package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakeSearchRepository struct {
	results    SearchResults
	err        error
	lastParams SearchParams
	called     bool
}

func (f *fakeSearchRepository) Search(_ context.Context, params SearchParams) (SearchResults, error) {
	f.called = true
	f.lastParams = params
	if f.err != nil {
		return SearchResults{}, f.err
	}
	return f.results, nil
}

func TestSearchHandlerRejectsInvalidTypeAndSort(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{
			name:   "invalid search type returns 400",
			target: "/api/search?q=tram&type=invalid",
		},
		{
			name:   "invalid sort option returns 400",
			target: "/api/search?q=tram&sort=drop_table",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeSearchRepository{}
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()

			searchHandler(repo).ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}
			if repo.called {
				t.Fatal("expected repository not to be called on invalid query params")
			}
		})
	}
}

func TestSearchHandlerForwardsNormalizedParamsAndFilters(t *testing.T) {
	repo := &fakeSearchRepository{
		results: SearchResults{
			Posts: []Post{
				{
					ID:           "post-1",
					CommunityID:  "comm-1",
					Author:       "tejas",
					Community:    "Dublin Local",
					Title:        "Tram update",
					Content:      "Red line running on schedule",
					CommentCount: 4,
					LikeCount:    9,
				},
			},

			Comments:    []SearchComment{},
			Users:       []SearchUser{},
			Communities: []Community{},
		},
	}

	// Ensure Posts is initialized as an empty slice for the test expectation.
	repo.results.Posts = []Post{
		{
			ID:           "post-1",
			CommunityID:  "comm-1",
			Author:       "tejas",
			Community:    "Dublin Local",
			Title:        "Tram update",
			Content:      "Red line running on schedule",
			CommentCount: 4,
			LikeCount:    9,
		},
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/search?q=+tram+update+&type=POSTS&communityId=comm-1&author=tejas&hasMedia=TRUE&timeframe=week&minLikes=5&minComments=2&sort=TOP",
		nil,
	)
	rec := httptest.NewRecorder()

	searchHandler(repo).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if !repo.called {
		t.Fatal("expected repository Search to be called")
	}

	wantParams := SearchParams{
		Query:          "tram update",
		Type:           "posts",
		CommunityID:    "comm-1",
		Author:         "tejas",
		HasMedia:       "true",
		Timeframe:      "week",
		MinLikes:       5,
		HasMinLikes:    true,
		MinComments:    2,
		HasMinComments: true,
		Sort:           "top",
	}
	if !reflect.DeepEqual(repo.lastParams, wantParams) {
		t.Fatalf("params mismatch:\ngot:  %+v\nwant: %+v", repo.lastParams, wantParams)
	}

	var gotResults SearchResults
	if err := json.Unmarshal(rec.Body.Bytes(), &gotResults); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if len(gotResults.Posts) != 1 || gotResults.Posts[0].ID != "post-1" {
		t.Fatalf("unexpected posts in response: %+v", gotResults.Posts)
	}
}

func TestSearchHandlerReturnsServerErrorWhenRepositoryFails(t *testing.T) {
	repo := &fakeSearchRepository{
		err: errors.New("database unavailable"),
	}
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=dublin", nil)
	rec := httptest.NewRecorder()

	searchHandler(repo).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestSearchHandlerPassesAuthenticatedUserID(t *testing.T) {
	jwtSecret = []byte("0123456789abcdef0123456789abcdef")
	token := signTestToken(t, jwtSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "user-123",
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	repo := &fakeSearchRepository{}
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=tram", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	searchHandler(repo).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if repo.lastParams.UserID != "user-123" {
		t.Fatalf("got userID %q, want user-123", repo.lastParams.UserID)
	}
}
