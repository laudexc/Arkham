ALTER TABLE game_sessions
    ADD COLUMN IF NOT EXISTS ancient_one_id TEXT;

ALTER TABLE game_sessions
    ADD COLUMN IF NOT EXISTS ancient_one_name TEXT;

ALTER TABLE game_sessions
    ADD COLUMN IF NOT EXISTS turn_number INTEGER;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'game_sessions'
          AND column_name = 'scenario_id'
    ) THEN
        UPDATE game_sessions
        SET
            ancient_one_id = COALESCE(ancient_one_id, scenario_id),
            ancient_one_name = COALESCE(ancient_one_name, scenario_title),
            turn_number = COALESCE(turn_number, round);
    END IF;
END $$;
