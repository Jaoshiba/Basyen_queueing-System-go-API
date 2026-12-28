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
	mux.HandleFunc("POST /api/queue", s.join)
	return mux
}

func (s *server) court(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	v := s.engine.View()
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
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
	err := s.engine.Join(name)
	s.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
