-- +goose Up
CREATE TABLE users (
    id                bigserial PRIMARY KEY,
    email             text NOT NULL UNIQUE,
    password_hash     text NOT NULL,
    email_verified_at timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id           bigserial PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash   bytea NOT NULL UNIQUE,
    expires_at   timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    ip_hash      bytea
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE email_tokens (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('verify', 'reset')),
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE links (
    id          bigserial PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    slug        text NOT NULL UNIQUE,
    destination text NOT NULL,
    title       text,
    click_count bigint NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    disabled_at timestamptz
);
CREATE INDEX links_user_created_idx ON links (user_id, created_at DESC, id DESC);

CREATE TABLE clicks (
    id            bigserial PRIMARY KEY,
    link_id       bigint NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    clicked_at    timestamptz NOT NULL,
    referrer_host text,
    country       text,
    device_class  text,
    is_bot        boolean NOT NULL DEFAULT false
);
CREATE INDEX clicks_link_clicked_idx ON clicks (link_id, clicked_at);

CREATE TABLE blocked_domains (
    id         bigserial PRIMARY KEY,
    domain     text NOT NULL UNIQUE,
    reason     text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE link_reports (
    id             bigserial PRIMARY KEY,
    link_id        bigint NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    reporter_email text,
    reason         text NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    resolved_at    timestamptz
);
CREATE INDEX link_reports_open_idx ON link_reports (created_at DESC) WHERE resolved_at IS NULL;

-- +goose Down
DROP TABLE link_reports;
DROP TABLE blocked_domains;
DROP TABLE clicks;
DROP TABLE links;
DROP TABLE email_tokens;
DROP TABLE sessions;
DROP TABLE users;
