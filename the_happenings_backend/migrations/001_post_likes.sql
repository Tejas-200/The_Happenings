CREATE TABLE IF NOT EXISTS post_likes (
    post_id uuid REFERENCES posts(id) ON DELETE CASCADE,
    user_id uuid REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamp with time zone DEFAULT current_timestamp,
    PRIMARY KEY (post_id, user_id)
);
