-- Connect demo seed data.
--
-- Usage:
--   psql "$DATABASE_URL" -f seed/demo.sql
--
-- The script resets all application data and creates three communities,
-- 30 users and a deterministic demo graph. Every account uses the password
-- "ConnectDemo2026!" and is already e-mail verified.
--
-- Demo logins:
--   alex@demo.connect  (requester)
--   mia@demo.connect   (mutual contact)
--   sam@demo.connect   (target)
--
-- Demo scenario: Alex asks for UI-design help, the matcher proposes Sam and
-- Mia as the best mutual contact. A second pending intro (Nora -> Ben via Mia)
-- and an active chat (Jo, David, Mia) make the inbox and chat list realistic.

BEGIN;

TRUNCATE TABLE users, communities, skills, outbox_events CASCADE;

-- ---------------------------------------------------------------------------
-- Communities
-- ---------------------------------------------------------------------------
INSERT INTO communities (id, name, slug, invite_code_hash, invite_policy, status) VALUES
  ('20000000-0000-4000-8000-000000000001', 'Connect Alumni', 'connect-alumni',
   'd874d169efd1887c2e0f7961ece0e88999b9e06efb928b6be1ac24ff8308f535', 'code', 'active'),
  ('20000000-0000-4000-8000-000000000002', 'Alumni Tech', 'alumni-tech',
   '57ab41eff4e46b6749bf53f3019c071fbc1775476a5ba1629d7639d7ca0f4203', 'code', 'active'),
  ('20000000-0000-4000-8000-000000000003', 'Design Circle', 'design-circle',
   '9843d13e0c12823faa42b3bb7909ae4b05e8d07e3262cd112bcade89b8872a4a', 'code', 'active');

