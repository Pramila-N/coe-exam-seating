package utils

import (
	"strings"
	"testing"
	"time"

	"coe-seating/backend/models"
)

const testSecret = "unit-test-secret-that-is-at-least-32-chars"

func TestGenerateAndParseToken(t *testing.T) {
	user := models.User{ID: 42, Email: "user@example.com", Role: models.RoleAdmin}
	token, expires, err := GenerateToken(testSecret, user, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if token == "" {
		t.Fatal("token is empty")
	}
	if time.Until(expires) < 59*time.Minute {
		t.Fatalf("expiry too soon: %v", expires)
	}

	claims, err := ParseToken(testSecret, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.UserID != user.ID || claims.Role != user.Role {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestParseTokenRejectsWrongSecretAndTampering(t *testing.T) {
	user := models.User{ID: 1, Role: models.RoleStudent}
	token, _, err := GenerateToken(testSecret, user, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	if _, err := ParseToken("another-secret-that-is-at-least-32-char", token); err == nil {
		t.Fatal("token signed with a different secret should fail")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token format: %d parts", len(parts))
	}
	tampered := parts[0] + "." + parts[1] + "." + parts[2][:len(parts[2])-2] + "aa"
	if _, err := ParseToken(testSecret, tampered); err == nil {
		t.Fatal("tampered signature should fail")
	}

	if _, err := ParseToken(testSecret, "not-a-jwt"); err == nil {
		t.Fatal("malformed token should fail")
	}
}

func TestParseTokenRejectsExpiredToken(t *testing.T) {
	user := models.User{ID: 7, Role: models.RoleInvigilator}
	token, _, err := GenerateToken(testSecret, user, -time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if _, err := ParseToken(testSecret, token); err == nil {
		t.Fatal("expired token should fail")
	}
}

func TestGenerateTokenRequiresSecret(t *testing.T) {
	if _, _, err := GenerateToken("", models.User{ID: 1}, time.Hour); err == nil {
		t.Fatal("empty secret should fail")
	}
}
