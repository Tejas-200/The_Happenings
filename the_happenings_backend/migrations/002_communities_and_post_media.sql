ALTER TABLE posts
    ADD COLUMN IF NOT EXISTS media_url text;

ALTER TABLE communities
    ADD COLUMN IF NOT EXISTS created_by uuid REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE communities
    ADD COLUMN IF NOT EXISTS invite_code varchar(16);

UPDATE communities
SET invite_code = left(upper(replace(gen_random_uuid()::text, '-', '')), 12)
WHERE invite_code IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS communities_invite_code_key
    ON communities(invite_code);
