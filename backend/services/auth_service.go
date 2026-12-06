package services

import (
	"context"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/config"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
	"coe-seating/backend/utils"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg   *config.Config
	users *repositories.UserRepository
}

func NewAuthService(cfg *config.Config, users *repositories.UserRepository) *AuthService {
	return &AuthService{cfg: cfg, users: users}
}

type LoginResult struct {
	Token     string            `json:"token"`
	TokenType string            `json:"token_type"`
	ExpiresAt string            `json:"expires_at"`
	User      models.PublicUser `json:"user"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	email = utils.NormalizeEmail(email)
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		// Deliberately identical response for unknown email and wrong password.
		return nil, apperrors.Unauthorized("Invalid email or password")
	}
	if !user.IsActive() {
		return nil, apperrors.Unauthorized("Invalid email or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, apperrors.Unauthorized("Invalid email or password")
	}

	token, expires, err := utils.GenerateToken(s.cfg.JWTSecret, *user, s.cfg.JWTExpiry)
	if err != nil {
		return nil, apperrors.Internal("Could not create access token")
	}
	return &LoginResult{
		Token:     token,
		TokenType: "Bearer",
		ExpiresAt: expires.Format(timeRFC3339),
		User:      user.Public(),
	}, nil
}

func (s *AuthService) Me(user *models.User) models.PublicUser {
	return user.Public()
}

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"
