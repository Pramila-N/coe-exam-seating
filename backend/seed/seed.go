// Package seed creates idempotent local-development data.
//
// Every account uses the shared demo password documented in
// docs/development-credentials.md. This package must never be run against a
// production database.
package seed

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"coe-seating/backend/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const DemoPassword = "Password@123"

type userSpec struct {
	Name  string
	Email string
	Role  string
}

type studentSpec struct {
	userSpec
	Dept       string
	RegisterNo string
}

var admins = []userSpec{
	{"Dr. Ananya Rao", "ananya.rao@iecc.edu", models.RoleAdmin},
	{"Prof. Vikram Menon", "vikram.menon@iecc.edu", models.RoleAdmin},
	{"Dr. Meera Iyer", "meera.iyer@iecc.edu", models.RoleAdmin},
}

var invigilators = []userSpec{
	{"Suresh Kumar", "suresh.kumar@iecc.edu", models.RoleInvigilator},
	{"Lakshmi Nair", "lakshmi.nair@iecc.edu", models.RoleInvigilator},
}

var students = []studentSpec{
	{userSpec{"Aarav Sharma", "aarav.sharma@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-001"},
	{userSpec{"Diya Patel", "diya.patel@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-002"},
	{userSpec{"Rohan Verma", "rohan.verma@student.iecc.edu", models.RoleStudent}, "ECE", "IECC-ECE-2023-003"},
	{userSpec{"Ishita Nair", "ishita.nair@student.iecc.edu", models.RoleStudent}, "EEE", "IECC-EEE-2023-004"},
	{userSpec{"Kabir Singh", "kabir.singh@student.iecc.edu", models.RoleStudent}, "MECH", "IECC-MEC-2023-005"},
	{userSpec{"Ananya Gupta", "ananya.gupta@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-006"},
	{userSpec{"Aditya Menon", "aditya.menon@student.iecc.edu", models.RoleStudent}, "ECE", "IECC-ECE-2023-007"},
	{userSpec{"Sneha Reddy", "sneha.reddy@student.iecc.edu", models.RoleStudent}, "CIVIL", "IECC-CIV-2023-008"},
	{userSpec{"Arjun Das", "arjun.das@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-009"},
	{userSpec{"Priya Krishnan", "priya.krishnan@student.iecc.edu", models.RoleStudent}, "EEE", "IECC-EEE-2023-010"},
	{userSpec{"Rahul Joshi", "rahul.joshi@student.iecc.edu", models.RoleStudent}, "MECH", "IECC-MEC-2023-011"},
	{userSpec{"Nisha Pillai", "nisha.pillai@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-012"},
	{userSpec{"Vihaan Mehta", "vihaan.mehta@student.iecc.edu", models.RoleStudent}, "ECE", "IECC-ECE-2023-013"},
	{userSpec{"Tara Iyer", "tara.iyer@student.iecc.edu", models.RoleStudent}, "CIVIL", "IECC-CIV-2023-014"},
	{userSpec{"Dev Malhotra", "dev.malhotra@student.iecc.edu", models.RoleStudent}, "CSE", "IECC-CSE-2023-015"},
}

type hallSpec struct {
	Name        string
	Block       string
	Rows        int
	SeatsPerRow int
}

// Run creates the development dataset. It is safe to call repeatedly: users
// are upserted by email, and other rows are matched by their natural
// development keys before insertion.
func Run(db *gorm.DB) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}

	adminUsers, err := ensureUsers(db, admins, string(hash))
	if err != nil {
		return err
	}
	invigilatorUsers, err := ensureUsers(db, invigilators, string(hash))
	if err != nil {
		return err
	}
	studentUsers, err := ensureUsers(db, studentSpecsToUsers(students), string(hash))
	if err != nil {
		return err
	}

	// Admin 1 owns the main demo dataset.
	adminA := adminUsers[0]
	adminB := adminUsers[1]

	hallsA, err := ensureHalls(db, adminA.ID, []hallSpec{
		{"Hall A", "Block A", 6, 10},
		{"Hall B", "Block B", 5, 8},
		{"Hall C", "Block C", 4, 8},
	})
	if err != nil {
		return err
	}
	hallsB, err := ensureHalls(db, adminB.ID, []hallSpec{
		{"Hall D", "Block D", 5, 6},
	})
	if err != nil {
		return err
	}

	now := time.Now()
	examDraft, err := ensureExam(db, adminA.ID, "CS301", "Data Structures", models.NewDate(now.AddDate(0, 0, 7)), "09:00", "12:00")
	if err != nil {
		return err
	}
	examPublished, err := ensureExam(db, adminA.ID, "CS302", "Operating Systems", models.NewDate(now.AddDate(0, 0, 10)), "09:00", "12:00")
	if err != nil {
		return err
	}
	_, err = ensureExam(db, adminB.ID, "EC201", "Digital Electronics", models.NewDate(now.AddDate(0, 0, 8)), "14:00", "16:00")
	if err != nil {
		return err
	}

	if err := ensureCandidates(db, examDraft.ID, studentUsers, 15); err != nil {
		return err
	}
	if err := ensureCandidates(db, examPublished.ID, studentUsers, 12); err != nil {
		return err
	}
	if err := ensurePublishedAllocations(db, examPublished, hallsA); err != nil {
		return err
	}
	if err := ensureAssignments(db, examPublished.ID, hallsA, invigilatorUsers); err != nil {
		return err
	}
	if err := ensureAuditSamples(db, adminA.ID, hallsA, examDraft, examPublished); err != nil {
		return err
	}

	_ = hallsB
	log.Printf("seed ready: admins=%d invigilators=%d students=%d halls=%d exams=3",
		len(adminUsers), len(invigilatorUsers), len(studentUsers), len(hallsA)+len(hallsB))
	return nil
}

func studentSpecsToUsers(specs []studentSpec) []userSpec {
	users := make([]userSpec, 0, len(specs))
	for _, spec := range specs {
		users = append(users, spec.userSpec)
	}
	return users
}

func ensureUsers(db *gorm.DB, specs []userSpec, hash string) ([]models.User, error) {
	result := make([]models.User, 0, len(specs))
	for _, spec := range specs {
		var user models.User
		err := db.Where("email = ?", spec.Email).First(&user).Error
		if err == gorm.ErrRecordNotFound {
			user = models.User{
				Name: spec.Name, Email: spec.Email, PasswordHash: hash,
				Role: spec.Role, Status: models.StatusActive,
			}
			if err := db.Create(&user).Error; err != nil {
				return nil, fmt.Errorf("create user %s: %w", spec.Email, err)
			}
		} else if err != nil {
			return nil, err
		} else {
			// Keep demo credentials deterministic even if the DB was edited.
			user.Name = spec.Name
			user.PasswordHash = hash
			user.Role = spec.Role
			user.Status = models.StatusActive
			if err := db.Save(&user).Error; err != nil {
				return nil, fmt.Errorf("update user %s: %w", spec.Email, err)
			}
		}
		result = append(result, user)
	}
	return result, nil
}

func ensureHalls(db *gorm.DB, ownerID uint64, specs []hallSpec) ([]models.Hall, error) {
	result := make([]models.Hall, 0, len(specs))
	for _, spec := range specs {
		var hall models.Hall
		err := db.Where("created_by = ? AND name = ? AND status = ?", ownerID, spec.Name, models.StatusActive).
			First(&hall).Error
		if err == gorm.ErrRecordNotFound {
			hall = models.Hall{
				Name: spec.Name, Block: spec.Block,
				Capacity: spec.Rows * spec.SeatsPerRow,
				Rows: spec.Rows, SeatsPerRow: spec.SeatsPerRow,
				CreatedBy: ownerID, Status: models.StatusActive,
			}
			if err := db.Create(&hall).Error; err != nil {
				return nil, fmt.Errorf("create hall %s: %w", spec.Name, err)
			}
		} else if err != nil {
			return nil, err
		}
		result = append(result, hall)
	}
	return result, nil
}

func ensureExam(db *gorm.DB, ownerID uint64, code, name string, date models.Date, start, end string) (*models.Examination, error) {
	var exam models.Examination
	err := db.Where("created_by = ? AND course_code = ? AND status = ?", ownerID, code, models.StatusActive).
		First(&exam).Error
	if err == gorm.ErrRecordNotFound {
		exam = models.Examination{
			CourseCode: code, CourseName: name, ExamDate: date,
			StartTime: models.TimeOfDay(start), EndTime: models.TimeOfDay(end),
			ExamStatus: models.ExamDraft, CreatedBy: ownerID, Status: models.StatusActive,
		}
		if err := db.Create(&exam).Error; err != nil {
			return nil, fmt.Errorf("create exam %s: %w", code, err)
		}
	} else if err != nil {
		return nil, err
	}
	return &exam, nil
}

func ensureCandidates(db *gorm.DB, examID uint64, users []models.User, limit int) error {
	if limit > len(users) {
		limit = len(users)
	}
	for i := 0; i < limit; i++ {
		user := users[i]
		dept := "CSE"
		register := fmt.Sprintf("IECC-CSE-2023-%03d", i+1)
		if i < len(students) {
			dept = students[i].Dept
			register = students[i].RegisterNo
		}
		var count int64
		if err := db.Model(&models.ExamCandidate{}).
			Where("examination_id = ? AND user_id = ? AND status = ?", examID, user.ID, models.StatusActive).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		candidate := models.ExamCandidate{
			ExaminationID: examID, UserID: user.ID, Dept: dept,
			RegisterNo: register, Status: models.StatusActive,
		}
		if err := db.Create(&candidate).Error; err != nil {
			return fmt.Errorf("create candidate: %w", err)
		}
	}
	return nil
}

func ensurePublishedAllocations(db *gorm.DB, exam *models.Examination, halls []models.Hall) error {
	var count int64
	if err := db.Model(&models.SeatAllocation{}).
		Where("examination_id = ? AND status = ?", exam.ID, models.StatusActive).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	var candidates []models.ExamCandidate
	if err := db.Where("examination_id = ? AND status = ?", exam.ID, models.StatusActive).
		Order("register_no ASC, id ASC").Find(&candidates).Error; err != nil {
		return err
	}
	if len(candidates) == 0 {
		return nil
	}

	// Distribute the 12 seeded candidates: 10 in Hall A, 2 in Hall B.
	distribution := []struct {
		hall     models.Hall
		seatFrom int
		seatTo   int
	}{
		{halls[0], 0, 10},
		{halls[1], 10, 12},
	}
	allocated := 0
	for _, part := range distribution {
		labels := part.hall.SeatLabels()
		for i := part.seatFrom; i < part.seatTo && i < len(candidates) && i < len(labels); i++ {
			allocation := models.SeatAllocation{
				ExaminationID: exam.ID,
				UserID:        candidates[i].UserID,
				HallID:        part.hall.ID,
				SeatLabel:     labels[i-part.seatFrom],
				Status:        models.StatusActive,
			}
			if err := db.Create(&allocation).Error; err != nil {
				return fmt.Errorf("create seed allocation: %w", err)
			}
			allocated++
		}
	}
	if allocated != len(candidates) {
		return fmt.Errorf("seed allocation incomplete: candidates=%d allocated=%d", len(candidates), allocated)
	}
	if err := db.Model(&models.Examination{}).Where("id = ?", exam.ID).
		Update("exam_status", models.ExamPublished).Error; err != nil {
		return err
	}
	exam.ExamStatus = models.ExamPublished
	return nil
}

func ensureAssignments(db *gorm.DB, examID uint64, halls []models.Hall, invigilators []models.User) error {
	if len(halls) < 2 || len(invigilators) < 2 {
		return nil
	}
	pairs := []struct {
		hall models.Hall
		user models.User
	}{
		{halls[0], invigilators[0]},
		{halls[1], invigilators[1]},
	}
	for _, pair := range pairs {
		var count int64
		if err := db.Model(&models.InvigilatorAssignment{}).
			Where("examination_id = ? AND hall_id = ? AND invigilator_user_id = ? AND status = ?",
				examID, pair.hall.ID, pair.user.ID, models.StatusActive).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		assignment := models.InvigilatorAssignment{
			ExaminationID: examID, HallID: pair.hall.ID,
			InvigilatorUserID: pair.user.ID, Status: models.StatusActive,
		}
		if err := db.Create(&assignment).Error; err != nil {
			return err
		}
	}
	return nil
}

func ensureAuditSamples(db *gorm.DB, actorID uint64, halls []models.Hall, draft, published *models.Examination) error {
	var count int64
	if err := db.Model(&models.AuditLog{}).Where("actor_user_id = ?", actorID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now()
	samples := []models.AuditLog{
		{ActorUserID: actorID, Action: "hall.created", EntityType: "hall", EntityID: halls[0].ID,
			Details: jsonString(map[string]any{"name": halls[0].Name, "block": halls[0].Block}), CreatedAt: now.Add(-48 * time.Hour)},
		{ActorUserID: actorID, Action: "exam.created", EntityType: "examination", EntityID: draft.ID,
			Details: jsonString(map[string]any{"course_code": draft.CourseCode}), CreatedAt: now.Add(-36 * time.Hour)},
		{ActorUserID: actorID, Action: "candidates.added", EntityType: "examination", EntityID: draft.ID,
			Details: jsonString(map[string]any{"count": 15}), CreatedAt: now.Add(-30 * time.Hour)},
		{ActorUserID: actorID, Action: "allocation.generated", EntityType: "examination", EntityID: published.ID,
			Details: jsonString(map[string]any{"candidate_count": 12, "allocated_count": 12}), CreatedAt: now.Add(-24 * time.Hour)},
		{ActorUserID: actorID, Action: "exam.published", EntityType: "examination", EntityID: published.ID,
			Details: jsonString(map[string]any{"course_code": published.CourseCode}), CreatedAt: now.Add(-20 * time.Hour)},
	}
	for _, sample := range samples {
		if err := db.Create(&sample).Error; err != nil {
			return err
		}
	}
	return nil
}

func jsonString(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(data)
}
