BEGIN;

CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    email text NOT NULL CHECK (email = btrim(email) AND email <> ''),
    password_hash text NOT NULL,
    email_verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_idx ON users (lower(email));

-- Token hashes and PDF hashes store the 32 raw bytes of a SHA-256 digest.
CREATE DOMAIN sha256_digest AS bytea CHECK (octet_length(VALUE) = 32);

CREATE TABLE email_verification_tokens (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    token_hash sha256_digest NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz
);

CREATE TABLE documents (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id bigint NOT NULL REFERENCES users,
    title text NOT NULL CHECK (btrim(title) <> ''),
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft','sent','viewed','signed','completed','declined','voided','expired')),
    email_subject text,
    email_message text,
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz,
    completed_at timestamptz,
    CHECK ((status = 'completed') = (completed_at IS NOT NULL))
);
CREATE INDEX documents_owner_created_idx ON documents (owner_id, created_at DESC);
CREATE INDEX documents_owner_status_idx ON documents (owner_id, status);

CREATE TABLE document_files (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id bigint NOT NULL REFERENCES documents,
    kind text NOT NULL CHECK (kind IN ('original','completed')),
    storage_key text NOT NULL UNIQUE,
    original_filename text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    page_count integer NOT NULL CHECK (page_count > 0),
    sha256 sha256_digest NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (document_id, kind)
);

CREATE TABLE recipients (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id bigint NOT NULL REFERENCES documents,
    name text NOT NULL,
    email text NOT NULL CHECK (email = btrim(email) AND email <> ''),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending','sent','viewed','signed','declined')),
    first_viewed_at timestamptz,
    signed_at timestamptz,
    declined_at timestamptz,
    CHECK ((status = 'signed') = (signed_at IS NOT NULL)),
    CHECK ((status = 'declined') = (declined_at IS NOT NULL)),
    UNIQUE (document_id, id)
);

-- Page numbers start at 1. Coordinates are fractions of the displayed page,
-- measured from its top-left corner after applying page rotation.
CREATE TABLE document_fields (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id bigint NOT NULL,
    recipient_id bigint NOT NULL,
    field_type text NOT NULL
        CHECK (field_type IN ('signature','initials','name','date','email','text','checkbox')),
    page_number integer NOT NULL CHECK (page_number >= 1),
    x numeric NOT NULL CHECK (x BETWEEN 0 AND 1),
    y numeric NOT NULL CHECK (y BETWEEN 0 AND 1),
    width numeric NOT NULL CHECK (width > 0 AND x + width <= 1),
    height numeric NOT NULL CHECK (height > 0 AND y + height <= 1),
    required boolean NOT NULL DEFAULT true,
    text_value text,
    checked_value boolean,
    signature_method text CHECK (signature_method IN ('typed','drawn','uploaded')),
    signature_storage_key text,
    submitted_at timestamptz,
    FOREIGN KEY (document_id, recipient_id) REFERENCES recipients (document_id, id),
    CHECK (checked_value IS NULL OR field_type = 'checkbox'),
    CHECK (text_value IS NULL OR field_type <> 'checkbox'),
    CHECK (signature_method IS NULL OR field_type IN ('signature','initials')),
    CHECK (signature_storage_key IS NULL OR
        (signature_method IS NOT NULL AND signature_method IN ('drawn','uploaded')))
);
CREATE INDEX document_fields_assignment_idx ON document_fields (document_id, recipient_id);

CREATE TABLE signing_links (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipient_id bigint NOT NULL REFERENCES recipients,
    token_hash sha256_digest NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at)
);
CREATE INDEX signing_links_recipient_idx ON signing_links (recipient_id);

CREATE TABLE signing_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    signing_link_id bigint NOT NULL REFERENCES signing_links,
    session_token_hash sha256_digest NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    email_verified_at timestamptz
);

CREATE TABLE signing_email_codes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id bigint NOT NULL REFERENCES signing_sessions,
    code_digest sha256_digest NOT NULL,
    expires_at timestamptz NOT NULL,
    attempt_count integer NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    used_at timestamptz
);
CREATE INDEX signing_email_codes_session_idx ON signing_email_codes (session_id);

CREATE TABLE document_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id bigint NOT NULL REFERENCES documents,
    recipient_id bigint,
    actor_user_id bigint REFERENCES users,
    event_type text NOT NULL CHECK (btrim(event_type) <> ''),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (document_id, recipient_id) REFERENCES recipients (document_id, id)
);
CREATE INDEX document_events_history_idx ON document_events (document_id, occurred_at, id);

COMMIT;
