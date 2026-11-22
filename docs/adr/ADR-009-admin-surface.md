# ADR-009: Admin surface and MVP scope

- **Status:** Accepted
- **Date:** 2026-11-22
- **Deciders:** Connect team
- **Supersedes:** the optional-admin note in `docs/plan-warm-intro.md:679`

## Context

The product plan contains three statements about community administration:

- `docs/plan-warm-intro.md:679` lists optional admin endpoints (invites,
  member suspension, report overview) as **not MVP**.
- `docs/plan-warm-intro.md:938` says the MVP needs an invite code and an
  admin surface **only for reports**.
- `docs/plan-warm-intro.md:105` is the permission matrix and grants the
  community admin exactly two capabilities: inviting members and reviewing
  reported content (audited).

The matrix is the narrowest and most concrete source. It is authoritative for
the MVP. The optional list at `:679` describes a larger back office that is
not part of this milestone.

## Decision

The MVP admin surface is a **server-rendered web application** under
`/admin/*`, served by the existing Go deployment against the same PostgreSQL
database. It has exactly three screens:

1. **Invite rotation** — show the community name and last rotation time;
   rotate the single invite code; show the raw code once in the POST response.
2. **Reports list** — paginated, cursor-based, scoped to one community.
3. **Report detail/resolve** — show the report and exactly the reported
   object; resolve with the single MVP outcome `dismissed` and an optional
   note.

There is no dashboard, no chart, no cross-community aggregate, and no
client-side application. The panel is intentionally plain HTML and CSS.

### Routes

```text
GET  /admin/login
POST /admin/login
POST /admin/logout
GET  /admin/
GET  /admin/communities/{id}/invite
POST /admin/communities/{id}/invite/rotate
GET  /admin/communities/{id}/reports
GET  /admin/reports/{id}
POST /admin/reports/{id}/resolve
```

### Out of scope

The following are explicitly deferred and require their own ADRs:

- member suspend, reinstate, remove, promote or demote;
- community settings (name, invite policy, archive);
- audit log UI (audit is DB-only in the MVP);
- moderation queue or `FLAGGED` status (no producer exists);
- platform-wide admin role;
- MFA or a second authentication system;
- chat-message report detail (see ADR-012);
- bulk actions, exports and notifications for admins.

## Consequences

- The admin surface stays small enough to audit and test.
- No separate admin SPA, API version or deployment is introduced.
- Admin actions are constrained by the same community boundaries as the
  member-facing product.
- A future member-management feature must define the downstream effects on
  matching, intro cancellation, chat access and rejoin before it can be
  added. It is not a simple `PATCH /members/{id}`.
