BEGIN;
ALTER TABLE signing_links DROP COLUMN last_challenge_at;
ALTER TABLE document_fields DROP CONSTRAINT document_fields_signature_storage_key_fkey;
DROP TABLE signature_images, invitation_deliveries;
COMMIT;
