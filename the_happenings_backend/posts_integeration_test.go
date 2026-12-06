//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests")
	}
	jwtSecret = []byte("0123456789abcdef0123456789abcdef")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Fatalf("ping db: %v", err)
	}
	if err := ensureCommunityFeaturesSchema(db); err != nil {
		db.Close()
		t.Fatalf("schema migration: %v", err)
	}
	if err := ensurePostLikesTable(db); err != nil {
		db.Close()
		t.Fatalf("likes migration: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func authHeaderForUser(t *testing.T, userID string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	signed, err := tok.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return "Bearer " + signed
}

func TestCreatePostRequiresMembership(t *testing.T) {
	db := setupTestDB(t)

	var memberID, outsiderID, communityID string
	suffix := time.Now().UnixNano()
	if err := db.QueryRow(`INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("member%d", suffix), fmt.Sprintf("m%d@example.com", suffix),
	).Scan(&memberID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("outsider%d", suffix), fmt.Sprintf("o%d@example.com", suffix),
	).Scan(&outsiderID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`
		INSERT INTO communities (name, created_by, invite_code)
		VALUES ($1, $2, $3) RETURNING id
	`, fmt.Sprintf("Go Devs %d", suffix), memberID, fmt.Sprintf("C%013d", suffix%10_000_000_000_000)).Scan(&communityID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM communities WHERE id = $1`, communityID)
		_, _ = db.Exec(`DELETE FROM users WHERE id IN ($1, $2)`, memberID, outsiderID)
	})
	if _, err := db.Exec(`INSERT INTO community_members (user_id, community_id, role) VALUES ($1, $2, 'owner')`, memberID, communityID); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(CreatePostRequest{
		Title:       "Hello Go",
		Content:     "Testing membership check",
		CommunityID: communityID,
	})

	// Outsider should get 403 Forbidden
	reqOutsider := httptest.NewRequest(http.MethodPost, "/api/posts", bytes.NewReader(payload))
	reqOutsider.Header.Set("Authorization", authHeaderForUser(t, outsiderID))
	recOutsider := httptest.NewRecorder()
	createPostHandler(db).ServeHTTP(recOutsider, reqOutsider)
	if recOutsider.Code != http.StatusForbidden {
		t.Fatalf("outsider got status %d, want %d", recOutsider.Code, http.StatusForbidden)
	}

	// Member should get 201 Created
	reqMember := httptest.NewRequest(http.MethodPost, "/api/posts", bytes.NewReader(payload))
	reqMember.Header.Set("Authorization", authHeaderForUser(t, memberID))
	recMember := httptest.NewRecorder()
	createPostHandler(db).ServeHTTP(recMember, reqMember)
	if recMember.Code != http.StatusCreated {
		t.Fatalf("member got status %d, want %d (body: %s)", recMember.Code, http.StatusCreated, recMember.Body.String())
	}
}

