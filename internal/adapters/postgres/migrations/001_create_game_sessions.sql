CREATE TABLE IF NOT EXISTS game_sessions (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    ancient_one_id TEXT NOT NULL,
    ancient_one_name TEXT NOT NULL,
    current_phase TEXT NOT NULL,
    turn_number INTEGER NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_game_sessions_updated_at
    ON game_sessions (updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_game_sessions_status
    ON game_sessions (status);
