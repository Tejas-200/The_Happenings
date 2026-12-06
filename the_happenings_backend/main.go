package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

const defaultConnStr = "host=localhost port=5433 user=postgres password=mysecretpassword dbname=postgres sslmode=disable"

var jwtSecret []byte

// ---------- STRUCTS ----------

type Post struct {
	ID           string     `json:"id"`
	CommunityID  string     `json:"communityId"`
	Author       string     `json:"author"`
	Community    string     `json:"community"`
	Title        string     `json:"title"`
	Content      string     `json:"content"`
	CreatedAt    *time.Time `json:"createdAt"`
	MediaURL     string     `json:"mediaUrl"`
	CommentCount int        `json:"commentCount"`
	LikeCount    int        `json:"likeCount"`
}

type Comment struct {
	ID        string     `json:"id"`
	Author    string     `json:"author"`
	Body      string     `json:"body"`
	Path      string     `json:"path"`
	CreatedAt *time.Time `json:"createdAt"`
}

type CreatePostRequest struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	CommunityID string `json:"communityId"`
	MediaURL    string `json:"mediaUrl"`
}

type Community struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	IsPrivate   bool          `json:"isPrivate"`
	InviteCode  string        `json:"inviteCode,omitempty"`
	IsMember    bool          `json:"isMember,omitempty"`
	Role        CommunityRole `json:"role,omitempty"`
	SiteRole    SiteRole      `json:"siteRole,omitempty"`
}

type CreateCommunityRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsPrivate   bool   `json:"isPrivate"`
}

type JoinCommunityRequest struct {
	Code string `json:"code"`
}

type SearchComment struct {
	ID        string `json:"id"`
	Body      string `json:"body"`
	Author    string `json:"author"`
	PostID    string `json:"postId"`
	PostTitle string `json:"postTitle"`
}

type SearchUser struct {
	Username string `json:"username"`
}

type UserProfile struct {
	Username    string `json:"username"`
	Description string `json:"description"`
	AvatarURL   string `json:"avatarUrl"`
}

type UpdateProfileRequest struct {
	Description string `json:"description"`
	AvatarURL   string `json:"avatarUrl"`
}

type SearchResults struct {
	Posts       []Post          `json:"posts"`
	Comments    []SearchComment `json:"comments"`
	Users       []SearchUser    `json:"users"`
	Communities []Community     `json:"communities"`
}

type CreateCommentRequest struct {
	Body            string `json:"body"`
	ParentCommentID string `json:"parentCommentId"`
}

type AuthRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ---------- POSTS ----------

func getPostsHandler(repository PostRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		userID, err := getUserIDFromToken(r)
		if err != nil {
			if err := json.NewEncoder(w).Encode([]Post{}); err != nil {
				log.Println("Failed to encode empty posts:", err)
			}
			return
		}

		posts, err := repository.ListPosts(r.Context(), userID)
		if err != nil {
			log.Println("Failed to load posts:", err)
			http.Error(w, "Failed to query DB", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(posts); err != nil {
			log.Println("Failed to encode posts:", err)
		}
	}
}

func getPostsFeedHandler(repository PostRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		userID, err := getUserIDFromToken(r)
		if err != nil {
			writeJSONResponse(w, http.StatusOK, PostFeedPage{Posts: []Post{}})
			return
		}

		limit := defaultFeedPageSize
		if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
			parsedLimit, err := strconv.Atoi(rawLimit)
			if err != nil || parsedLimit < 1 || parsedLimit > maxFeedPageSize {
				writeJSONError(w, http.StatusBadRequest, "Limit must be between 1 and 50")
				return
			}
			limit = parsedLimit
		}

		cursor, err := decodePostCursor(r.URL.Query().Get("cursor"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid feed cursor")
			return
		}

		page, err := repository.ListPostsPage(r.Context(), userID, cursor, limit)
		if err != nil {
			log.Println("Failed to load feed page:", err)
			writeJSONError(w, http.StatusInternalServerError, "Failed to query DB")
			return
		}

		writeJSONResponse(w, http.StatusOK, page)
	}
}

