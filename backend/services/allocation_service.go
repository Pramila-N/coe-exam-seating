package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"

	"gorm.io/gorm"
)

type HallSeatSummary struct {
	HallID             uint64  `json:"hall_id"`
	HallName           string  `json:"hall_name"`
	Block              string  `json:"block"`
	Capacity           int     `json:"capacity"`
	Occupied           int     `json:"occupied"`
	Vacant             int     `json:"vacant"`
	UtilizationPercent float64 `json:"utilization_percent"`
	Used               bool    `json:"used"`
}

type AllocationSummary struct {
	ExamID             uint64            `json:"exam_id"`
	CourseCode         string            `json:"course_code"`
	CandidateCount     int               `json:"candidate_count"`
	TotalCapacity      int               `json:"total_capacity"`
	AllocatedCount     int               `json:"allocated_count"`
	HallsUsed          int               `json:"halls_used"`
	OccupiedSeats      int               `json:"occupied_seats"`
	VacantSeats        int               `json:"vacant_seats"`
	UtilizationPercent float64           `json:"utilization_percent"`
	Status             string            `json:"status"`
	Halls              []HallSeatSummary `json:"halls"`
}

type MoveSeatInput struct {
	HallID    uint64 `json:"hall_id" binding:"required"`
	SeatLabel string `json:"seat_label" binding:"required"`
}

type MoveResult struct {
	AllocationID uint64 `json:"allocation_id"`
	ExaminationID uint64 `json:"examination_id"`
	HallID       uint64 `json:"hall_id"`
	HallName     string `json:"hall_name"`
	SeatLabel    string `json:"seat_label"`
	RegisterNo   string `json:"register_no"`
}

type PublishResult struct {
	ExamID         uint64 `json:"exam_id"`
	CandidateCount int    `json:"candidate_count"`
	AllocationCount int   `json:"allocation_count"`
	Status         string `json:"status"`
	Message        string `json:"message"`
}

type AllocationService struct {
	db          *gorm.DB
	exams       *repositories.ExamRepository
	halls       *repositories.HallRepository
	candidates  *repositories.CandidateRepository
	allocations *repositories.AllocationRepository
	audits      *AuditService
}

func NewAllocationService(
	db *gorm.DB,
	exams *repositories.ExamRepository,
	halls *repositories.HallRepository,
	candidates *repositories.CandidateRepository,
	allocations *repositories.AllocationRepository,
	audits *AuditService,
) *AllocationService {
	return &AllocationService{
		db: db, exams: exams, halls: halls, candidates: candidates,
		allocations: allocations, audits: audits,
	}
}

