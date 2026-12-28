CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  line_id TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'player' CHECK (role IN ('player','admin'))
);
CREATE TABLE teams (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  captain_id BIGINT NOT NULL REFERENCES users(id),
  status TEXT NOT NULL DEFAULT 'forming',
  recruiting BOOLEAN NOT NULL DEFAULT false
);
CREATE TABLE team_members (
  team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL UNIQUE REFERENCES users(id),
  PRIMARY KEY (team_id, user_id)
);
CREATE TABLE join_requests (
  id BIGSERIAL PRIMARY KEY,
  team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES users(id),
  kind TEXT NOT NULL CHECK (kind IN ('invite','request')),
  status TEXT NOT NULL DEFAULT 'pending'
);
CREATE TABLE courts (
  id BIGSERIAL PRIMARY KEY,
  engine_state JSONB NOT NULL DEFAULT '{}',
  version BIGINT NOT NULL DEFAULT 0
);
CREATE TABLE matches (
  id BIGSERIAL PRIMARY KEY,
  court_id BIGINT NOT NULL REFERENCES courts(id),
  team_a BIGINT NOT NULL REFERENCES teams(id),
  team_b BIGINT REFERENCES teams(id),
  winner_id BIGINT REFERENCES teams(id),
  checkin_deadline TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE votes (
  match_id BIGINT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('skip','result')),
  target_team_id BIGINT NOT NULL REFERENCES teams(id),
  voter_team_id BIGINT NOT NULL REFERENCES teams(id),
  PRIMARY KEY (match_id, kind, target_team_id, voter_team_id)
);
