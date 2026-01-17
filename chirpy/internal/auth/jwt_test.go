package auth

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	userID, _ := uuid.Parse("be93db0d-4c6d-49cf-b56d-ba22392eb160")
	secret := "verysecret"

	jwt, err := MakeJWT(userID, secret)

	if err != nil {
		t.Errorf("MakeJWT() error = %v, want nil", err)
	}
	if jwt == "" {
		t.Error("MakeJWT() returned empty token")
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "verysecret"

	token, err := MakeJWT(userID, secret)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}

	parsedUserID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Errorf("ValidateJWT() error = %v, want nil", err)
	}
	if parsedUserID != userID {
		t.Errorf("ValidateJWT() userID = %v, want %v", parsedUserID, userID)
	}
}

func TestValidateJWT_InvalidSecret(t *testing.T) {
	userID := uuid.New()
	secret := "verysecret"
	wrongSecret := "wrongsecret"

	token, err := MakeJWT(userID, secret)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}

	_, err = ValidateJWT(token, wrongSecret)
	if err == nil {
		t.Error("ValidateJWT() with wrong secret should return error")
	}
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	secret := "verysecret"
	invalidToken := "invalid.token.string"

	_, err := ValidateJWT(invalidToken, secret)
	if err == nil {
		t.Error("ValidateJWT() with invalid token should return error")
	}
}
func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		wantToken  string
		wantErr    bool
	}{
		{
			name:       "valid bearer token",
			authHeader: "Bearer test.token.here",
			wantToken:  "Bearer test.token.here",
			wantErr:    false,
		},
		{
			name:       "no authorization header",
			authHeader: "",
			wantToken:  "",
			wantErr:    true,
		},
		{
			name:       "malformed header - no Bearer prefix",
			authHeader: "test.token.here",
			wantToken:  "",
			wantErr:    true,
		},
		{
			name:       "malformed header - Bearer without token",
			authHeader: "Bearer",
			wantToken:  "",
			wantErr:    true,
		},
		{
			name:       "malformed header - Bearer with only space",
			authHeader: "Bearer ",
			wantToken:  "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := make(http.Header)
			if tt.authHeader != "" {
				headers.Set("Authorization", tt.authHeader)
			}

			token, err := GetBearerToken(headers)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if token != tt.wantToken {
				t.Errorf("GetBearerToken() token = %v, want %v", token, tt.wantToken)
			}
		})
	}
}
