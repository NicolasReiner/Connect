-- Test scenario for agreeing on a price in a chat (virtual points).
--
-- Load backend/seed/demo.sql first. This script can be run again at any time
-- to reset the scenario: Alex (requester) and Sam (target) were just
-- introduced by Mia, their chat is open and nothing has been offered yet.
-- Both start with the default 100 points.
--
--   alex@demo.connect / sam@demo.connect, password ConnectDemo2026!

BEGIN;

-- Reset: drop an earlier run of this scenario (cascades to the chat, its
-- deals and messages) and both points accounts with their bookings.
DELETE FROM requests WHERE id = '50000000-0000-4000-8000-000000000099';
DELETE FROM notifications WHERE entity_id IN (
  '52000000-0000-4000-8000-000000000099', '54000000-0000-4000-8000-000000000099');
DELETE FROM point_transactions WHERE user_id IN (
  '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000003');
DELETE FROM point_accounts WHERE user_id IN (
  '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000003');

INSERT INTO requests (id, requester_id, community_id, text, status, attempts, created_at, updated_at) VALUES
  ('50000000-0000-4000-8000-000000000099', '10000000-0000-4000-8000-000000000001',
   '20000000-0000-4000-8000-000000000001',
   'Wer kann mir helfen, die Oberfläche meiner App schöner und benutzerfreundlicher zu gestalten?',
   'CHAT_ACTIVE', 1, now() - interval '10 minutes', now() - interval '1 minute');

INSERT INTO match_candidates (id, request_id, target_id, mutual_contact_id, score, score_version, reasons, matched_skills, status, created_at) VALUES
  ('51000000-0000-4000-8000-000000000099', '50000000-0000-4000-8000-000000000099',
   '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000002', 0.81, 'v1',
   '["Sam hat UI-Design als Skill.", "Mia kennt beide Seiten."]'::jsonb,
   ARRAY['UI-Design'], 'active', now() - interval '10 minutes');

INSERT INTO intro_requests (id, request_id, candidate_id, mutual_contact_id, status, message, created_at, expires_at, decided_at) VALUES
  ('52000000-0000-4000-8000-000000000099', '50000000-0000-4000-8000-000000000099',
   '51000000-0000-4000-8000-000000000099', '10000000-0000-4000-8000-000000000002',
   'APPROVED', 'Ich stelle euch gern vor.', now() - interval '10 minutes',
   now() + interval '62 hours', now() - interval '1 minute');

INSERT INTO chats (id, intro_request_id, status, created_at, last_activity_at) VALUES
  ('54000000-0000-4000-8000-000000000099', '52000000-0000-4000-8000-000000000099',
   'active', now() - interval '1 minute', now() - interval '1 minute');

INSERT INTO chat_members (chat_id, user_id, role, joined_at, last_read_at) VALUES
  ('54000000-0000-4000-8000-000000000099', '10000000-0000-4000-8000-000000000001', 'requester',
   now() - interval '1 minute', now() - interval '2 minutes'),
  ('54000000-0000-4000-8000-000000000099', '10000000-0000-4000-8000-000000000003', 'target',
   now() - interval '1 minute', now() - interval '2 minutes');

INSERT INTO messages (id, chat_id, sender_id, type, body, created_at) VALUES
  ('55000000-0000-4000-8000-000000000099', '54000000-0000-4000-8000-000000000099', NULL, 'system',
   'Ihr wurdet über einen gemeinsamen Kontakt miteinander bekannt gemacht. Anliegen: Wer kann mir helfen, die Oberfläche meiner App schöner und benutzerfreundlicher zu gestalten?',
   now() - interval '1 minute');

INSERT INTO notifications (id, user_id, type, entity_type, entity_id, payload, created_at) VALUES
  ('53000000-0000-4000-8000-000000000098', '10000000-0000-4000-8000-000000000001',
   'chat_started', 'chat', '54000000-0000-4000-8000-000000000099',
   '{"chat_id":"54000000-0000-4000-8000-000000000099"}'::jsonb, now() - interval '1 minute'),
  ('53000000-0000-4000-8000-000000000099', '10000000-0000-4000-8000-000000000003',
   'chat_started', 'chat', '54000000-0000-4000-8000-000000000099',
   '{"chat_id":"54000000-0000-4000-8000-000000000099"}'::jsonb, now() - interval '1 minute');

COMMIT;
