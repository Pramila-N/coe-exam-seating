package services

import (
	"context"
	"errors"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"

	"gorm.io/gorm"
)

type InvigilatorInput struct {
	InvigilatorUserID uint64 `json:"invigilator_user_id" binding:"required"`
	HallID            uint64 `json:"hall_id" binding:"required"`
}

type InvigilatorService struct {
	db          *gorm.DB
	exams       *repositories.ExamRepository
	halls       *repositories.HallRepository
	users       *repositories.UserRepository
	assignments *repositories.AssignmentRepository
	allocations *repositories.AllocationRepository
	audits      *AuditService
}

func NewInvigilatorService(
	db *gorm.DB,
	exams *repositories.ExamRepository,
	halls *repositories.HallRepository,
	users *repositories.UserRepository,
	assignments *repositories.AssignmentRepository,
	allocations *repositories.AllocationRepository,
	audits *AuditService,
) *InvigilatorService {
	return &InvigilatorService{
		db: db, exams: exams, halls: halls, users: users,
		assignments: assignments, allocations: allocations, audits: audits,
	}
}

func (s *InvigilatorService) Assign(ctx context.Context, actor *models.User, examID uint64, input InvigilatorInput) (*models.InvigilatorAssignment, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if input.HallID == 0 || input.InvigilatorUserID == 0 {
		return nil, apperrors.BadRequest("hall_id and invigilator_user_id are required")
	}

	var created *models.InvigilatorAssignment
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
		if exam.ExamStatus == models.ExamCancelled {
			return apperrors.Conflict("Cannot assign invigilators to a cancelled examination")
		}

		hall, err := s.halls.WithTx(tx).FindActiveByIDForUpdate(ctx, input.HallID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Hall not found")
			}
			return err
		}
		if hall.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this hall")
		}
		if exam.ExamStatus == models.ExamAllocated || exam.ExamStatus == models.ExamPublished {
			occupied, err := s.allocations.WithTx(tx).CountActiveByExamAndHall(ctx, exam.ID, hall.ID)
			if err != nil {
				return err
			}
			if occupied == 0 {
				return apperrors.Conflict("This hall has no seating data for the examination")
			}
		}

		invigilator, err := s.users.WithTx(tx).FindByID(ctx, input.InvigilatorUserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Invigilator account not found")
			}
			return err
		}
		if !invigilator.IsActive() || invigilator.Role != models.RoleInvigilator {
			return apperrors.BadRequest("The selected account is not an active invigilator")
		}

		exists, err := s.assignments.WithTx(tx).Exists(ctx, exam.ID, hall.ID, invigilator.ID)
		if err != nil {
			return err
		}
		if exists {
			return apperrors.Conflict("This invigilator is already assigned to this hall")
		}

		assignment := &models.InvigilatorAssignment{
			ExaminationID: exam.ID,
			HallID: hall.ID,
			InvigilatorUserID: invigilator.ID,
			Status: models.StatusActive,
		}
		if err := s.assignments.WithTx(tx).Create(ctx, assignment); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("This invigilator is already assigned to this hall")
			}
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "invigilator.assigned", "examination", exam.ID, map[string]any{
			"assignment_id": assignment.ID, "hall_id": hall.ID, "hall_name": hall.Name,
			"invigilator_user_id": invigilator.ID, "invigilator_name": invigilator.Name,
		}); err != nil {
			return err
		}
		created = assignment
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not assign invigilator")
	}
	return created, nil
}

func (s *InvigilatorService) List(ctx context.Context, actor *models.User, examID uint64) ([]repositories.AssignmentView, error) {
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
	rows, err := s.assignments.ListByExamWithDetails(ctx, exam.ID)
	if err != nil {
		return nil, apperrors.Internal("Could not load invigilator assignments")
	}
	return rows, nil
}

func (s *InvigilatorService) Remove(ctx context.Context, actor *models.User, examID, assignmentID uint64) error {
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
		assignment, err := s.assignments.WithTx(tx).FindActiveByIDAndExamForUpdate(ctx, assignmentID, exam.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Assignment not found")
			}
			return err
		}
		if err := s.assignments.WithTx(tx).SoftDelete(ctx, assignment.ID); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "invigilator.unassigned", "examination", exam.ID, map[string]any{
			"assignment_id": assignment.ID, "hall_id": assignment.HallID,
			"invigilator_user_id": assignment.InvigilatorUserID,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return err
		}
		return apperrors.Internal("Could not remove invigilator assignment")
	}
	return nil
}

// MyAssignments returns only published exams for the JWT-authenticated
// invigilator. No id is accepted from the request.
func (s *InvigilatorService) MyAssignments(ctx context.Context, actor *models.User) ([]repositories.AssignmentView, error) {
	if err := requireRole(actor, models.RoleInvigilator); err != nil {
		return nil, err
	}
	rows, err := s.assignments.ListByInvigilator(ctx, actor.ID, true)
	if err != nil {
		return nil, apperrors.Internal("Could not load assignments")
	}
	return rows, nil
}
