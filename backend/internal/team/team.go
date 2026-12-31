// Package team holds users, teams, invitations and join requests.
package team

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

const MaxSize = 3

// Error is a rule violation that is safe to show to the user.
type Error string

func (e Error) Error() string { return string(e) }

const (
	errInTeam     = Error("อยู่ในทีมนี้แล้ว")
	errOneCaptain = Error("เป็นหัวหน้าได้ทีมเดียว")
	errFull       = Error("ทีมเต็มแล้ว")
	errNotCaptain = Error("เฉพาะหัวหน้าทีม")
	errNotFound   = Error("ไม่พบข้อมูล")
	errDenied     = Error("ไม่มีสิทธิ์")
)

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Team struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CaptainID  int64  `json:"captainId"`
	Recruiting bool   `json:"recruiting"`
	Members    []User `json:"members"`
	Guest      bool   `json:"guest"`
}

type Request struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"userId"`
	Kind     string `json:"kind"`
	TeamName string `json:"teamName"`
	UserName string `json:"userName"`
}

type Overview struct {
	Me       User      `json:"me"`
	Admin    bool      `json:"admin"`
	Teams    []*Team   `json:"teams"`
	Requests []Request `json:"requests"`
	Open     []Team    `json:"open"`
}

type Service struct{ db *sql.DB }

func New(db *sql.DB) *Service { return &Service{db} }

// Login is for development only: the name is the whole identity.
func (s *Service) Login(ctx context.Context, name string) (u User, err error) {
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (line_id, name) VALUES ('dev:' || lower($1::text), $1::text)
		ON CONFLICT (line_id) DO UPDATE SET line_id = EXCLUDED.line_id
		RETURNING id, name`, name).Scan(&u.ID, &u.Name)
	return u, err
}

func (s *Service) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// id returns the single id from query, or 0 if there is no row.
func id(tx *sql.Tx, query string, args ...any) (n int64, err error) {
	err = tx.QueryRow(query, args...).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

func isMember(tx *sql.Tx, team, user int64) (bool, error) {
	n, err := id(tx, `SELECT count(*) FROM team_members WHERE team_id = $1 AND user_id = $2`, team, user)
	return n > 0, err
}

func captainTeam(tx *sql.Tx, user int64) (int64, error) {
	t, err := id(tx, `SELECT id FROM teams WHERE captain_id = $1 FOR UPDATE`, user)
	if err == nil && t == 0 {
		err = errNotCaptain
	}
	return t, err
}

// addMember expects the team row to be locked or newly created.
func addMember(tx *sql.Tx, team, user int64) error {
	if in, err := isMember(tx, team, user); err != nil {
		return err
	} else if in {
		return errInTeam
	}
	n, err := id(tx, `SELECT count(*) FROM team_members WHERE team_id = $1`, team)
	if err != nil {
		return err
	}
	if n >= MaxSize {
		return errFull
	}
	if _, err := tx.Exec(`INSERT INTO team_members (team_id, user_id) VALUES ($1, $2)`, team, user); err != nil {
		return err
	}
	if n+1 >= MaxSize { // now full: stop recruiting and drop pending requests
		if _, err := tx.Exec(`UPDATE teams SET guest = false WHERE id = $1`, team); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE teams SET recruiting = false WHERE id = $1`, team); err != nil {
			return err
		}
		_, err = tx.Exec(`DELETE FROM join_requests WHERE team_id = $1`, team)
		return err
	}
	_, err = tx.Exec(`DELETE FROM join_requests WHERE user_id = $1 AND team_id = $2`, user, team)
	return err
}

func (s *Service) Create(ctx context.Context, user int64, name string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if other, err := id(tx, `SELECT id FROM teams WHERE captain_id = $1`, user); err != nil {
			return err
		} else if other != 0 {
			return errOneCaptain
		}
		team, err := id(tx, `INSERT INTO teams (name, captain_id) VALUES ($1, $2) RETURNING id`, name, user)
		if err != nil {
			return err
		}
		return addMember(tx, team, user)
	})
}

func (s *Service) SetRecruiting(ctx context.Context, user int64, on bool) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		team, err := captainTeam(tx, user)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE teams SET recruiting = $1 WHERE id = $2`, on, team)
		return err
	})
}

func addRequest(tx *sql.Tx, team, user int64, kind string) error {
	_, err := tx.Exec(`
		INSERT INTO join_requests (team_id, user_id, kind)
		SELECT $1::bigint, $2::bigint, $3::text
		WHERE NOT EXISTS (SELECT 1 FROM join_requests WHERE team_id = $1 AND user_id = $2)`,
		team, user, kind)
	return err
}

func (s *Service) Invite(ctx context.Context, captain int64, name string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		team, err := captainTeam(tx, captain)
		if err != nil {
			return err
		}
		user, err := findUser(tx, name)
		if err != nil {
			return err
		}
		if in, err := isMember(tx, team, user); err != nil {
			return err
		} else if in {
			return errInTeam
		}
		return addRequest(tx, team, user, "invite")
	})
}

