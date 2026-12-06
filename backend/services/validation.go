package services

import (
	"strings"
	"unicode/utf8"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
)

func requireRole(actor *models.User, role string) error {
	if actor == nil {
		return apperrors.Unauthorized("Authentication required")
	}
	if actor.Role != role {
		return apperrors.Forbidden("You do not have permission to perform this action")
	}
	return nil
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func validateLength(field, value string, min, max int) error {
	length := utf8.RuneCountInString(value)
	if length < min {
		return apperrors.BadRequest(field + " is too short")
	}
	if length > max {
		return apperrors.BadRequest(field + " is too long")
	}
	return nil
}
