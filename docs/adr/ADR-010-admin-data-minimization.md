# ADR-010: Admin data minimization

- **Status:** Accepted
- **Date:** 2026-11-22

## Context

A community admin needs enough context to decide a report, but must not gain a
general-purpose view of member profiles, contact graphs or chats. The product
plan forbids the admin from seeing target identities before an intro is
approved (`docs/plan-warm-intro.md:105`) and requires data minimization for
reports.

## Decision

The admin views expose only the following fields.

| Screen | Fields |
|---|---|
| Invite rotation | community name, `invite_rotated_at`, raw invite code (once, in the POST response only) |
| Reports list | report ID, target type, target ID, reason (truncated), status, created time, community ID |
| Report detail | report ID, reporter **user ID only**, target type, target ID, reason, created time, resolution metadata, and only the reported object |
| Resolve | outcome `dismissed`, optional `resolution_note` |

The reported object is limited to:

- **request:** request ID, text, status, created time — and only when the
  request belongs to the report's community;
- **user:** user ID, display name, status — and only when the user is an
  active member of the report's community;
- **message:** not loaded in the MVP. The report is shown with an
  “unsupported” notice instead of exposing chat content.

### Never returned

The admin surface never returns or renders:

- e-mail addresses;
- timezones;
- skills or `user_interests`;
- connections or contact-graph data;
- chat messages or chat membership;
- profile headlines, bios, avatars or availability;
- member lists of any kind;
- invite-code hashes or previous invite codes.

The reporter is rendered as a UUID, not as a display name. The reported user
is the only person whose display name may appear, because the report is about
that user.

### Free-text quarantine

The report reason and resolution note are user-controlled free text:

- the reason is truncated in the list view and shown in full only on the
  detail page;
- neither the reason nor the note is written to `audit_events` metadata;
- neither is included in structured logs;
- there is no audit UI in the MVP that could re-expose them.

Audit metadata is limited to non-content fields such as `target_type`,
`status` and `outcome`.

## Consequences

- The admin cannot browse members or reconstruct the social graph.
- A request or user report whose target no longer belongs to the community
  is shown as unavailable rather than fetched from another community.
- Any future need for more context requires a new ADR and a new data-flow
  review.
