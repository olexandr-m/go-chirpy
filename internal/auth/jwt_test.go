package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	validSecret := "secret-key-123"
	validToken, _ := MakeJWT(userID, validSecret, time.Hour)
	expiredToken, _ := MakeJWT(userID, validSecret, -time.Hour)

	type testCase struct {
		tokenString string
		tokenSecret string
		wantErr     bool
		expected    uuid.UUID
	}

	cases := []testCase{
		{
			tokenString: validToken,
			tokenSecret: validSecret,
			wantErr:     false,
			expected:    userID,
		},
		{
			tokenString: validToken,
			tokenSecret: "wrong-secret",
			wantErr:     true,
			expected:    uuid.Nil,
		},
		{
			tokenString: expiredToken,
			tokenSecret: validSecret,
			wantErr:     true,
			expected:    uuid.Nil,
		},
		{
			tokenString: "invalid.token.string",
			tokenSecret: validSecret,
			wantErr:     true,
			expected:    uuid.Nil,
		},
	}

	for _, c := range cases {
		actual, err := ValidateJWT(c.tokenString, c.tokenSecret)
		if (err != nil) != c.wantErr {
			t.Errorf("ValidateJWT(%q, %q) error = %v; wantErr %v", c.tokenString, c.tokenSecret, err, c.wantErr)
		}
		if actual != c.expected {
			t.Errorf("ValidateJWT(%q, %q) = %v; want %v", c.tokenString, c.tokenSecret, actual, c.expected)
		}
	}
}
