BEGIN;
ALTER TABLE email_verification_tokens ADD COLUMN created_at timestamptz;
UPDATE email_verification_tokens SET created_at = expires_at - interval '24 hours';
ALTER TABLE email_verification_tokens ALTER COLUMN created_at SET DEFAULT now(),
    ALTER COLUMN created_at SET NOT NULL;
CREATE INDEX email_verification_tokens_user_created_idx ON email_verification_tokens (user_id, created_at);
COMMIT;
