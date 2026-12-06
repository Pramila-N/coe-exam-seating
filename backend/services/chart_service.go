package services

import (
	"context"
	"errors"
	"sort"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"

	"gorm.io/gorm"
)

type ChartExam struct {
	ID         uint64           `json:"id"`
	CourseCode string           `json:"course_code"`
	CourseName string           `json:"course_name"`
	ExamDate   models.Date      `json:"exam_date"`
	StartTime  models.TimeOfDay `json:"start_time"`
	EndTime    models.TimeOfDay `json:"end_time"`
	ExamStatus string           `json:"exam_status"`
}

type ChartSeat struct {
	SeatLabel    string  `json:"seat_label"`
	Row          int     `json:"row"`
	Seat         int     `json:"seat"`
	Occupied     bool    `json:"occupied"`
	AllocationID *uint64 `json:"allocation_id,omitempty"`
	RegisterNo   string  `json:"register_no,omitempty"`
	StudentName  string  `json:"student_name,omitempty"`
	Dept         string  `json:"dept,omitempty"`
}

type ChartHall struct {
	HallID             uint64      `json:"hall_id"`
	HallName           string      `json:"hall_name"`
	Block              string      `json:"block"`
	Capacity           int         `json:"capacity"`
	Rows               int         `json:"rows"`
	SeatsPerRow        int         `json:"seats_per_row"`
	Occupied           int         `json:"occupied"`
	Vacant             int         `json:"vacant"`
	UtilizationPercent float64     `json:"utilization_percent"`
	Seats              []ChartSeat `json:"seats"`
}

type ExamChart struct {
	Examination     ChartExam   `json:"examination"`
	CandidateCount  int64       `json:"candidate_count"`
	AllocatedCount  int64       `json:"allocated_count"`
	Halls           []ChartHall `json:"halls"`
	TotalOccupied   int         `json:"total_occupied"`
	TotalVacant     int         `json:"total_vacant"`
}

type MySeatItem struct {
	ExaminationID uint64           `json:"examination_id"`
	CourseCode    string           `json:"course_code"`
	CourseName    string           `json:"course_name"`
	ExamDate      models.Date      `json:"exam_date"`
	StartTime     models.TimeOfDay `json:"start_time"`
	EndTime       models.TimeOfDay `json:"end_time"`
	HallName      string           `json:"hall_name"`
	Block         string           `json:"block"`
	Row           int              `json:"row"`
	Desk          int              `json:"desk"`
	SeatLabel     string           `json:"seat_label"`
}

type ChartService struct {
	exams       *repositories.ExamRepository
	candidates  *repositories.CandidateRepository
	allocations *repositories.AllocationRepository
	assignments *repositories.AssignmentRepository
}

func NewChartService(
	exams *repositories.ExamRepository,
	candidates *repositories.CandidateRepository,
	allocations *repositories.AllocationRepository,
	assignments *repositories.AssignmentRepository,
) *ChartService {
	return &ChartService{exams: exams, candidates: candidates, allocations: allocations, assignments: assignments}
}