func (s *Service) Ask(ctx context.Context, user, team int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if in, err := isMember(tx, team, user); err != nil {
			return err
		} else if in {
			return errInTeam
		}
		found, err := id(tx, `SELECT id FROM teams WHERE id = $1 AND recruiting
			AND (SELECT count(*) FROM team_members WHERE team_id = $1) < 3`, team)
		if err != nil {
			return err
		}
		if found == 0 {
			return errNotFound
		}
		return addRequest(tx, team, user, "request")
	})
}

// Answer accepts, rejects or cancels an invitation or join request.
func (s *Service) Answer(ctx context.Context, actor, request int64, accept bool) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var team, user, captain int64
		var kind string
		err := tx.QueryRow(`
			SELECT r.team_id, r.user_id, r.kind, t.captain_id
			FROM join_requests r JOIN teams t ON t.id = r.team_id
			WHERE r.id = $1 FOR UPDATE`, request).Scan(&team, &user, &kind, &captain)
		if errors.Is(err, sql.ErrNoRows) {
			return errNotFound
		}
		if err != nil {
			return err
		}
		approver := captain
		if kind == "invite" {
			approver = user
		}
		if actor != approver && (accept || (actor != user && actor != captain)) {
			return errDenied
		}
		if accept {
			return addMember(tx, team, user) // also deletes the request
		}
		_, err = tx.Exec(`DELETE FROM join_requests WHERE id = $1`, request)
		return err
	})
}

// Remove kicks a member or leaves. A captain must name a successor,
// and the last member leaving disbands the team.
func (s *Service) Remove(ctx context.Context, actor, team, target, successor int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		in, err := isMember(tx, team, target)
		if err != nil {
			return err
		}
		captain, err := id(tx, `SELECT captain_id FROM teams WHERE id = $1 FOR UPDATE`, team)
		if err != nil {
			return err
		}
		if captain == 0 || !in {
			return errNotFound
		}
		if actor != target && actor != captain {
			return errDenied
		}
		if target == captain {
			n, err := id(tx, `SELECT count(*) FROM team_members WHERE team_id = $1`, team)
			if err != nil {
				return err
			}
			if n == 1 {
				_, err = tx.Exec(`DELETE FROM teams WHERE id = $1`, team)
				return err
			}
			next, err := isMember(tx, team, successor)
			if err != nil {
				return err
			}
			if successor == target || !next {
				return Error("เลือกหัวหน้าทีมคนใหม่ก่อน")
			}
			if other, err := id(tx, `SELECT id FROM teams WHERE captain_id = $1`, successor); err != nil {
				return err
			} else if other != 0 {
				return errOneCaptain
			}
			if _, err := tx.Exec(`UPDATE teams SET captain_id = $1 WHERE id = $2`, successor, team); err != nil {
				return err
			}
		}
		_, err = tx.Exec(`DELETE FROM team_members WHERE user_id = $1 AND team_id = $2`, target, team)
		return err
	})
}

func (s *Service) Overview(ctx context.Context, me User) (Overview, error) {
	o := Overview{Me: me, Requests: []Request{}, Open: []Team{}, Teams: []*Team{}}
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.captain_id, t.recruiting, t.guest, u.id, u.name
		FROM teams t JOIN team_members m ON m.team_id = t.id JOIN users u ON u.id = m.user_id
		WHERE t.id IN (SELECT team_id FROM team_members WHERE user_id = $1)
		ORDER BY t.id, u.id`, me.ID)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Team
		var u User
		if err := rows.Scan(&t.ID, &t.Name, &t.CaptainID, &t.Recruiting, &t.Guest, &u.ID, &u.Name); err != nil {
			return o, err
		}
		if n := len(o.Teams); n == 0 || o.Teams[n-1].ID != t.ID {
			o.Teams = append(o.Teams, &t)
		}
		last := o.Teams[len(o.Teams)-1]
		last.Members = append(last.Members, u)
	}
	if err := rows.Err(); err != nil {
		return o, err
	}

	reqs, err := s.db.QueryContext(ctx, `
		SELECT r.id, r.user_id, r.kind, t.name, u.name
		FROM join_requests r JOIN teams t ON t.id = r.team_id JOIN users u ON u.id = r.user_id
		WHERE r.user_id = $1 OR t.captain_id = $1 ORDER BY r.id`, me.ID)
	if err != nil {
		return o, err
	}
	defer reqs.Close()
	for reqs.Next() {
		var r Request
		if err := reqs.Scan(&r.ID, &r.UserID, &r.Kind, &r.TeamName, &r.UserName); err != nil {
			return o, err
		}
		o.Requests = append(o.Requests, r)
	}
	if err := reqs.Err(); err != nil {
		return o, err
	}

	open, err := s.db.QueryContext(ctx, `SELECT id, name FROM teams
		WHERE recruiting AND (SELECT count(*) FROM team_members WHERE team_id = teams.id) < $1
		AND id NOT IN (SELECT team_id FROM team_members WHERE user_id = $2)
		ORDER BY id`, MaxSize, me.ID)
	if err != nil {
		return o, err
	}
	defer open.Close()
	for open.Next() {
		var t Team
		if err := open.Scan(&t.ID, &t.Name); err != nil {
			return o, err
		}
		o.Open = append(o.Open, t)
	}
	return o, open.Err()
}

// Memberships lists the user's team ids, oldest first, and the one they captain.
func (s *Service) Memberships(ctx context.Context, user int64) (ids []int64, captainOf int64, err error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.captain_id = $1 FROM team_members m JOIN teams t ON t.id = m.team_id
		WHERE m.user_id = $1 ORDER BY t.id`, user)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var team int64
		var captain bool
		if err := rows.Scan(&team, &captain); err != nil {
			return nil, 0, err
		}
		ids = append(ids, team)
		if captain {
			captainOf = team
		}
	}
	return ids, captainOf, rows.Err()
}

