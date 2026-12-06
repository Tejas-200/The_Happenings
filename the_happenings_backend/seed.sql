BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS ltree;

-- 1. Seed Users (Password for all demo accounts: Password123!)
-- 1. Seed Users (Password for all demo accounts: Password123!)
INSERT INTO users (id, username, email, password_hash, description, avatar_url, role)
VALUES
  (
    '10000000-0000-0000-0000-000000000001',
    'tejas_demo',
    'tejas@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Software engineer & platform admin building local community tools in Dublin.',
    '',
    'admin'
  ),
  (
    '10000000-0000-0000-0000-000000000002',
    'aoife_demo',
    'aoife@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Community organizer for Dublin 8 neighbourhood events and local transit updates.',
    '',
    'user'
  ),
  (
    '10000000-0000-0000-0000-000000000003',
    'liam_demo',
    'liam@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Moderating local tech meetups and weekend hiking groups.',
    '',
    'user'
  ),
  (
    '10000000-0000-0000-0000-000000000004',
    'ciara_demo',
    'ciara@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Sharing book swaps, coffee spots, and weekend market finds.',
    '',
    'user'
  )
ON CONFLICT (email) DO UPDATE SET
  username = EXCLUDED.username,
  description = EXCLUDED.description,
  role = EXCLUDED.role;

-- 2. Seed Communities (2 Public, 1 Private with invite code DUBLIN2026)
INSERT INTO communities (id, name, description, is_private, created_by, invite_code)
VALUES
  (
    '20000000-0000-0000-0000-000000000001',
    'Dublin 8 Neighbourhood',
    'Local updates, tram alerts, lost & found, and weekend market announcements around Saint James and Kilmainham.',
    false,
    '10000000-0000-0000-0000-0₀₀₀₀₀₀₀₀₀₁',
    'PUBDUB０１'
  ),
  (
    '2０００００００-００００-００００-００００-００００００００００２',
    'TU Dublin Tech & Systems',
    'Architecture discussions, Go & Next.js notes, study sessions, and hackathon team-ups.',
    false,
    '1₀₀₀₀₀₀₀-₀₀₀₀-₀₀₀₀-₀₀₀₀-₀₀₀₀₀₀₀₀₀₁',
    'PUBTECH２'
  ),
  (
    '2００００００１-１１１１-１１１１-１１１１-１１１１１１１１１１３',
    'Resident Committee',
    'Private building & maintenance coordination for verified residents.',
    true,
    '1₁₁₁₁₁₁₁₁-₁₁₁₁-₁₁₁₁-₁₁₁₁-₁₁₁₁₁₁₁₁₁₂',
    'DUBLIN２２２６'
  )
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  description = EXCLUDED.description,
  is_private = EXCLUDED.is_private,
  invite_code = EXCLUDED.invite_code;

    'Community organizer for Dublin 8 neighbourhood events and local transit updates.',
    '',
    'user'
  ),
  (
    '10000000-0000-0000-0000-000000000003',
    'liam',
    'liam@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Moderating local tech meetups and weekend hiking groups.',
    '',
    'user'
  ),
  (
    '10000000-0000-0000-0000-000000000004',
    'ciara',
    'ciara@happenings.local',
    crypt('Password123!', gen_salt('bf', 10)),
    'Sharing book swaps, coffee spots, and weekend market finds.',
    '',
    'user'
  )
ON CONFLICT (email) DO UPDATE SET
  username = EXCLUDED.username,
  description = EXCLUDED.description,
  role = EXCLUDED.role;

-- 2. Seed Communities (2 Public, 1 Private with invite code DUBLIN2026)
INSERT INTO communities (id, name, description, is_private, created_by, invite_code)
VALUES
  (
    '20000000-0000-0000-0000-000000000001',
    'Dublin 8 Neighbourhood',
    'Local updates, tram alerts, lost & found, and weekend market announcements around Saint James and Kilmainham.',
    false,
    '10000000-0000-0000-0000-000000000002',
    'PUBDUB01'
  ),
  (
    '20000000-0000-0000-0000-000000000002',
    'TU Dublin Tech & Systems',
    'Architecture discussions, Go & Next.js notes, study sessions, and hackathon team-ups.',
    false,
    '10000000-0000-0000-0000-000000000001',
    'PUBTECH2'
  ),
  (
    '20000000-0000-0000-0000-000000000003',
    'Resident Committee',
    'Private building & maintenance coordination for verified residents.',
    true,
    '10000000-0000-0000-0000-000000000002',
    'DUBLIN2026'
  )
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  description = EXCLUDED.description,
  is_private = EXCLUDED.is_private,
  invite_code = EXCLUDED.invite_code;

