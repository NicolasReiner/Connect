-- Connect demo with exactly three users.
--
-- Usage (PowerShell, from the repository root):
--   Get-Content backend\seed\demo_three_users.sql | docker exec -i connect-postgres psql -U connect -d connect
--
-- The script resets all application data and creates one community with
-- three users. Every account uses the password "ConnectDemo2026!" and is
-- already e-mail verified.
--
-- The API must run with MATCH_MIN_COMMUNITY_SIZE=3, otherwise the community
-- is too small for matching (default 10).
--
-- Demo logins:
--   user1@demo.connect  requester, asks for help
--   user2@demo.connect  mutual contact, approves the intro, community admin
--   user3@demo.connect  UI designer who gets matched
--
-- Graph: user1 - user2 - user3. user1 and user3 do not know each other, so
-- user3 is the only possible target and user2 the only mutual contact.
-- Try it as user1 with: "Wer kann mir helfen, die Oberfläche meiner App
-- schöner und benutzerfreundlicher zu gestalten?"
--
-- Community invite code: CONNECT-DEMO

BEGIN;

TRUNCATE TABLE users, communities, skills, outbox_events CASCADE;

-- ---------------------------------------------------------------------------
-- Community (only the SHA-256 hash of the invite code is stored)
-- ---------------------------------------------------------------------------
INSERT INTO communities (id, name, slug, invite_code_hash, invite_policy, status) VALUES
  ('20000000-0000-4000-8000-000000000001', 'Connect Demo', 'connect-demo',
   encode(sha256('CONNECT-DEMO'::bytea), 'hex'), 'code', 'active');

-- ---------------------------------------------------------------------------
-- Users (all share the demo password "ConnectDemo2026!")
-- ---------------------------------------------------------------------------
INSERT INTO users (id, email, password_hash, display_name, status, locale, email_verified_at, created_at) VALUES
  ('10000000-0000-4000-8000-000000000001', 'user1@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'user1', 'active', 'de', now() - interval '200 days', now() - interval '200 days'),
  ('10000000-0000-4000-8000-000000000002', 'user2@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'user2', 'active', 'de', now() - interval '199 days', now() - interval '199 days'),
  ('10000000-0000-4000-8000-000000000003', 'user3@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'user3', 'active', 'de', now() - interval '198 days', now() - interval '198 days');

-- ---------------------------------------------------------------------------
-- Profiles (the matcher embeds headline and bio)
-- ---------------------------------------------------------------------------
INSERT INTO profiles (user_id, headline, bio, timezone, availability, avatar_url, open_to_intros, updated_at) VALUES
  ('10000000-0000-4000-8000-000000000001', 'Gründer:in & Produktstrateg:in',
   'Baut seit sechs Jahren frühe Produktteams und denkt gern laut über Positionierung nach.',
   'Europe/Berlin', 'Mo–Fr, 9–17 Uhr', '', true, now() - interval '2 hours'),
  ('10000000-0000-4000-8000-000000000002', 'Engineering Lead',
   'Skaliert Backend-Teams, liebt klare Schnittstellen und mentoriert gern neue Lead-Rollen.',
   'Europe/Berlin', 'Di–Do, 10–16 Uhr', '', true, now() - interval '1 day'),
  ('10000000-0000-4000-8000-000000000003', 'Product Designer:in',
   'Design Systems, Barrierefreiheit und Figma-Workshops. Ich freue mich über konkrete Produktfragen.',
   'Europe/Berlin', 'Mo–Mi, 13–18 Uhr', '', true, now() - interval '3 days');

-- ---------------------------------------------------------------------------
-- Skill catalog (same as demo.sql, so onboarding search finds skills)
-- ---------------------------------------------------------------------------
INSERT INTO skills (id, canonical_name, aliases) VALUES
  ('30000000-0000-4000-8000-000000000001', 'UI Design',
   ARRAY['UI-Design', 'User Interface Design', 'Interface Design']),
  ('30000000-0000-4000-8000-000000000002', 'Figma', ARRAY['Figma', 'FigJam']),
  ('30000000-0000-4000-8000-000000000003', 'Design Systems', ARRAY['Designsystem', 'Design System']),
  ('30000000-0000-4000-8000-000000000004', 'Accessibility', ARRAY['Barrierefreiheit', 'A11y']),
  ('30000000-0000-4000-8000-000000000005', 'UX Research', ARRAY['Nutzerforschung', 'User Research']),
  ('30000000-0000-4000-8000-000000000006', 'Product Strategy', ARRAY['Produktstrategie']),
  ('30000000-0000-4000-8000-000000000007', 'Go', ARRAY['Golang']),
  ('30000000-0000-4000-8000-000000000008', 'Cloud', ARRAY['AWS', 'Kubernetes']),
  ('30000000-0000-4000-8000-000000000009', 'Flutter', ARRAY['Flutter']),
  ('30000000-0000-4000-8000-000000000010', 'Python', ARRAY['Python']),
  ('30000000-0000-4000-8000-000000000011', 'Machine Learning', ARRAY['ML', 'KI']),
  ('30000000-0000-4000-8000-000000000012', 'Data Visualization', ARRAY['Datenvisualisierung']),
  ('30000000-0000-4000-8000-000000000013', 'Product Management', ARRAY['Produktmanagement']),
  ('30000000-0000-4000-8000-000000000014', 'Marketing', ARRAY['Growth', 'Growth Marketing']),
  ('30000000-0000-4000-8000-000000000015', 'Fundraising', ARRAY['Finanzierung']),
  ('30000000-0000-4000-8000-000000000016', 'Recruiting', ARRAY['Talent Acquisition']),
  ('30000000-0000-4000-8000-000000000017', 'Mentoring', ARRAY['Coaching']),
  ('30000000-0000-4000-8000-000000000018', 'Public Speaking', ARRAY['Vorträge']),
  ('30000000-0000-4000-8000-000000000019', 'Legal', ARRAY['Recht', 'Datenschutzrecht']),
  ('30000000-0000-4000-8000-000000000020', 'Finance', ARRAY['Finanzen']),
  ('30000000-0000-4000-8000-000000000021', 'React', ARRAY['React.js', 'ReactJS']),
  ('30000000-0000-4000-8000-000000000022', 'Backend', ARRAY['Backend Development']),
  ('30000000-0000-4000-8000-000000000023', 'Frontend', ARRAY['Frontend Development']),
  ('30000000-0000-4000-8000-000000000024', 'Branding', ARRAY['Marke', 'Markenführung']);

INSERT INTO user_skills (user_id, skill_id, level, years) VALUES
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000006', 'expert', 4),
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000009', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000015', 'beginner', 1),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000007', 'expert', 8),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000008', 'expert', 6),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000017', 'expert', 4),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000022', 'expert', 8),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000001', 'expert', 8),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000002', 'expert', 7),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000003', 'expert', 5),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000004', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000005', 'intermediate', 3);

