package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
	"coe-seating/backend/utils"

	"gorm.io/gorm"
)

type ExamInput struct {
	CourseCode string `json:"course_code" binding:"required"`
	CourseName string `json:"course_name" binding:"required"`
	ExamDate   string `json:"exam_date" binding:"required"`
	StartTime  string `json:"start_time" binding:"required"`
	EndTime    string `json:"end_time" binding:"required"`
}

type ExamView struct {
	models.Examination
	CandidateCount  int64 `json:"candidate_count"`
	AllocationCount int64 `json:"allocation_count"`
}

type CandidateInput struct {
	UserID     uint64 `json:"user_id" binding:"required"`
	Dept       string `json:"dept" binding:"required"`
	RegisterNo string `json:"register_no" binding:"required"`
}

type AddCandidatesInput struct {
	Candidates []CandidateInput `json:"candidates" binding:"required"`
}

type ClashDetail struct {
	UserID            uint64 `json:"user_id"`
	StudentName       string `json:"student_name"`
	RegisterNo        string `json:"register_no"`
	ConflictingExamID uint64 `json:"conflicting_exam_id"`
	CourseCode        string `json:"course_code"`
	CourseName        string `json:"course_name"`
	StartTime         string `json:"start_time"`
	EndTime           string `json:"end_time"`
}

type ExamService struct {
	db         *gorm.DB
	exams      *repositories.ExamRepository
	halls      *repositories.HallRepository
	candidates *repositories.CandidateRepository
	allocations *repositories.AllocationRepository
	users      *repositories.UserRepository
	audits     *AuditService
}

func NewExamService(
	db *gorm.DB,
	exams *repositories.ExamRepository,
	halls *repositories.HallRepository,
	candidates *repositories.CandidateRepository,
	allocations *repositories.AllocationRepository,
	users *repositories.UserRepository,
	audits *AuditService,
) *ExamService {
	return &ExamService{
		db: db, exams: exams, halls: halls, candidates: candidates,
		allocations: allocations, users: users, audits: audits,
	}
}

func (s *ExamService) Create(ctx context.Context, actor *models.User, input ExamInput) (*models.Examination, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	courseCode, courseName, date, start, end, err := validateExamInput(input, false)
	if err != nil {
		return nil, err
	}

	exam := &models.Examination{
		CourseCode: courseCode,
		CourseName: courseName,
		ExamDate:   date,
		StartTime:  start,
		EndTime:    end,
		ExamStatus: models.ExamDraft,
		CreatedBy:  actor.ID,
		Status:     models.StatusActive,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.exams.WithTx(tx).Create(ctx, exam); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "exam.created", "examination", exam.ID, map[string]any{
			"course_code": exam.CourseCode, "course_name": exam.CourseName,
			"exam_date": exam.ExamDate.String(), "start_time": string(exam.StartTime),
			"end_time": string(exam.EndTime), "exam_status": exam.ExamStatus,
		})
	})
	if err != nil {
		return nil, apperrors.Internal("Could not create examination")
	}
	return exam, nil
}

func (s *ExamService) Update(ctx context.Context, actor *models.User, examID uint64, input ExamInput) (*models.Examination, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	courseCode, courseName, date, start, end, err := validateExamInput(input, false)
	if err != nil {
		return nil, err
	}

	var updated *models.Examination
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.exams.WithTx(tx)
		exam, err := repo.FindActiveByIDForUpdate(ctx, examID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Examination not found")
			}
			return err
		}
		if exam.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this examination")
		}
		if exam.ExamStatus != models.ExamDraft {
			return apperrors.Conflict("Only draft examinations can be edited")
		}

		candidateRows, err := s.candidates.WithTx(tx).ListActiveByExam(ctx, exam.ID)
		if err != nil {
			return err
		}
		userIDs := make([]uint64, 0, len(candidateRows))
		registerByUser := make(map[uint64]string, len(candidateRows))
		for _, candidate := range candidateRows {
			userIDs = append(userIDs, candidate.UserID)
			registerByUser[candidate.UserID] = candidate.RegisterNo
		}
		if len(userIDs) > 0 {
			candidacies, err := s.candidates.WithTx(tx).ListCandidaciesForUsersOnDate(ctx, userIDs, date, exam.ID)
			if err != nil {
				return err
			}
			clashes := detectClashes(candidacies, userIDs, registerByUser, start, end)
			if len(clashes) > 0 {
				return apperrors.Conflict("The updated date/time clashes with other examinations for existing candidates", clashes)
			}
		}

		exam.CourseCode = courseCode
		exam.CourseName = courseName
		exam.ExamDate = date
		exam.StartTime = start
		exam.EndTime = end
		if err := repo.Update(ctx, exam); err != nil {
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "exam.updated", "examination", exam.ID, map[string]any{
			"course_code": exam.CourseCode, "exam_date": exam.ExamDate.String(),
			"start_time": string(exam.StartTime), "end_time": string(exam.EndTime),
		}); err != nil {
			return err
		}
		updated = exam
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not update examination")
	}
	return updated, nil
}

