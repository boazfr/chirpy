package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	secret := "my-super-secret-key"
	userID := uuid.New()

	t.Run("Valid Token", func(t *testing.T) {
		expiresIn := time.Hour
		token, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			t.Fatalf("Failed to make JWT: %v", err)
		}

		validatedID, err := ValidateJWT(token, secret)
		if err != nil {
			t.Fatalf("Failed to validate valid JWT: %v", err)
		}

		if validatedID != userID {
			t.Errorf("Expected ID %v, got %v", userID, validatedID)
		}
	})

	t.Run("Expired Token", func(t *testing.T) {
		// Use a negative duration to force immediate expiration
		expiresIn := -time.Hour
		token, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			t.Fatalf("Failed to make JWT: %v", err)
		}

		_, err = ValidateJWT(token, secret)
		if err == nil {
			t.Error("Expected error for expired token, but got nil")
		}
	})

	t.Run("Wrong Secret", func(t *testing.T) {
		expiresIn := time.Hour
		token, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			t.Fatalf("Failed to make JWT: %v", err)
		}

		_, err = ValidateJWT(token, "the-wrong-secret")
		if err == nil {
			t.Error("Expected error for wrong secret, but got nil")
		}
	})
}