package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

const (
	defaultFeedPageSize = 20
	maxFeedPageSize     = 50
)

type PostCursor struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        string    `json:"id"`
}

type PostFeedPage struct {
	Posts      []Post `json:"posts"`
	NextCursor string `json:"nextCursor"`
	HasMore    bool   `json:"hasMore"`
}

type PostRepository interface {
	ListPosts(ctx context.Context, userID string) ([]Post, error)
	ListPostsPage(ctx context.Context, userID string, cursor *PostCursor, limit int) (PostFeedPage, error)
}

type postgresPostRepository struct {
	db *sql.DB
}

var postCursorIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func NewPostgresPostRepository(db *sql.DB) PostRepository {
	return &postgresPostRepository{db: db}
}

func decodePostCursor(encoded string) (*PostCursor, error) {
	if encoded == "" {
		return nil, nil
	}
	if len(encoded) > 512 {
		return nil, fmt.Errorf("cursor is too long")
	}

	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode cursor: %w", err)
	}

	var cursor PostCursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, fmt.Errorf("parse cursor: %w", err)
	}
	if cursor.CreatedAt.IsZero() || !postCursorIDPattern.MatchString(cursor.ID) {
		return nil, fmt.Errorf("cursor is incomplete")
	}
	return &cursor, nil
}

func encodePostCursor(post Post) (string, error) {
	if post.CreatedAt == nil {
		return "", fmt.Errorf("post %s has no creation time", post.ID)
	}
	data, err := json.Marshal(PostCursor{CreatedAt: *post.CreatedAt, ID: post.ID})
	if err != nil {
		return "", fmt.Errorf("encode cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func (repository *postgresPostRepository) ListPosts(ctx context.Context, userID string) ([]Post, error) {
	rows, err := repository.db.QueryContext(ctx, `
		SELECT p.id, p.community_id, u.username, c.name, p.title, p.content,
		       COALESCE(p.media_url, ''),
		       p.created_at,
		       COALESCE(comment_counts.comment_count, 0),
		       COALESCE(like_counts.like_count, 0)
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN communities c ON p.community_id = c.id
		LEFT JOIN community_members mem ON mem.community_id = c.id AND mem.user_id = $1::uuid
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS comment_count
			FROM comments
			GROUP BY post_id
		) comment_counts ON comment_counts.post_id = p.id
		LEFT JOIN (
			SELECT post_id, COUNT(*) AS like_count
			FROM post_likes
			GROUP BY post_id
		) like_counts ON like_counts.post_id = p.id
		WHERE mem.user_id IS NOT NULL
		   OR EXISTS (
		       SELECT 1 FROM users auth_user
		       WHERE auth_user.id = $1::uuid AND auth_user.role = 'admin'
		   )
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query posts: %w", err)
	}
	defer rows.Close()

	posts := make([]Post, 0)
	for rows.Next() {
		var post Post
		if err := rows.Scan(
			&post.ID, &post.CommunityID, &post.Author, &post.Community, &post.Title, &post.Content,
			&post.MediaURL, &post.CreatedAt, &post.CommentCount, &post.LikeCount,
		); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}

	return posts, nil
}

func (repository *postgresPostRepository) ListPostsPage(
	ctx context.Context,
	userID string,
	cursor *PostCursor,
	limit int,
) (PostFeedPage, error) {
	if limit < 1 || limit > maxFeedPageSize {
		return PostFeedPage{}, fmt.Errorf("page size must be between 1 and %d", maxFeedPageSize)
	}

	var cursorCreatedAt, cursorID any
	if cursor != nil {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	rows, err := repository.db.QueryContext(ctx, `
		WITH page_posts AS MATERIALIZED (
			SELECT p.id, p.community_id, p.user_id, p.title, p.content,
			       COALESCE(p.media_url, '') AS media_url, p.created_at
			FROM posts p
			JOIN communities c ON p.community_id = c.id
			LEFT JOIN community_members mem ON mem.community_id = c.id AND mem.user_id = $1::uuid
			WHERE (
				mem.user_id IS NOT NULL
				OR EXISTS (
					SELECT 1 FROM users auth_user
					WHERE auth_user.id = $1::uuid AND auth_user.role = 'admin'
				)
			)
			  AND (
				$2::timestamptz IS NULL
				OR (p.created_at, p.id) < ($2::timestamptz, $3::uuid)
			  )
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT $4
		)
		SELECT page_posts.id, page_posts.community_id, u.username, c.name,
		       page_posts.title, page_posts.content, page_posts.media_url,
		       page_posts.created_at,
		       (SELECT COUNT(*) FROM comments cm WHERE cm.post_id = page_posts.id),
		       (SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = page_posts.id)
		FROM page_posts
		JOIN users u ON page_posts.user_id = u.id
		JOIN communities c ON page_posts.community_id = c.id
		ORDER BY page_posts.created_at DESC, page_posts.id DESC
	`, userID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return PostFeedPage{}, fmt.Errorf("query post page: %w", err)
	}
	defer rows.Close()

	posts := make([]Post, 0, limit+1)
	for rows.Next() {
		var post Post
		if err := rows.Scan(
			&post.ID, &post.CommunityID, &post.Author, &post.Community, &post.Title, &post.Content,
			&post.MediaURL, &post.CreatedAt, &post.CommentCount, &post.LikeCount,
		); err != nil {
			return PostFeedPage{}, fmt.Errorf("scan post page: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return PostFeedPage{}, fmt.Errorf("iterate post page: %w", err)
	}

	page := PostFeedPage{Posts: posts}
	if len(posts) > limit {
		page.HasMore = true
		page.Posts = posts[:limit]
		page.NextCursor, err = encodePostCursor(page.Posts[len(page.Posts)-1])
		if err != nil {
			return PostFeedPage{}, err
		}
	}
	return page, nil
}