INSERT INTO user_interests (user_id, label) VALUES
  ('10000000-0000-4000-8000-000000000001', 'Startups'),
  ('10000000-0000-4000-8000-000000000001', 'Produktstrategie'),
  ('10000000-0000-4000-8000-000000000002', 'Engineering Culture'),
  ('10000000-0000-4000-8000-000000000002', 'Mentoring'),
  ('10000000-0000-4000-8000-000000000003', 'Design Systems'),
  ('10000000-0000-4000-8000-000000000003', 'Barrierefreiheit'),
  ('10000000-0000-4000-8000-000000000003', 'Produktdesign');

-- ---------------------------------------------------------------------------
-- Membership: user2 administers the community in the admin panel
-- ---------------------------------------------------------------------------
INSERT INTO memberships (community_id, user_id, role, status, joined_at)
SELECT '20000000-0000-4000-8000-000000000001', id,
       CASE WHEN id = '10000000-0000-4000-8000-000000000002' THEN 'admin' ELSE 'member' END,
       'active', now() - interval '180 days'
FROM users;

-- ---------------------------------------------------------------------------
-- Consents (policy version must match CONSENT_POLICY_VERSION); matching
-- needs profile_processing and network_processing for all three users.
-- ---------------------------------------------------------------------------
INSERT INTO consents (id, user_id, type, policy_version, granted_at, source)
SELECT gen_random_uuid(), u.id, t.type, '2026-11-01', now() - interval '180 days', 'onboarding'
FROM users u
CROSS JOIN (VALUES ('profile_processing'), ('network_processing'),
                   ('email_notifications'), ('profile_discoverability')) AS t(type);

-- ---------------------------------------------------------------------------
-- Connections (undirected, user_low_id < user_high_id): user1 - user2 - user3
-- ---------------------------------------------------------------------------
INSERT INTO connections (id, user_low_id, user_high_id, status, requested_by, is_trusted, created_at, accepted_at) VALUES
  ('40000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000002',
   'accepted', '10000000-0000-4000-8000-000000000001', true, now() - interval '301 days', now() - interval '300 days'),
  ('40000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000003',
   'accepted', '10000000-0000-4000-8000-000000000002', true, now() - interval '301 days', now() - interval '300 days');

COMMIT;