func TestCommunityRolePermissions(t *testing.T) {
	db := setupTestDB(t)
	suffix := time.Now().UnixNano()

	createUser := func(prefix string) string {
		t.Helper()
		username := fmt.Sprintf("%s%d", prefix, suffix)
		email := fmt.Sprintf("%s%d@example.com", prefix, suffix)
		var userID string
		if err := db.QueryRow(
			`INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id`,
			username,
			email,
		).Scan(&userID); err != nil {
			t.Fatalf("create %s: %v", prefix, err)
		}
		return userID
	}

	ownerID := createUser("owner")
	moderatorID := createUser("moderator")
	promoteID := createUser("promote")
	memberID := createUser("member")
	adminID := createUser("admin")
	outsiderID := createUser("outsider")
	var communityID string
	createPayload, err := json.Marshal(CreateCommunityRequest{
		Name:      fmt.Sprintf("Role test %d", suffix),
		IsPrivate: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	createRequest := httptest.NewRequest(http.MethodPost, "/api/communities", bytes.NewReader(createPayload))
	createRequest.Header.Set("Authorization", authHeaderForUser(t, ownerID))
	createResponse := httptest.NewRecorder()
	createCommunityHandler(db).ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create community got %d, want %d (body: %s)", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}
	var createdCommunity Community
	if err := json.Unmarshal(createResponse.Body.Bytes(), &createdCommunity); err != nil {
		t.Fatalf("decode created community: %v", err)
	}
	communityID = createdCommunity.ID
	if createdCommunity.Role != CommunityRoleOwner || !createdCommunity.IsMember {
		t.Fatalf("created community role is %q (member: %v), want owner", createdCommunity.Role, createdCommunity.IsMember)
	}
	var publicCommunityID string
	publicInviteCode := fmt.Sprintf("PUB%013d", suffix%10_000_000_000_000)
	if err := db.QueryRow(`
		INSERT INTO communities (name, is_private, created_by, invite_code)
		VALUES ($1, false, $2, $3) RETURNING id
	`, fmt.Sprintf("Public role test %d", suffix), ownerID, publicInviteCode).Scan(&publicCommunityID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO community_members (user_id, community_id, role)
		VALUES ($1, $2, 'owner')
	`, ownerID, publicCommunityID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM communities WHERE id = $1`, communityID)
		_, _ = db.Exec(`DELETE FROM communities WHERE id = $1`, publicCommunityID)
		_, _ = db.Exec(
			`DELETE FROM users WHERE id IN ($1, $2, $3, $4, $5, $6)`,
			ownerID,
			moderatorID,
			promoteID,
			memberID,
			adminID,
			outsiderID,
		)
	})
	for _, entry := range []struct {
		userID string
		role   string
	}{
		{moderatorID, "moderator"},
		{promoteID, "member"},
		{memberID, "member"},
	} {
		if _, err := db.Exec(`
			INSERT INTO community_members (user_id, community_id, role)
			VALUES ($1, $2, $3)
		`, entry.userID, communityID, entry.role); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE id = $1`, adminID); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("PATCH /api/communities/{id}/members/{userId}/role", updateCommunityMemberRoleHandler(db))
	mux.Handle("DELETE /api/communities/{id}/members/{userId}", removeCommunityMemberHandler(db))
	mux.Handle("PATCH /api/admin/users/{id}/role", updateSiteRoleHandler(db))
	mux.Handle("GET /api/communities/{id}", getCommunityHandler(db))
	mux.Handle("GET /api/communities/mine", getMyCommunitiesHandler(db))
	mux.Handle("POST /api/communities/join", joinCommunityHandler(db))

	request := func(method, path, body, userID string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", authHeaderForUser(t, userID))
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}

	privateCommunityResponse := request(
		http.MethodGet,
		fmt.Sprintf("/api/communities/%s", communityID),
		"",
		outsiderID,
	)
	if privateCommunityResponse.Code != http.StatusNotFound {
		t.Fatalf("private community access by outsider got %d, want %d", privateCommunityResponse.Code, http.StatusNotFound)
	}
	adminCommunityResponse := request(
		http.MethodGet,
		fmt.Sprintf("/api/communities/%s", communityID),
		"",
		adminID,
	)
	if adminCommunityResponse.Code != http.StatusOK {
		t.Fatalf("private community access by site admin got %d, want %d", adminCommunityResponse.Code, http.StatusOK)
	}

	publicCommunityResponse := request(
		http.MethodGet,
		fmt.Sprintf("/api/communities/%s", publicCommunityID),
		"",
		ownerID,
	)
	var publicCommunity Community
	if err := json.Unmarshal(publicCommunityResponse.Body.Bytes(), &publicCommunity); err != nil {
		t.Fatalf("decode public community: %v", err)
	}
	if publicCommunity.IsPrivate || publicCommunity.InviteCode != "" {
		t.Fatalf("public community returned invite code %q or private=%v", publicCommunity.InviteCode, publicCommunity.IsPrivate)
	}

	myCommunitiesResponse := request(http.MethodGet, "/api/communities/mine", "", ownerID)
	var myCommunities []Community
	if err := json.Unmarshal(myCommunitiesResponse.Body.Bytes(), &myCommunities); err != nil {
		t.Fatalf("decode my communities: %v", err)
	}
	for _, community := range myCommunities {
		if community.ID == publicCommunityID && community.InviteCode != "" {
			t.Fatalf("public community in mine list returned invite code %q", community.InviteCode)
		}
	}

	publicInviteJoinResponse := request(
		http.MethodPost,
		"/api/communities/join",
		fmt.Sprintf(`{"code":%q}`, publicInviteCode),
		outsiderID,
	)
	if publicInviteJoinResponse.Code != http.StatusNotFound {
		t.Fatalf("joining public community with invite code got %d, want %d", publicInviteJoinResponse.Code, http.StatusNotFound)
	}

	pathForRole := fmt.Sprintf("/api/communities/%s/members/%s/role", communityID, promoteID)
	moderatorResponse := request(http.MethodPatch, pathForRole, `{"role":"moderator"}`, moderatorID)
	if moderatorResponse.Code != http.StatusForbidden {
		t.Fatalf("moderator role update got %d, want %d", moderatorResponse.Code, http.StatusForbidden)
	}

	ownerResponse := request(http.MethodPatch, pathForRole, `{"role":"moderator"}`, ownerID)
	if ownerResponse.Code != http.StatusOK {
		t.Fatalf("owner role update got %d, want %d (body: %s)", ownerResponse.Code, http.StatusOK, ownerResponse.Body.String())
	}

	ownerRemoval := request(
		http.MethodDelete,
		fmt.Sprintf("/api/communities/%s/members/%s", communityID, ownerID),
		"",
		moderatorID,
	)
	if ownerRemoval.Code != http.StatusForbidden {
		t.Fatalf("moderator owner removal got %d, want %d", ownerRemoval.Code, http.StatusForbidden)
	}

	moderatorRemoval := request(
		http.MethodDelete,
		fmt.Sprintf("/api/communities/%s/members/%s", communityID, promoteID),
		"",
		moderatorID,
	)
	if moderatorRemoval.Code != http.StatusForbidden {
		t.Fatalf("moderator removal of another moderator got %d, want %d", moderatorRemoval.Code, http.StatusForbidden)
	}

	memberRemoval := request(
		http.MethodDelete,
		fmt.Sprintf("/api/communities/%s/members/%s", communityID, memberID),
		"",
		moderatorID,
	)
	if memberRemoval.Code != http.StatusNoContent {
		t.Fatalf("moderator removal of member got %d, want %d", memberRemoval.Code, http.StatusNoContent)
	}

	adminResponse := request(http.MethodPatch, pathForRole, `{"role":"member"}`, adminID)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("site admin role update got %d, want %d (body: %s)", adminResponse.Code, http.StatusOK, adminResponse.Body.String())
	}

	meRequest := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	meRequest.Header.Set("Authorization", authHeaderForUser(t, adminID))
	meResponse := httptest.NewRecorder()
	meHandler(db).ServeHTTP(meResponse, meRequest)
	var currentUser struct {
		Role SiteRole `json:"role"`
	}
	if err := json.Unmarshal(meResponse.Body.Bytes(), &currentUser); err != nil {
		t.Fatalf("decode current user: %v", err)
	}
	if currentUser.Role != SiteRoleAdmin {
		t.Fatalf("GET /api/me returned role %q, want admin", currentUser.Role)
	}

	promoteGlobal := request(
		http.MethodPatch,
		fmt.Sprintf("/api/admin/users/%s/role", memberID),
		`{"role":"admin"}`,
		adminID,
	)
	if promoteGlobal.Code != http.StatusOK {
		t.Fatalf("global role promotion got %d, want %d (body: %s)", promoteGlobal.Code, http.StatusOK, promoteGlobal.Body.String())
	}

	demoteSelf := request(
		http.MethodPatch,
		fmt.Sprintf("/api/admin/users/%s/role", memberID),
		`{"role":"user"}`,
		memberID,
	)
	if demoteSelf.Code != http.StatusOK {
		t.Fatalf("admin self-demotion with another admin got %d, want %d", demoteSelf.Code, http.StatusOK)
	}

	demoteLastAdmin := request(
		http.MethodPatch,
		fmt.Sprintf("/api/admin/users/%s/role", adminID),
		`{"role":"user"}`,
		adminID,
	)
	if demoteLastAdmin.Code != http.StatusConflict {
		t.Fatalf("last admin demotion got %d, want %d", demoteLastAdmin.Code, http.StatusConflict)
	}
}

func TestSearchOnlyReturnsPostsFromUserCommunities(t *testing.T) {
	db := setupTestDB(t)
	suffix := time.Now().UnixNano()

	createUser := func(prefix string) string {
		t.Helper()
		var userID string
		if err := db.QueryRow(
			`INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id`,
			fmt.Sprintf("%s%d", prefix, suffix),
			fmt.Sprintf("%s%d@example.com", prefix, suffix),
		).Scan(&userID); err != nil {
			t.Fatalf("create %s: %v", prefix, err)
		}
		return userID
	}

	memberID := createUser("searchmember")
	outsiderID := createUser("searchoutsider")
	var communityID string
	if err := db.QueryRow(`
		INSERT INTO communities (name, is_private, created_by)
		VALUES ($1, false, $2) RETURNING id
	`, fmt.Sprintf("Search visibility %d", suffix), memberID).Scan(&communityID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM communities WHERE id = $1`, communityID)
		_, _ = db.Exec(`DELETE FROM users WHERE id IN ($1, $2)`, memberID, outsiderID)
	})
	if _, err := db.Exec(`
		INSERT INTO community_members (user_id, community_id, role)
		VALUES ($1, $2, 'owner')
	`, memberID, communityID); err != nil {
		t.Fatal(err)
	}

	marker := fmt.Sprintf("VisibilityProbe%d", suffix)
	postPayload, err := json.Marshal(CreatePostRequest{
		Title:       marker,
		Content:     "Membership search regression",
		CommunityID: communityID,
	})
	if err != nil {
		t.Fatal(err)
	}
	postRequest := httptest.NewRequest(http.MethodPost, "/api/posts", bytes.NewReader(postPayload))
	postRequest.Header.Set("Authorization", authHeaderForUser(t, memberID))
	postResponse := httptest.NewRecorder()
	createPostHandler(db).ServeHTTP(postResponse, postRequest)
	if postResponse.Code != http.StatusCreated {
		t.Fatalf("create post got %d, want %d (body: %s)", postResponse.Code, http.StatusCreated, postResponse.Body.String())
	}

	repository := NewPostgresSearchRepository(db)
	outsiderResults, err := repository.Search(context.Background(), SearchParams{
		Query:  marker,
		Type:   "posts",
		UserID: outsiderID,
	})
	if err != nil {
		t.Fatalf("search as outsider: %v", err)
	}
	if len(outsiderResults.Posts) != 0 {
		t.Fatalf("outsider search returned %d post(s), want none", len(outsiderResults.Posts))
	}

	memberResults, err := repository.Search(context.Background(), SearchParams{
		Query:  marker,
		Type:   "posts",
		UserID: memberID,
	})
	if err != nil {
		t.Fatalf("search as member: %v", err)
	}
	if len(memberResults.Posts) != 1 || memberResults.Posts[0].Title != marker {
		t.Fatalf("member search returned %+v, want the matching post", memberResults.Posts)
	}
}

