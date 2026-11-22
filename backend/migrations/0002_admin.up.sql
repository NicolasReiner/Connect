-- Reports are scoped to exactly one community. The column is added nullable so
-- the migration can backfill existing rows; the NOT VALID check below enforces
-- the invariant for every new report without failing on legacy data.
ALTER TABLE reports
    ADD COLUMN community_id uuid REFERENCES communities(id) ON DELETE CASCADE,
    ADD COLUMN resolved_at timestamptz,
    ADD COLUMN resolved_by uuid REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN resolution text CHECK (resolution IN ('dismissed')),
    ADD COLUMN resolution_note text;

-- Request reports carry their community directly.
UPDATE reports r
SET community_id = req.community_id
FROM requests req
WHERE r.target_type = 'request'
  AND r.target_id = req.id
  AND r.community_id IS NULL;

-- Message reports derive the community through chat -> intro -> request.
UPDATE reports r
SET community_id = req.community_id
FROM messages msg
JOIN chats c ON c.id = msg.chat_id
JOIN intro_requests ir ON ir.id = c.intro_request_id
JOIN requests req ON req.id = ir.request_id
WHERE r.target_type = 'message'
  AND r.target_id = msg.id
  AND r.community_id IS NULL;

-- User reports can only be backfilled when reporter and target share exactly
-- one active community. Ambiguous legacy reports stay unscoped and are not
-- visible to community admins.
UPDATE reports r
SET community_id = shared.community_id
FROM (
    SELECT r2.id AS report_id, (array_agg(m1.community_id))[1] AS community_id
    FROM reports r2
    JOIN memberships m1
      ON m1.user_id = r2.reporter_id AND m1.status = 'active'
    JOIN communities c
      ON c.id = m1.community_id AND c.status = 'active'
    JOIN memberships m2
      ON m2.community_id = m1.community_id
     AND m2.user_id = r2.target_id
     AND m2.status = 'active'
    WHERE r2.target_type = 'user'
      AND r2.community_id IS NULL
    GROUP BY r2.id
    HAVING count(*) = 1
) shared
WHERE r.id = shared.report_id;

ALTER TABLE reports
    ADD CONSTRAINT reports_community_required CHECK (community_id IS NOT NULL) NOT VALID;

CREATE INDEX reports_community_status_created_idx
    ON reports (community_id, status, created_at DESC, id DESC);

ALTER TABLE audit_events
    ADD COLUMN community_id uuid REFERENCES communities(id) ON DELETE SET NULL;

CREATE INDEX audit_events_community_created_idx
    ON audit_events (community_id, created_at DESC)
    WHERE community_id IS NOT NULL;

-- The MVP keeps one invite code per community and rotates it. The raw code is
-- returned once and never stored; only its SHA-256 hash is persisted.
ALTER TABLE communities
    ADD COLUMN invite_rotated_at timestamptz,
    ADD COLUMN invite_rotated_by uuid REFERENCES users(id) ON DELETE SET NULL;
