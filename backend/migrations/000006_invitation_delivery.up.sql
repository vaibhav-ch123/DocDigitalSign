BEGIN;
CREATE TABLE invitation_deliveries (
    recipient_id bigint PRIMARY KEY REFERENCES recipients,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued','failed','delivered')),
    attempts integer NOT NULL DEFAULT 0,
    retry_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE signature_images (
    storage_key text PRIMARY KEY,
    png bytea NOT NULL
);
ALTER TABLE document_fields ADD FOREIGN KEY (signature_storage_key) REFERENCES signature_images;
ALTER TABLE signing_links ADD COLUMN last_challenge_at timestamptz;
COMMIT;
