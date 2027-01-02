-- +goose up
CREATE TABLE IF NOT EXISTS leetcode_cards (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    number INT NOT NULL,
    complete BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT NOT NULL,
    problems TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS osumap_cards (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    map_id INT NOT NULL,
    full_combo BOOLEAN NOT NULL DEFAULT FALSE,
    miss INT NOT NULL DEFAULT 0,
    description TEXT NOT NULL,
    problems TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose down
DROP TABLE IF EXISTS leetcode_cards;
DROP TABLE IF EXISTS osumap_cards;