func (s *ExamService) Delete(ctx context.Context, actor *models.User, examID uint64) error {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		exam, err := s.exams.WithTx(tx).FindActiveByIDForUpdate(ctx, examID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Examination not found")
			}
			return err
		}
		if exam.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this examination")
		}
		if exam.ExamStatus == models.ExamAllocated || exam.ExamStatus == models.ExamPublished {
			return apperrors.Conflict("Allocated or published examinations cannot be deleted")
		}

		// Soft-delete dependent active rows before the exam itself. Foreign
		// keys remain intact, preserving history and referential consistency.
		if err := s.candidates.WithTx(tx).SoftDeleteByExam(ctx, exam.ID); err != nil {
			return err
		}
		if err := s.allocations.WithTx(tx).SoftDeleteByExam(ctx, exam.ID); err != nil {
			return err
		}
		if err := s.exams.WithTx(tx).SoftDelete(ctx, exam.ID); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "exam.deleted", "examination", exam.ID, map[string]any{
			"course_code": exam.CourseCode, "exam_status": exam.ExamStatus,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return err
		}
		return apperrors.Internal("Could not delete examination")
	}
	return nil
}

// Cancel is a server-controlled transition. The client never supplies a status.
func (s *ExamService) Cancel(ctx context.Context, actor *models.User, examID uint64) error {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		exam, err := s.exams.WithTx(tx).FindActiveByIDForUpdate(ctx, examID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Examination not found")
			}
			return err
		}
		if exam.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this examination")
		}
		if exam.ExamStatus != models.ExamDraft && exam.ExamStatus != models.ExamAllocated {
			return apperrors.Conflict("Only draft or allocated examinations can be cancelled")
		}
		previous := exam.ExamStatus
		if exam.ExamStatus == models.ExamAllocated {
			if err := s.allocations.WithTx(tx).SoftDeleteByExam(ctx, exam.ID); err != nil {
				return err
			}
		}
		if err := s.exams.WithTx(tx).UpdateStatus(ctx, exam.ID, models.ExamCancelled); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "exam.cancelled", "examination", exam.ID, map[string]any{
			"previous_status": previous, "new_status": models.ExamCancelled,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return err
		}
		return apperrors.Internal("Could not cancel examination")
	}
	return nil
}

func (s *ExamService) Get(ctx context.Context, actor *models.User, examID uint64) (*ExamView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	exam, err := s.exams.FindActiveByIDForOwner(ctx, examID, actor.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Examination not found")
		}
		return nil, apperrors.Internal("Could not load examination")
	}
	candidates, _ := s.candidates.CountActiveByExam(ctx, exam.ID)
	allocations, _ := s.allocations.CountActiveByExam(ctx, exam.ID)
	return &ExamView{Examination: *exam, CandidateCount: candidates, AllocationCount: allocations}, nil
}

func (s *ExamService) List(ctx context.Context, actor *models.User, filters repositories.ExamFilters) ([]ExamView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if filters.Status != "" && !validExamStatus(filters.Status) {
		return nil, apperrors.BadRequest("Invalid examination status filter")
	}
	if filters.Date != "" {
		if _, err := models.ParseDate(filters.Date); err != nil {
			return nil, apperrors.BadRequest("Invalid date filter; use YYYY-MM-DD")
		}
	}
	filters.Search = cleanText(filters.Search)
	exams, err := s.exams.ListByOwner(ctx, actor.ID, filters)
	if err != nil {
		return nil, apperrors.Internal("Could not load examinations")
	}
	ids := make([]uint64, 0, len(exams))
	for _, exam := range exams {
		ids = append(ids, exam.ID)
	}
	candidateCounts, _ := s.exams.CountCandidatesByExamIDs(ctx, ids)
	allocationCounts, _ := s.exams.CountAllocationsByExamIDs(ctx, ids)
	views := make([]ExamView, 0, len(exams))
	for _, exam := range exams {
		views = append(views, ExamView{
			Examination: exam,
			CandidateCount: candidateCounts[exam.ID],
			AllocationCount: allocationCounts[exam.ID],
		})
	}
	return views, nil
}

