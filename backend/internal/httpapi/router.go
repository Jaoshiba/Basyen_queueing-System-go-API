// Package httpapi is a development skeleton: in memory, no authentication yet.
package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"basyen/internal/match"
)

type request struct {
	Name  string `json:"name"`
	Voter string `json:"voter"`
}

// action decodes the request and runs do.
func action(do func(request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body request
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		body.Name = strings.TrimSpace(body.Name)
		if body.Name == "" || len(body.Name) > 100 {
			http.Error(w, "invalid name", http.StatusBadRequest)
			return
		}
		if err := do(body); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func New() http.Handler {
	s := match.New()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/court", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.State())
	})
	// Development only: anyone can call these until login exists.
	mux.HandleFunc("POST /api/queue", action(func(r request) error { return s.Join(r.Name) }))
	mux.HandleFunc("POST /api/checkin", action(func(r request) error { return s.CheckIn(r.Name) }))
	mux.HandleFunc("POST /api/result", action(func(r request) error { return s.Finish(r.Name) }))
	mux.HandleFunc("POST /api/skip", action(func(r request) error { return s.VoteSkip(r.Name, r.Voter) }))
	return mux
}
