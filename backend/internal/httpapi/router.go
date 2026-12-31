// Package httpapi exposes the service over HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"basyen/internal/match"
	"basyen/internal/team"
)

func New(m *match.Service, teams *team.Service, devLogin bool) http.Handler {
	mux := http.NewServeMux()
	events := newHub()
	mux.HandleFunc("GET /api/events", events.serve)
	s := accounts(mux, teams, m, devLogin)

	mux.HandleFunc("GET /api/court", func(w http.ResponseWriter, r *http.Request) {
		sizes, names, err := teams.All(r.Context())
		if err != nil {
			reply(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			match.State
			Names map[string]string `json:"names"`
			Sizes map[string]int    `json:"sizes"`
		}{m.State(), names, sizes})
	})

	// play runs do with the user's team ids and the team id sent by the client.
	play := func(do func(ctx context.Context, mine []string, target string) error) http.HandlerFunc {
		return s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
			ids, _, err := teams.Memberships(r.Context(), me.ID)
			if err != nil {
				return err
			}
			mine := []string{}
			for _, id := range ids {
				mine = append(mine, strconv.FormatInt(id, 10))
			}
			return do(r.Context(), mine, in.Name)
		})
	}
	// voter picks one team per person, so nobody can vote twice through two teams.
	voter := func(mine, exclude []string) (string, error) {
		for _, id := range exclude {
			if slices.Contains(mine, id) {
				return "", team.Error("คุณอยู่ในทีมนี้ ต้องให้คนอื่นกด")
			}
		}
		st := m.State()
		all := slices.Concat(st.Court, st.New, st.Old, []string{st.Champ})
		for _, id := range mine {
			if slices.Contains(all, id) {
				return id, nil
			}
		}
		return "", team.Error("ทีมของคุณยังไม่ได้อยู่ในคิว")
	}
	member := func(mine []string, target string) error {
		if !slices.Contains(mine, target) {
			return team.Error("ไม่ใช่ทีมของคุณ")
		}
		return nil
	}
	mux.HandleFunc("POST /api/arrive", play(func(ctx context.Context, mine []string, target string) error {
		if err := member(mine, target); err != nil {
			return err
		}
		st := m.State()
		var opponent int64 // only counts once the other side has shown up
		for _, id := range st.Court {
			if id != target && (st.Arrived[id] || slices.Contains(st.CheckedIn, id)) {
				opponent, _ = strconv.ParseInt(id, 10, 64)
			}
		}
		own, _ := strconv.ParseInt(target, 10, 64)
		n, err := teams.Available(ctx, own, opponent)
		if err != nil {
			return err
		}
		if n < team.MaxSize {
			return team.Error("ต้องมีผู้เล่นครบ 3 คน ที่ไม่ซ้ำกับทีมคู่แข่ง")
		}
		return m.CheckIn(target)
	}))
	mux.HandleFunc("POST /api/lost", play(func(_ context.Context, mine []string, target string) error {
		if err := member(mine, target); err != nil {
			return err
		}
		return m.Finish(target)
	}))
	mux.HandleFunc("POST /api/skip", play(func(_ context.Context, mine []string, target string) error {
		by, err := voter(mine, []string{target})
		if err != nil {
			return err
		}
		return m.VoteSkip(target, by)
	}))
	mux.HandleFunc("POST /api/result-vote", play(func(_ context.Context, mine []string, target string) error {
		by, err := voter(mine, m.State().Court)
		if err != nil {
			return err
		}
		return m.VoteResult(target, by)
	}))
	admin(mux, s, teams, m)
	m.EndLoans = teams.EndLoans
	turn := func(do func(id, other string) error) http.HandlerFunc {
		return s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
			id, err := eligible(r.Context(), teams, me.ID)
			if err != nil {
				return err
			}
			return do(id, in.Name)
		})
	}
	mux.HandleFunc("POST /api/defer", turn(func(id, _ string) error { return m.Defer(id) }))
	mux.HandleFunc("POST /api/swap", turn(m.Swap))
	mux.HandleFunc("POST /api/borrow", s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
		st, key := m.State(), strconv.FormatInt(in.Team, 10)
		if !slices.Contains(st.Court, key) || slices.Contains(st.CheckedIn, key) {
			return team.Error("ยืมตัวได้เฉพาะทีมที่ถูกเรียกและยังไม่ check-in")
		}
		return teams.Borrow(r.Context(), me.ID, in.Team)
	}))
	feedback(mux, s, teams)
	mux.HandleFunc("POST /api/queue", s.authed(func(r *http.Request, me team.User, _ int64, _ input) error {
		return m.Enter(func() (string, error) { return eligible(r.Context(), teams, me.ID) })
	}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := m.Tick(teams.Reset); err != nil {
			reply(w, err)
			return
		}
		if r.Method == http.MethodGet {
			mux.ServeHTTP(w, r)
			return
		}
		rec := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(rec, r)
		if rec.status < 400 {
			events.notify()
		}
	})
}

func eligible(ctx context.Context, teams *team.Service, user int64) (string, error) {
	_, captainOf, err := teams.Memberships(ctx, user)
	if err != nil {
		return "", err
	}
	if captainOf == 0 {
		return "", team.Error("เฉพาะหัวหน้าทีม")
	}
	return strconv.FormatInt(captainOf, 10), teams.Touch(ctx, captainOf)
}
