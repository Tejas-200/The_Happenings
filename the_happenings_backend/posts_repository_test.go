package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakePostRepository struct {
	posts      []Post
	err        error
	userID     string
	called     bool
	page       PostFeedPage
	pageErr    error
	pageCursor *PostCursor
	pageLimit  int
	pageCalled bool
}

func (repository *fakePostRepository) ListPosts(_ context.Context, userID string) ([]Post, error) {
	repository.called = true
	repository.userID = userID
	return repository.posts, repository.err
}

func (repository *fakePostRepository) ListPostsPage(
	_ context.Context,
	userID string,
	cursor *PostCursor,
	limit int,
) (PostFeedPage, error) {
	repository.pageCalled = true
	repository.userID = userID
	repository.pageCursor = cursor
	repository.pageLimit = limit
	return repository.page, repository.pageErr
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

func TestGetPostsFeedHandlerReturnsPageAndPassesCursor(t *testing.T) {
	cursorTime := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	cursorID := "123e4567-e89b-12d3-a456-426614174000"
	encodedCursor, err := encodePostCursor(Post{
		ID:        cursorID,
		CreatedAt: &cursorTime,
	})
	if err != nil {
		t.Fatal(err)
	}

	repository := &fakePostRepository{
		page: PostFeedPage{
			Posts:      []Post{{ID: "post-1"}},
			NextCursor: "next-page",
			HasMore:    true,
		},
	}
	request := authenticatedPostsRequest(t)
	request.URL.Path = "/api/posts/feed"
	request.URL.RawQuery = url.Values{
		"limit":  []string{"10"},
		"cursor": []string{encodedCursor},
	}.Encode()
	response := httptest.NewRecorder()

	getPostsFeedHandler(repository).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var page PostFeedPage
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(page.Posts) != 1 || page.Posts[0].ID != "post-1" || !page.HasMore || page.NextCursor != "next-page" {
		t.Fatalf("unexpected page response: %+v", page)
	}
	if !repository.pageCalled || repository.userID != "user-123" || repository.pageLimit != 10 {
		t.Fatalf("repository received userID %q, limit %d, called %v", repository.userID, repository.pageLimit, repository.pageCalled)
	}
	if repository.pageCursor == nil || repository.pageCursor.ID != cursorID || !repository.pageCursor.CreatedAt.Equal(cursorTime) {
		t.Fatalf("repository received unexpected cursor: %+v", repository.pageCursor)
	}
}

func TestGetPostsFeedHandlerReturnsEmptyForMissingToken(t *testing.T) {
	repository := &fakePostRepository{}
	request := httptest.NewRequest(http.MethodGet, "/api/posts/feed", nil)
	response := httptest.NewRecorder()

	getPostsFeedHandler(repository).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var page PostFeedPage
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(page.Posts) != 0 || page.HasMore || page.NextCursor != "" {
		t.Fatalf("expected empty feed page, got %+v", page)
	}
	if repository.pageCalled {
		t.Fatal("repository should not be called without a valid token")
	}
}

func TestGetPostsFeedHandlerRejectsInvalidLimitAndCursor(t *testing.T) {
	for _, query := range []string{"limit=0", "limit=51", "cursor=invalid"} {
		t.Run(query, func(t *testing.T) {
			repository := &fakePostRepository{}
			request := authenticatedPostsRequest(t)
			request.URL.Path = "/api/posts/feed"
			request.URL.RawQuery = query
			response := httptest.NewRecorder()

			getPostsFeedHandler(repository).ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
			}
			if repository.pageCalled {
				t.Fatal("repository should not be called for invalid pagination parameters")
			}
		})
	}
}
