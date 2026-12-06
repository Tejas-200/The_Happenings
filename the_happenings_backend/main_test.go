package main

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func signTestToken(t *testing.T, secret []byte, method jwt.SigningMethod, claims jwt.Claims) string {
	t.Helper()
	tok := jwt.NewWithClaims(method, claims)
	signed, err := tok.SignedString(secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestGetUserIDFromToken(t *testing.T) {
	validSecret := []byte("0123456789abcdef0123456789abcdef") // 32 bytes

	t.Run("valid HS256 token returns user_id", func(t *testing.T) {
		jwtSecret = validSecret
		tok := signTestToken(t, validSecret, jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-123",
			"exp":     time.Now().Add(time.Hour).Unix(),
		})

		req := httptest.NewRequest("GET", "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		gotID, err := getUserIDFromToken(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotID != "user-123" {
			t.Fatalf("got userID %q, want %q", gotID, "user-123")
		}
	})

	t.Run("missing or malformed header fails", func(t *testing.T) {
		jwtSecret = validSecret
		for _, header := range []string{"", "Token abc", "Bearer", "Bearer a b"} {
			req := httptest.NewRequest("GET", "/api/me", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			if _, err := getUserIDFromToken(req); err == nil {
				t.Errorf("expected error for header %q, got nil", header)
			}
		}
	})

	t.Run("short secret is rejected", func(t *testing.T) {
		jwtSecret = []byte("too-short-secret")
		tok := signTestToken(t, jwtSecret, jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-123",
			"exp":     time.Now().Add(time.Hour).Unix(),
		})

		req := httptest.NewRequest("GET", "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		if _, err := getUserIDFromToken(req); err == nil {
			t.Fatal("expected error for short jwtSecret, got nil")
		}
	})

	t.Run("expired token is rejected", func(t *testing.T) {
		jwtSecret = validSecret
		tok := signTestToken(t, validSecret, jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-123",
			"exp":     time.Now().Add(-time.Minute).Unix(),
		})

		req := httptest.NewRequest("GET", "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		if _, err := getUserIDFromToken(req); err == nil {
			t.Fatal("expected error for expired token, got nil")
		}
	})

	t.Run("missing user_id claim is rejected", func(t *testing.T) {
		jwtSecret = validSecret
		tok := signTestToken(t, validSecret, jwt.SigningMethodHS256, jwt.MapClaims{
			"exp": time.Now().Add(time.Hour).Unix(),
		})

		req := httptest.NewRequest("GET", "/api/me", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		if _, err := getUserIDFromToken(req); err == nil {
			t.Fatal("expected error for missing user_id, got nil")
		}
	})
}