CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
    id uuid PRIMARY KEY,
    email citext NOT NULL UNIQUE,
    password_hash text NOT NULL,
    display_name text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),
    locale text NOT NULL DEFAULT 'de',
    email_verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE profiles (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    headline text NOT NULL DEFAULT '',
    bio text NOT NULL DEFAULT '',
    timezone text NOT NULL DEFAULT 'Europe/Berlin',
    availability text NOT NULL DEFAULT '',
    avatar_url text NOT NULL DEFAULT '',
    open_to_intros boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    user_agent text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_active_idx ON sessions (user_id, revoked_at);

CREATE TABLE auth_tokens (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('verify_email', 'password_reset')),
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX auth_tokens_user_type_idx ON auth_tokens (user_id, type, created_at DESC);

CREATE TABLE skills (
    id uuid PRIMARY KEY,
    canonical_name citext NOT NULL UNIQUE,
    aliases text[] NOT NULL DEFAULT '{}'
);
CREATE INDEX skills_aliases_gin ON skills USING gin (aliases);

CREATE TABLE user_skills (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    skill_id uuid NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    level text NOT NULL DEFAULT 'intermediate' CHECK (level IN ('beginner', 'intermediate', 'expert')),
    years integer NOT NULL DEFAULT 0 CHECK (years >= 0 AND years <= 60),
    PRIMARY KEY (user_id, skill_id)
);
CREATE INDEX user_skills_skill_idx ON user_skills (skill_id);

CREATE TABLE user_interests (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label text NOT NULL,
    PRIMARY KEY (user_id, label)
);

CREATE TABLE communities (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    slug citext NOT NULL UNIQUE,
    invite_code_hash text NOT NULL,
    invite_policy text NOT NULL DEFAULT 'code',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived'))
);
CREATE INDEX communities_invite_idx ON communities (invite_code_hash);

CREATE TABLE memberships (
    community_id uuid NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'left')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (community_id, user_id)
);
CREATE INDEX memberships_user_status_idx ON memberships (user_id, status);
CREATE INDEX memberships_community_status_idx ON memberships (community_id, status);

CREATE TABLE connections (
    id uuid PRIMARY KEY,
    user_low_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_high_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined')),
    requested_by uuid NOT NULL REFERENCES users(id),
    is_trusted boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    accepted_at timestamptz,
    CONSTRAINT connections_sorted CHECK (user_low_id < user_high_id),
    CONSTRAINT connections_participants CHECK (requested_by IN (user_low_id, user_high_id)),
    UNIQUE (user_low_id, user_high_id)
);
CREATE INDEX connections_low_idx ON connections (user_low_id, status);
CREATE INDEX connections_high_idx ON connections (user_high_id, status);

CREATE TABLE blocks (
    blocker_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    blocked_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (blocker_id, blocked_id),
    CHECK (blocker_id <> blocked_id)
);

CREATE TABLE consents (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('profile_processing', 'network_processing', 'email_notifications', 'profile_discoverability')),
    policy_version text NOT NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    source text NOT NULL DEFAULT 'settings'
);
CREATE INDEX consents_user_type_idx ON consents (user_id, type, granted_at DESC);

CREATE TABLE requests (
    id uuid PRIMARY KEY,
    requester_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    community_id uuid NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    text text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 280),
    status text NOT NULL DEFAULT 'SUBMITTED',
    attempts integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    completed_at timestamptz
);
CREATE INDEX requests_requester_idx ON requests (requester_id, created_at DESC);
CREATE INDEX requests_open_idx ON requests (requester_id, status);

CREATE TABLE match_candidates (
    id uuid PRIMARY KEY,
    request_id uuid NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    target_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mutual_contact_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    score double precision NOT NULL,
    score_version text NOT NULL,
    reasons jsonb NOT NULL DEFAULT '[]',
    matched_skills text[] NOT NULL DEFAULT '{}',
    status text NOT NULL DEFAULT 'active',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT candidates_distinct CHECK (target_id <> mutual_contact_id),
    UNIQUE (request_id, target_id)
);
CREATE INDEX candidates_request_score_idx ON match_candidates (request_id, score DESC);

CREATE TABLE intro_requests (
    id uuid PRIMARY KEY,
    request_id uuid NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    candidate_id uuid NOT NULL REFERENCES match_candidates(id) ON DELETE CASCADE,
    mutual_contact_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'PENDING',
    message text NOT NULL DEFAULT '',
    decline_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    decided_at timestamptz,
    UNIQUE (candidate_id)
);
CREATE INDEX intro_inbox_idx ON intro_requests (mutual_contact_id, status, created_at DESC);
CREATE INDEX intro_expiry_idx ON intro_requests (status, expires_at);

CREATE TABLE chats (
    id uuid PRIMARY KEY,
    intro_request_id uuid NOT NULL UNIQUE REFERENCES intro_requests(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    closed_at timestamptz,
    last_activity_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE chat_members (
    chat_id uuid NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('requester', 'target', 'contact')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    left_at timestamptz,
    last_read_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chat_id, user_id)
);
CREATE INDEX chat_members_user_idx ON chat_members (user_id, left_at);

CREATE TABLE messages (
    id uuid PRIMARY KEY,
    chat_id uuid NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    sender_id uuid REFERENCES users(id) ON DELETE SET NULL,
    type text NOT NULL DEFAULT 'text' CHECK (type IN ('text', 'system')),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX messages_chat_idx ON messages (chat_id, created_at, id);
CREATE INDEX messages_sender_idx ON messages (sender_id);

CREATE TABLE notifications (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type text NOT NULL,
    entity_type text NOT NULL DEFAULT '',
    entity_id uuid,
    payload jsonb NOT NULL DEFAULT '{}',
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, read_at, created_at DESC);

CREATE TABLE reports (
    id uuid PRIMARY KEY,
    reporter_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_type text NOT NULL,
    target_id uuid NOT NULL,
    reason text NOT NULL,
    status text NOT NULL DEFAULT 'open',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reports_status_idx ON reports (status, created_at);

CREATE TABLE outbox_events (
    id uuid PRIMARY KEY,
    topic text NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}',
    available_at timestamptz NOT NULL DEFAULT now(),
    attempts integer NOT NULL DEFAULT 0,
    processed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbox_pending_idx ON outbox_events (processed_at, available_at);

CREATE TABLE audit_events (
    id uuid PRIMARY KEY,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_events_entity_idx ON audit_events (entity_type, entity_id, created_at DESC);

CREATE VIEW connection_edges AS
SELECT user_low_id AS user_id, user_high_id AS peer_id, is_trusted, accepted_at
FROM connections WHERE status = 'accepted'
UNION ALL
SELECT user_high_id AS user_id, user_low_id AS peer_id, is_trusted, accepted_at
FROM connections WHERE status = 'accepted';
