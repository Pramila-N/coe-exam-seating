package services

import (
	"context"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
)

type DashboardStats struct {
	TotalHalls        int   `json:"total_halls"`
	TotalCapacity     int   `json:"total_capacity"`
	TotalExams        int   `json:"total_exams"`
	TotalCandidates   int64 `json:"total_candidates"`
	TotalAllocations  int64 `json:"total_allocations"`
	DraftExams        int   `json:"draft_exams"`
	AllocatedExams    int   `json:"allocated_exams"`
	PublishedExams    int   `json:"published_exams"`
	CancelledExams    int   `json:"cancelled_exams"`
}

type HallUtilization struct {
	HallID             uint64  `json:"hall_id"`
	HallName           string  `json:"hall_name"`
	Block              string  `json:"block"`
	Capacity           int     `json:"capacity"`
	Occupied           int     `json:"occupied"`
	Vacant             int     `json:"vacant"`
	UtilizationPercent float64 `json:"utilization_percent"`
	ExamID             uint64  `json:"exam_id,omitempty"`
	ExamCourseCode     string  `json:"exam_course_code,omitempty"`
}

type Dashboard struct {
	Stats        DashboardStats            `json:"stats"`
	Halls        []HallUtilization         `json:"halls"`
	RecentAudit  []repositories.AuditView  `json:"recent_audit"`
}

type DashboardService struct {
	exams       *repositories.ExamRepository
	halls       *repositories.HallRepository
	allocations *repositories.AllocationRepository
	audits      *AuditService
}

func NewDashboardService(
	exams *repositories.ExamRepository,
	halls *repositories.HallRepository,
	allocations *repositories.AllocationRepository,
	audits *AuditService,
) *DashboardService {
	return &DashboardService{exams: exams, halls: halls, allocations: allocations, audits: audits}
}

func (s *DashboardService) Get(ctx context.Context, actor *models.User) (*Dashboard, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	halls, err := s.halls.ListActiveByOwner(ctx, actor.ID)
	if err != nil {
		return nil, apperrors.Internal("Could not load dashboard halls")
	}
	exams, err := s.exams.ListByOwner(ctx, actor.ID, repositories.ExamFilters{})
	if err != nil {
		return nil, apperrors.Internal("Could not load dashboard examinations")
	}
	candidates, _ := s.exams.CountActiveCandidates(ctx, actor.ID)
	allocations, _ := s.exams.CountActiveAllocations(ctx, actor.ID)

	stats := DashboardStats{
		TotalHalls: len(halls), TotalExams: len(exams),
		TotalCandidates: candidates, TotalAllocations: allocations,
	}
	for _, hall := range halls {
		stats.TotalCapacity += hall.Capacity
	}
	for _, exam := range exams {
		switch exam.ExamStatus {
		case models.ExamDraft:
			stats.DraftExams++
		case models.ExamAllocated:
			stats.AllocatedExams++
		case models.ExamPublished:
			stats.PublishedExams++
		case models.ExamCancelled:
			stats.CancelledExams++
		}
	}

	// Hall utilization is measured against the most recent allocated or
	// published examination that uses each hall. Seats are reused between
	// exams, so summing allocations across exams would not represent physical
	// occupancy.
	type occupancy struct {
		count      int
		examID     uint64
		courseCode string
	}
	latest := make(map[uint64]occupancy)
	hallByID := make(map[uint64]models.Hall, len(halls))
	for _, hall := range halls {
		hallByID[hall.ID] = hall
	}
	for _, exam := range exams { // already sorted newest first
		if exam.ExamStatus != models.ExamAllocated && exam.ExamStatus != models.ExamPublished {
			continue
		}
		rows, err := s.allocations.ListActiveByExam(ctx, exam.ID)
		if err != nil {
			continue
		}
		counts := make(map[uint64]int)
		for _, row := range rows {
			counts[row.HallID]++
		}
		for hallID, count := range counts {
			if _, exists := latest[hallID]; !exists {
				latest[hallID] = occupancy{count: count, examID: exam.ID, courseCode: exam.CourseCode}
			}
		}
	}

	hallViews := make([]HallUtilization, 0, len(halls))
	for _, hall := range halls {
		info := latest[hall.ID]
		view := HallUtilization{
			HallID: hall.ID, HallName: hall.Name, Block: hall.Block,
			Capacity: hall.Capacity, Occupied: info.count,
			Vacant: maxInt(hall.Capacity-info.count, 0),
			UtilizationPercent: utilization(int64(info.count), hall.Capacity),
			ExamID: info.examID, ExamCourseCode: info.courseCode,
		}
		hallViews = append(hallViews, view)
	}

	auditRows, _ := s.audits.List(ctx, actor, 8)
	return &Dashboard{Stats: stats, Halls: hallViews, RecentAudit: auditRows}, nil
}
