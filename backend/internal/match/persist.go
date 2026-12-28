package match

import (
	"encoding/json"
	"time"

	"basyen/internal/domain/queue"
)

// Store keeps the state of one court. Load returns nil data if nothing is saved.
type Store interface {
	Load() ([]byte, error)
	Save([]byte) error
}

type saved struct {
	Engine   json.RawMessage
	Deadline map[string]time.Time
	Votes    map[string]map[string]bool
	Arrived  map[string]bool
	Banned   map[string]bool
	Day      string
	Results  map[string]string
}

// Open returns a service that resumes from, and writes to, the store.
func Open(store Store) (*Service, error) {
	s := New()
	data, err := store.Load()
	if err != nil {
		return nil, err
	}
	if data != nil {
		if err := s.decode(data); err != nil {
			return nil, err
		}
	}
	s.store = store
	return s, nil
}

func (s *Service) encode() ([]byte, error) {
	engine, err := s.engine.Snapshot()
	if err != nil {
		return nil, err
	}
	return json.Marshal(saved{engine, s.deadline, s.votes, s.arrived, s.banned, s.day, s.results})
}

func (s *Service) decode(data []byte) error {
	var v saved
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if len(v.Engine) == 0 {
		return nil
	}
	engine, err := queue.Restore(v.Engine)
	if err != nil {
		return err
	}
	s.engine, s.deadline, s.votes = engine, v.Deadline, v.Votes
	s.arrived, s.banned, s.day = v.Arrived, v.Banned, v.Day
	s.results = v.Results
	if s.results == nil {
		s.results = map[string]string{}
	}
	if s.arrived == nil {
		s.arrived = map[string]bool{}
	}
	if s.banned == nil {
		s.banned = map[string]bool{}
	}
	if s.deadline == nil {
		s.deadline = map[string]time.Time{}
	}
	if s.votes == nil {
		s.votes = map[string]map[string]bool{}
	}
	return nil
}