// GetChart returns the full hall layout including vacant seats. Frontend code
// renders this data; it never computes assignments itself.
func (s *ChartService) GetChart(ctx context.Context, actor *models.User, examID uint64, hallID *uint64) (*ExamChart, error) {
	exam, err := s.exams.FindActiveByID(ctx, examID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Examination not found")
		}
		return nil, apperrors.Internal("Could not load examination")
	}

	allowedHalls := make(map[uint64]bool)
	restrictHalls := false

	switch actor.Role {
	case models.RoleAdmin:
		if exam.CreatedBy != actor.ID {
			return nil, apperrors.Forbidden("You do not own this examination")
		}
	case models.RoleInvigilator:
		if exam.ExamStatus != models.ExamPublished {
			return nil, apperrors.Forbidden("Only published seating charts are available to invigilators")
		}
		ids, err := s.assignments.AssignedHallIDs(ctx, exam.ID, actor.ID)
		if err != nil {
			return nil, apperrors.Internal("Could not verify invigilator assignment")
		}
		if len(ids) == 0 {
			return nil, apperrors.Forbidden("You are not assigned to this examination")
		}
		restrictHalls = true
		for _, id := range ids {
			allowedHalls[id] = true
		}
	case models.RoleStudent:
		// Students never receive the staff chart: it contains other students'
		// personal information. They use GET /coe/exams/my-seat instead.
		return nil, apperrors.Forbidden("Students cannot access the seating chart API; use My Seat")
	default:
		return nil, apperrors.Forbidden("You do not have permission to view this chart")
	}

	if hallID != nil && !restrictHalls {
		// For admins the hall must be part of this exam's active allocation data.
		rows, err := s.allocations.ListActiveByExam(ctx, exam.ID)
		if err != nil {
			return nil, apperrors.Internal("Could not validate hall")
		}
		found := false
		for _, row := range rows {
			if row.HallID == *hallID {
				found = true
				break
			}
		}
		if !found {
			return nil, apperrors.NotFound("The requested hall is not part of this examination's seating data")
		}
	}
	if hallID != nil && restrictHalls && !allowedHalls[*hallID] {
		return nil, apperrors.Forbidden("You are not assigned to the requested hall")
	}

	rows, err := s.allocations.ListActiveByExamWithDetails(ctx, exam.ID)
	if err != nil {
		return nil, apperrors.Internal("Could not load seating data")
	}
	candidateCount, _ := s.candidates.CountActiveByExam(ctx, exam.ID)

	type hallBuild struct {
		info  repositories.AllocationView
		seats map[string]repositories.AllocationView
	}
	builds := make(map[uint64]*hallBuild)
	for _, row := range rows {
		if hallID != nil && row.HallID != *hallID {
			continue
		}
		if restrictHalls && !allowedHalls[row.HallID] {
			continue
		}
		build, ok := builds[row.HallID]
		if !ok {
			build = &hallBuild{info: row, seats: make(map[string]repositories.AllocationView)}
			builds[row.HallID] = build
		}
		build.seats[row.SeatLabel] = row
	}
	if hallID != nil && len(builds) == 0 {
		return nil, apperrors.NotFound("No seating data is available for the requested hall")
	}

	hallIDs := make([]uint64, 0, len(builds))
	for id := range builds {
		hallIDs = append(hallIDs, id)
	}
	sort.Slice(hallIDs, func(i, j int) bool {
		left := builds[hallIDs[i]].info
		right := builds[hallIDs[j]].info
		if left.HallName == right.HallName {
			return left.HallID < right.HallID
		}
		return left.HallName < right.HallName
	})

	chart := &ExamChart{
		Examination: ChartExam{
			ID: exam.ID, CourseCode: exam.CourseCode, CourseName: exam.CourseName,
			ExamDate: exam.ExamDate, StartTime: exam.StartTime, EndTime: exam.EndTime,
			ExamStatus: exam.ExamStatus,
		},
		CandidateCount: candidateCount,
		Halls:          make([]ChartHall, 0, len(hallIDs)),
	}
	for _, id := range hallIDs {
		build := builds[id]
		hall := ChartHall{
			HallID: build.info.HallID, HallName: build.info.HallName,
			Block: build.info.Block, Capacity: build.info.HallCapacity,
			Rows: build.info.HallRows, SeatsPerRow: build.info.SeatsPerRow,
		}
		hallModel := models.Hall{
			ID: build.info.HallID, Name: build.info.HallName, Block: build.info.Block,
			Capacity: build.info.HallCapacity, Rows: build.info.HallRows,
			SeatsPerRow: build.info.SeatsPerRow,
		}
		for _, label := range hallModel.SeatLabels() {
			row, seat, ok := models.ParseSeatLabel(label)
			if !ok {
				continue
			}
			chartSeat := ChartSeat{SeatLabel: label, Row: row, Seat: seat}
			if allocation, occupied := build.seats[label]; occupied {
				allocationID := allocation.ID
				chartSeat.Occupied = true
				chartSeat.AllocationID = &allocationID
				chartSeat.RegisterNo = allocation.RegisterNo
				chartSeat.StudentName = allocation.StudentName
				chartSeat.Dept = allocation.Dept
				hall.Occupied++
				chart.TotalOccupied++
			}
			hall.Seats = append(hall.Seats, chartSeat)
		}
		hall.Vacant = hall.Capacity - hall.Occupied
		if hall.Vacant < 0 {
			hall.Vacant = 0
		}
		hall.UtilizationPercent = utilization(int64(hall.Occupied), hall.Capacity)
		chart.TotalVacant += hall.Vacant
		chart.Halls = append(chart.Halls, hall)
	}
	// Count only the allocations visible in this response. Administrators see
	// every hall, while invigilators receive just the halls assigned to them.
	chart.AllocatedCount = int64(chart.TotalOccupied)
	return chart, nil
}

// MySeat derives the student identity exclusively from the JWT-authenticated
// actor. No user/student id is accepted from the request.
func (s *ChartService) MySeat(ctx context.Context, actor *models.User) ([]MySeatItem, error) {
	if err := requireRole(actor, models.RoleStudent); err != nil {
		return nil, err
	}
	rows, err := s.allocations.ListPublishedByUser(ctx, actor.ID)
	if err != nil {
		return nil, apperrors.Internal("Could not load your seat")
	}
	if len(rows) == 0 {
		return nil, apperrors.NotFound("No published seat is available for your account")
	}
	items := make([]MySeatItem, 0, len(rows))
	for _, row := range rows {
		rowNumber, desk, ok := models.ParseSeatLabel(row.SeatLabel)
		if !ok {
			continue
		}
		items = append(items, MySeatItem{
			ExaminationID: row.ExaminationID,
			CourseCode: row.CourseCode, CourseName: row.CourseName,
			ExamDate: row.ExamDate, StartTime: row.StartTime, EndTime: row.EndTime,
			HallName: row.HallName, Block: row.Block,
			Row: rowNumber, Desk: desk, SeatLabel: row.SeatLabel,
		})
	}
	if len(items) == 0 {
		return nil, apperrors.NotFound("No published seat is available for your account")
	}
	return items, nil
}
