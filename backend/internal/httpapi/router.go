// Package httpapi exposes the service over HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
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
		_, names, err := teams.All(r.Context())
		if err != nil {
			reply(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			match.State
			Names map[string]string `json:"names"`
		}{m.State(), names})
	})

	// play runs do with the logged-in user's team id.
	play := func(do func(mine, target string) error) http.HandlerFunc {
		return s.authed(func(r *http.Request, me team.User, _ int64, in input) error {
			id, _, err := teams.Mine(r.Context(), me.ID)
			if err != nil {
				return err
			}
			if id == 0 {
				return team.Error("ยังไม่มีทีม")
			}
			return do(strconv.FormatInt(id, 10), in.Name)
		})
	}
	mux.HandleFunc("POST /api/arrive", play(func(mine, _ string) error { return m.Arrive(mine) }))
	mux.HandleFunc("POST /api/confirm", play(func(mine, target string) error { return m.Confirm(target, mine) }))
	mux.HandleFunc("POST /api/lost", play(func(mine, _ string) error { return m.Finish(mine) }))
	mux.HandleFunc("POST /api/skip", play(func(mine, target string) error { return m.VoteSkip(target, mine) }))
	mux.HandleFunc("POST /api/result-vote", play(func(mine, target string) error { return m.VoteResult(target, mine) }))
	admin(mux, s, teams, m)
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
	id, captain, err := teams.Mine(ctx, user)
	if err != nil {
		return "", err
	}
	if id == 0 || !captain {
		return "", team.Error("เฉพาะหัวหน้าทีม")
	}
	counts, _, err := teams.All(ctx)
	if err != nil {
		return "", err
	}
	key := strconv.FormatInt(id, 10)
	if counts[key] < team.MaxSize {
		return "", team.Error("ต้องครบ 3 คน")
	}
	return key, nil
}