func getUserIDFromToken(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("missing authorization")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid authorization syntax")
	}

	if len(jwtSecret) < 32 {
		return "", fmt.Errorf("JWT_SECRET is not configured")
	}

	claims := struct {
		UserID string `json:"user_id"`
		jwt.RegisteredClaims
	}{}
	token, err := jwt.ParseWithClaims(parts[1], &claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid || claims.UserID == "" {
		return "", fmt.Errorf("invalid token")
	}
	return claims.UserID, nil
}

func meHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		userID, err := getUserIDFromToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var profile UserProfile
		var email string
		var siteRole SiteRole
		query := `SELECT username, email, description, avatar_url, role FROM users WHERE id = $1`
		err = db.QueryRowContext(r.Context(), query, userID).Scan(
			&profile.Username, &email, &profile.Description, &profile.AvatarURL, &siteRole,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Println("Me Query Error:", err)
			http.Error(w, "Failed to load user profile", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"id":          userID,
			"username":    profile.Username,
			"email":       email,
			"description": profile.Description,
			"avatarUrl":   profile.AvatarURL,
			"role":        string(siteRole),
		})
	}
}

func getUserProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var profile UserProfile
		err := db.QueryRowContext(r.Context(), `
			SELECT username, description, avatar_url
			FROM users
			WHERE username = $1
		`, r.PathValue("username")).Scan(&profile.Username, &profile.Description, &profile.AvatarURL)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Failed to load profile", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(profile)
	}
}

func updateMyProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		userID, err := getUserIDFromToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var req UpdateProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Description = strings.TrimSpace(req.Description)
		if len(req.Description) > 500 {
			http.Error(w, "Description must be at most 500 characters", http.StatusBadRequest)
			return
		}

		var profile UserProfile
		err = db.QueryRowContext(r.Context(), `
			UPDATE users
			SET description = $2, avatar_url = $3
			WHERE id = $1
			RETURNING username, description, avatar_url
		`, userID, req.Description, strings.TrimSpace(req.AvatarURL)).Scan(
			&profile.Username, &profile.Description, &profile.AvatarURL,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User profile not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Println("Profile Update Error:", err)
			http.Error(w, "Failed to update profile", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(profile)
	}
}

func createPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		userID, err := getUserIDFromToken(r)
		if err != nil {
			log.Println("Auth Error:", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var req CreatePostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Title = strings.TrimSpace(req.Title)
		req.Content = strings.TrimSpace(req.Content)
		req.CommunityID = strings.TrimSpace(req.CommunityID)
		if req.Title == "" || len(req.Title) > 25 || req.Content == "" || req.CommunityID == "" {
			http.Error(w, "Title, content, and community are required", http.StatusBadRequest)
			return
		}

		var postID string
		err = db.QueryRowContext(r.Context(), `
			INSERT INTO posts (user_id, community_id, title, content, media_url)
			SELECT $1, cm.community_id, $3, $4, $5
			FROM community_members cm
			WHERE cm.user_id = $1 AND cm.community_id = $2
			RETURNING id
		`, userID, req.CommunityID, req.Title, req.Content, req.MediaURL).Scan(&postID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "You must join this community before posting", http.StatusForbidden)
			return
		}
		if err != nil {
			log.Println("Insert Error:", err)
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "id": postID})
	}
}

func randomInviteCode() (string, error) {
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randomBytes), nil
}

func createCommunityHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		userID, err := getUserIDFromToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var req CreateCommunityRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.Description = strings.TrimSpace(req.Description)
		if req.Name == "" || len(req.Name) > 50 || len(req.Description) > 256 {
			http.Error(w, "Community name is required and must be at most 50 characters; description must be at most 256 characters", http.StatusBadRequest)
			return
		}

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, "Failed to create community", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		var inviteCode sql.NullString
		if req.IsPrivate {
			code, err := randomInviteCode()
			if err != nil {
				http.Error(w, "Failed to generate invite code", http.StatusInternalServerError)
				return
			}
			inviteCode = sql.NullString{String: code, Valid: true}
		}

		var community Community
		var scannedCode sql.NullString
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO communities (name, description, is_private, created_by, invite_code)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, name, COALESCE(description, ''), is_private, invite_code
		`, req.Name, req.Description, req.IsPrivate, userID, inviteCode).Scan(
			&community.ID, &community.Name, &community.Description, &community.IsPrivate, &scannedCode,
		)
		if err != nil {
			log.Println("Community Insert Error:", err)
			http.Error(w, "Failed to create community", http.StatusInternalServerError)
			return
		}
		if scannedCode.Valid {
			community.InviteCode = scannedCode.String
		}

		if _, err := tx.ExecContext(r.Context(),
			`INSERT INTO community_members (user_id, community_id, role) VALUES ($1, $2, 'owner')`,
			userID, community.ID,
		); err != nil {
			log.Println("Community Membership Insert Error:", err)
			http.Error(w, "Failed to create community", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save community", http.StatusInternalServerError)
			return
		}

		community.IsMember = true
		community.Role = CommunityRoleOwner
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(community)
	}
}
func getMyCommunitiesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		auth, err := getAuthContext(r.Context(), db, r)
		if err != nil {
			writeAuthError(w, err)
			return
		}

		rows, err := db.QueryContext(r.Context(), `
			SELECT c.id, c.name, COALESCE(c.description, ''), c.is_private, COALESCE(cm.role, ''),
			       CASE WHEN c.is_private AND ($2 = 'admin' OR cm.role IN ('owner', 'moderator'))
			            THEN COALESCE(c.invite_code, '') ELSE '' END,
			       cm.user_id IS NOT NULL
			FROM communities c
			LEFT JOIN community_members cm
			       ON cm.community_id = c.id AND cm.user_id = $1
			WHERE cm.user_id = $1 OR $2 = 'admin'
			ORDER BY c.name
		`, auth.UserID, auth.SiteRole)
		if err != nil {
			http.Error(w, "Failed to query communities", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		communities := []Community{}
		for rows.Next() {
			var community Community
			if err := rows.Scan(
				&community.ID,
				&community.Name,
				&community.Description,
				&community.IsPrivate,
				&community.Role,
				&community.InviteCode,
				&community.IsMember,
			); err != nil {
				http.Error(w, "Failed to read communities", http.StatusInternalServerError)
				return
			}
			community.SiteRole = auth.SiteRole
			communities = append(communities, community)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Failed to read communities", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(communities)
	}
}

func getPublicCommunitiesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		rows, err := db.QueryContext(r.Context(), `
			SELECT id, name, COALESCE(description, ''), is_private
			FROM communities
			WHERE is_private = false
			ORDER BY name
		`)
		if err != nil {
			http.Error(w, "Failed to query communities", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		communities := []Community{}
		for rows.Next() {
			var community Community
			if err := rows.Scan(
				&community.ID,
				&community.Name,
				&community.Description,
				&community.IsPrivate,
			); err != nil {
				http.Error(w, "Failed to read communities", http.StatusInternalServerError)
				return
			}
			communities = append(communities, community)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Failed to read communities", http.StatusInternalServerError)
			return
		}
		if err := json.NewEncoder(w).Encode(communities); err != nil {
			log.Println("Failed to encode communities:", err)
		}
	}
}

func joinCommunityHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		userID, err := getUserIDFromToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var req JoinCommunityRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
		if req.Code == "" {
			http.Error(w, "Invite code is required", http.StatusBadRequest)
			return
		}

		var community Community
		err = db.QueryRowContext(r.Context(), `
			INSERT INTO community_members (user_id, community_id, role)
			SELECT $1, c.id, 'member'
			FROM communities c
			WHERE c.is_private = true AND c.invite_code = $2
			ON CONFLICT (user_id, community_id) DO NOTHING
			RETURNING community_id
		`, userID, req.Code).Scan(&community.ID)
		if errors.Is(err, sql.ErrNoRows) {
			err = db.QueryRowContext(r.Context(),
				`SELECT id FROM communities WHERE is_private = true AND invite_code = $1`,
				req.Code,
			).Scan(&community.ID)
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Invalid invite code", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Failed to join community", http.StatusInternalServerError)
				return
			}
		} else if err != nil {
			http.Error(w, "Failed to join community", http.StatusInternalServerError)
			return
		}

		err = db.QueryRowContext(r.Context(), `
			SELECT c.id, c.name, COALESCE(c.description, ''), cm.role
			FROM communities c
			JOIN community_members cm ON cm.community_id = c.id
			WHERE c.id = $1 AND cm.user_id = $2
		`, community.ID, userID).Scan(
			&community.ID, &community.Name, &community.Description, &community.Role,
		)
		if err != nil {
			http.Error(w, "Failed to load community", http.StatusInternalServerError)
			return
		}
		community.IsMember = true
		json.NewEncoder(w).Encode(community)
	}
}
func getCommunityHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		communityID := r.PathValue("id")
		auth := AuthContext{SiteRole: SiteRoleUser}
		if r.Header.Get("Authorization") != "" {
			var err error
			auth, err = getAuthContext(r.Context(), db, r)
			if err != nil {
				writeAuthError(w, err)
				return
			}
		}

		var community Community
		var inviteCode string
		err := db.QueryRowContext(r.Context(), `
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
		`, communityID, auth.UserID, auth.SiteRole).Scan(
			&community.ID,
			&community.Name,
			&community.Description,
			&community.IsPrivate,
			&community.Role,
			&inviteCode,
			&community.IsMember,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Community not found", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Println("Get Community Error:", err)
			http.Error(w, "Failed to load community", http.StatusInternalServerError)
			return
		}
		if community.IsPrivate && !community.IsMember && auth.SiteRole != SiteRoleAdmin {
			http.Error(w, "Community not found", http.StatusNotFound)
			return
		}

		community.InviteCode = inviteCode
		community.SiteRole = auth.SiteRole

		json.NewEncoder(w).Encode(community)
	}
}

func joinPublicCommunityHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		userID, err := getUserIDFromToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		communityID := r.PathValue("id")
		var community Community
		err = db.QueryRowContext(r.Context(), `
			SELECT id, name, COALESCE(description, ''), is_private
			FROM communities
			WHERE id = $1
		`, communityID).Scan(&community.ID, &community.Name, &community.Description, &community.IsPrivate)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Community not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Failed to load community", http.StatusInternalServerError)
			return
		}

		if community.IsPrivate {
			http.Error(w, "This community is private and requires an invite code", http.StatusForbidden)
			return
		}

		if _, err := db.ExecContext(r.Context(), `
			INSERT INTO community_members (user_id, community_id, role)
			VALUES ($1, $2, 'member')
			ON CONFLICT (user_id, community_id) DO NOTHING
		`, userID, community.ID); err != nil {
			http.Error(w, "Failed to join community", http.StatusInternalServerError)
			return
		}
		if err := db.QueryRowContext(r.Context(), `
			SELECT role FROM community_members
			WHERE user_id = $1 AND community_id = $2
		`, userID, community.ID).Scan(&community.Role); err != nil {
			http.Error(w, "Failed to load community membership", http.StatusInternalServerError)
			return
		}

		community.IsMember = true
		json.NewEncoder(w).Encode(community)
	}
}

// ---------- COMMENTS ----------

func getCommentsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		auth, err := getAuthContext(r.Context(), db, r)
		if err != nil {
			writeAuthError(w, err)
			return
		}
		postID := r.PathValue("id")
		var communityID string
		err = db.QueryRowContext(r.Context(), `
			SELECT community_id FROM posts WHERE id = $1
		`, postID).Scan(&communityID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
			return
		}
		canAccess, err := canAccessCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			http.Error(w, "Failed to verify community permissions", http.StatusInternalServerError)
			return
		}
		if !canAccess {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		query := `
			SELECT c.id, u.username, c.body, c.path::text, c.created_at
			FROM comments c
			JOIN users u ON c.user_id = u.id
			WHERE c.post_id = $1
			ORDER BY c.path
		`
		rows, err := db.QueryContext(r.Context(), query, postID)
		if err != nil {
			log.Println("Comments Query Error:", err)
			http.Error(w, "Failed to query comments", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		comments := []Comment{}
		for rows.Next() {
			var c Comment
			if err := rows.Scan(&c.ID, &c.Author, &c.Body, &c.Path, &c.CreatedAt); err != nil {
				log.Println("Scan Error:", err)
				http.Error(w, "Failed to read row", http.StatusInternalServerError)
				return
			}
			comments = append(comments, c)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Failed to read comments", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(comments)
	}
}

func createCommentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		auth, err := getAuthContext(r.Context(), db, r)
		if err != nil {
			writeAuthError(w, err)
			return
		}

		var req CreateCommentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Body) == "" {
			http.Error(w, "Comment body is required", http.StatusBadRequest)
			return
		}

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		var postID, communityID string
		if err := tx.QueryRowContext(r.Context(), `
			SELECT id, community_id FROM posts WHERE id = $1 FOR UPDATE
		`, r.PathValue("id")).Scan(&postID, &communityID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Post not found", http.StatusNotFound)
			} else {
				http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			}
			return
		}
		canAccess, err := canAccessCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			http.Error(w, "Failed to verify community permissions", http.StatusInternalServerError)
			return
		}
		if !canAccess {
			http.Error(w, "You must join this community before commenting", http.StatusForbidden)
			return
		}

		parentPath := ""
		if req.ParentCommentID != "" {
			err := tx.QueryRowContext(r.Context(),
				`SELECT path::text FROM comments WHERE id = $1 AND post_id = $2`,
				req.ParentCommentID, postID,
			).Scan(&parentPath)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					http.Error(w, "Parent comment not found", http.StatusNotFound)
				} else {
					http.Error(w, "Failed to create comment", http.StatusInternalServerError)
				}
				return
			}
		}

		var nextPath int
		if parentPath == "" {
			err = tx.QueryRowContext(r.Context(), `
				SELECT COALESCE(MAX(subpath(path, 0, 1)::text::integer), 0) + 1
				FROM comments
				WHERE post_id = $1 AND nlevel(path) = 1
			`, postID).Scan(&nextPath)
		} else {
			err = tx.QueryRowContext(r.Context(), `
				SELECT COALESCE(MAX(subpath(path, nlevel($2::ltree), 1)::text::integer), 0) + 1
				FROM comments
				WHERE post_id = $1
				  AND path <@ $2::ltree
				  AND nlevel(path) = nlevel($2::ltree) + 1
			`, postID, parentPath).Scan(&nextPath)
		}
		if err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}

		commentPath := fmt.Sprint(nextPath)
		if parentPath != "" {
			commentPath = parentPath + "." + commentPath
		}

		if _, err := tx.ExecContext(r.Context(),
			`INSERT INTO comments (post_id, user_id, body, path) VALUES ($1, $2, $3, $4::ltree)`,
			postID, auth.UserID, strings.TrimSpace(req.Body), commentPath,
		); err != nil {
			log.Println("Comment Insert Error:", err)
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save comment", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}

type PostLikeStatus struct {
	Count int  `json:"count"`
	Liked bool `json:"liked"`
}

func postLikeStatusHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		auth, err := getAuthContext(r.Context(), db, r)
		if err != nil {
			writeAuthError(w, err)
			return
		}

		var communityID string
		err = db.QueryRowContext(r.Context(), `
			SELECT community_id FROM posts WHERE id = $1
		`, r.PathValue("id")).Scan(&communityID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
			return
		}
		canAccess, err := canAccessCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			http.Error(w, "Failed to verify community permissions", http.StatusInternalServerError)
			return
		}
		if !canAccess {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		var status PostLikeStatus
		err = db.QueryRowContext(r.Context(), `
			SELECT COUNT(*), COALESCE(BOOL_OR(user_id = $2), false)
			FROM post_likes
			WHERE post_id = $1
		`, r.PathValue("id"), auth.UserID).Scan(&status.Count, &status.Liked)
		if err != nil {
			http.Error(w, "Failed to load likes", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(status)
	}
}

func togglePostLikeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		auth, err := getAuthContext(r.Context(), db, r)
		if err != nil {
			writeAuthError(w, err)
			return
		}

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, "Failed to update like", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		var postID string
		var communityID string
		if err := tx.QueryRowContext(r.Context(), `
			SELECT id, community_id FROM posts WHERE id = $1 FOR UPDATE
		`, r.PathValue("id")).Scan(&postID, &communityID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Post not found", http.StatusNotFound)
			} else {
				http.Error(w, "Failed to update like", http.StatusInternalServerError)
			}
			return
		}
		canAccess, err := canAccessCommunity(r.Context(), db, communityID, auth)
		if err != nil {
			http.Error(w, "Failed to verify community permissions", http.StatusInternalServerError)
			return
		}
		if !canAccess {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		var liked bool
		err = tx.QueryRowContext(r.Context(),
			`DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2 RETURNING false`,
			postID, auth.UserID,
		).Scan(&liked)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(r.Context(), `INSERT INTO post_likes (post_id, user_id) VALUES ($1, $2)`, postID, auth.UserID)
			liked = true
		}
		if err != nil {
			http.Error(w, "Failed to update like", http.StatusInternalServerError)
			return
		}

		var status PostLikeStatus
		status.Liked = liked
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM post_likes WHERE post_id = $1`, postID).Scan(&status.Count); err != nil {
			http.Error(w, "Failed to update like", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save like", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(status)
	}
}

func ensurePostLikesTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS post_likes (
			post_id uuid REFERENCES posts(id) ON DELETE CASCADE,
			user_id uuid REFERENCES users(id) ON DELETE CASCADE,
			created_at timestamp with time zone DEFAULT current_timestamp,
			PRIMARY KEY (post_id, user_id)
		)
	`)
	if err != nil {
		return fmt.Errorf("create post_likes table: %w", err)
	}
	return nil
}

func ensureCommunityFeaturesSchema(db *sql.DB) error {
	_, err := db.Exec(`
		ALTER TABLE communities
		ADD COLUMN IF NOT EXISTS is_private boolean NOT NULL DEFAULT false;
		ALTER TABLE posts ADD COLUMN IF NOT EXISTS media_url text;
		ALTER TABLE communities ADD COLUMN IF NOT EXISTS created_by uuid REFERENCES users(id) ON DELETE SET NULL;
		ALTER TABLE communities ADD COLUMN IF NOT EXISTS invite_code varchar(16);
		ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS description varchar(500) NOT NULL DEFAULT '';
		ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url text NOT NULL DEFAULT '';
		ALTER TABLE users ADD COLUMN IF NOT EXISTS role varchar(20) NOT NULL DEFAULT 'user';
		ALTER TABLE community_members ADD COLUMN IF NOT EXISTS role varchar(20) NOT NULL DEFAULT 'member';
		UPDATE communities
		SET invite_code = left(upper(replace(gen_random_uuid()::text, '-', '')), 12)
		WHERE is_private = true AND invite_code IS NULL;
		UPDATE communities SET invite_code = NULL WHERE is_private = false;
		UPDATE community_members cm
		SET role = 'owner'
		FROM communities c
		WHERE cm.community_id = c.id
		  AND c.created_by = cm.user_id
		  AND cm.role = 'member';
		INSERT INTO community_members (community_id, user_id, role)
		SELECT c.id, c.created_by, 'owner'
		FROM communities c
		WHERE c.created_by IS NOT NULL
		ON CONFLICT (user_id, community_id)
		DO UPDATE SET role = 'owner';
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conrelid = 'users'::regclass AND conname = 'users_role_check'
			) THEN
				ALTER TABLE users
					ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));
			END IF;
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conrelid = 'community_members'::regclass
				  AND conname = 'community_members_role_check'
			) THEN
				ALTER TABLE community_members
					ADD CONSTRAINT community_members_role_check
					CHECK (role IN ('owner', 'moderator', 'member'));
			END IF;
		END;
		$$;
		CREATE UNIQUE INDEX IF NOT EXISTS communities_invite_code_key ON communities(invite_code);
	`)
	if err != nil {
		return fmt.Errorf("migrate community and post fields: %w", err)
	}
	return nil
}

func loadSupabaseConfigFromFrontendEnv() error {
	envFile, err := os.Open("../the_happenings/.env.local")
	if os.IsNotExist(err) {
		envFile, err = os.Open("the_happenings/.env.local")
	}
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open frontend environment file: %w", err)
	}
	defer envFile.Close()

	scanner := bufio.NewScanner(envFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name != "NEXT_PUBLIC_SUPABASE_URL" && name != "JWT_SECRET" && name != "SUPABASE_SERVICE_ROLE_KEY" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if os.Getenv(name) == "" {
			if err := os.Setenv(name, value); err != nil {
				return fmt.Errorf("set Supabase environment: %w", err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read frontend environment file: %w", err)
	}
	return nil
}

// ---------- UPLOAD ----------

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID, err := getUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	kind := r.PathValue("kind")
	if kind != "post" && kind != "avatar" {
		http.Error(w, "Invalid media type", http.StatusBadRequest)
		return
	}
	if r.ContentLength > 6<<20 {
		http.Error(w, "Image must be 5 MB or smaller", http.StatusRequestEntityTooLarge)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	err = r.ParseMultipartForm(6 << 20)
	if err != nil {
		http.Error(w, "Image must be 5 MB or smaller", http.StatusRequestEntityTooLarge)
		return
	}

	file, _, err := r.FormFile("media")
	if err != nil {
		http.Error(w, "Image is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imageData, err := io.ReadAll(io.LimitReader(file, (5<<20)+1))
	if err != nil {
		http.Error(w, "Failed to read image", http.StatusBadRequest)
		return
	}
	if len(imageData) == 0 || len(imageData) > 5<<20 {
		http.Error(w, "Image must be between 1 byte and 5 MB", http.StatusRequestEntityTooLarge)
		return
	}

	contentType := http.DetectContentType(imageData)
	extensions := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
		"image/gif":  ".gif",
	}
	extension, ok := extensions[contentType]
	if !ok {
		http.Error(w, "Only JPEG, PNG, WebP, or GIF images are supported", http.StatusBadRequest)
		return
	}

	storageURL := strings.TrimRight(os.Getenv("SUPABASE_URL"), "/")
	if storageURL == "" {
		storageURL = strings.TrimRight(os.Getenv("NEXT_PUBLIC_SUPABASE_URL"), "/")
	}
	serviceKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if storageURL == "" || serviceKey == "" {
		log.Println("Image upload requires SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY")
		http.Error(w, "Image storage is not configured", http.StatusServiceUnavailable)
		return
	}
	bucket := os.Getenv("SUPABASE_STORAGE_BUCKET")
	if bucket == "" {
		bucket = "media"
	}
	randomName := make([]byte, 16)
	if _, err := rand.Read(randomName); err != nil {
		http.Error(w, "Failed to generate image name", http.StatusInternalServerError)
		return
	}
	objectPath := kind + "/" + userID + "/" + hex.EncodeToString(randomName) + extension
	escapedPath := make([]string, 0, 3)
	for _, segment := range strings.Split(objectPath, "/") {
		escapedPath = append(escapedPath, url.PathEscape(segment))
	}
	objectURL := storageURL + "/storage/v1/object/" + url.PathEscape(bucket) + "/" + strings.Join(escapedPath, "/")
	request, err := http.NewRequestWithContext(r.Context(), http.MethodPost, objectURL, bytes.NewReader(imageData))
	if err != nil {
		http.Error(w, "Failed to create image storage request", http.StatusInternalServerError)
		return
	}
	request.Header.Set("Authorization", "Bearer "+serviceKey)
	request.Header.Set("apikey", serviceKey)
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("x-upsert", "false")
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(request)
	if err != nil {
		log.Println("Supabase image upload error:", err)
		http.Error(w, "Image storage service is unavailable", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		storageError, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		log.Printf("Supabase image upload failed: status %d: %s", response.StatusCode, strings.TrimSpace(string(storageError)))
		http.Error(w, "Image upload failed", http.StatusBadGateway)
		return
	}

	publicURL := storageURL + "/storage/v1/object/public/" + url.PathEscape(bucket) + "/" + strings.Join(escapedPath, "/")
	json.NewEncoder(w).Encode(map[string]string{
		"url": publicURL,
	})
}

// ---------- AUTH ----------

func registerHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req AuthRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.Email = strings.ToLower(strings.TrimSpace(req.Email))
		if req.Username == "" || len(req.Username) > 50 || !strings.Contains(req.Email, "@") || len(req.Email) > 255 {
			http.Error(w, "Enter a valid username and email", http.StatusBadRequest)
			return
		}
		if len(req.Password) < 8 || len(req.Password) > 72 {
			http.Error(w, "Password must be between 8 and 72 bytes", http.StatusBadRequest)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}

		query := `INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3)`
		_, err = db.ExecContext(r.Context(), query, req.Username, req.Email, string(hashedPassword))
		if err != nil {
			log.Println("Register Error:", err)
			if strings.Contains(err.Error(), "unique") {
				http.Error(w, "Username or email is already registered", http.StatusConflict)
			} else {
				http.Error(w, "Failed to register account", http.StatusInternalServerError)
			}
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
	}
}

func loginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req AuthRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		req.Email = strings.ToLower(strings.TrimSpace(req.Email))
		if req.Email == "" || req.Password == "" {
			http.Error(w, "Email and password are required", http.StatusBadRequest)
			return
		}

		var userID, username string
		var hashedPassword sql.NullString
		query := `SELECT id, username, password_hash FROM users WHERE email = $1`
		err := db.QueryRowContext(r.Context(), query, req.Email).Scan(&userID, &username, &hashedPassword)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Failed to look up account", http.StatusInternalServerError)
				return
			}
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}
		if !hashedPassword.Valid {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(hashedPassword.String), []byte(req.Password))
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id":  userID,
			"username": username,
			"exp":      time.Now().Add(24 * time.Hour).Unix(),
		})

		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			http.Error(w, "Failed to generate session", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"token":    tokenString,
			"username": username,
		})
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:3000" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ---------- MAIN ----------

func main() {
	if err := loadSupabaseConfigFromFrontendEnv(); err != nil {
		log.Fatal(err)
	}
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must be configured with at least 32 characters")
	}

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = defaultConnStr
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open database: ", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	if err := ensureCommunityFeaturesSchema(db); err != nil {
		log.Fatal(err)
	}
	if err := ensurePostLikesTable(db); err != nil {
		log.Fatal(err)
	}

	http.Handle("GET /api/posts", getPostsHandler(NewPostgresPostRepository(db)))
	http.Handle("GET /api/posts/feed", getPostsFeedHandler(NewPostgresPostRepository(db)))
	http.Handle("POST /api/register", registerHandler(db))
	http.Handle("POST /api/login", loginHandler(db))
	http.Handle("POST /api/posts", createPostHandler(db))
	http.Handle("GET /api/search", searchHandler(NewPostgresSearchRepository(db)))
	http.Handle("POST /api/communities", createCommunityHandler(db))
	http.Handle("GET /api/communities/mine", getMyCommunitiesHandler(db))
	http.Handle("GET /api/communities/public", getPublicCommunitiesHandler(db))
	http.Handle("POST /api/communities/join", joinCommunityHandler(db))
	http.Handle("POST /api/communities/{id}/join", joinPublicCommunityHandler(db))
	http.Handle("GET /api/communities/{id}", getCommunityHandler(db))
	http.Handle("GET /api/communities/{id}/members", getCommunityMembersHandler(db))
	http.Handle("PATCH /api/communities/{id}/members/{userId}/role", updateCommunityMemberRoleHandler(db))
	http.Handle("DELETE /api/communities/{id}/members/{userId}", removeCommunityMemberHandler(db))
	http.Handle("POST /api/communities/{id}/invite-code/rotate", rotateCommunityInviteCodeHandler(db))
	http.Handle("DELETE /api/posts/{id}", deletePostHandler(db))
	http.Handle("DELETE /api/comments/{id}", deleteCommentHandler(db))
	http.Handle("DELETE /api/communities/{id}", deleteCommunityHandler(db))
	http.Handle("GET /api/posts/{id}/comments", getCommentsHandler(db))
	http.Handle("POST /api/posts/{id}/comments", createCommentHandler(db))
	http.Handle("GET /api/posts/{id}/likes", postLikeStatusHandler(db))
	http.Handle("POST /api/posts/{id}/likes", togglePostLikeHandler(db))
	http.HandleFunc("POST /api/upload/{kind}", uploadHandler)
	http.Handle("GET /api/me", meHandler(db))
	http.Handle("GET /api/admin/users", getAdminUsersHandler(db))
	http.Handle("PATCH /api/admin/users/{id}/role", updateSiteRoleHandler(db))
	http.Handle("GET /api/users/{username}", getUserProfileHandler(db))
	http.Handle("PATCH /api/me/profile", updateMyProfileHandler(db))

	fs := http.FileServer(http.Dir("./uploads"))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", fs))

	fmt.Println("Go backend running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux)))
}
