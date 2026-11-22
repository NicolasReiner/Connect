# ADR-012: Report scoping and resolution

- **Status:** Accepted
- **Date:** 2026-11-22

## Context

Reports were global rows with a free `target_type`/`target_id` pair. A
community admin must only see reports for their own community, and report
creation must not let a user attach a report to a community they do not
share with the target. The MVP also needs a resolution state that is safe
under retries and concurrent requests.

## Decision

### Schema

Add to `reports`:

- `community_id uuid REFERENCES communities(id) ON DELETE CASCADE`;
- `resolved_at timestamptz`;
- `resolved_by uuid REFERENCES users(id) ON DELETE SET NULL`;
- `resolution text CHECK (resolution IN ('dismissed'))`;
- `resolution_note text`.

Add the index:

```sql
CREATE INDEX reports_community_status_created_idx
    ON reports (community_id, status, created_at DESC, id DESC);
```

Add `community_id` to `audit_events` with a partial index on non-null values.
Add `invite_rotated_at` and `invite_rotated_by` to `communities`.

The migration backfills request and message reports through their owning
request, and user reports only when reporter and target share exactly one
active community. Ambiguous legacy user reports stay unscoped and are not
visible to community admins. A `CHECK (community_id IS NOT NULL) NOT VALID`
constraint enforces the invariant for all new rows without failing on legacy
data. If the deployment has no pre-pilot reports, the check can be validated
and the column made `NOT NULL` in a later migration.

### Report creation

`network.Service.Report` derives and validates the community:

- **request:** read `requests.community_id`; the reporter must be an active
  member of that community. A caller-supplied `community_id` must match.
- **user:** the caller supplies `community_id`. Both reporter and target must
  be active members of that community. If the reporter shares more than one
  community with the target, the caller must choose one; there is no silent
  default.
- **message:** derive through message → chat → intro request → request →
  community. This is implemented for validation, but the admin detail view
  for messages is deferred.

Invalid or missing targets return `VALIDATION_ERROR` or `NOT_FOUND`; a
message report from a non-member returns `FORBIDDEN`.

The Flutter network screen sends the selected community ID with a user
report. If the selected community is not shared with the target, the API
rejects the report instead of guessing.

### Resolution

The only MVP outcome is `dismissed`. `suspend_member` and
`escalate_to_platform` are not added to the enum until their downstream
effects (chat access, discovery, cancellation, rejoin, platform role) exist.

Resolution is a single conditional update:

```sql
UPDATE reports
SET status = 'dismissed', resolution = 'dismissed',
    resolution_note = $2, resolved_at = $3, resolved_by = $4
WHERE id = $1 AND status = 'open'
RETURNING ...;
```

- First resolution: one row updated, one `admin.report_resolved` audit row,
  response 200 with the current state.
- Repeated dismissal: zero rows updated; the current dismissed state is
  returned with 200 and no second resolution audit row.
- Concurrent resolution: the `WHERE status = 'open'` predicate makes exactly
  one request win; the loser observes the current state or gets `CONFLICT`
  if the state is neither open nor dismissed.
- A different outcome is not accepted in the MVP; a conflicting state
  returns 409.

### Report detail scoping

The reported object is loaded only inside the report's community:

- request targets require `requests.community_id = reports.community_id`;
- user targets require an active membership in that community;
- message targets are marked unsupported and their content is not loaded.

## Consequences

- Reports are community-scoped at the storage layer, not only in the UI.
- A report cannot be used to read another community's request or member.
- Retries and double-clicks cannot create duplicate resolution audits.
- Adding member suspension or platform escalation later requires a new ADR
  that defines the downstream effects first.
