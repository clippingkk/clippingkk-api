CREATE TABLE IF NOT EXISTS reactions (
    id SERIAL PRIMARY KEY,
    symbol VARCHAR(32) NOT NULL DEFAULT '',
    creator INT NOT NULL DEFAULT 0,
    -- 0: clipping
    -- 1: book
    -- 2: profile
    target SMALLINT NOT NULL DEFAULT 0,
    target_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP DEFAULT NULL
);