// Allocate performs the deterministic greedy allocation. The exam row is locked
// for the entire transaction so two concurrent requests cannot both observe
// draft status. Database unique indexes remain the final safety net.
func (s *AllocationService) Allocate(ctx context.Context, actor *models.User, examID uint64) (*AllocationSummary, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}

	var summary *AllocationSummary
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
			return apperrors.Conflict("Only a draft examination can be allocated", map[string]any{"exam_status": exam.ExamStatus})
		}
		existing, err := s.allocations.WithTx(tx).CountActiveByExam(ctx, exam.ID)
		if err != nil {
			return err
		}
		if existing > 0 {
			return apperrors.Conflict("This examination already has active allocations")
		}

		candidates, err := s.candidates.WithTx(tx).ListActiveByExamForUpdate(ctx, exam.ID)
		if err != nil {
			return err
		}
		if len(candidates) == 0 {
			return apperrors.BadRequest("Cannot allocate an examination with no candidates")
		}

		// Locking halls serialises allocation against concurrent hall deletion
		// or layout changes.
		halls, err := s.halls.WithTx(tx).ListActiveByOwnerForUpdate(ctx, actor.ID)
		if err != nil {
			return err
		}
		if len(halls) == 0 {
			return apperrors.BadRequest("No active halls are available for allocation")
		}

		totalCapacity := 0
		for _, hall := range halls {
			totalCapacity += hall.Capacity
		}
		if len(candidates) > totalCapacity {
			return apperrors.BadRequest("Not enough hall capacity for all candidates", map[string]any{
				"candidate_count": len(candidates),
				"total_capacity":  totalCapacity,
				"shortage":        len(candidates) - totalCapacity,
			})
		}

		allocations := make([]models.SeatAllocation, 0, len(candidates))
		candidateIndex := 0
		for _, hall := range halls {
			labels := hall.SeatLabels()
			for _, label := range labels {
				if candidateIndex >= len(candidates) {
					break
				}
				candidate := candidates[candidateIndex]
				allocations = append(allocations, models.SeatAllocation{
					ExaminationID: exam.ID,
					UserID:        candidate.UserID,
					HallID:        hall.ID,
					SeatLabel:     label,
					Status:        models.StatusActive,
				})
				candidateIndex++
			}
			if candidateIndex >= len(candidates) {
				break
			}
		}

		if len(allocations) != len(candidates) {
			return apperrors.Internal("Allocation engine produced an incomplete assignment")
		}
		if err := s.allocations.WithTx(tx).CreateBatch(ctx, allocations); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("Seat allocation conflict detected; please retry")
			}
			return err
		}
		if err := s.exams.WithTx(tx).UpdateStatus(ctx, exam.ID, models.ExamAllocated); err != nil {
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "allocation.generated", "examination", exam.ID, map[string]any{
			"candidate_count": len(candidates), "allocated_count": len(allocations),
			"total_capacity": totalCapacity, "halls_used": countUsedHalls(halls, allocations),
			"status": models.ExamAllocated,
		}); err != nil {
			return err
		}

		exam.ExamStatus = models.ExamAllocated
		summary = buildAllocationSummary(exam, halls, allocations)
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Allocation failed")
	}
	return summary, nil
}

func (s *AllocationService) MoveSeat(ctx context.Context, actor *models.User, allocationID uint64, input MoveSeatInput) (*MoveResult, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if input.HallID == 0 {
		return nil, apperrors.BadRequest("A valid destination hall_id is required")
	}
	seatLabel := strings.ToUpper(strings.TrimSpace(input.SeatLabel))
	if seatLabel == "" {
		return nil, apperrors.BadRequest("A destination seat_label is required")
	}

	var result *MoveResult
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		allocation, err := s.allocations.WithTx(tx).FindActiveByIDForUpdate(ctx, allocationID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Allocation not found")
			}
			return err
		}
		exam, err := s.exams.WithTx(tx).FindActiveByIDForUpdate(ctx, allocation.ExaminationID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Examination not found")
			}
			return err
		}
		if exam.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this examination")
		}
		if exam.ExamStatus != models.ExamAllocated {
			return apperrors.Conflict("Seats can only be moved while the examination is allocated")
		}

		hall, err := s.halls.WithTx(tx).FindActiveByIDForUpdate(ctx, input.HallID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Destination hall not found")
			}
			return err
		}
		if hall.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own the destination hall")
		}
		if !models.IsValidSeatForHall(seatLabel, *hall) {
			return apperrors.BadRequest("Seat label does not exist in the destination hall layout", map[string]any{
				"hall_id": hall.ID, "seat_label": seatLabel,
				"rows": hall.Rows, "seats_per_row": hall.SeatsPerRow,
			})
		}
		candidate, err := s.candidates.WithTx(tx).FindActiveByExamAndUser(ctx, exam.ID, allocation.UserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.Conflict("The candidate is no longer active")
			}
			return err
		}
		taken, err := s.allocations.WithTx(tx).SeatTaken(ctx, exam.ID, hall.ID, seatLabel, allocation.ID)
		if err != nil {
			return err
		}
		if taken {
			return apperrors.Conflict("The destination seat is already occupied", map[string]any{
				"hall_id": hall.ID, "seat_label": seatLabel,
			})
		}

		previousHallID := allocation.HallID
		previousSeat := allocation.SeatLabel
		allocation.HallID = hall.ID
		allocation.SeatLabel = seatLabel
		if err := s.allocations.WithTx(tx).Update(ctx, allocation); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("The destination seat is already occupied")
			}
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "allocation.moved", "seat_allocation", allocation.ID, map[string]any{
			"examination_id": exam.ID, "user_id": allocation.UserID,
			"from_hall_id": previousHallID, "from_seat": previousSeat,
			"to_hall_id": hall.ID, "to_seat": seatLabel,
		}); err != nil {
			return err
		}
		result = &MoveResult{
			AllocationID: allocation.ID, ExaminationID: exam.ID,
			HallID: hall.ID, HallName: hall.Name, SeatLabel: seatLabel,
			RegisterNo: candidate.RegisterNo,
		}
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not move seat")
	}
	return result, nil
}

