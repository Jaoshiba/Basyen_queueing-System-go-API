// Package httpapi is a development skeleton: in memory, no authentication yet.
package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"basyen/internal/domain/queue"
)

type server struct {
	mu     sync.Mutex
	engine *queue.Engine
}

func New() http.Handler {
	s := &server{engine: queue.New()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/court", s.court)
	mux.HandleFunc("POST /api/queue", s.action((*queue.Engine).Join))
	// Development only: anyone can call these until login exists.
	mux.HandleFunc("POST /api/checkin", s.action((*queue.Engine).CheckIn))
	mux.HandleFunc("POST /api/result", s.action((*queue.Engine).Finish))
	return mux
}

func (s *server) court(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	v := s.engine.View()
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// action reads {"name": ...} and runs do on the engine under the lock.
func (s *server) action(do func(*queue.Engine, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(body.Name)
		if name == "" || len(name) > 100 {
			http.Error(w, "invalid name", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		err := do(s.engine, name)
		s.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
