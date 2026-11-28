BEGIN;
DROP INDEX documents_pending_finalization_idx;
ALTER TABLE documents DROP COLUMN finalization_retry_at;
COMMIT;