// Available counts members of team who are not also in the opposing team (0 if none).
func (s *Service) Available(ctx context.Context, team, opponent int64) (n int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT count(*) + (SELECT guest::int FROM teams WHERE id = $1) FROM team_members WHERE team_id = $1
		AND user_id NOT IN (SELECT user_id FROM team_members WHERE team_id = $2)`, team, opponent).Scan(&n)
	return n, err
}

// All returns member counts and names of every team, keyed by id.
func (s *Service) All(ctx context.Context) (map[string]int, map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id::text, t.name, count(m.user_id) + t.guest::int FROM teams t
		LEFT JOIN team_members m ON m.team_id = t.id GROUP BY t.id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	counts, names := map[string]int{}, map[string]string{}
	for rows.Next() {
		var id, name string
		var n int
		if err := rows.Scan(&id, &name, &n); err != nil {
			return nil, nil, err
		}
		counts[id], names[id] = n, name
	}
	return counts, names, rows.Err()
}

// Reset runs each new day. Teams and their members stay; one-game extras go.
// Teams that have not queued for 30 days are removed.
func (s *Service) Reset() error {
	for _, query := range []string{
		`DELETE FROM team_members WHERE loan`,
		`UPDATE teams SET guest = false`,
		`DELETE FROM join_requests`,
		`DELETE FROM teams WHERE last_queued < now() - interval '30 days'`,
	} {
		if _, err := s.db.Exec(query); err != nil {
			return err
		}
	}
	return nil
}

// Touch records that a team is still in use.
func (s *Service) Touch(ctx context.Context, team int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE teams SET last_queued = now() WHERE id = $1`, team)
	return err
}

// SetGuest adds or removes the one on-site player without a phone.
// A guest can only be the third player.
func (s *Service) SetGuest(ctx context.Context, captain int64, on bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE teams SET guest = $1::boolean WHERE captain_id = $2
		AND (NOT $1::boolean OR (SELECT count(*) FROM team_members WHERE team_id = teams.id) = 2)`, on, captain)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return Error("หัวหน้าเพิ่ม Guest ได้เมื่อทีมมีสมาชิกจริง 2 คน")
	}
	return nil
}

func (s *Service) HasGuest(ctx context.Context, team int64) (ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT guest FROM teams WHERE id = $1`, team).Scan(&ok)
	return ok, err
}

// IsAdmin reads the role from the database on every call.
func (s *Service) IsAdmin(ctx context.Context, user int64) (ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT role = 'admin' FROM users WHERE id = $1`, user).Scan(&ok)
	return ok, err
}

// LoginLINE creates or updates the user for a verified LINE account.
func (s *Service) LoginLINE(ctx context.Context, sub, name string) (u User, err error) {
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (line_id, name) VALUES ('line:' || $1::text, $2)
		ON CONFLICT (line_id) DO UPDATE SET name = EXCLUDED.name
		RETURNING id, name`, sub, name).Scan(&u.ID, &u.Name)
	return u, err
}

// findUser accepts "#12" (user code) or a display name.
func findUser(tx *sql.Tx, text string) (int64, error) {
	query, arg := `lower(name) = lower($1)`, any(text)
	if code, ok := strings.CutPrefix(text, "#"); ok {
		n, err := strconv.ParseInt(code, 10, 64)
		if err != nil {
			return 0, Error("รหัสผู้ใช้ไม่ถูกต้อง")
		}
		query, arg = `id = $1`, n
	}
	var count, user int64
	err := tx.QueryRow(`SELECT count(*), coalesce(min(id), 0) FROM users WHERE `+query, arg).Scan(&count, &user)
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, Error("ไม่พบผู้ใช้ (ต้องเคย login ก่อน)")
	}
	if count > 1 {
		return 0, Error("มีชื่อซ้ำ ให้ใช้รหัส เช่น #12")
	}
	return user, nil
}
