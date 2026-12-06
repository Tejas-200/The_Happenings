-- 1. Insert Users
INSERT INTO users (username, email, password_hash) VALUES
('tejas', 'tejas@example.com', 'fakehash1'),
('sarah', 'sarah@example.com', 'fakehash2'),
('john', 'john@example.com', 'fakehash3');

-- 2. Insert Communities
INSERT INTO communities (name, description) VALUES
('Dublin City Centre', 'General news and updates for the city centre'),
('Neighbourhood Watch', 'Safety and community alerts');

-- 3. Insert Community Members (Linking users to communities)
INSERT INTO community_members (user_id, community_id)
SELECT u.id, c.id FROM users u, communities c
WHERE (u.username = 'tejas' AND c.name = 'Dublin City Centre')
   OR (u.username = 'sarah' AND c.name = 'Dublin City Centre')
   OR (u.username = 'sarah' AND c.name = 'Neighbourhood Watch')
   OR (u.username = 'john' AND c.name = 'Neighbourhood Watch');

-- 4. Insert Moderators (Sarah is a mod for Neighbourhood Watch)
INSERT INTO moderators (community_id, user_id, permissions)
SELECT c.id, u.id, ARRAY['can_delete_posts', 'can_ban_users']
FROM users u, communities c
WHERE u.username = 'sarah' AND c.name = 'Neighbourhood Watch';

-- 5. Insert Posts
INSERT INTO posts (community_id, user_id, title, content) VALUES
((SELECT id FROM communities WHERE name = 'Dublin City Centre'), (SELECT id FROM users WHERE username = 'tejas'), 'Tram delays', 'Does anyone know if the tram is running on time today?'),
((SELECT id FROM communities WHERE name = 'Dublin City Centre'), (SELECT id FROM users WHERE username = 'sarah'), 'Lost keys', 'Found a set of keys near the park. Message me if they are yours!'),
((SELECT id FROM communities WHERE name = 'Neighbourhood Watch'), (SELECT id FROM users WHERE username = 'john'), 'Street light broken', 'The light on Main St has been out for 3 days.'),
((SELECT id FROM communities WHERE name = 'Neighbourhood Watch'), (SELECT id FROM users WHERE username = 'sarah'), 'Suspicious activity', 'Saw someone checking car doors last night at 2 AM.');

-- 6. Insert Comments (Using LTREE paths)
INSERT INTO comments (post_id, user_id, body, path) VALUES
-- Comment on "Tram delays"
((SELECT id FROM posts WHERE title = 'Tram delays'), (SELECT id FROM users WHERE username = 'sarah'), 'It is delayed by 20 minutes.', '1'),
-- Reply to the above comment (nested under path 1)
((SELECT id FROM posts WHERE title = 'Tram delays'), (SELECT id FROM users WHERE username = 'tejas'), 'Thanks for the heads up!', '1.1'),
-- Different comment on "Tram delays"
((SELECT id FROM posts WHERE title = 'Tram delays'), (SELECT id FROM users WHERE username = 'john'), 'The buses are running fine though.', '2'),
-- Comment on "Lost keys"
((SELECT id FROM posts WHERE title = 'Lost keys'), (SELECT id FROM users WHERE username = 'john'), 'I think I saw them near the fountain.', '1'),
-- Comment on "Suspicious activity"
((SELECT id FROM posts WHERE title = 'Suspicious activity'), (SELECT id FROM users WHERE username = 'tejas'), 'I will report it to the Gardaí.', '1');