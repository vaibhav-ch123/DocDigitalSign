BEGIN;
ALTER TABLE documents ADD COLUMN finalization_retry_at timestamptz;
CREATE INDEX documents_pending_finalization_idx ON documents (id) WHERE status = 'signed';
COMMIT;