-- ---------------------------------------------------------------------------
-- Users (all share the demo password "ConnectDemo2026!")
-- ---------------------------------------------------------------------------
INSERT INTO users (id, email, password_hash, display_name, status, locale, email_verified_at, created_at) VALUES
  ('10000000-0000-4000-8000-000000000001', 'alex@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Alex Rivera', 'active', 'de', now() - interval '200 days', now() - interval '200 days'),
  ('10000000-0000-4000-8000-000000000002', 'mia@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Mia Klein', 'active', 'de', now() - interval '199 days', now() - interval '199 days'),
  ('10000000-0000-4000-8000-000000000003', 'sam@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Sam Lang', 'active', 'de', now() - interval '198 days', now() - interval '198 days'),
  ('10000000-0000-4000-8000-000000000004', 'jo@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Jo Chen', 'active', 'de', now() - interval '197 days', now() - interval '197 days'),
  ('10000000-0000-4000-8000-000000000005', 'nora@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Nora Fischer', 'active', 'de', now() - interval '196 days', now() - interval '196 days'),
  ('10000000-0000-4000-8000-000000000006', 'tarek@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Tarek Yilmaz', 'active', 'de', now() - interval '195 days', now() - interval '195 days'),
  ('10000000-0000-4000-8000-000000000007', 'lena@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Lena Hoffmann', 'active', 'de', now() - interval '194 days', now() - interval '194 days'),
  ('10000000-0000-4000-8000-000000000008', 'ben@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Ben Weber', 'active', 'de', now() - interval '193 days', now() - interval '193 days'),
  ('10000000-0000-4000-8000-000000000009', 'sofia@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Sofia Rossi', 'active', 'de', now() - interval '192 days', now() - interval '192 days'),
  ('10000000-0000-4000-8000-000000000010', 'david@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'David Nguyen', 'active', 'de', now() - interval '191 days', now() - interval '191 days'),
  ('10000000-0000-4000-8000-000000000011', 'emre@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Emre Kaya', 'active', 'de', now() - interval '190 days', now() - interval '190 days'),
  ('10000000-0000-4000-8000-000000000012', 'clara@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Clara Schmidt', 'active', 'de', now() - interval '189 days', now() - interval '189 days'),
  ('10000000-0000-4000-8000-000000000013', 'jonas@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Jonas Becker', 'active', 'de', now() - interval '188 days', now() - interval '188 days'),
  ('10000000-0000-4000-8000-000000000014', 'aylin@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Aylin Demir', 'active', 'de', now() - interval '187 days', now() - interval '187 days'),
  ('10000000-0000-4000-8000-000000000015', 'felix@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Felix Wagner', 'active', 'de', now() - interval '186 days', now() - interval '186 days'),
  ('10000000-0000-4000-8000-000000000016', 'maya@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Maya Patel', 'active', 'de', now() - interval '185 days', now() - interval '185 days'),
  ('10000000-0000-4000-8000-000000000017', 'luca@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Luca Braun', 'active', 'de', now() - interval '184 days', now() - interval '184 days'),
  ('10000000-0000-4000-8000-000000000018', 'hannah@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Hannah Wolf', 'active', 'de', now() - interval '183 days', now() - interval '183 days'),
  ('10000000-0000-4000-8000-000000000019', 'oskar@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Oskar Novak', 'active', 'de', now() - interval '182 days', now() - interval '182 days'),
  ('10000000-0000-4000-8000-000000000020', 'elif@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Elif Sahin', 'active', 'de', now() - interval '181 days', now() - interval '181 days'),
  ('10000000-0000-4000-8000-000000000021', 'paul@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Paul Krueger', 'active', 'de', now() - interval '180 days', now() - interval '180 days'),
  ('10000000-0000-4000-8000-000000000022', 'ines@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Ines Martin', 'active', 'de', now() - interval '179 days', now() - interval '179 days'),
  ('10000000-0000-4000-8000-000000000023', 'tom@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Tom Fischer', 'active', 'de', now() - interval '178 days', now() - interval '178 days'),
  ('10000000-0000-4000-8000-000000000024', 'zara@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Zara Ali', 'active', 'de', now() - interval '177 days', now() - interval '177 days'),
  ('10000000-0000-4000-8000-000000000025', 'noah@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Noah Klein', 'active', 'de', now() - interval '176 days', now() - interval '176 days'),
  ('10000000-0000-4000-8000-000000000026', 'greta@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Greta Jensen', 'active', 'de', now() - interval '175 days', now() - interval '175 days'),
  ('10000000-0000-4000-8000-000000000027', 'ravi@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Ravi Kumar', 'active', 'de', now() - interval '174 days', now() - interval '174 days'),
  ('10000000-0000-4000-8000-000000000028', 'emma@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Emma Schulz', 'active', 'de', now() - interval '173 days', now() - interval '173 days'),
  ('10000000-0000-4000-8000-000000000029', 'deniz@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Deniz Aydin', 'active', 'de', now() - interval '172 days', now() - interval '172 days'),
  ('10000000-0000-4000-8000-000000000030', 'laura@demo.connect',
   '$argon2id$v=19$m=65536,t=3,p=2$i4fG4w+vlUPo2gJrjyS3wQ$8rUcBr5D1YNMbce0Gz4CNOB6qUaJE7xE7Qqsu6FpWBE',
   'Laura Vogt', 'active', 'de', now() - interval '171 days', now() - interval '171 days');

-- ---------------------------------------------------------------------------
-- Profiles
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
   'Europe/Berlin', 'Mo–Mi, 13–18 Uhr', '', true, now() - interval '3 days'),
  ('10000000-0000-4000-8000-000000000004', 'Data Scientist',
   'Übersetzt Produktfragen in messbare Experimente und baut Dashboards, die wirklich genutzt werden.',
   'Europe/Berlin', 'Mo–Fr, 8–15 Uhr', '', true, now() - interval '4 hours'),
  ('10000000-0000-4000-8000-000000000005', 'Growth & Brand',
   'Markenaufbau für B2B-Startups, Community-Launches und ehrliche Positionierung.',
   'Europe/Berlin', 'Di–Fr, 9–16 Uhr', '', true, now() - interval '5 days'),
  ('10000000-0000-4000-8000-000000000006', 'Staff Engineer',
   'Go, React und Cloud-Architektur. Ich gebe gern Feedback zu technischen Entscheidungen.',
   'Europe/Berlin', 'Mo–Do, 14–18 Uhr', '', true, now() - interval '6 days'),
  ('10000000-0000-4000-8000-000000000007', 'Product Lead',
   'Von der Idee zum zahlenden Kunden. Schwerpunkte: Produktstrategie, Fundraising und Teams.',
   'Europe/Berlin', 'Mo–Fr, 10–17 Uhr', '', true, now() - interval '8 hours'),
  ('10000000-0000-4000-8000-000000000008', 'Frontend Engineer',
   'React, Design Systems und barrierefreie Interfaces. Ich baue gern schnelle Prototypen.',
   'Europe/Berlin', 'Mi–Fr, 11–17 Uhr', '', true, now() - interval '2 days'),
  ('10000000-0000-4000-8000-000000000009', 'UX Researcher:in',
   'Nutzerforschung für frühe Produkte, Interviewleitfäden und aussagekräftige Synthesen.',
   'Europe/Berlin', 'Di–Do, 9–13 Uhr', '', true, now() - interval '7 days'),
  ('10000000-0000-4000-8000-000000000010', 'Analytics Lead',
   'Datenvisualisierung, Produktmetriken und Experiment-Design für datengetriebene Teams.',
   'Europe/Berlin', 'Mo–Fr, 9–18 Uhr', '', true, now() - interval '1 hour'),
  ('10000000-0000-4000-8000-000000000011', 'Legal Counsel',
   'Vertragsrecht und Datenschutz für junge Technologieunternehmen.',
   'Europe/Berlin', 'Mo–Di, 10–15 Uhr', '', true, now() - interval '12 days'),
  ('10000000-0000-4000-8000-000000000012', 'Brand Designerin',
   'Visuelle Identität, Markenarchitektur und Launch-Kampagnen.',
   'Europe/Berlin', 'Mi–Fr, 10–16 Uhr', '', true, now() - interval '14 days'),
  ('10000000-0000-4000-8000-000000000013', 'Finance Manager',
   'Finanzplanung, Fördermittel und saubere Zahlen für Wachstumsphasen.',
   'Europe/Berlin', 'Mo–Do, 9–16 Uhr', '', true, now() - interval '15 days'),
  ('10000000-0000-4000-8000-000000000014', 'Talent Lead',
   'Recruiting-Prozesse, Arbeitgebermarke und faire Auswahlverfahren.',
   'Europe/Berlin', 'Di–Fr, 10–17 Uhr', '', true, now() - interval '16 days'),
  ('10000000-0000-4000-8000-000000000015', 'Cloud Architect',
   'Kubernetes, Plattform-Teams und Kostenoptimierung in der Cloud.',
   'Europe/Berlin', 'Mo–Mi, 14–18 Uhr', '', true, now() - interval '17 days'),
  ('10000000-0000-4000-8000-000000000016', 'Mobile Engineer',
   'Flutter, App-Architektur und Performance auf Android und iOS.',
   'Europe/Berlin', 'Mo–Fr, 10–16 Uhr', '', true, now() - interval '18 days'),
  ('10000000-0000-4000-8000-000000000017', 'Data Analyst',
   'SQL, Machine Learning und visuelle Auswertungen für Produktteams.',
   'Europe/Berlin', 'Di–Do, 9–17 Uhr', '', true, now() - interval '20 days'),
  ('10000000-0000-4000-8000-000000000018', 'Product Managerin',
   'Roadmaps, Discovery und die Kunst, das Wichtigste zuerst zu machen.', 'Europe/Berlin',
   'Mo–Fr, 9–15 Uhr', '', false, now() - interval '21 days'),
  ('10000000-0000-4000-8000-000000000019', 'Design Lead',
   'Interface Design, Markenführung und Design-Teams im Aufbau.',
   'Europe/Berlin', 'Mo–Do, 11–17 Uhr', '', true, now() - interval '22 days'),
  ('10000000-0000-4000-8000-000000000020', 'Design Systems Engineer',
   'Figma-Bibliotheken, Tokens und barrierefreie Komponenten.',
   'Europe/Berlin', 'Di–Fr, 9–14 Uhr', '', true, now() - interval '23 days'),
  ('10000000-0000-4000-8000-000000000021', 'Fullstack Engineer',
   'React und Go, mit Liebe für saubere APIs und kleine Deployments.',
   'Europe/Berlin', 'Mo–Fr, 13–18 Uhr', '', true, now() - interval '24 days'),
  ('10000000-0000-4000-8000-000000000022', 'Brand Strategin',
   'Markenpositionierung, zielgruppennahe Sprache und Redaktionspläne.', 'Europe/Berlin',
   'Di–Do, 10–16 Uhr', '', false, now() - interval '25 days'),
  ('10000000-0000-4000-8000-000000000023', 'Fundraising Lead',
   'Investorenbeziehungen, Finanzierungsrunden und Fördermittel.',
   'Europe/Berlin', 'Mo–Mi, 10–15 Uhr', '', true, now() - interval '26 days'),
  ('10000000-0000-4000-8000-000000000024', 'Communications Lead',
   'Public Speaking, Pressearbeit und Krisenkommunikation.',
   'Europe/Berlin', 'Mo–Fr, 9–12 Uhr', '', true, now() - interval '27 days'),
  ('10000000-0000-4000-8000-000000000025', 'Platform Engineer',
   'Go-Services, Cloud-Infrastruktur und Developer Experience.',
   'Europe/Berlin', 'Di–Do, 11–17 Uhr', '', true, now() - interval '28 days'),
  ('10000000-0000-4000-8000-000000000026', 'Product Advisor',
   'Produktstrategie für B2B-SaaS und Begleitung beim ersten Produktteam.',
   'Europe/Berlin', 'Mo–Do, 9–13 Uhr', '', true, now() - interval '29 days'),
  ('10000000-0000-4000-8000-000000000027', 'ML Engineer',
   'Machine-Learning-Pipelines, Python und saubere Experimente.',
   'Europe/Berlin', 'Mo–Fr, 10–18 Uhr', '', true, now() - interval '30 days'),
  ('10000000-0000-4000-8000-000000000028', 'Accessibility Specialist',
   'Barrierefreiheit, UX Research und inklusive Design-Prozesse.',
   'Europe/Berlin', 'Di–Fr, 9–15 Uhr', '', true, now() - interval '31 days'),
  ('10000000-0000-4000-8000-000000000029', 'Flutter Developer',
   'Flutter-Architektur, App-Performance und Design-Integration.',
   'Europe/Berlin', 'Mo–Mi, 10–16 Uhr', '', true, now() - interval '32 days'),
  ('10000000-0000-4000-8000-000000000030', 'People Partner',
   'Recruiting, Mentoring und gesunde Teamkultur in Wachstumsphasen.',
   'Europe/Berlin', 'Mo–Fr, 9–14 Uhr', '', true, now() - interval '33 days');

