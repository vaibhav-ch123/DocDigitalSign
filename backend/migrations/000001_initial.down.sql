BEGIN;

DROP TABLE document_events;
DROP TABLE signing_email_codes;
DROP TABLE signing_sessions;
DROP TABLE signing_links;
DROP TABLE document_fields;
DROP TABLE recipients;
DROP TABLE document_files;
DROP TABLE documents;
DROP TABLE email_verification_tokens;
DROP DOMAIN sha256_digest;
DROP TABLE users;

COMMIT;