func (s *ExamService) AddCandidates(ctx context.Context, actor *models.User, examID uint64, input AddCandidatesInput) ([]models.CandidateView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if len(input.Candidates) == 0 {
		return nil, apperrors.BadRequest("At least one candidate is required")
	}
	if len(input.Candidates) > 500 {
		return nil, apperrors.BadRequest("A single bulk request may contain at most 500 candidates")
	}

	var result []models.CandidateView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		exam, err := s.exams.WithTx(tx).FindActiveByIDForUpdate(ctx, examID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Examination not found")
			}
			return err
		}
		if exam.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this examination")
		}
		if exam.ExamStatus != models.ExamDraft {
			return apperrors.Conflict("Candidates can only be added to a draft examination")
		}

		userIDs := make([]uint64, 0, len(input.Candidates))
		for _, item := range input.Candidates {
			if item.UserID == 0 {
				return apperrors.BadRequest("Every candidate must reference a valid student user_id")
			}
			userIDs = append(userIDs, item.UserID)
		}
		users, err := s.users.WithTx(tx).FindActiveStudentsByIDs(ctx, uniqueUint64(userIDs))
		if err != nil {
			return err
		}
		userByID := make(map[uint64]models.User, len(users))
		for _, user := range users {
			userByID[user.ID] = user
		}
		if len(userByID) != len(uniqueUint64(userIDs)) {
			missing := make([]uint64, 0)
			for _, id := range uniqueUint64(userIDs) {
				if _, ok := userByID[id]; !ok {
					missing = append(missing, id)
				}
			}
			return apperrors.BadRequest("Some candidates are not active student accounts", map[string]any{"invalid_user_ids": missing})
		}

		existing, err := s.candidates.WithTx(tx).ListActiveByExam(ctx, exam.ID)
		if err != nil {
			return err
		}
		existingUsers := make(map[uint64]bool, len(existing))
		existingRegister := make(map[string]bool, len(existing))
		for _, candidate := range existing {
			existingUsers[candidate.UserID] = true
			existingRegister[strings.ToUpper(candidate.RegisterNo)] = true
		}

		seenUsers := make(map[uint64]bool, len(input.Candidates))
		seenRegister := make(map[string]bool, len(input.Candidates))
		toCreate := make([]models.ExamCandidate, 0, len(input.Candidates))
		for _, item := range input.Candidates {
			dept := cleanText(item.Dept)
			register := strings.ToUpper(strings.TrimSpace(item.RegisterNo))
			if err := validateLength("Department", dept, 1, 120); err != nil {
				return err
			}
			if !utils.ValidRegisterNo(register) {
				return apperrors.BadRequest("Register number contains invalid characters", map[string]any{"register_no": item.RegisterNo})
			}
			if seenUsers[item.UserID] || existingUsers[item.UserID] {
				return apperrors.Conflict("The same student cannot be added to an examination twice", map[string]any{"user_id": item.UserID})
			}
			if seenRegister[register] || existingRegister[register] {
				return apperrors.Conflict("Register number is already used in this examination", map[string]any{"register_no": register})
			}
			seenUsers[item.UserID] = true
			seenRegister[register] = true
			toCreate = append(toCreate, models.ExamCandidate{
				ExaminationID: exam.ID,
				UserID:        item.UserID,
				Dept:          dept,
				RegisterNo:    register,
				Status:        models.StatusActive,
			})
		}

		// Same-day interval clash detection across the students' active exams.
		candidacies, err := s.candidates.WithTx(tx).ListCandidaciesForUsersOnDate(ctx, uniqueUint64(userIDs), exam.ExamDate, exam.ID)
		if err != nil {
			return err
		}
		registerByUser := make(map[uint64]string, len(toCreate))
		studentNames := make(map[uint64]string, len(toCreate))
		for _, candidate := range toCreate {
			registerByUser[candidate.UserID] = candidate.RegisterNo
			studentNames[candidate.UserID] = userByID[candidate.UserID].Name
		}
		clashes := detectClashesWithNames(candidacies, registerByUser, studentNames, exam.StartTime, exam.EndTime)
		if len(clashes) > 0 {
			return apperrors.Conflict("One or more candidates clash with another examination on the same date", clashes)
		}

		if err := s.candidates.WithTx(tx).CreateBatch(ctx, toCreate); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("A candidate or register number is already present in this examination")
			}
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "candidates.added", "examination", exam.ID, map[string]any{
			"count": len(toCreate), "user_ids": uniqueUint64(userIDs),
			"register_nos": sortedKeys(seenRegister),
		}); err != nil {
			return err
		}

		result, err = s.candidates.WithTx(tx).ListByExamWithUser(ctx, exam.ID)
		return err
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not add candidates")
	}
	return result, nil
}

