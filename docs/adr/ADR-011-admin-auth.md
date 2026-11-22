# ADR-011: Admin authentication, authorization and audit

- **Status:** Accepted
- **Date:** 2026-11-22

## Context

The admin panel needs authentication without creating a second identity
system. The existing API uses e-mail/password credentials and opaque refresh
sessions stored in `sessions`; access tokens are JWTs for the mobile client.
A separate admin JWT, a second password store or an MFA flow would duplicate
security-critical code and increase the attack surface.

The plan requires the community admin role to be revocable immediately and
limits the role to invite and report actions (`docs/plan-warm-intro.md:105`).

## Decision

### Login and session

- The admin logs in at `GET/POST /admin/login` with the **existing Connect
  e-mail and password**.
- The handler calls `auth.Service.VerifyCredentials`, checks the admin role,
  and only then creates a session with `auth.Service.CreateSession` using
  `ADMIN_SESSION_TTL` (default 8 hours).
- The existing `sessions` table is reused. No admin-specific session table,
  JWT or scope claim is introduced.
- `POST /admin/logout` revokes the session and clears the cookie.

### Per-request authorization

Every request resolves the cookie to a session, then checks the database:

1. The user must have at least one active `admin` membership in an active
   community; otherwise the response is **403**.
2. For a community-scoped resource, the user must be an active `admin` of
   that community; otherwise the response is **404**, not 403, so the panel
   does not disclose the existence of another community's resources.

The role is not embedded in a token. Revoking the membership takes effect on
the next request.

### Cookie

The production cookie is:

```text
__Host-admin_session
HttpOnly
Secure
SameSite=Lax
Path=/
```

**Correction to the earlier draft:** a `__Host-` cookie cannot use
`Path=/admin`; the prefix requires `Path=/` and `Secure`. The cookie is
therefore scoped to the whole host, but the session is only accepted by the
admin routes. For local HTTP development, set a non-prefixed name and a
narrower path:

```bash
ADMIN_COOKIE_NAME=admin_session
ADMIN_COOKIE_PATH=/admin
ADMIN_COOKIE_SECURE=false
```

`config.Load` rejects a `__Host-` name combined with `Secure=false` or a path
other than `/`.

### CSRF

- Every state-changing form contains a synchronizer token.
- The token is `HMAC-SHA256(JWT_SECRET, "admin-csrf:" + rawSessionToken)`,
  compared in constant time.
- The login form uses a separate random `admin_login_csrf` cookie with
  `Path=/admin`, `HttpOnly`, `SameSite=Lax` and a ten-minute lifetime.
- The handler also rejects state-changing requests whose `Origin` or
  `Referer` is a different host. Double-submit alone is not accepted.

### CORS

- CORS is applied **only** to `/api/v1/*`.
- `/admin/*` is same-origin and server-rendered. It does not inherit the
  API's `Access-Control-Allow-Origin: *`.
- No bearer token is stored in JavaScript; the admin session lives in an
  `HttpOnly` cookie.

### Audit

Every admin read and write writes exactly one admin-attributed audit row:

| Action | Trigger |
|---|---|
| `admin.invite_viewed` | GET invite page |
| `admin.invite_rotated` | POST invite rotation |
| `admin.reports_listed` | GET reports list |
| `admin.report_viewed` | GET report detail |
| `admin.report_resolved` | first successful resolution |

Rows carry `actor_id`, `community_id`, `entity_type`, `entity_id` and
non-content metadata. Repeated idempotent resolutions do not create a second
`admin.report_resolved` row. Audit writes that are cascades of a service
action (for example, a future membership change) are separate rows and are
not admin-attributed.

### MFA

MFA is not part of the MVP. If it becomes necessary, it changes the login
flow for all users and requires its own ADR; it is not an admin-only switch.

## Consequences

- Admin security reuses the tested credential and session code.
- A stolen admin cookie is short-lived and revocable.
- A user who loses the admin role is locked out immediately.
- Cross-community probing returns 404 and does not reveal resource existence.
- The admin panel has no wildcard CORS surface and no token in JavaScript.
