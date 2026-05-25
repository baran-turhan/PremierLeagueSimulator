CREATE TABLE IF NOT EXISTS teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    strength INT NOT NULL CHECK (strength > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS seasons (
    id SERIAL PRIMARY KEY,
    current_week INT NOT NULL DEFAULT 0 CHECK (current_week >= 0),
    total_weeks INT NOT NULL DEFAULT 6 CHECK (total_weeks > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS matches (
    id SERIAL PRIMARY KEY,
    season_id INT NOT NULL REFERENCES seasons(id) ON DELETE CASCADE,
    week INT NOT NULL CHECK (week > 0),
    home_team_id INT NOT NULL REFERENCES teams(id),
    away_team_id INT NOT NULL REFERENCES teams(id),
    home_goals INT NULL CHECK (home_goals >= 0),
    away_goals INT NULL CHECK (away_goals >= 0),
    is_played BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT matches_distinct_teams CHECK (home_team_id <> away_team_id),
    CONSTRAINT matches_score_consistency CHECK (
        (is_played = FALSE AND home_goals IS NULL AND away_goals IS NULL)
        OR
        (is_played = TRUE AND home_goals IS NOT NULL AND away_goals IS NOT NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_matches_unique_fixture
    ON matches (season_id, week, home_team_id, away_team_id);

CREATE INDEX IF NOT EXISTS idx_matches_season_week
    ON matches (season_id, week);

CREATE INDEX IF NOT EXISTS idx_matches_season_played
    ON matches (season_id, is_played, week);

CREATE TABLE IF NOT EXISTS standings (
    id SERIAL PRIMARY KEY,
    season_id INT NOT NULL REFERENCES seasons(id) ON DELETE CASCADE,
    team_id INT NOT NULL REFERENCES teams(id),
    played INT NOT NULL DEFAULT 0 CHECK (played >= 0),
    won INT NOT NULL DEFAULT 0 CHECK (won >= 0),
    drawn INT NOT NULL DEFAULT 0 CHECK (drawn >= 0),
    lost INT NOT NULL DEFAULT 0 CHECK (lost >= 0),
    goals_for INT NOT NULL DEFAULT 0 CHECK (goals_for >= 0),
    goals_against INT NOT NULL DEFAULT 0 CHECK (goals_against >= 0),
    goal_difference INT GENERATED ALWAYS AS (goals_for - goals_against) STORED,
    points INT NOT NULL DEFAULT 0 CHECK (points >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (season_id, team_id)
);

CREATE INDEX IF NOT EXISTS idx_standings_season_order
    ON standings (season_id, points DESC, goal_difference DESC, goals_for DESC);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_set_updated_at_seasons ON seasons;
CREATE TRIGGER trg_set_updated_at_seasons
BEFORE UPDATE ON seasons
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_set_updated_at_matches ON matches;
CREATE TRIGGER trg_set_updated_at_matches
BEFORE UPDATE ON matches
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_set_updated_at_standings ON standings;
CREATE TRIGGER trg_set_updated_at_standings
BEFORE UPDATE ON standings
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