-- 3. Seed Memberships & Community Roles (owner, moderator, member)
INSERT INTO community_members (user_id, community_id, role)
VALUES
  -- Dublin 8 Neighbourhood (aoife = owner, liam = moderator, tejas & ciara = members)
  ('10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'owner'),
  ('10000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000001', 'moderator'),
  ('10000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 'member'),
  ('10000000-0000-0000-0000-000000000004', '20000000-0000-0000-0000-000000000001', 'member'),

  -- TU Dublin Tech & Systems (tejas = owner, liam = moderator, aoife = member)
  ('10000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000002', 'owner'),
  ('10000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000002', 'moderator'),
  ('10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000002', 'member'),

  -- Resident Committee (Private: aoife = owner, liam = member; ciara intentionally NOT a member)
  ('10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000003', 'owner'),
  ('10000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000003', 'member')
ON CONFLICT (user_id, community_id) DO UPDATE SET
  role = EXCLUDED.role;

-- 4. Seed Posts (Titles <= 25 chars to match schema & validation)
INSERT INTO posts (id, user_id, community_id, title, content, media_url, created_at)
VALUES
  (
    '30000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000001',
    'Red Line Luas Delays',
    'Heads up: trams between Heuston and James''s are running about 10 minutes behind schedule this afternoon.',
    NULL,
    NOW() - INTERVAL '5 hours'
  ),
  (
    '30000000-0000-0000-0000-000000000002',
    '10000000-0000-0000-0000-000000000004',
    '20000000-0000-0000-0000-000000000001',
    'Sunday Book Swap',
    'Setting up a free book swap table near the Kilmainham gate at 11 AM Sunday. Bring any paperbacks you want to trade!',
    NULL,
    NOW() - INTERVAL '3 hours'
  ),
  (
    '30000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000001',
    '20000000-0000-0000-0000-000000000002',
    'Go + PostgreSQL Benchmarks',
    'Just ran k6 against the monolith API: 39k requests over 3 minutes with a 31ms p95 latency and zero errors.',
    NULL,
    NOW() - INTERVAL '2 hours'
  ),
  (
    '30000000-0000-0000-0000-000000000004',
    '10000000-0000-0000-0000-000000000003',
    '20000000-0000-0000-0000-000000000002',
    'ltree Nested Comments',
    'Using PostgreSQL ltree paths keeps deep reply trees fast to query in a single ordered scan without recursive CTEs.',
    NULL,
    NOW() - INTERVAL '90 minutes'
  ),
  (
    '30000000-0000-0000-0000-000000000005',
    '10000000-0000-0000-0000-000000000002',
    '20000000-0000-0000-0000-000000000003',
    'Courtyard Gate Code',
    'Maintenance updated the evening courtyard keypad schedule. Only members with the invite code can view this thread.',
    NULL,
    NOW() - INTERVAL '45 minutes'
  )
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  content = EXCLUDED.content;

-- 5. Seed Nested Comments (using ltree paths 1, 1.1, 2)
INSERT INTO comments (id, post_id, user_id, body, path, created_at)
VALUES
  (
    '40000000-0000-0000-0000-000000000001',
    '30000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000003',
    'Thanks for the heads up—taking the bus along Thomas Street instead.',
    '1'::ltree,
    NOW() - INTERVAL '4 hours'
  ),
  (
    '40000000-0000-0000-0000-000000000002',
    '30000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002',
    'Good call, looks like service is slowly clearing up now.',
    '1.1'::ltree,
    NOW() - INTERVAL '3 hours 30 minutes'
  ),
  (
    '40000000-0000-0000-0000-000000000003',
    '30000000-0000-0000-0000-000000000003',
    '10000000-0000-0000-0000-000000000003',
    'Great p95 numbers! Connection pooling + parameterized queries really paid off.',
    '1'::ltree,
    NOW() - INTERVAL '1 hour'
  ),
  (
    '40000000-0000-0000-0000-000000000004',
    '30000000-0000-0000-0000-000000000005',
    '10000000-0000-0000-0000-000000000003',
    'Confirmed—worked smoothly when I got back last night.',
    '1'::ltree,
    NOW() - INTERVAL '20 minutes'
  )
ON CONFLICT (id) DO NOTHING;

-- 6. Seed Post Likes
INSERT INTO post_likes (post_id, user_id)
VALUES
  ('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001'),
  ('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000003'),
  ('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000004'),
  ('30000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000002'),
  ('30000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000002'),
  ('30000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000003'),
  ('30000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000001')
ON CONFLICT (post_id, user_id) DO NOTHING;

COMMIT;