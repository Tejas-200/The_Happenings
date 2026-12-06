package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

type SiteRole string
type CommunityRole string

const (
	SiteRoleUser  SiteRole = "user"
	SiteRoleAdmin SiteRole = "admin"

	CommunityRoleOwner     CommunityRole = "owner"
	CommunityRoleModerator CommunityRole = "moderator"
	CommunityRoleMember    CommunityRole = "member"
)

type AuthContext struct {
	UserID   string
	SiteRole SiteRole
}

type CommunityMember struct {
	UserID   string        `json:"userId"`
	Username string        `json:"username"`
	Role     CommunityRole `json:"role"`
}

type AdminUser struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Role     SiteRole `json:"role"`
}

var errUnauthorized = errors.New("unauthorized")

func getAuthContext(ctx context.Context, db *sql.DB, r *http.Request) (AuthContext, error) {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		return AuthContext{}, fmt.Errorf("%w: %v", errUnauthorized, err)
	}

	var role SiteRole
	err = db.QueryRowContext(ctx, `SELECT role FROM users WHERE id = $1`, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthContext{}, fmt.Errorf("%w: user does not exist", errUnauthorized)
	}
	if err != nil {
		return AuthContext{}, fmt.Errorf("load site role: %w", err)
	}
	if role != SiteRoleUser && role != SiteRoleAdmin {
		return AuthContext{}, fmt.Errorf("unknown site role %q", role)
	}
	return AuthContext{UserID: userID, SiteRole: role}, nil
}

func writeAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, errUnauthorized) {
		writeJSONError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	log.Println("Failed to load authentication context:", err)
	writeJSONError(w, http.StatusInternalServerError, "Failed to verify authentication")
}

func requireAuthContext(w http.ResponseWriter, r *http.Request, db *sql.DB) (AuthContext, error) {
	auth, err := getAuthContext(r.Context(), db, r)
	if err != nil {
		writeAuthError(w, err)
		return AuthContext{}, err
	}
	return auth, nil
}

func writeJSONResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("Failed to encode JSON response:", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSONResponse(w, status, map[string]string{"error": message})
}

func getCommunityRole(ctx context.Context, db *sql.DB, communityID, userID string) (CommunityRole, error) {
	var role CommunityRole
	err := db.QueryRowContext(ctx, `
		SELECT role
		FROM community_members
		WHERE community_id = $1 AND user_id = $2
	`, communityID, userID).Scan(&role)
	return role, err
}

func canAccessCommunity(ctx context.Context, db *sql.DB, communityID string, auth AuthContext) (bool, error) {
	if auth.SiteRole == SiteRoleAdmin {
		return true, nil
	}
	_, err := getCommunityRole(ctx, db, communityID, auth.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func canModerateCommunity(ctx context.Context, db *sql.DB, communityID string, auth AuthContext) (bool, error) {
	if auth.SiteRole == SiteRoleAdmin {
		return true, nil
	}
	role, err := getCommunityRole(ctx, db, communityID, auth.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return role == CommunityRoleOwner || role == CommunityRoleModerator, nil
}

func canManageCommunityRoles(ctx context.Context, db *sql.DB, communityID string, auth AuthContext) (bool, error) {
	if auth.SiteRole == SiteRoleAdmin {
		return true, nil
	}
	role, err := getCommunityRole(ctx, db, communityID, auth.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return role == CommunityRoleOwner, nil
}

func getCommunityMembersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		communityID := r.PathValue("id")
		allowed, err := canModerateCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}

		rows, err := db.QueryContext(r.Context(), `
			SELECT u.id, u.username, cm.role
			FROM community_members cm
			JOIN users u ON u.id = cm.user_id
			WHERE cm.community_id = $1
			ORDER BY CASE cm.role WHEN 'owner' THEN 0 WHEN 'moderator' THEN 1 ELSE 2 END,
			         u.username
		`, communityID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load community members")
			return
		}
		defer rows.Close()

		members := []CommunityMember{}
		for rows.Next() {
			var member CommunityMember
			if err := rows.Scan(&member.UserID, &member.Username, &member.Role); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "Failed to read community members")
				return
			}
			members = append(members, member)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to read community members")
			return
		}
		writeJSONResponse(w, http.StatusOK, members)
	}
}

func updateCommunityMemberRoleHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		var req struct {
			Role CommunityRole `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if req.Role != CommunityRoleModerator && req.Role != CommunityRoleMember {
			writeJSONError(w, http.StatusBadRequest, "Role must be moderator or member")
			return
		}

		communityID := r.PathValue("id")
		userID := r.PathValue("userId")
		allowed, err := canManageCommunityRoles(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Only the community owner or a site admin can manage roles")
			return
		}

		var currentRole CommunityRole
		err = db.QueryRowContext(r.Context(), `
			SELECT role FROM community_members
			WHERE community_id = $1 AND user_id = $2
		`, communityID, userID).Scan(&currentRole)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "Community member not found")
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load community member")
			return
		}
		if currentRole == CommunityRoleOwner {
			writeJSONError(w, http.StatusForbidden, "The community owner role cannot be changed")
			return
		}

		var member CommunityMember
		err = db.QueryRowContext(r.Context(), `
			UPDATE community_members cm
			SET role = $3
			FROM users u
			WHERE cm.community_id = $1 AND cm.user_id = $2 AND u.id = cm.user_id
			RETURNING u.id, u.username, cm.role
		`, communityID, userID, req.Role).Scan(&member.UserID, &member.Username, &member.Role)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to update community role")
			return
		}
		writeJSONResponse(w, http.StatusOK, member)
	}
}

func removeCommunityMemberHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		communityID := r.PathValue("id")
		userID := r.PathValue("userId")
		allowed, err := canModerateCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}

		var targetRole CommunityRole
		err = db.QueryRowContext(r.Context(), `
			SELECT role FROM community_members
			WHERE community_id = $1 AND user_id = $2
		`, communityID, userID).Scan(&targetRole)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "Community member not found")
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load community member")
			return
		}
		if targetRole == CommunityRoleOwner {
			writeJSONError(w, http.StatusForbidden, "The community owner cannot be removed")
			return
		}
		if auth.SiteRole != SiteRoleAdmin {
			callerRole, err := getCommunityRole(r.Context(), db, communityID, auth.UserID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
				return
			}
			if callerRole == CommunityRoleModerator && targetRole != CommunityRoleMember {
				writeJSONError(w, http.StatusForbidden, "Moderators can only remove regular members")
				return
			}
		}

		result, err := db.ExecContext(r.Context(), `
			DELETE FROM community_members
			WHERE community_id = $1 AND user_id = $2
		`, communityID, userID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to remove community member")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community member removal")
			return
		}
		if affected == 0 {
			writeJSONError(w, http.StatusNotFound, "Community member not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func rotateCommunityInviteCodeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		communityID := r.PathValue("id")
		allowed, err := canManageCommunityRoles(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Only the community owner or a site admin can rotate invite codes")
			return
		}

		var isPrivate bool
		if err := db.QueryRowContext(r.Context(), `
			SELECT is_private FROM communities WHERE id = $1
		`, communityID).Scan(&isPrivate); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "Community not found")
			} else {
				writeJSONError(w, http.StatusInternalServerError, "Failed to load community")
			}
			return
		}
		if !isPrivate {
			writeJSONError(w, http.StatusBadRequest, "Only private communities have invite codes")
			return
		}

		code, err := randomInviteCode()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to generate invite code")
			return
		}
		if err := db.QueryRowContext(r.Context(), `
			UPDATE communities SET invite_code = $2
			WHERE id = $1
			RETURNING invite_code
		`, communityID, code).Scan(&code); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to rotate invite code")
			return
		}
		writeJSONResponse(w, http.StatusOK, map[string]string{"inviteCode": code})
	}
}

func getAdminUsersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}
		if auth.SiteRole != SiteRoleAdmin {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}

		rows, err := db.QueryContext(r.Context(), `
			SELECT id, username, email, role FROM users ORDER BY username
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load users")
			return
		}
		defer rows.Close()

		users := []AdminUser{}
		for rows.Next() {
			var user AdminUser
			if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Role); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "Failed to read users")
				return
			}
			users = append(users, user)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to read users")
			return
		}
		writeJSONResponse(w, http.StatusOK, users)
	}
}

func updateSiteRoleHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}
		if auth.SiteRole != SiteRoleAdmin {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}

		var req struct {
			Role SiteRole `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}
		if req.Role != SiteRoleUser && req.Role != SiteRoleAdmin {
			writeJSONError(w, http.StatusBadRequest, "Role must be user or admin")
			return
		}

		tx, err := db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to update user role")
			return
		}
		defer tx.Rollback()

		rows, err := tx.QueryContext(r.Context(), `SELECT id FROM users WHERE role = 'admin' FOR UPDATE`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify site administrators")
			return
		}
		adminCount := 0
		for rows.Next() {
			var adminID string
			if err := rows.Scan(&adminID); err != nil {
				rows.Close()
				writeJSONError(w, http.StatusInternalServerError, "Failed to verify site administrators")
				return
			}
			adminCount++
		}
		rowsErr := rows.Err()
		if err := rows.Close(); rowsErr == nil {
			rowsErr = err
		}
		if rowsErr != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify site administrators")
			return
		}

		var currentRole SiteRole
		err = tx.QueryRowContext(r.Context(), `
			SELECT role FROM users WHERE id = $1 FOR UPDATE
		`, r.PathValue("id")).Scan(&currentRole)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load user")
			return
		}
		if currentRole == SiteRoleAdmin && req.Role == SiteRoleUser && adminCount <= 1 {
			writeJSONError(w, http.StatusConflict, "The last site admin cannot be demoted")
			return
		}

		var user AdminUser
		err = tx.QueryRowContext(r.Context(), `
			UPDATE users SET role = $2
			WHERE id = $1
			RETURNING id, username, email, role
		`, r.PathValue("id"), req.Role).Scan(&user.ID, &user.Username, &user.Email, &user.Role)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to update user role")
			return
		}
		if err := tx.Commit(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to save user role")
			return
		}
		writeJSONResponse(w, http.StatusOK, user)
	}
}

func deletePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		var communityID string
		err = db.QueryRowContext(r.Context(), `
			SELECT community_id FROM posts WHERE id = $1
		`, r.PathValue("id")).Scan(&communityID)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "Post not found")
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load post")
			return
		}
		allowed, err := canModerateCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}
		result, err := db.ExecContext(r.Context(), `DELETE FROM posts WHERE id = $1`, r.PathValue("id"))
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to delete post")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify post deletion")
			return
		}
		if affected == 0 {
			writeJSONError(w, http.StatusNotFound, "Post not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func deleteCommentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}

		var communityID, postID, path string
		err = db.QueryRowContext(r.Context(), `
			SELECT p.community_id, c.post_id, c.path::text
			FROM comments c
			JOIN posts p ON p.id = c.post_id
			WHERE c.id = $1
		`, r.PathValue("id")).Scan(&communityID, &postID, &path)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "Comment not found")
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to load comment")
			return
		}
		allowed, err := canModerateCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community permissions")
			return
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}
		result, err := db.ExecContext(r.Context(), `
			DELETE FROM comments
			WHERE post_id = $1 AND path <@ $2::ltree
		`, postID, path)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to delete comment")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify comment deletion")
			return
		}
		if affected == 0 {
			writeJSONError(w, http.StatusNotFound, "Comment not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func deleteCommunityHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth, err := requireAuthContext(w, r, db)
		if err != nil {
			return
		}
		if auth.SiteRole != SiteRoleAdmin {
			writeJSONError(w, http.StatusForbidden, "Forbidden")
			return
		}

		result, err := db.ExecContext(r.Context(), `
			DELETE FROM communities WHERE id = $1
		`, r.PathValue("id"))
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to delete community")
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Failed to verify community deletion")
			return
		}
		if affected == 0 {
			writeJSONError(w, http.StatusNotFound, "Community not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
