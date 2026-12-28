package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"basyen/internal/team"
)

const cookieName = "session"

type input struct {
	Name   string `json:"name"`
	On     bool   `json:"on"`
	Accept bool   `json:"accept"`
}

// Sessions live in memory: restarting the API logs everyone out.
type sessions struct {
	mu    sync.Mutex
	users map[string]team.User
}

func (s *sessions) user(r *http.Request) (team.User, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return team.User{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[c.Value]
	return u, ok
}

func reply(w http.ResponseWriter, err error) {
	var rule team.Error
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.As(err, &rule):
		http.Error(w, rule.Error(), http.StatusConflict)
	default:
		log.Print(err)
		http.Error(w, "เกิดข้อผิดพลาด", http.StatusInternalServerError)
	}
}

func read(w http.ResponseWriter, r *http.Request) (in input, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return in, false
	}
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Name) > 100 {
		http.Error(w, "ชื่อยาวเกินไป", http.StatusBadRequest)
		return in, false
	}
	return in, true
}

func accounts(mux *http.ServeMux, teams *team.Service, devLogin bool) {
	s := &sessions{users: map[string]team.User{}}

	// authed runs do for a logged-in user. id is the {id} path value, or 0.
	authed := func(do func(r *http.Request, me team.User, id int64, in input) error) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			me, ok := s.user(r)
			if !ok {
				http.Error(w, "กรุณา login", http.StatusUnauthorized)
				return
			}
			in, ok := read(w, r)
			if !ok {
				return
			}
			id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
			reply(w, do(r, me, id, in))
		}
	}

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		if !devLogin {
			http.NotFound(w, r)
			return
		}
		in, ok := read(w, r)
		if !ok {
			return
		}
		if in.Name == "" {
			http.Error(w, "กรอกชื่อ", http.StatusBadRequest)
			return
		}
		u, err := teams.Login(r.Context(), in.Name)
		if err != nil {
			reply(w, err)
			return
		}
		token := rand.Text()
		s.mu.Lock()
		s.users[token] = u
		s.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/",
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.mu.Lock()
			delete(s.users, c.Value)
			s.mu.Unlock()
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) {
		me, ok := s.user(r)
		if !ok {
			http.Error(w, "กรุณา login", http.StatusUnauthorized)
			return
		}
		o, err := teams.Overview(r.Context(), me)
		if err != nil {
			reply(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(o)
	})

	mux.HandleFunc("POST /api/teams", authed(func(r *http.Request, me team.User, _ int64, in input) error {
		if in.Name == "" {
			return team.Error("กรอกชื่อทีม")
		}
		return teams.Create(r.Context(), me.ID, in.Name)
	}))
	mux.HandleFunc("POST /api/teams/recruiting", authed(func(r *http.Request, me team.User, _ int64, in input) error {
		return teams.SetRecruiting(r.Context(), me.ID, in.On)
	}))
	mux.HandleFunc("POST /api/teams/invite", authed(func(r *http.Request, me team.User, _ int64, in input) error {
		return teams.Invite(r.Context(), me.ID, in.Name)
	}))
	mux.HandleFunc("POST /api/teams/{id}/join", authed(func(r *http.Request, me team.User, id int64, _ input) error {
		return teams.Ask(r.Context(), me.ID, id)
	}))
	mux.HandleFunc("POST /api/requests/{id}", authed(func(r *http.Request, me team.User, id int64, in input) error {
		return teams.Answer(r.Context(), me.ID, id, in.Accept)
	}))
	mux.HandleFunc("DELETE /api/members/{id}", authed(func(r *http.Request, me team.User, id int64, _ input) error {
		return teams.Remove(r.Context(), me.ID, id)
	}))
}
