-- Scheduled sending: campaigns wait in 'scheduled' until the first claim;
-- messages whose consent was withdrawn before sending end as 'skipped'.
ALTER TABLE campaigns ADD COLUMN send_at TIMESTAMPTZ;
ALTER TABLE campaigns DROP CONSTRAINT campaigns_status_check;
ALTER TABLE campaigns ADD CONSTRAINT campaigns_status_check
    CHECK (status IN ('draft', 'approved', 'scheduled', 'sending', 'done'));
ALTER TABLE messages DROP CONSTRAINT messages_status_check;
ALTER TABLE messages ADD CONSTRAINT messages_status_check
    CHECK (status IN ('queued', 'sending', 'sent', 'retrying', 'failed', 'skipped'));