func (s *AllocationService) Clear(ctx context.Context, actor *models.User, examID uint64) error {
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
		if exam.ExamStatus != models.ExamAllocated {
			return apperrors.Conflict("Only an allocated examination can have its allocations cleared")
		}
		if err := s.allocations.WithTx(tx).SoftDeleteByExam(ctx, exam.ID); err != nil {
			return err
		}
		if err := s.exams.WithTx(tx).UpdateStatus(ctx, exam.ID, models.ExamDraft); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "allocation.cleared", "examination", exam.ID, map[string]any{
			"previous_status": models.ExamAllocated, "new_status": models.ExamDraft,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return err
		}
		return apperrors.Internal("Could not clear allocations")
	}
	return nil
}

// Publish is the final gate. It re-validates the complete seating plan instead
// of trusting the earlier allocation step.
func (s *AllocationService) Publish(ctx context.Context, actor *models.User, examID uint64) (*PublishResult, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	var result *PublishResult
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
		if exam.ExamStatus != models.ExamAllocated {
			return apperrors.Conflict("Only an allocated examination can be published", map[string]any{
				"exam_status": exam.ExamStatus,
			})
		}

		candidates, err := s.candidates.WithTx(tx).ListActiveByExamForUpdate(ctx, exam.ID)
		if err != nil {
			return err
		}
		allocations, err := s.allocations.WithTx(tx).ListActiveByExamForUpdate(ctx, exam.ID)
		if err != nil {
			return err
		}
		if len(candidates) == 0 || len(allocations) != len(candidates) {
			return apperrors.Conflict("Every candidate must have exactly one active allocation before publishing", map[string]any{
				"candidate_count": len(candidates), "allocation_count": len(allocations),
				"missing_allocations": maxInt(len(candidates)-len(allocations), 0),
			})
		}

		candidateByUser := make(map[uint64]models.ExamCandidate, len(candidates))
		for _, candidate := range candidates {
			candidateByUser[candidate.UserID] = candidate
		}
		allocByUser := make(map[uint64]bool, len(allocations))
		seatKeys := make(map[string]bool, len(allocations))
		hallOccupancy := make(map[uint64]int)
		failures := make([]string, 0)

		for _, allocation := range allocations {
			if allocByUser[allocation.UserID] {
				failures = append(failures, fmt.Sprintf("student %d has duplicate allocations", allocation.UserID))
			}
			allocByUser[allocation.UserID] = true
			if _, ok := candidateByUser[allocation.UserID]; !ok {
				failures = append(failures, fmt.Sprintf("allocation %d references a candidate that is not active", allocation.ID))
			}
			key := fmt.Sprintf("%d:%d:%s", allocation.ExaminationID, allocation.HallID, allocation.SeatLabel)
			if seatKeys[key] {
				failures = append(failures, fmt.Sprintf("seat %s is duplicated", allocation.SeatLabel))
			}
			seatKeys[key] = true
			hallOccupancy[allocation.HallID]++
		}
		for userID := range candidateByUser {
			if !allocByUser[userID] {
				failures = append(failures, fmt.Sprintf("candidate user %d has no allocation", userID))
			}
		}

		// Validate every referenced hall is still active and owned by the actor.
		hallCache := make(map[uint64]models.Hall)
		for hallID := range hallOccupancy {
			hall, err := s.halls.WithTx(tx).FindActiveByIDForUpdate(ctx, hallID)
			if err != nil {
				failures = append(failures, fmt.Sprintf("hall %d is missing or inactive", hallID))
				continue
			}
			if hall.CreatedBy != actor.ID {
				failures = append(failures, fmt.Sprintf("hall %d is not owned by you", hallID))
				continue
			}
			if hallOccupancy[hallID] > hall.Capacity {
				failures = append(failures, fmt.Sprintf("hall %s exceeds capacity", hall.Name))
			}
			hallCache[hallID] = *hall
		}
		for _, allocation := range allocations {
			hall, ok := hallCache[allocation.HallID]
			if !ok {
				continue
			}
			if !models.IsValidSeatForHall(allocation.SeatLabel, hall) {
				failures = append(failures, fmt.Sprintf("invalid seat label %s for hall %s", allocation.SeatLabel, hall.Name))
			}
		}
		if len(failures) > 0 {
			return apperrors.Conflict("The seating plan failed publication validation", map[string]any{"failures": failures})
		}

		if err := s.exams.WithTx(tx).UpdateStatus(ctx, exam.ID, models.ExamPublished); err != nil {
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "exam.published", "examination", exam.ID, map[string]any{
			"candidate_count": len(candidates), "allocation_count": len(allocations),
			"halls_used": len(hallOccupancy), "status": models.ExamPublished,
		}); err != nil {
			return err
		}
		result = &PublishResult{
			ExamID: exam.ID, CandidateCount: len(candidates),
			AllocationCount: len(allocations), Status: models.ExamPublished,
			Message: "Examination seating published successfully",
		}
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not publish examination")
	}
	return result, nil
}

