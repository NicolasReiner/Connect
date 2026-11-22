ALTER TABLE communities
    DROP COLUMN IF EXISTS invite_rotated_by,
    DROP COLUMN IF EXISTS invite_rotated_at;

DROP INDEX IF EXISTS audit_events_community_created_idx;
ALTER TABLE audit_events
    DROP COLUMN IF EXISTS community_id;

DROP INDEX IF EXISTS reports_community_status_created_idx;
ALTER TABLE reports
    DROP CONSTRAINT IF EXISTS reports_community_required;
ALTER TABLE reports
    DROP COLUMN IF EXISTS resolution_note,
    DROP COLUMN IF EXISTS resolution,
    DROP COLUMN IF EXISTS resolved_by,
    DROP COLUMN IF EXISTS resolved_at,
    DROP COLUMN IF EXISTS community_id;
