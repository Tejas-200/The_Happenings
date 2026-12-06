ALTER TABLE users
    ADD COLUMN IF NOT EXISTS role varchar(20) NOT NULL DEFAULT 'user';

ALTER TABLE community_members
    ADD COLUMN IF NOT EXISTS role varchar(20) NOT NULL DEFAULT 'member';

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
