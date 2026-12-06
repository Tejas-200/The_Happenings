package main

import (
	"context"
	"database/sql"
	"fmt"
)

type PostRepository interface {
	ListPosts(ctx context.Context, userID string) ([]Post, error)
}

type postgresPostRepository struct {
	db *sql.DB
}

func NewPostgresPostRepository(db *sql.DB) PostRepository {
	return &postgresPostRepository{db: db}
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
