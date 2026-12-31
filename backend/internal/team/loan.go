package team

import (
	"context"
	"database/sql"
	"log"
	"strconv"
)

// Borrow adds the user to a short team for one game.
func (s *Service) Borrow(ctx context.Context, user, team int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		found, err := id(tx, `SELECT id FROM teams WHERE id = $1 FOR UPDATE`, team)
		if err != nil {
			return err
		}
		if found == 0 {
			return errNotFound
		}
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
		_, err = tx.Exec(`INSERT INTO team_members (team_id, user_id, loan) VALUES ($1, $2, true)`, team, user)
		if err == nil && n+1 >= MaxSize {
			_, err = tx.Exec(`UPDATE teams SET guest = false WHERE id = $1`, team)
		}
		return err
	})
}

// EndLoans removes borrowed players and guests and returns the teams that lost one.
func (s *Service) EndLoans(ids []string) (changed []string) {
	for _, key := range ids {
		team, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			continue
		}
		res, err := s.db.Exec(`DELETE FROM team_members WHERE team_id = $1 AND loan`, team)
		if err != nil {
			log.Print("end loans: ", err)
			continue
		}
		n, _ := res.RowsAffected()
		res, err = s.db.Exec(`UPDATE teams SET guest = false WHERE id = $1 AND guest`, team)
		if err != nil {
			log.Print("end guest: ", err)
			continue
		}
		g, _ := res.RowsAffected()
		if n+g > 0 {
			changed = append(changed, key)
		}
	}
	return changed
}

func (s *Service) IsLoan(ctx context.Context, team, user int64) (ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM team_members
		WHERE team_id = $1 AND user_id = $2 AND loan)`, team, user).Scan(&ok)
	return ok, err
}
