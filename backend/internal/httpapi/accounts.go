package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"basyen/internal/domain/queue"
	"basyen/internal/match"
	"basyen/internal/team"
)

const cookieName = "session"

type input struct {
	Name   string `json:"name"`
	On     bool   `json:"on"`
	Accept    bool  `json:"accept"`
	Successor int64  `json:"successor"`
	Message   string `json:"message"`
	Team      int64  `json:"team"`
}

// Sessions are kept in the database, so they survive restarts.
type sessions struct {
	teams  *team.Service
	cache  sync.Map // token -> cached session
	authed func(func(*http.Request, team.User, int64, input) error) http.HandlerFunc
}

func (s *sessions) user(r *http.Request) (team.User, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return team.User{}, false
	}
	if v, found := s.cache.Load(c.Value); found {
		if hit := v.(cached); time.Now().Before(hit.until) {
			return hit.user, true
		}
	}
	u, ok, err := s.teams.SessionUser(r.Context(), c.Value)
	if err != nil {
		log.Print("session: ", err)
	}
	if ok {
		s.cache.Store(c.Value, cached{u, time.Now().Add(time.Minute)})
	}
	return u, ok
}

type cached struct {
	user  team.User
	until time.Time
}

// start creates a session and sets its cookie.
func (s *sessions) start(w http.ResponseWriter, r *http.Request, u team.User) error {
	token, err := s.teams.CreateSession(r.Context(), u.ID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/",
		MaxAge: int(team.SessionTTL.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	return nil
}

func reply(w http.ResponseWriter, err error) {
	var rule team.Error
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.As(err, &rule), expected(err):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		log.Print(err)
		http.Error(w, "เกิดข้อผิดพลาด", http.StatusInternalServerError)
	}
}

func expected(err error) bool {
	for _, e := range []error{queue.ErrDuplicate, queue.ErrNotFound, queue.ErrNotReady,
		match.ErrTooEarly, match.ErrBadVoter, match.ErrSave, match.ErrLocked, match.ErrBanned, match.ErrSelf, match.ErrNotPlaying, queue.ErrNoNext} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

func read(w http.ResponseWriter, r *http.Request) (in input, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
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

func accounts(mux *http.ServeMux, teams *team.Service, m *match.Service, devLogin bool) *sessions {
	s := &sessions{teams: teams}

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
			err := do(r, me, id, in)
			// Only roster changes can affect which teams are ready.
			roster := !strings.HasPrefix(r.URL.Path, "/api/admin/") && (strings.HasPrefix(r.URL.Path, "/api/teams") ||
				strings.HasPrefix(r.URL.Path, "/api/members/") || strings.HasPrefix(r.URL.Path, "/api/requests/"))
			if err == nil && roster {
				err = m.Refresh(func() (map[string]int, error) {
					counts, _, err := teams.All(r.Context())
					return counts, err
				})
			}
			reply(w, err)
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
		if err := s.start(w, r, u); err != nil {
			reply(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			s.cache.Delete(c.Value)
			if err := teams.DeleteSession(r.Context(), c.Value); err != nil {
				reply(w, err)
				return
			}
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
		if err == nil {
			o.Admin, err = teams.IsAdmin(r.Context(), me.ID)
		}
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
	mux.HandleFunc("POST /api/teams/guest", authed(func(r *http.Request, me team.User, _ int64, in input) error {
		_, captainOf, err := teams.Memberships(r.Context(), me.ID)
		if err != nil {
			return err
		}
		if slices.Contains(m.State().CheckedIn, strconv.FormatInt(captainOf, 10)) {
			return match.ErrLocked
		}
		return teams.SetGuest(r.Context(), me.ID, in.On)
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
	mux.HandleFunc("DELETE /api/members/{id}", authed(func(r *http.Request, me team.User, id int64, in input) error {
		key := strconv.FormatInt(in.Team, 10)
		loan, err := teams.IsLoan(r.Context(), in.Team, id)
		if err != nil {
			return err
		}
		// A borrowed player may be removed while the team is still waiting to check in.
		if loan && !slices.Contains(m.State().CheckedIn, key) {
			return teams.Remove(r.Context(), me.ID, in.Team, id, 0)
		}
		return m.Locked(key, func() error {
			return teams.Remove(r.Context(), me.ID, in.Team, id, in.Successor)
		})
	}))
	s.authed = authed
	lineLogin(mux, s, teams)
	return s
}
