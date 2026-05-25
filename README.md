# Premier League Simulator (Go + PostgreSQL)

A production-style Go backend that simulates a 4-team football league and exposes REST endpoints for season lifecycle, weekly simulation, standings, score editing, and Monte Carlo championship predictions.

## Stack
- Go (`net/http`, `database/sql`)
- PostgreSQL 16
- Docker + Docker Compose

## Architecture
Layered and interface-driven, as requested:

`handler -> service -> repository -> PostgreSQL`

- `internal/handler`: HTTP routing, request parsing, JSON responses
- `internal/service`: business logic (fixture simulation, standings rebuild, Monte Carlo)
- `internal/repository`: SQL queries only (no business logic)
- `internal/model`: domain entities
- `internal/dto`: API payloads
- `db`: schema + seed SQL

All handler/service/repository dependencies are wired through interfaces in `cmd/api/main.go`.

## One-command Run
From repository root:

```bash
docker-compose up
```

That single command starts:
- `db` (PostgreSQL, auto-initialized with `db/schema.sql` + `db/seed.sql`)
- `app` (Go API on port `8080`)

API base URL:

```text
http://localhost:8080
```

Swagger UI:

```text
http://localhost:8080/swagger/index.html
```

OpenAPI spec file:

```text
http://localhost:8080/swagger/openapi.yaml
```

Health check:

```bash
curl http://localhost:8080/health
```

## Testing with Swagger
- Open `http://localhost:8080/swagger/index.html` in your browser to test all endpoints from a single UI.
- If you use Postman, import the OpenAPI specification via `Import -> Link` using `http://localhost:8080/swagger/openapi.yaml`.
- When the API is started with Docker, the host address remains the same: `http://localhost:8080`.

## Environment Variables
Used by the application:

- `APP_PORT` (default `8080`)
- `DB_HOST`
- `DB_PORT`
- `DB_NAME`
- `DB_USER`
- `DB_PASSWORD`
- `PREDICTION_ITERATIONS` (default `10000`)

Reference file: `.env.example`

## Fixed Teams and Strengths
These are seeded and validated at season initialization:

- Manchester United = 20
- Liverpool = 20
- Arsenal = 14
- Manchester City = 10

## Rules Implemented
- Win = 3 points, Draw = 1 point, Loss = 0 points
- Double round-robin (home/away), 6 weeks total, 2 matches per week
- Standings order: Points -> Goal Difference -> Goals For -> Head-to-head
- Standings are always recalculated from scratch by replaying all played matches
- Predictions are available from week 4 onward
- Monte Carlo championship prediction with configurable iteration count

## API Endpoints

### 1) Initialize League
`POST /api/league/init`

Creates a new season and all fixtures.

```bash
curl -X POST http://localhost:8080/api/league/init
```

Example response (truncated):

```json
{
  "season": {
    "id": 1,
    "current_week": 0,
    "total_weeks": 6,
    "status": "pending"
  },
  "fixtures_by_week": {
    "1": [{ "week": 1, "is_played": false }],
    "2": [{ "week": 2, "is_played": false }]
  }
}
```

### 2) League Status
`GET /api/league/status`

```bash
curl http://localhost:8080/api/league/status
```

Example response:

```json
{
  "id": 1,
  "current_week": 2,
  "total_weeks": 6,
  "status": "in_progress"
}
```

### 3) Standings
`GET /api/league/standings`

```bash
curl http://localhost:8080/api/league/standings
```

Example response (truncated):

```json
{
  "season": { "id": 1, "current_week": 2, "total_weeks": 6, "status": "in_progress" },
  "standings": [
    {
      "position": 1,
      "team": { "id": 2, "name": "Liverpool", "strength": 20 },
      "played": 2,
      "won": 1,
      "drawn": 1,
      "lost": 0,
      "goals_for": 3,
      "goals_against": 1,
      "goal_difference": 2,
      "points": 4
    }
  ]
}
```

### 4) Play Next Week
`POST /api/league/next-week`

Simulates only the next unplayed week.

```bash
curl -X POST http://localhost:8080/api/league/next-week
```

Example response (truncated):

```json
{
  "season": { "id": 1, "current_week": 3, "total_weeks": 6, "status": "in_progress" },
  "week": 3,
  "matches": [{ "id": 5, "week": 3, "is_played": true, "home_goals": 2, "away_goals": 1 }],
  "standings": [{ "position": 1, "points": 7 }]
}
```

### 5) Play All Remaining Weeks (Extra)
`POST /api/league/play-all`

Simulates every remaining unplayed fixture and returns results grouped by week.

```bash
curl -X POST http://localhost:8080/api/league/play-all
```

Example response (truncated):

```json
{
  "season": { "id": 1, "current_week": 6, "total_weeks": 6, "status": "completed" },
  "results_by_week": {
    "4": [{ "id": 7, "week": 4, "is_played": true }],
    "5": [{ "id": 9, "week": 5, "is_played": true }],
    "6": [{ "id": 11, "week": 6, "is_played": true }]
  },
  "standings": [{ "position": 1, "points": 12 }]
}
```

### 6) Matches By Week
`GET /api/matches/week/{week}`

```bash
curl http://localhost:8080/api/matches/week/3
```

Example response (truncated):

```json
{
  "season_id": 1,
  "week": 3,
  "matches": [
    {
      "id": 5,
      "week": 3,
      "is_played": true,
      "home_team": { "id": 1, "name": "Manchester United", "strength": 20 },
      "away_team": { "id": 3, "name": "Arsenal", "strength": 14 },
      "home_goals": 2,
      "away_goals": 1
    }
  ]
}
```

### 7) Edit Match Result (Extra)
`PUT /api/matches/{id}`

Updates a played match score and recalculates standings from scratch.

```bash
curl -X PUT http://localhost:8080/api/matches/5 \
  -H "Content-Type: application/json" \
  -d '{"home_goals":1,"away_goals":1}'
```

Example response (truncated):

```json
{
  "season": { "id": 1, "current_week": 3, "total_weeks": 6, "status": "in_progress" },
  "standings": [
    { "position": 1, "points": 6 },
    { "position": 2, "points": 5 }
  ]
}
```

### 8) Championship Predictions
`GET /api/league/predictions`

Available from week 4 onward.

```bash
curl http://localhost:8080/api/league/predictions
```

Example response:

```json
{
  "season": { "id": 1, "current_week": 4, "total_weeks": 6, "status": "in_progress" },
  "predictions": [
    { "team_id": 2, "team_name": "Liverpool", "win_probability_pct": 41.27 },
    { "team_id": 1, "team_name": "Manchester United", "win_probability_pct": 37.88 },
    { "team_id": 3, "team_name": "Arsenal", "win_probability_pct": 14.15 },
    { "team_id": 4, "team_name": "Manchester City", "win_probability_pct": 6.70 }
  ]
}
```

## Notes / Documented Assumptions
- The API always works on the **latest created season** for read/simulate endpoints.
- `POST /api/league/init` creates a new season without deleting old seasons.
- Path format is implemented as `/api/matches/{id}` and `/api/matches/week/{week}` (Go `net/http` style), equivalent to `:id` / `:week` semantics.
- Head-to-head tie-breaker is implemented via a mini-table among teams tied on points, goal difference, and goals for.
- `POST /api/league/play-all` on a completed season returns current standings with an empty `results_by_week` object.
- `PREDICTION_ITERATIONS` controls Monte Carlo sample count.

## Project Structure

```text
cmd/api/main.go
internal/handler/
internal/service/
internal/repository/
internal/model/
internal/dto/
db/schema.sql
db/seed.sql
Dockerfile
docker-compose.yml
```