func buildAllocationSummary(exam *models.Examination, halls []models.Hall, allocations []models.SeatAllocation) *AllocationSummary {
	occupiedByHall := make(map[uint64]int)
	for _, allocation := range allocations {
		occupiedByHall[allocation.HallID]++
	}
	summaries := make([]HallSeatSummary, 0, len(halls))
	totalCapacity := 0
	hallsUsed := 0
	for _, hall := range halls {
		occupied := occupiedByHall[hall.ID]
		if occupied > 0 {
			hallsUsed++
		}
		totalCapacity += hall.Capacity
		summaries = append(summaries, HallSeatSummary{
			HallID: hall.ID, HallName: hall.Name, Block: hall.Block,
			Capacity: hall.Capacity, Occupied: occupied, Vacant: hall.Capacity - occupied,
			UtilizationPercent: utilization(int64(occupied), hall.Capacity),
			Used: occupied > 0,
		})
	}
	return &AllocationSummary{
		ExamID: exam.ID, CourseCode: exam.CourseCode,
		CandidateCount: len(allocations), TotalCapacity: totalCapacity,
		AllocatedCount: len(allocations), HallsUsed: hallsUsed,
		OccupiedSeats: len(allocations), VacantSeats: maxInt(totalCapacity-len(allocations), 0),
		UtilizationPercent: utilization(int64(len(allocations)), totalCapacity),
		Status: models.ExamAllocated, Halls: summaries,
	}
}

func countUsedHalls(halls []models.Hall, allocations []models.SeatAllocation) int {
	occupied := make(map[uint64]bool)
	for _, allocation := range allocations {
		occupied[allocation.HallID] = true
	}
	count := 0
	for _, hall := range halls {
		if occupied[hall.ID] {
			count++
		}
	}
	return count
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
