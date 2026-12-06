package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakePostRepository struct {
	posts  []Post
	err    error
	userID string
	called bool
}

func (repository *fakePostRepository) ListPosts(_ context.Context, userID string) ([]Post, error) {
	repository.called = true
	repository.userID = userID
	return repository.posts, repository.err
}

func authenticatedPostsRequest(t *testing.T) *http.Request {
	t.Helper()
	jwtSecret = []byte("0123456789abcdef0123456789abcdef")
	token := signTestToken(t, jwtSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	request := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	return request
}

func TestGetPostsHandlerReturnsRepositoryPosts(t *testing.T) {
	repository := &fakePostRepository{}
	expected := []Post{{
		ID:           "post-1",
		CommunityID:  "community-1",
		Author:       "tejas",
		Community:    "Dublin",
		Title:        "Local update",
		Content:      "Roadworks begin today",
		CommentCount: 2,
		LikeCount:    3,
	}}
	repository.posts = expected
	handler := getPostsHandler(repository)
	request := authenticatedPostsRequest(t)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON content type, got %q", response.Header().Get("Content-Type"))
	}
	if response.Body.String() != `[{"id":"post-1","communityId":"community-1","author":"tejas","community":"Dublin","title":"Local update","content":"Roadworks begin today","createdAt":null,"mediaUrl":"","commentCount":2,"likeCount":3}]`+"\n" {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}
	if !repository.called || repository.userID != "user-123" {
		t.Fatalf("repository received userID %q (called: %v), want user-123", repository.userID, repository.called)
	}
}

func TestGetPostsHandlerReturnsEmptyForMissingOrInvalidToken(t *testing.T) {
	jwtSecret = []byte("0123456789abcdef0123456789abcdef")
	tests := []struct {
		name          string
		authorization string
	}{
		{name: "missing authorization"},
		{name: "invalid token", authorization: "Bearer invalid"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &fakePostRepository{posts: []Post{{ID: "private-post"}}}
			handler := getPostsHandler(repository)
			request := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
			if test.authorization != "" {
				request.Header.Set("Authorization", test.authorization)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}
			if response.Body.String() != "[]\n" {
				t.Fatalf("unexpected response body: %s", response.Body.String())
			}
			if repository.called {
				t.Fatal("repository should not be called without a valid token")
			}
		})
	}
}

func TestGetPostsHandlerReturnsServerErrorWhenRepositoryFails(t *testing.T) {
	repository := &fakePostRepository{err: errors.New("database unavailable")}
	handler := getPostsHandler(repository)
	request := authenticatedPostsRequest(t)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, response.Code)
	}
	if response.Body.String() != "Failed to query DB\n" {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}
}