func (s *ExamService) ListCandidates(ctx context.Context, actor *models.User, examID uint64, search string) ([]models.CandidateView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	exam, err := s.exams.FindActiveByIDForOwner(ctx, examID, actor.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Examination not found")
		}
		return nil, apperrors.Internal("Could not load examination")
	}
	rows, err := s.candidates.ListByExamWithUser(ctx, exam.ID)
	if err != nil {
		return nil, apperrors.Internal("Could not load candidates")
	}
	search = strings.TrimSpace(search)
	if search == "" {
		return rows, nil
	}
	filtered := make([]models.CandidateView, 0)
	for _, row := range rows {
		if strings.Contains(strings.ToLower(row.RegisterNo), strings.ToLower(search)) ||
			strings.Contains(strings.ToLower(row.StudentName), strings.ToLower(search)) {
			filtered = append(filtered, row)
		}
	}
	return filtered, nil
}

func validateExamInput(input ExamInput, allowPast bool) (string, string, models.Date, models.TimeOfDay, models.TimeOfDay, error) {
	courseCode := utils.NormalizeCourseCode(input.CourseCode)
	courseName := cleanText(input.CourseName)
	if !utils.ValidCourseCode(courseCode) {
		return "", "", models.Date{}, "", "", apperrors.BadRequest("Course code must be 2-20 characters using letters, numbers or hyphens")
	}
	if err := validateLength("Course name", courseName, 2, 200); err != nil {
		return "", "", models.Date{}, "", "", err
	}
	date, start, end, err := utils.ValidateExamInput(input.ExamDate, input.StartTime, input.EndTime, allowPast)
	if err != nil {
		return "", "", models.Date{}, "", "", apperrors.BadRequest(err.Error())
	}
	return courseCode, courseName, date, start, end, nil
}

func validExamStatus(status string) bool {
	switch status {
	case models.ExamDraft, models.ExamAllocated, models.ExamPublished, models.ExamCancelled:
		return true
	default:
		return false
	}
}

func detectClashes(
	candidacies []repositories.StudentExamOnDate,
	userIDs []uint64,
	registerByUser map[uint64]string,
	start, end models.TimeOfDay,
) []ClashDetail {
	names := make(map[uint64]string, len(userIDs))
	return detectClashesWithNames(candidacies, registerByUser, names, start, end)
}

func detectClashesWithNames(
	candidacies []repositories.StudentExamOnDate,
	registerByUser map[uint64]string,
	studentNames map[uint64]string,
	start, end models.TimeOfDay,
) []ClashDetail {
	clashes := make([]ClashDetail, 0)
	for _, row := range candidacies {
		if row.StartTime.Minutes() < end.Minutes() && start.Minutes() < row.EndTime.Minutes() {
			clashes = append(clashes, ClashDetail{
				UserID: row.UserID, StudentName: studentNames[row.UserID],
				RegisterNo: registerByUser[row.UserID], ConflictingExamID: row.ExamID,
				CourseCode: row.CourseCode, CourseName: row.CourseName,
				StartTime: string(row.StartTime), EndTime: string(row.EndTime),
			})
		}
	}
	return clashes
}

func uniqueUint64(values []uint64) []uint64 {
	seen := make(map[uint64]bool, len(values))
	result := make([]uint64, 0, len(values))
	for _, value := range values {
		if value == 0 || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func sortedKeys(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sortStrings(result)
	return result
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

var _ = fmt.Sprintf
