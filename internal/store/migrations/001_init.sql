CREATE TABLE users (
    id           BIGSERIAL PRIMARY KEY,
    first_name   TEXT NOT NULL,
    last_name    TEXT NOT NULL,
    email        TEXT NOT NULL UNIQUE,
    phone        TEXT NOT NULL UNIQUE,
    city         TEXT NOT NULL,
    age          INT  NOT NULL CHECK (age BETWEEN 13 AND 120),
    language     TEXT NOT NULL CHECK (language IN ('tr', 'en')),
    sms_opt_in   BOOLEAN NOT NULL,
    email_opt_in BOOLEAN NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE events (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    type       TEXT NOT NULL CHECK (type IN ('cart_add', 'purchase', 'product_view')),
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX events_type_user_time ON events (type, user_id, created_at);

CREATE TABLE campaigns (
    id          BIGSERIAL PRIMARY KEY,
    brief       TEXT NOT NULL,
    rule        JSONB NOT NULL,
    content     JSONB,
    status      TEXT NOT NULL DEFAULT 'draft'
                CHECK (status IN ('draft', 'approved', 'sending', 'done')),
    version     INT NOT NULL DEFAULT 1,
    approved_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE messages (
    id                  BIGSERIAL PRIMARY KEY,
    campaign_id         BIGINT NOT NULL REFERENCES campaigns(id),
    user_id             BIGINT NOT NULL REFERENCES users(id),
    channel             TEXT NOT NULL CHECK (channel IN ('sms', 'email')),
    language            TEXT NOT NULL,
    recipient           TEXT NOT NULL,
    subject             TEXT,
    body                TEXT NOT NULL,
    status              TEXT NOT NULL DEFAULT 'queued'
                        CHECK (status IN ('queued', 'sending', 'sent', 'retrying', 'failed')),
    attempts            INT NOT NULL DEFAULT 0,
    throttle_attempts   INT NOT NULL DEFAULT 0,
    next_attempt_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    lease_until         TIMESTAMPTZ,
    lease_token         UUID,
    last_error          TEXT,
    provider_message_id TEXT,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Dedup guarantee: one message per user per channel per campaign.
    UNIQUE (campaign_id, user_id, channel)
);
CREATE INDEX messages_claim ON messages (channel, status, next_attempt_at);
