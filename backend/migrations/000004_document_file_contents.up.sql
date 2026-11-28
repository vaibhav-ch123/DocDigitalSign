-- Keep original bytes in the same transaction and private volume as their metadata.
CREATE TABLE document_file_contents (
    file_id bigint PRIMARY KEY REFERENCES document_files(id) ON DELETE CASCADE,
    contents bytea NOT NULL
);
