package team

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

const SessionTTL = 24 * time.Hour

// EnsureSchema creates tables added after the first database was initialised.
func (s *Service) EnsureSchema() error {
	if _, err := s.db.Exec(`ALTER TABLE team_members ADD COLUMN IF NOT EXISTS loan BOOLEAN NOT NULL DEFAULT false`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`ALTER TABLE teams ADD COLUMN IF NOT EXISTS guest BOOLEAN NOT NULL DEFAULT false`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`ALTER TABLE teams ADD COLUMN IF NOT EXISTS last_queued TIMESTAMPTZ NOT NULL DEFAULT now()`); err != nil {
		return err
	}
	// A player may now belong to several teams.
	if _, err := s.db.Exec(`ALTER TABLE team_members DROP CONSTRAINT IF EXISTS team_members_user_id_key`); err != nil {
		return err
	}
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		token_hash TEXT PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at TIMESTAMPTZ NOT NULL)`)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`CREATE TABLE IF NOT EXISTS feedback (
		id BIGSERIAL PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		message TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	return err
}

// Only the hash is stored, so a leaked table cannot be used to log in.
func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) CreateSession(ctx context.Context, user int64) (string, error) {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return "", err
	}
	token := rand.Text()
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions VALUES ($1, $2, $3)`,
		hash(token), user, time.Now().Add(SessionTTL))
	return token, err
}

func (s *Service) SessionUser(ctx context.Context, token string) (u User, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hash(token)).Scan(&u.ID, &u.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return u, false, nil
	}
	return u, err == nil, err
}

func (s *Service) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash(token))
	return err
}
