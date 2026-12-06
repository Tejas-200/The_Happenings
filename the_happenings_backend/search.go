package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

var allowedPostSorts = map[string]string{
	"new":       "p.created_at DESC, p.id DESC",
	"top":       "COALESCE(lc.like_count, 0) DESC, p.created_at DESC, p.id DESC",
	"discussed": "COALESCE(cc.comment_count, 0) DESC, p.created_at DESC, p.id DESC",
	"relevance": "rank DESC, p.created_at DESC, p.id DESC",
}

type SearchParams struct {
	Query          string
	Type           string
	UserID         string
	CommunityID    string
	Author         string
	HasMedia       string
	Timeframe      string
	MinLikes       int
	HasMinLikes    bool
	MinComments    int
	HasMinComments bool
	Sort           string
}

type SearchRepository interface {
	Search(ctx context.Context, params SearchParams) (SearchResults, error)
}

type PostgresSearchRepository struct {
	db *sql.DB
}

func NewPostgresSearchRepository(db *sql.DB) *PostgresSearchRepository {
	return &PostgresSearchRepository{db: db}
}

func timeframeCutoff(timeframe string) (time.Time, bool) {
	now := time.Now().UTC()
	switch strings.ToLower(strings.TrimSpace(timeframe)) {
	case "day", "24h":
		return now.Add(-24 * time.Hour), true
	case "week", "7d":
		return now.Add(-7 * 24 * time.Hour), true
	case "month", "30d":
		return now.Add(-30 * 24 * time.Hour), true
	case "year", "365d":
		return now.Add(-365 * 24 * time.Hour), true
	default:
		return time.Time{}, false
	}
}

func parseNonNegativeInt(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	var val int
	if _, err := fmt.Sscanf(raw, "%d", &val); err != nil || val < 0 {
		return 0, false
	}
	return val, true
}

