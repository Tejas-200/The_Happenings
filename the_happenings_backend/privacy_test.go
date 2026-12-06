package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v5"
)

func setupPrivacyTestSecret(t *testing.T) {
	t.Helper()
	prev := jwtSecret
	jwtSecret = []byte("test-secret-key-must-be-at-least-32-bytes!!")
	t.Cleanup(func() { jwtSecret = prev })
}

func mintTestJWT(t *testing.T, userID, username string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("sign test jwt: %v", err)
	}
	return signed
}

func TestGetPublicCommunitiesHandler_ExcludesPrivateCommunities(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "description", "is_private"}).
		AddRow("pub-1", "Dublin Tech", "Open local engineering chat", false)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, COALESCE(description, ''), is_private
		FROM communities
		WHERE is_private = false
		ORDER BY name
	`)).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/communities/public", nil)
	rec := httptest.NewRecorder()

	getPublicCommunitiesHandler(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var got []Community
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got) != 1 || got[0].ID != "pub-1" || got[0].IsPrivate {
		t.Fatalf("unexpected public communities response: %+v", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestJoinPublicCommunityHandler_BlocksPrivateAndAllowsPublic(t *testing.T) {
	setupPrivacyTestSecret(t)
	userID := "11111111-1111-1111-1111-111111111111"
	token := mintTestJWT(t, userID, "tejas")

	t.Run("rejects private community with 403", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT id, name, COALESCE(description, ''), is_private
			FROM communities
			WHERE id = $1
		`)).WithArgs("priv-1").WillReturnRows(
			sqlmock.NewRows([]string{"id", "name", "description", "is_private"}).
				AddRow("priv-1", "Secret Club", "Invite only", true),
		)

		req := httptest.NewRequest(http.MethodPost, "/api/communities/priv-1/join", nil)
		req.SetPathValue("id", "priv-1")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		joinPublicCommunityHandler(db).ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for private community, got %d: %s", rec.Code, rec.Body.String())
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("joins public community as member", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT id, name, COALESCE(description, ''), is_private
			FROM communities
			WHERE id = $1
		`)).WithArgs("pub-1").WillReturnRows(
			sqlmock.NewRows([]string{"id", "name", "description", "is_private"}).
				AddRow("pub-1", "Dublin Tech", "Open chat", false),
		)

		mock.ExpectExec(regexp.QuoteMeta(`
			INSERT INTO community_members (user_id, community_id, role)
			VALUES ($1, $2, 'member')
			ON CONFLICT (user_id, community_id) DO NOTHING
		`)).WithArgs(userID, "pub-1").WillReturnResult(sqlmock.NewResult(1, 1))

		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT role FROM community_members
			WHERE user_id = $1 AND community_id = $2
		`)).WithArgs(userID, "pub-1").WillReturnRows(
			sqlmock.NewRows([]string{"role"}).AddRow("member"),
		)

		req := httptest.NewRequest(http.MethodPost, "/api/communities/pub-1/join", nil)
		req.SetPathValue("id", "pub-1")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		joinPublicCommunityHandler(db).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for public join, got %d: %s", rec.Code, rec.Body.String())
		}

		var got Community
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if !got.IsMember || got.Role != CommunityRoleMember {
			t.Fatalf("expected member status after join, got %+v", got)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}

func TestJoinCommunityHandler_ValidAndInvalidInviteCode(t *testing.T) {
	setupPrivacyTestSecret(t)
	userID := "11111111-1111-1111-1111-111111111111"
	token := mintTestJWT(t, userID, "tejas")

	t.Run("invalid invite code returns 404", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
			INSERT INTO community_members (user_id, community_id, role)
			SELECT $1, c.id, 'member' FROM communities c WHERE c.is_private = true AND c.invite_code = $2
			ON CONFLICT (user_id, community_id) DO NOTHING
			RETURNING community_id
		`)).WithArgs(userID, "BADCODE").WillReturnRows(sqlmock.NewRows([]string{"community_id"}))

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM communities WHERE is_private = true AND invite_code = $1`)).
			WithArgs("BADCODE").
			WillReturnRows(sqlmock.NewRows([]string{"id"}))

		body := bytes.NewBufferString(`{"code":"badcode"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/communities/join", body)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		joinCommunityHandler(db).ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for invalid invite code, got %d: %s", rec.Code, rec.Body.String())
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})

	t.Run("valid invite code joins community", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
			INSERT INTO community_members (user_id, community_id, role)
			SELECT $1, c.id, 'member' FROM communities c WHERE c.is_private = true AND c.invite_code = $2
			ON CONFLICT (user_id, community_id) DO NOTHING
			RETURNING community_id
		`)).WithArgs(userID, "INVITE123").WillReturnRows(
			sqlmock.NewRows([]string{"community_id"}).AddRow("priv-1"),
		)

		mock.ExpectQuery(regexp.QuoteMeta(`
			SELECT c.id, c.name, COALESCE(c.description, ''), cm.role
			FROM communities c
			JOIN community_members cm ON cm.community_id = c.id
			WHERE c.id = $1 AND cm.user_id = $2
		`)).WithArgs("priv-1", userID).WillReturnRows(
			sqlmock.NewRows([]string{"id", "name", "description", "role"}).
				AddRow("priv-1", "Private Guild", "Members only", "member"),
		)

		body := bytes.NewBufferString(`{"code":"invite123"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/communities/join", body)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		joinCommunityHandler(db).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for valid invite code, got %d: %s", rec.Code, rec.Body.String())
		}
		var got Community
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.ID != "priv-1" || !got.IsMember {
			t.Fatalf("expected membership in priv-1, got %+v", got)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sql expectations: %v", err)
		}
	})
}

func TestGetCommunityHandler_HidesPrivateCommunityFromNonMember(t *testing.T) {
	setupPrivacyTestSecret(t)
	userID := "11111111-1111-1111-1111-111111111111"
	token := mintTestJWT(t, userID, "tejas")

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT role FROM users WHERE id = $1`)).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("user"))

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT c.id, c.name, COALESCE(c.description, ''), c.is_private,
		       COALESCE(cm.role, ''),
		       CASE WHEN c.is_private AND ($3 = 'admin' OR cm.role IN ('owner', 'moderator')
		                 OR c.created_by = NULLIF($2, '')::uuid)
		            THEN COALESCE(c.invite_code, '') ELSE '' END,
		       cm.user_id IS NOT NULL
		FROM communities c
		LEFT JOIN community_members cm
		       ON cm.community_id = c.id AND cm.user_id = NULLIF($2, '')::uuid
		WHERE c.id = $1
	`)).WithArgs("priv-1", userID, SiteRoleUser).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "description", "is_private", "role", "invite_code", "is_member"}).
			AddRow("priv-1", "Private Guild", "Members only", true, "", "", false),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/communities/priv-1", nil)
	req.SetPathValue("id", "priv-1")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	getCommunityHandler(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unjoined private community, got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}