func TestListPostsPageUsesCursorAcrossPages(t *testing.T) {
	db := setupTestDB(t)
	suffix := time.Now().UnixNano()

	var userID, communityID string
	if err := db.QueryRow(
		`INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("feedmember%d", suffix),
		fmt.Sprintf("feedmember%d@example.com", suffix),
	).Scan(&userID); err != nil {
		t.Fatalf("create feed member: %v", err)
	}
	if err := db.QueryRow(`
		INSERT INTO communities (name, is_private, created_by)
		VALUES ($1, false, $2) RETURNING id
	`, fmt.Sprintf("Feed pagination %d", suffix), userID).Scan(&communityID); err != nil {
		t.Fatalf("create community: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM communities WHERE id = $1`, communityID)
		_, _ = db.Exec(`DELETE FROM users WHERE id = $1`, userID)
	})
	if _, err := db.Exec(`
		INSERT INTO community_members (user_id, community_id, role)
		VALUES ($1, $2, 'owner')
	`, userID, communityID); err != nil {
		t.Fatalf("add community owner: %v", err)
	}

	expectedIDs := make([]string, 3)
	now := time.Now().UTC()
	for index := range expectedIDs {
		createdAt := now.Add(-time.Duration(index+1) * time.Hour)
		if err := db.QueryRow(`
			INSERT INTO posts (user_id, community_id, title, content, created_at)
			VALUES ($1, $2, $3, $4, $5) RETURNING id
		`, userID, communityID, fmt.Sprintf("Feed post %d", index), "Pagination test", createdAt).
			Scan(&expectedIDs[index]); err != nil {
			t.Fatalf("create feed post %d: %v", index, err)
		}
	}

	repository := NewPostgresPostRepository(db)
	firstPage, err := repository.ListPostsPage(context.Background(), userID, nil, 2)
	if err != nil {
		t.Fatalf("load first feed page: %v", err)
	}
	if len(firstPage.Posts) != 2 || !firstPage.HasMore || firstPage.NextCursor == "" {
		t.Fatalf("unexpected first feed page: %+v", firstPage)
	}
	if firstPage.Posts[0].ID != expectedIDs[0] || firstPage.Posts[1].ID != expectedIDs[1] {
		t.Fatalf("first page IDs = %v, want %v", []string{firstPage.Posts[0].ID, firstPage.Posts[1].ID}, expectedIDs[:2])
	}

	cursor, err := decodePostCursor(firstPage.NextCursor)
	if err != nil {
		t.Fatalf("decode first-page cursor: %v", err)
	}
	secondPage, err := repository.ListPostsPage(context.Background(), userID, cursor, 2)
	if err != nil {
		t.Fatalf("load second feed page: %v", err)
	}
	if len(secondPage.Posts) != 1 || secondPage.HasMore || secondPage.NextCursor != "" {
		t.Fatalf("unexpected second feed page: %+v", secondPage)
	}
	if secondPage.Posts[0].ID != expectedIDs[2] {
		t.Fatalf("second page post ID = %s, want %s", secondPage.Posts[0].ID, expectedIDs[2])
	}
}
