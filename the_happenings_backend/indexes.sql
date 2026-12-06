CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS ltree;

-- Full-text search on posts (title + content) and comments (body)
CREATE INDEX IF NOT EXISTS idx_posts_fts
  ON posts USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(content, '')));

CREATE INDEX IF NOT EXISTS idx_comments_body_fts
  ON comments USING GIN (to_tsvector('english', coalesce(body, '')));

-- Trigram indexes for substring / fuzzy matching on usernames and community names
CREATE INDEX IF NOT EXISTS idx_users_username_trgm
  ON users USING GIN (username gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_communities_name_trgm
  ON communities USING GIN (name gin_trgm_ops);

-- Composite indexes for community, author, and chronological feed queries
CREATE INDEX IF NOT EXISTS idx_posts_community_created
  ON posts (community_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_posts_user_created
  ON posts (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_posts_created_id
  ON posts (created_at DESC, id DESC);

-- Comment thread lookups and hierarchical LTREE paths
CREATE INDEX IF NOT EXISTS idx_comments_post_path
  ON comments (post_id, path);

CREATE INDEX IF NOT EXISTS idx_comments_path_gist
  ON comments USING GIST (path);

-- Post likes / engagement lookups
CREATE INDEX IF NOT EXISTS idx_post_likes_post_id
  ON post_likes (post_id);
