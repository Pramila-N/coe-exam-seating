package services

import (
	"context"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
)

type UserService struct {
	users *repositories.UserRepository
}

func NewUserService(users *repositories.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) ListStudents(ctx context.Context, actor *models.User, search string) ([]models.PublicUser, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	rows, err := s.users.ListStudents(ctx, cleanText(search))
	if err != nil {
		return nil, apperrors.Internal("Could not load students")
	}
	result := make([]models.PublicUser, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.Public())
	}
	return result, nil
}

func (s *UserService) ListInvigilators(ctx context.Context, actor *models.User, search string) ([]models.PublicUser, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	rows, err := s.users.ListInvigilators(ctx, cleanText(search))
	if err != nil {
		return nil, apperrors.Internal("Could not load invigilators")
	}
	result := make([]models.PublicUser, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.Public())
	}
	return result, nil
}