func (r *PostgresSearchRepository) Search(ctx context.Context, params SearchParams) (SearchResults, error) {
	results := SearchResults{
		Posts:       []Post{},
		Comments:    []SearchComment{},
		Users:       []SearchUser{},
		Communities: []Community{},
	}

	sortKey := params.Sort
	if sortKey == "" {
		if params.Query != "" {
			sortKey = "relevance"
		} else {
			sortKey = "new"
		}
	}
	orderExpr := allowedPostSorts[sortKey]
	if sortKey == "relevance" && params.Query == "" {
		orderExpr = allowedPostSorts["new"]
	}

	includePosts := params.Type == "all" || params.Type == "posts"
	includeComments := params.Type == "all" || params.Type == "comments"
	includeUsers := params.Type == "all" || params.Type == "users"
	includeCommunities := params.Type == "all" || params.Type == "communities"

	if includePosts {
		args := []any{}
		argPos := 1

		rankSelect := "0.0::real AS rank"
		conditions := []string{"1=1"}

		if params.Query != "" {
			rankSelect = fmt.Sprintf(
				"ts_rank(to_tsvector('english', coalesce(p.title, '') || ' ' || coalesce(p.content, '')), websearch_to_tsquery('english', $%d)) AS rank",
				argPos,
			)
			tsCondition := fmt.Sprintf(
				"to_tsvector('english', coalesce(p.title, '') || ' ' || coalesce(p.content, '')) @@ websearch_to_tsquery('english', $%d)",
				argPos,
			)
			argPos++
			likePattern := "%" + params.Query + "%"
			likeCondition := fmt.Sprintf("(p.title ILIKE $%d OR p.content ILIKE $%d)", argPos, argPos)
			argPos++

			conditions = append(conditions, "("+tsCondition+" OR "+likeCondition+")")
			args = append(args, params.Query, likePattern)
		}

		if params.CommunityID != "" {
			conditions = append(conditions, fmt.Sprintf("p.community_id = $%d", argPos))
			args = append(args, params.CommunityID)
			argPos++
		}
		if params.Author != "" {
			conditions = append(conditions, fmt.Sprintf("u.username = $%d", argPos))
			args = append(args, params.Author)
			argPos++
		}
		if params.HasMedia == "true" {
			conditions = append(conditions, "COALESCE(p.media_url, '') <> ''")
		} else if params.HasMedia == "false" {
			conditions = append(conditions, "COALESCE(p.media_url, '') = ''")
		}
		if cutoff, ok := timeframeCutoff(params.Timeframe); ok {
			conditions = append(conditions, fmt.Sprintf("p.created_at >= $%d", argPos))
			args = append(args, cutoff)
			argPos++
		}
		if params.HasMinLikes {
			conditions = append(conditions, fmt.Sprintf("COALESCE(lc.like_count, 0) >= $%d", argPos))
			args = append(args, params.MinLikes)
			argPos++
		}
		if params.HasMinComments {
			conditions = append(conditions, fmt.Sprintf("COALESCE(cc.comment_count, 0) >= $%d", argPos))
			args = append(args, params.MinComments)
			argPos++
		}
		conditions = append(conditions, fmt.Sprintf(`
			(
				EXISTS (
					SELECT 1 FROM users auth_user
					WHERE auth_user.id = NULLIF($%d, '')::uuid AND auth_user.role = 'admin'
				)
				OR EXISTS (
					SELECT 1 FROM community_members search_member
					WHERE search_member.community_id = p.community_id
					  AND search_member.user_id = NULLIF($%d, '')::uuid
				)
			)
		`, argPos, argPos))
		args = append(args, params.UserID)
		argPos++

		postSQL := fmt.Sprintf(`
			SELECT p.id, p.community_id, u.username, c.name, p.title, p.content,
			       COALESCE(p.media_url, ''),
			       p.created_at,
			       COALESCE(cc.comment_count, 0),
			       COALESCE(lc.like_count, 0),
			       %s
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN communities c ON p.community_id = c.id
			LEFT JOIN (
				SELECT post_id, COUNT(*) AS comment_count FROM comments GROUP BY post_id
			) cc ON cc.post_id = p.id
			LEFT JOIN (
				SELECT post_id, COUNT(*) AS like_count FROM post_likes GROUP BY post_id
			) lc ON lc.post_id = p.id
			WHERE %s
			ORDER BY %s
			LIMIT 20
		`, rankSelect, strings.Join(conditions, " AND "), orderExpr)

		postRows, err := r.db.QueryContext(ctx, postSQL, args...)
		if err != nil {
			return SearchResults{}, fmt.Errorf("search posts: %w", err)
		}
		for postRows.Next() {
			var post Post
			var rank float64
			if err := postRows.Scan(
				&post.ID, &post.CommunityID, &post.Author, &post.Community, &post.Title, &post.Content,
				&post.MediaURL, &post.CreatedAt, &post.CommentCount, &post.LikeCount, &rank,
			); err != nil {
				postRows.Close()
				return SearchResults{}, fmt.Errorf("scan post search result: %w", err)
			}
			results.Posts = append(results.Posts, post)
		}
		if err := postRows.Err(); err != nil {
			postRows.Close()
			return SearchResults{}, fmt.Errorf("iterate post search results: %w", err)
		}
		postRows.Close()
	}

	if params.Query != "" && includeComments {
		commentRows, err := r.db.QueryContext(ctx, `
			SELECT c.id, c.body, u.username, p.id, p.title
			FROM comments c
			JOIN users u ON u.id = c.user_id
			JOIN posts p ON p.id = c.post_id
			WHERE c.body ILIKE $1
			  AND (
				  EXISTS (
					  SELECT 1 FROM users auth_user
					  WHERE auth_user.id = NULLIF($2, '')::uuid AND auth_user.role = 'admin'
				  )
				  OR EXISTS (
					  SELECT 1 FROM community_members search_member
					  WHERE search_member.community_id = p.community_id
					    AND search_member.user_id = NULLIF($2, '')::uuid
				  )
			  )
			ORDER BY c.created_at DESC LIMIT 20
		`, "%"+params.Query+"%", params.UserID)
		if err != nil {
			return SearchResults{}, fmt.Errorf("search comments: %w", err)
		}
		for commentRows.Next() {
			var comment SearchComment
			if err := commentRows.Scan(&comment.ID, &comment.Body, &comment.Author, &comment.PostID, &comment.PostTitle); err != nil {
				commentRows.Close()
				return SearchResults{}, fmt.Errorf("scan comment search result: %w", err)
			}
			results.Comments = append(results.Comments, comment)
		}
		if err := commentRows.Err(); err != nil {
			commentRows.Close()
			return SearchResults{}, fmt.Errorf("iterate comment search results: %w", err)
		}
		commentRows.Close()
	}

	if params.Query != "" && includeUsers {
		userRows, err := r.db.QueryContext(ctx,
			`SELECT username FROM users WHERE username ILIKE $1 ORDER BY username LIMIT 20`,
			"%"+params.Query+"%",
		)
		if err != nil {
			return SearchResults{}, fmt.Errorf("search users: %w", err)
		}
		for userRows.Next() {
			var user SearchUser
			if err := userRows.Scan(&user.Username); err != nil {
				userRows.Close()
				return SearchResults{}, fmt.Errorf("scan user search result: %w", err)
			}
			results.Users = append(results.Users, user)
		}
		if err := userRows.Err(); err != nil {
			userRows.Close()
			return SearchResults{}, fmt.Errorf("iterate user search results: %w", err)
		}
		userRows.Close()
	}

	if params.Query != "" && includeCommunities {
		communityRows, err := r.db.QueryContext(ctx, `
			SELECT c.id, c.name, COALESCE(c.description, '')
			FROM communities c
			WHERE (c.is_private = false
			       OR EXISTS (
			           SELECT 1 FROM users auth_user
			           WHERE auth_user.id = NULLIF($2, '')::uuid AND auth_user.role = 'admin'
			       )
			       OR EXISTS (
			           SELECT 1 FROM community_members search_member
			           WHERE search_member.community_id = c.id
			             AND search_member.user_id = NULLIF($2, '')::uuid
			       ))
			  AND (c.name ILIKE $1 OR COALESCE(c.description, '') ILIKE $1)
			ORDER BY name LIMIT 20
		`, "%"+params.Query+"%", params.UserID)
		if err != nil {
			return SearchResults{}, fmt.Errorf("search communities: %w", err)
		}
		for communityRows.Next() {
			var community Community
			if err := communityRows.Scan(&community.ID, &community.Name, &community.Description); err != nil {
				communityRows.Close()
				return SearchResults{}, fmt.Errorf("scan community search result: %w", err)
			}
			results.Communities = append(results.Communities, community)
		}
		if err := communityRows.Err(); err != nil {
			communityRows.Close()
			return SearchResults{}, fmt.Errorf("iterate community search results: %w", err)
		}
		communityRows.Close()
	}

	return results, nil
}

