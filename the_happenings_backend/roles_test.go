package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoleManagementHandlersRejectUnauthenticatedRequests(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		handler http.HandlerFunc
	}{
		{
			name:    "list community members",
			method:  http.MethodGet,
			path:    "/api/communities/community-1/members",
			handler: getCommunityMembersHandler(nil),
		},
		{
			name:    "update community member role",
			method:  http.MethodPatch,
			path:    "/api/communities/community-1/members/user-1/role",
			handler: updateCommunityMemberRoleHandler(nil),
		},
		{
			name:    "remove community member",
			method:  http.MethodDelete,
			path:    "/api/communities/community-1/members/user-1",
			handler: removeCommunityMemberHandler(nil),
		},
		{
			name:    "rotate community invite",
			method:  http.MethodPost,
			path:    "/api/communities/community-1/invite-code/rotate",
			handler: rotateCommunityInviteCodeHandler(nil),
		},
		{
			name:    "list site users",
			method:  http.MethodGet,
			path:    "/api/admin/users",
			handler: getAdminUsersHandler(nil),
		},
		{
			name:    "update site role",
			method:  http.MethodPatch,
			path:    "/api/admin/users/user-1/role",
			handler: updateSiteRoleHandler(nil),
		},
		{
			name:    "delete post",
			method:  http.MethodDelete,
			path:    "/api/posts/post-1",
			handler: deletePostHandler(nil),
		},
		{
			name:    "delete comment",
			method:  http.MethodDelete,
			path:    "/api/comments/comment-1",
			handler: deleteCommentHandler(nil),
		},
		{
			name:    "delete community",
			method:  http.MethodDelete,
			path:    "/api/communities/community-1",
			handler: deleteCommunityHandler(nil),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response := httptest.NewRecorder()

			test.handler.ServeHTTP(response, request)

			if response.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
			}
			if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
				t.Fatalf("expected JSON content type, got %q", contentType)
			}
			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode JSON error response: %v", err)
			}
			if body.Error != "Unauthorized" {
				t.Fatalf("expected Unauthorized error, got %q", body.Error)
			}
		})
	}
}

func TestCORSMiddlewareOnlyAllowsConfiguredOrigin(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	tests := []struct {
		name           string
		origin         string
		expectedOrigin string
	}{
		{name: "configured local origin", origin: "http://localhost:3000", expectedOrigin: "http://localhost:3000"},
		{name: "unconfigured origin", origin: "https://untrusted.example"},
		{name: "missing origin"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if actual := response.Header().Get("Access-Control-Allow-Origin"); actual != test.expectedOrigin {
				t.Fatalf("expected Access-Control-Allow-Origin %q, got %q", test.expectedOrigin, actual)
			}
		})
	}
}
