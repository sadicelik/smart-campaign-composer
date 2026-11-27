-- A/B variants: content stays the control A; content_b (with the element it varies)
-- is the test variant. Each message records its variant and a simulated click.
ALTER TABLE campaigns ADD COLUMN content_b JSONB;
ALTER TABLE messages ADD COLUMN variant TEXT NOT NULL DEFAULT 'a' CHECK (variant IN ('a', 'b'));
ALTER TABLE messages ADD COLUMN clicked_at TIMESTAMPTZ;
CREATE INDEX messages_provider_id ON messages (provider_message_id);