-- ---------------------------------------------------------------------------
-- Skill catalog (canonical names plus German/English aliases)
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

-- ---------------------------------------------------------------------------
-- Skills per user
-- ---------------------------------------------------------------------------
INSERT INTO user_skills (user_id, skill_id, level, years) VALUES
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000006', 'expert', 4),
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000009', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000015', 'beginner', 1),
  ('10000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000018', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000007', 'expert', 8),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000008', 'expert', 6),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000017', 'expert', 4),
  ('10000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000022', 'expert', 8),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000001', 'expert', 8),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000002', 'expert', 7),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000003', 'expert', 5),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000004', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000005', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000000010', 'expert', 6),
  ('10000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000000011', 'expert', 5),
  ('10000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000000012', 'expert', 4),
  ('10000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000000013', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000005', '30000000-0000-4000-8000-000000000014', 'expert', 6),
  ('10000000-0000-4000-8000-000000000005', '30000000-0000-4000-8000-000000000024', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000000007', 'expert', 6),
  ('10000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000000021', 'expert', 5),
  ('10000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000000008', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000000017', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000000013', 'expert', 6),
  ('10000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000000015', 'expert', 5),
  ('10000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000000019', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000000018', 'expert', 4),
  ('10000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000000021', 'expert', 5),
  ('10000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000000023', 'expert', 6),
  ('10000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000000004', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000000002', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000009', '30000000-0000-4000-8000-000000000005', 'expert', 5),
  ('10000000-0000-4000-8000-000000000009', '30000000-0000-4000-8000-000000000013', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000009', '30000000-0000-4000-8000-000000000004', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000010', '30000000-0000-4000-8000-000000000010', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000010', '30000000-0000-4000-8000-000000000012', 'expert', 5),
  ('10000000-0000-4000-8000-000000000010', '30000000-0000-4000-8000-000000000020', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000000019', 'expert', 9),
  ('10000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000000018', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000000014', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000000024', 'expert', 6),
  ('10000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000000023', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000000020', 'expert', 7),
  ('10000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000000015', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000000019', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000014', '30000000-0000-4000-8000-000000000016', 'expert', 6),
  ('10000000-0000-4000-8000-000000000014', '30000000-0000-4000-8000-000000000014', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000014', '30000000-0000-4000-8000-000000000018', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000015', '30000000-0000-4000-8000-000000000008', 'expert', 8),
  ('10000000-0000-4000-8000-000000000015', '30000000-0000-4000-8000-000000000007', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000015', '30000000-0000-4000-8000-000000000022', 'expert', 7),
  ('10000000-0000-4000-8000-000000000016', '30000000-0000-4000-8000-000000000009', 'expert', 6),
  ('10000000-0000-4000-8000-000000000016', '30000000-0000-4000-8000-000000000023', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000017', '30000000-0000-4000-8000-000000000012', 'expert', 4),
  ('10000000-0000-4000-8000-000000000017', '30000000-0000-4000-8000-000000000010', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000017', '30000000-0000-4000-8000-000000000011', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000018', '30000000-0000-4000-8000-000000000013', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000018', '30000000-0000-4000-8000-000000000014', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000018', '30000000-0000-4000-8000-000000000005', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000019', '30000000-0000-4000-8000-000000000001', 'expert', 9),
  ('10000000-0000-4000-8000-000000000019', '30000000-0000-4000-8000-000000000024', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000020', '30000000-0000-4000-8000-000000000002', 'expert', 6),
  ('10000000-0000-4000-8000-000000000020', '30000000-0000-4000-8000-000000000003', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000020', '30000000-0000-4000-8000-000000000004', 'expert', 5),
  ('10000000-0000-4000-8000-000000000021', '30000000-0000-4000-8000-000000000021', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000021', '30000000-0000-4000-8000-000000000022', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000021', '30000000-0000-4000-8000-000000000008', 'beginner', 1),
  ('10000000-0000-4000-8000-000000000022', '30000000-0000-4000-8000-000000000024', 'expert', 7),
  ('10000000-0000-4000-8000-000000000022', '30000000-0000-4000-8000-000000000014', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000022', '30000000-0000-4000-8000-000000000005', 'intermediate', 2),
  ('10000000-0000-4000-8000-000000000023', '30000000-0000-4000-8000-000000000015', 'expert', 7),
  ('10000000-0000-4000-8000-000000000023', '30000000-0000-4000-8000-000000000020', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000023', '30000000-0000-4000-8000-000000000019', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000024', '30000000-0000-4000-8000-000000000018', 'expert', 6),
  ('10000000-0000-4000-8000-000000000024', '30000000-0000-4000-8000-000000000014', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000024', '30000000-0000-4000-8000-000000000016', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000025', '30000000-0000-4000-8000-000000000007', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000025', '30000000-0000-4000-8000-000000000010', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000025', '30000000-0000-4000-8000-000000000008', 'beginner', 2),
  ('10000000-0000-4000-8000-000000000026', '30000000-0000-4000-8000-000000000006', 'expert', 8),
  ('10000000-0000-4000-8000-000000000026', '30000000-0000-4000-8000-000000000013', 'intermediate', 5),
  ('10000000-0000-4000-8000-000000000026', '30000000-0000-4000-8000-000000000018', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000027', '30000000-0000-4000-8000-000000000011', 'expert', 6),
  ('10000000-0000-4000-8000-000000000027', '30000000-0000-4000-8000-000000000010', 'expert', 7),
  ('10000000-0000-4000-8000-000000000027', '30000000-0000-4000-8000-000000000012', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000028', '30000000-0000-4000-8000-000000000004', 'expert', 7),
  ('10000000-0000-4000-8000-000000000028', '30000000-0000-4000-8000-000000000005', 'intermediate', 4),
  ('10000000-0000-4000-8000-000000000028', '30000000-0000-4000-8000-000000000002', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000029', '30000000-0000-4000-8000-000000000009', 'expert', 6),
  ('10000000-0000-4000-8000-000000000029', '30000000-0000-4000-8000-000000000021', 'intermediate', 3),
  ('10000000-0000-4000-8000-000000000030', '30000000-0000-4000-8000-000000000016', 'expert', 5),
  ('10000000-0000-4000-8000-000000000030', '30000000-0000-4000-8000-000000000017', 'intermediate', 4);

-- ---------------------------------------------------------------------------
-- Interests
-- ---------------------------------------------------------------------------
INSERT INTO user_interests (user_id, label) VALUES
  ('10000000-0000-4000-8000-000000000001', 'Startups'),
  ('10000000-0000-4000-8000-000000000001', 'Produktstrategie'),
  ('10000000-0000-4000-8000-000000000001', 'Klima'),
  ('10000000-0000-4000-8000-000000000002', 'Engineering Culture'),
  ('10000000-0000-4000-8000-000000000002', 'Mentoring'),
  ('10000000-0000-4000-8000-000000000003', 'Design Systems'),
  ('10000000-0000-4000-8000-000000000003', 'Barrierefreiheit'),
  ('10000000-0000-4000-8000-000000000003', 'Produktdesign'),
  ('10000000-0000-4000-8000-000000000004', 'Datenvisualisierung'),
  ('10000000-0000-4000-8000-000000000004', 'Experimente'),
  ('10000000-0000-4000-8000-000000000005', 'Markenaufbau'),
  ('10000000-0000-4000-8000-000000000005', 'Community'),
  ('10000000-0000-4000-8000-000000000006', 'Open Source'),
  ('10000000-0000-4000-8000-000000000006', 'Cloud-Kosten'),
  ('10000000-0000-4000-8000-000000000007', 'Fundraising'),
  ('10000000-0000-4000-8000-000000000007', 'Produktteams'),
  ('10000000-0000-4000-8000-000000000008', 'Barrierefreiheit'),
  ('10000000-0000-4000-8000-000000000008', 'Prototyping'),
  ('10000000-0000-4000-8000-000000000009', 'Nutzerforschung'),
  ('10000000-0000-4000-8000-000000000009', 'Interviewmethoden'),
  ('10000000-0000-4000-8000-000000000010', 'Analytics'),
  ('10000000-0000-4000-8000-000000000010', 'Dashboards'),
  ('10000000-0000-4000-8000-000000000011', 'Datenschutz'),
  ('10000000-0000-4000-8000-000000000012', 'Markendesign'),
  ('10000000-0000-4000-8000-000000000013', 'Finance'),
  ('10000000-0000-4000-8000-000000000014', 'Recruiting'),
  ('10000000-0000-4000-8000-000000000015', 'Platform Engineering'),
  ('10000000-0000-4000-8000-000000000016', 'Mobile Apps'),
  ('10000000-0000-4000-8000-000000000017', 'Machine Learning'),
  ('10000000-0000-4000-8000-000000000018', 'Produktmanagement'),
  ('10000000-0000-4000-8000-000000000019', 'Design Leadership'),
  ('10000000-0000-4000-8000-000000000020', 'Design Tokens'),
  ('10000000-0000-4000-8000-000000000021', 'APIs'),
  ('10000000-0000-4000-8000-000000000022', 'Markenstrategie'),
  ('10000000-0000-4000-8000-000000000023', 'Investoren'),
  ('10000000-0000-4000-8000-000000000024', 'Kommunikation'),
  ('10000000-0000-4000-8000-000000000025', 'Developer Experience'),
  ('10000000-0000-4000-8000-000000000026', 'B2B-SaaS'),
  ('10000000-0000-4000-8000-000000000027', 'ML-Pipelines'),
  ('10000000-0000-4000-8000-000000000028', 'Inklusion'),
  ('10000000-0000-4000-8000-000000000029', 'Flutter'),
  ('10000000-0000-4000-8000-000000000030', 'Teamkultur');

-- ---------------------------------------------------------------------------
-- Memberships
-- ---------------------------------------------------------------------------
INSERT INTO memberships (community_id, user_id, role, status, joined_at)
SELECT '20000000-0000-4000-8000-000000000001', id,
       CASE WHEN id = '10000000-0000-4000-8000-000000000002' THEN 'admin' ELSE 'member' END,
       'active', now() - interval '180 days'
FROM users
WHERE id IN (
  '10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000002',
  '10000000-0000-4000-8000-000000000003','10000000-0000-4000-8000-000000000004',
  '10000000-0000-4000-8000-000000000005','10000000-0000-4000-8000-000000000006',
  '10000000-0000-4000-8000-000000000007','10000000-0000-4000-8000-000000000008',
  '10000000-0000-4000-8000-000000000009','10000000-0000-4000-8000-000000000010',
  '10000000-0000-4000-8000-000000000011','10000000-0000-4000-8000-000000000012',
  '10000000-0000-4000-8000-000000000013','10000000-0000-4000-8000-000000000014',
  '10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000016'
);

INSERT INTO memberships (community_id, user_id, role, status, joined_at)
SELECT '20000000-0000-4000-8000-000000000002', id,
       CASE WHEN id = '10000000-0000-4000-8000-000000000004' THEN 'admin' ELSE 'member' END,
       'active', now() - interval '170 days'
FROM users
WHERE id IN (
  '10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000002',
  '10000000-0000-4000-8000-000000000003','10000000-0000-4000-8000-000000000004',
  '10000000-0000-4000-8000-000000000005','10000000-0000-4000-8000-000000000006',
  '10000000-0000-4000-8000-000000000007','10000000-0000-4000-8000-000000000008',
  '10000000-0000-4000-8000-000000000009','10000000-0000-4000-8000-000000000010',
  '10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000017',
  '10000000-0000-4000-8000-000000000018','10000000-0000-4000-8000-000000000021',
  '10000000-0000-4000-8000-000000000025','10000000-0000-4000-8000-000000000027',
  '10000000-0000-4000-8000-000000000029'
);

INSERT INTO memberships (community_id, user_id, role, status, joined_at)
SELECT '20000000-0000-4000-8000-000000000003', id,
       CASE WHEN id = '10000000-0000-4000-8000-000000000003' THEN 'admin' ELSE 'member' END,
       'active', now() - interval '160 days'
FROM users
WHERE id IN (
  '10000000-0000-4000-8000-000000000002','10000000-0000-4000-8000-000000000003',
  '10000000-0000-4000-8000-000000000004','10000000-0000-4000-8000-000000000011',
  '10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000013',
  '10000000-0000-4000-8000-000000000014','10000000-0000-4000-8000-000000000019',
  '10000000-0000-4000-8000-000000000020','10000000-0000-4000-8000-000000000022',
  '10000000-0000-4000-8000-000000000023','10000000-0000-4000-8000-000000000024',
  '10000000-0000-4000-8000-000000000028','10000000-0000-4000-8000-000000000030'
);

-- ---------------------------------------------------------------------------
-- Consents (policy version must match CONSENT_POLICY_VERSION)
-- ---------------------------------------------------------------------------
INSERT INTO consents (id, user_id, type, policy_version, granted_at, source)
SELECT gen_random_uuid(), id, 'profile_processing', '2026-11-01',
       now() - interval '180 days', 'onboarding'
FROM users
WHERE id <> '10000000-0000-4000-8000-000000000012';

INSERT INTO consents (id, user_id, type, policy_version, granted_at, source)
SELECT gen_random_uuid(), id, 'network_processing', '2026-11-01',
       now() - interval '180 days', 'onboarding'
FROM users
WHERE id NOT IN ('10000000-0000-4000-8000-000000000011', '10000000-0000-4000-8000-000000000013');

INSERT INTO consents (id, user_id, type, policy_version, granted_at, revoked_at, source)
VALUES (gen_random_uuid(), '10000000-0000-4000-8000-000000000013',
        'network_processing', '2026-11-01', now() - interval '100 days',
        now() - interval '10 days', 'settings');

INSERT INTO consents (id, user_id, type, policy_version, granted_at, source)
SELECT gen_random_uuid(), id, 'email_notifications', '2026-11-01',
       now() - interval '180 days', 'onboarding'
FROM users
WHERE id IN (
  '10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000002',
  '10000000-0000-4000-8000-000000000003','10000000-0000-4000-8000-000000000004',
  '10000000-0000-4000-8000-000000000005','10000000-0000-4000-8000-000000000006',
  '10000000-0000-4000-8000-000000000007','10000000-0000-4000-8000-000000000008',
  '10000000-0000-4000-8000-000000000009','10000000-0000-4000-8000-000000000010',
  '10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000017',
  '10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000025'
);

INSERT INTO consents (id, user_id, type, policy_version, granted_at, source)
SELECT gen_random_uuid(), id, 'profile_discoverability', '2026-11-01',
       now() - interval '180 days', 'onboarding'
FROM users
WHERE id NOT IN (
  '10000000-0000-4000-8000-000000000011','10000000-0000-4000-8000-000000000012',
  '10000000-0000-4000-8000-000000000013','10000000-0000-4000-8000-000000000018',
  '10000000-0000-4000-8000-000000000022'
);

-- ---------------------------------------------------------------------------
-- Blocks
-- ---------------------------------------------------------------------------
INSERT INTO blocks (blocker_id, blocked_id, created_at) VALUES
  ('10000000-0000-4000-8000-000000000011', '10000000-0000-4000-8000-000000000012', now() - interval '40 days'),
  ('10000000-0000-4000-8000-000000000014', '10000000-0000-4000-8000-000000000013', now() - interval '35 days'),
  ('10000000-0000-4000-8000-000000000018', '10000000-0000-4000-8000-000000000019', now() - interval '30 days');

-- ---------------------------------------------------------------------------
-- Connections (undirected, user_low_id < user_high_id)
-- ---------------------------------------------------------------------------
INSERT INTO connections (id, user_low_id, user_high_id, status, requested_by, is_trusted, created_at, accepted_at) VALUES
  ('40000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000002', 'accepted', '10000000-0000-4000-8000-000000000001', true,  now() - interval '301 days', now() - interval '300 days'),
  ('40000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000003', 'accepted', '10000000-0000-4000-8000-000000000002', true,  now() - interval '301 days', now() - interval '300 days'),
  ('40000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000004', 'accepted', '10000000-0000-4000-8000-000000000001', true,  now() - interval '281 days', now() - interval '280 days'),
  ('40000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000004', 'accepted', '10000000-0000-4000-8000-000000000003', false, now() - interval '271 days', now() - interval '270 days'),
  ('40000000-0000-4000-8000-000000000005', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000005', 'accepted', '10000000-0000-4000-8000-000000000005', false, now() - interval '241 days', now() - interval '240 days'),
  ('40000000-0000-4000-8000-000000000006', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000005', 'accepted', '10000000-0000-4000-8000-000000000002', false, now() - interval '231 days', now() - interval '230 days'),
  ('40000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000005', 'accepted', '10000000-0000-4000-8000-000000000005', false, now() - interval '221 days', now() - interval '220 days'),
  ('40000000-0000-4000-8000-000000000008', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000006', 'accepted', '10000000-0000-4000-8000-000000000002', true,  now() - interval '251 days', now() - interval '250 days'),
  ('40000000-0000-4000-8000-000000000009', '10000000-0000-4000-8000-000000000005', '10000000-0000-4000-8000-000000000006', 'accepted', '10000000-0000-4000-8000-000000000006', true,  now() - interval '211 days', now() - interval '210 days'),
  ('40000000-0000-4000-8000-000000000010', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000008', 'accepted', '10000000-0000-4000-8000-000000000008', false, now() - interval '201 days', now() - interval '200 days'),
  ('40000000-0000-4000-8000-000000000011', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000008', 'accepted', '10000000-0000-4000-8000-000000000003', false, now() - interval '191 days', now() - interval '190 days'),
  ('40000000-0000-4000-8000-000000000012', '10000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000009', 'accepted', '10000000-0000-4000-8000-000000000009', false, now() - interval '181 days', now() - interval '180 days'),
  ('40000000-0000-4000-8000-000000000013', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000009', 'accepted', '10000000-0000-4000-8000-000000000003', false, now() - interval '171 days', now() - interval '170 days'),
  ('40000000-0000-4000-8000-000000000014', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000010', 'accepted', '10000000-0000-4000-8000-000000000010', false, now() - interval '161 days', now() - interval '160 days'),
  ('40000000-0000-4000-8000-000000000015', '10000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000010', 'accepted', '10000000-0000-4000-8000-000000000004', false, now() - interval '151 days', now() - interval '150 days'),
  ('40000000-0000-4000-8000-000000000016', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000007', 'accepted', '10000000-0000-4000-8000-000000000007', false, now() - interval '141 days', now() - interval '140 days'),
  ('40000000-0000-4000-8000-000000000017', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000007', 'accepted', '10000000-0000-4000-8000-000000000003', true,  now() - interval '131 days', now() - interval '130 days'),
  ('40000000-0000-4000-8000-000000000018', '10000000-0000-4000-8000-000000000006', '10000000-0000-4000-8000-000000000015', 'accepted', '10000000-0000-4000-8000-000000000006', false, now() - interval '121 days', now() - interval '120 days'),
  ('40000000-0000-4000-8000-000000000019', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000015', 'accepted', '10000000-0000-4000-8000-000000000002', false, now() - interval '111 days', now() - interval '110 days'),
  ('40000000-0000-4000-8000-000000000020', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000015', 'accepted', '10000000-0000-4000-8000-000000000015', false, now() - interval '101 days', now() - interval '100 days'),
  ('40000000-0000-4000-8000-000000000021', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000016', 'accepted', '10000000-0000-4000-8000-000000000002', false, now() - interval '91 days',  now() - interval '90 days'),
  ('40000000-0000-4000-8000-000000000022', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000016', 'accepted', '10000000-0000-4000-8000-000000000003', false, now() - interval '81 days',  now() - interval '80 days'),
  ('40000000-0000-4000-8000-000000000023', '10000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000006', 'accepted', '10000000-0000-4000-8000-000000000003', true,  now() - interval '261 days', now() - interval '260 days'),
  ('40000000-0000-4000-8000-000000000024', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000004', 'accepted', '10000000-0000-4000-8000-000000000002', true,  now() - interval '291 days', now() - interval '290 days'),
  ('40000000-0000-4000-8000-000000000025', '10000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000008', 'accepted', '10000000-0000-4000-8000-000000000007', false, now() - interval '71 days',  now() - interval '70 days'),
  ('40000000-0000-4000-8000-000000000026', '10000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000009', 'accepted', '10000000-0000-4000-8000-000000000009', false, now() - interval '61 days',  now() - interval '60 days'),
  ('40000000-0000-4000-8000-000000000027', '10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000015', 'pending',  '10000000-0000-4000-8000-000000000015', false, now() - interval '2 days',   NULL),
  ('40000000-0000-4000-8000-000000000028', '10000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000016', 'pending',  '10000000-0000-4000-8000-000000000004', false, now() - interval '1 day',    NULL),
  ('40000000-0000-4000-8000-000000000029', '10000000-0000-4000-8000-000000000006', '10000000-0000-4000-8000-000000000007', 'pending',  '10000000-0000-4000-8000-000000000006', false, now() - interval '3 days',   NULL),
  ('40000000-0000-4000-8000-000000000030', '10000000-0000-4000-8000-000000000010', '10000000-0000-4000-8000-000000000011', 'declined', '10000000-0000-4000-8000-000000000010', false, now() - interval '30 days',  NULL),
  ('40000000-0000-4000-8000-000000000031', '10000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000009', 'accepted', '10000000-0000-4000-8000-000000000002', false, now() - interval '121 days', now() - interval '120 days'),
  ('40000000-0000-4000-8000-000000000032', '10000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000008', 'accepted', '10000000-0000-4000-8000-000000000008', false, now() - interval '96 days',  now() - interval '95 days'),
  ('40000000-0000-4000-8000-000000000033', '10000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000016', 'accepted', '10000000-0000-4000-8000-000000000007', true,  now() - interval '126 days', now() - interval '125 days');

-- ---------------------------------------------------------------------------
-- Seeded requests, intros and one active chat
-- ---------------------------------------------------------------------------
INSERT INTO requests (id, requester_id, community_id, text, status, attempts, created_at, updated_at, expires_at, completed_at) VALUES
  ('50000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000005',
   '20000000-0000-4000-8000-000000000001',
   'Ich suche jemanden, der einen React-Workshop für unser Team leiten kann.',
   'WAITING_FOR_INTRO', 1, now() - interval '2 hours', now() - interval '2 hours',
   now() + interval '70 hours', NULL),
  ('50000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000004',
   '20000000-0000-4000-8000-000000000002',
   'Ich suche Austausch zu Data Visualization für unser neues Dashboard.',
   'CHAT_ACTIVE', 1, now() - interval '3 days', now() - interval '2 days', NULL, NULL),
  ('50000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000001',
   '20000000-0000-4000-8000-000000000001',
   'Ich suche jemanden für Flutter-Architektur und Performance-Fragen.',
   'INTRO_DECLINED', 1, now() - interval '5 days', now() - interval '4 days', NULL, NULL);

INSERT INTO match_candidates (id, request_id, target_id, mutual_contact_id, score, score_version, reasons, matched_skills, status, created_at) VALUES
  ('51000000-0000-4000-8000-000000000001', '50000000-0000-4000-8000-000000000001',
   '10000000-0000-4000-8000-000000000008', '10000000-0000-4000-8000-000000000002', 0.8421, 'v1',
   '["Ben hat React als Skill.", "Mia kennt beide Seiten und wurde als bester gemeinsamer Kontakt gewählt."]'::jsonb,
   ARRAY['React'], 'active', now() - interval '2 hours'),
  ('51000000-0000-4000-8000-000000000002', '50000000-0000-4000-8000-000000000002',
   '10000000-0000-4000-8000-000000000010', '10000000-0000-4000-8000-000000000002', 0.7914, 'v1',
   '["David hat Data Visualization als Skill.", "Mia kennt beide Seiten und wurde als bester gemeinsamer Kontakt gewählt."]'::jsonb,
   ARRAY['Data Visualization'], 'active', now() - interval '3 days'),
  ('51000000-0000-4000-8000-000000000003', '50000000-0000-4000-8000-000000000003',
   '10000000-0000-4000-8000-000000000016', '10000000-0000-4000-8000-000000000007', 0.7342, 'v1',
   '["Maya hat Flutter als Skill.", "Lena kennt beide Seiten und wurde als bester gemeinsamer Kontakt gewählt."]'::jsonb,
   ARRAY['Flutter'], 'active', now() - interval '5 days');

INSERT INTO intro_requests (id, request_id, candidate_id, mutual_contact_id, status, message, decline_reason, created_at, expires_at, decided_at) VALUES
  ('52000000-0000-4000-8000-000000000001', '50000000-0000-4000-8000-000000000001',
   '51000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000002',
   'PENDING', '', '', now() - interval '2 hours', now() + interval '70 hours', NULL),
  ('52000000-0000-4000-8000-000000000002', '50000000-0000-4000-8000-000000000002',
   '51000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002',
   'APPROVED', 'Ich stelle euch gern vor.', '', now() - interval '3 days', now() - interval '1 day',
   now() - interval '2 days'),
  ('52000000-0000-4000-8000-000000000003', '50000000-0000-4000-8000-000000000003',
   '51000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000007',
   'DECLINED', '', 'Ich kenne Maya gerade nicht gut genug.', now() - interval '5 days',
   now() - interval '3 days', now() - interval '4 days');

INSERT INTO chats (id, intro_request_id, status, created_at, closed_at, last_activity_at) VALUES
  ('54000000-0000-4000-8000-000000000001', '52000000-0000-4000-8000-000000000002',
   'active', now() - interval '2 days', NULL, now() - interval '1 hour');

INSERT INTO chat_members (chat_id, user_id, role, joined_at, left_at, last_read_at) VALUES
  ('54000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000004', 'requester', now() - interval '2 days', NULL, now() - interval '1 hour'),
  ('54000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000010', 'target',    now() - interval '2 days', NULL, now() - interval '2 hours'),
  ('54000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000002', 'contact',   now() - interval '2 days', NULL, now() - interval '3 hours');

INSERT INTO messages (id, chat_id, sender_id, type, body, created_at) VALUES
  ('55000000-0000-4000-8000-000000000001', '54000000-0000-4000-8000-000000000001', NULL,
   'system', 'Ihr wurdet über einen gemeinsamen Kontakt miteinander bekannt gemacht. Anliegen: Ich suche Austausch zu Data Visualization für unser neues Dashboard.',
   now() - interval '2 days'),
  ('55000000-0000-4000-8000-000000000002', '54000000-0000-4000-8000-000000000001',
   '10000000-0000-4000-8000-000000000004', 'text',
   'Hi David, danke für die Vermittlung! Ich freue mich auf den Austausch zu unserem Dashboard.',
   now() - interval '2 days' + interval '5 minutes'),
  ('55000000-0000-4000-8000-000000000003', '54000000-0000-4000-8000-000000000001',
   '10000000-0000-4000-8000-000000000010', 'text',
   'Gerne, Jo. Schick mir gern schon den aktuellen Entwurf, dann schaue ich vorab drauf.',
   now() - interval '1 day'),
  ('55000000-0000-4000-8000-000000000004', '54000000-0000-4000-8000-000000000001',
   '10000000-0000-4000-8000-000000000002', 'text',
   'Ich lasse euch dann mal machen. Meldet euch, wenn ich noch etwas beitragen kann!',
   now() - interval '1 hour');

-- ---------------------------------------------------------------------------
-- Notifications
-- ---------------------------------------------------------------------------
INSERT INTO notifications (id, user_id, type, entity_type, entity_id, payload, read_at, created_at) VALUES
  ('53000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000002',
   'intro_created', 'intro_request', '52000000-0000-4000-8000-000000000001',
   '{"intro_id":"52000000-0000-4000-8000-000000000001","request_id":"50000000-0000-4000-8000-000000000001"}'::jsonb,
   NULL, now() - interval '2 hours'),
  ('53000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000004',
   'chat_started', 'chat', '54000000-0000-4000-8000-000000000001',
   '{"chat_id":"54000000-0000-4000-8000-000000000001","intro_id":"52000000-0000-4000-8000-000000000002"}'::jsonb,
   now() - interval '2 days', now() - interval '2 days'),
  ('53000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000010',
   'chat_started', 'chat', '54000000-0000-4000-8000-000000000001',
   '{"chat_id":"54000000-0000-4000-8000-000000000001","intro_id":"52000000-0000-4000-8000-000000000002"}'::jsonb,
   now() - interval '2 days', now() - interval '2 days'),
  ('53000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000002',
   'chat_started', 'chat', '54000000-0000-4000-8000-000000000001',
   '{"chat_id":"54000000-0000-4000-8000-000000000001","intro_id":"52000000-0000-4000-8000-000000000002"}'::jsonb,
   now() - interval '2 days', now() - interval '2 days'),
  ('53000000-0000-4000-8000-000000000005', '10000000-0000-4000-8000-000000000001',
   'intro_declined', 'request', '50000000-0000-4000-8000-000000000003',
   '{"request_id":"50000000-0000-4000-8000-000000000003"}'::jsonb,
   NULL, now() - interval '4 days');

COMMIT;
