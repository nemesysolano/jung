drop table if exists documents cascade;
CREATE TABLE documents (
    id BIGSERIAL NOT NULL PRIMARY KEY,
    file_path VARCHAR(256) NOT NULL,
    chunk TEXT NOT NULL,
    lemmatized_chunk TEXT NOT NULL,
    fts TSVECTOR GENERATED ALWAYS AS (to_tsvector('english', lemmatized_chunk)) STORED,
    embedding VECTOR(1024) NOT NULL
);
CREATE INDEX ON documents USING gin (fts);
CREATE INDEX ON documents USING hnsw (embedding vector_cosine_ops);