func searchHandler(repo SearchRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		qp := r.URL.Query()
		entityType := strings.ToLower(strings.TrimSpace(qp.Get("type")))
		if entityType == "" {
			entityType = "all"
		}
		switch entityType {
		case "all", "posts", "comments", "users", "communities":
		default:
			http.Error(w, "Invalid search type", http.StatusBadRequest)
			return
		}

		sortKey := strings.ToLower(strings.TrimSpace(qp.Get("sort")))
		if sortKey != "" {
			if _, ok := allowedPostSorts[sortKey]; !ok {
				http.Error(w, "Invalid sort option", http.StatusBadRequest)
				return
			}
		}

		communityID := strings.TrimSpace(qp.Get("communityId"))
		if communityID == "" {
			communityID = strings.TrimSpace(qp.Get("community"))
		}

		minLikes, hasMinLikes := parseNonNegativeInt(qp.Get("minLikes"))
		minComments, hasMinComments := parseNonNegativeInt(qp.Get("minComments"))

		params := SearchParams{
			Query:          strings.TrimSpace(qp.Get("q")),
			Type:           entityType,
			UserID:         searchUserID(r),
			CommunityID:    communityID,
			Author:         strings.TrimSpace(qp.Get("author")),
			HasMedia:       strings.ToLower(strings.TrimSpace(qp.Get("hasMedia"))),
			Timeframe:      strings.TrimSpace(qp.Get("timeframe")),
			MinLikes:       minLikes,
			HasMinLikes:    hasMinLikes,
			MinComments:    minComments,
			HasMinComments: hasMinComments,
			Sort:           sortKey,
		}

		results, err := repo.Search(r.Context(), params)
		if err != nil {
			log.Println("Search error:", err)
			http.Error(w, "Failed to execute search", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(results)
	}
}

func searchUserID(r *http.Request) string {
	userID, err := getUserIDFromToken(r)
	if err != nil {
		return ""
	}
	return userID
}
