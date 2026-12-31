// Package match adds the check-in timer and skip votes around the queue engine.
package match

import (
	"bytes"
	"errors"
	"log"
	"maps"
	"math"
	"slices"
	"sync"
	"time"

	"basyen/internal/domain/queue"
)

const (
	CheckInWindow = 30 * time.Second
	skipVotes     = 1
)

var (
	ErrTooEarly = errors.New("check-in time is not over yet")
	ErrBadVoter = errors.New("this team cannot vote")
	ErrSave     = errors.New("could not save, please try again")
)

type State struct {
	queue.View
	SecondsLeft map[string]int `json:"secondsLeft"`
	Votes       map[string]int `json:"votes"`
	VotesNeeded int             `json:"votesNeeded"`
	Arrived     map[string]bool `json:"arrived"`
	ResultVotes map[string]int  `json:"resultVotes"`
	Banned      map[string]bool `json:"banned"`
	ResultNeeded int            `json:"resultVotesNeeded"`
}

type Service struct {
	// EndLoans removes borrowed players and returns the teams affected.
	EndLoans func([]string) []string

	mu       sync.Mutex
	engine   *queue.Engine
	store    Store // nil keeps state in memory only
	now      func() time.Time
	deadline map[string]time.Time       // called teams not yet checked in
	votes    map[string]map[string]bool // target -> voters
	arrived  map[string]bool            // waiting for confirmation
	banned   map[string]bool            // skipped twice today
	results  map[string]string          // voter -> losing team
	day      string
}

func New() *Service {
	return &Service{
		engine:   queue.New(),
		now:      time.Now,
		deadline: map[string]time.Time{},
		votes:    map[string]map[string]bool{},
		arrived:  map[string]bool{},
		banned:   map[string]bool{},
		results:  map[string]string{},
	}
}

func (s *Service) Join(id string) error    { return s.do(func() error { return s.engine.Join(id) }) }
func (s *Service) CheckIn(id string) error { return s.do(func() error { return s.engine.CheckIn(id) }) }
func (s *Service) Finish(id string) error  { return s.do(func() error { return s.finish(id) }) }

// VoteSkip records one vote per team and skips the target once there are enough.
func (s *Service) VoteSkip(target, voter string) error {
	return s.do(func() error {
		d, ok := s.deadline[target]
		if !ok {
			return queue.ErrNotFound
		}
		if s.now().Before(d) {
			return ErrTooEarly
		}
		if voter == target || !s.engine.Has(voter) {
			return ErrBadVoter
		}
		if s.votes[target] == nil {
			s.votes[target] = map[string]bool{}
		}
		s.votes[target][voter] = true
		if len(s.votes[target]) < skipVotes {
			return nil
		}
		// Clear first, so a team that is called again gets a new timer.
		delete(s.deadline, target)
		delete(s.votes, target)
		if err := s.engine.Skip(target); err != nil {
			return err
		}
		delete(s.arrived, target)
		s.endLoans([]string{target})
		return nil
	})
}

func (s *Service) do(action func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	before, err := s.encode()
	if err != nil {
		return err
	}
	err = action()
	s.sync()
	if s.store == nil {
		return err
	}
	after, encodeErr := s.encode()
	if encodeErr == nil && bytes.Equal(before, after) {
		return err
	}
	if encodeErr == nil {
		encodeErr = s.store.Save(after)
	}
	if encodeErr != nil {
		log.Print("save state: ", encodeErr)
		if restoreErr := s.decode(before); restoreErr != nil {
			log.Print("restore state: ", restoreErr)
		}
		return ErrSave
	}
	return err
}

// sync starts timers for newly called teams and drops finished ones.
func (s *Service) sync() {
	if !s.playing() {
		clear(s.results)
	}
	v := s.engine.View()
	waiting := func(id string) bool {
		return slices.Contains(v.Court, id) && !slices.Contains(v.CheckedIn, id)
	}
	for id := range s.deadline {
		if !waiting(id) {
			delete(s.deadline, id)
			delete(s.votes, id)
		}
	}
	for id := range s.arrived {
		if !waiting(id) {
			delete(s.arrived, id)
		}
	}
	for _, id := range v.Court {
		if _, ok := s.deadline[id]; !ok && waiting(id) {
			s.deadline[id] = s.now().Add(CheckInWindow)
		}
	}
}

func (s *Service) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := State{
		View:        s.engine.View(),
		SecondsLeft: map[string]int{},
		Votes:       map[string]int{},
		Arrived:     maps.Clone(s.arrived),
		Banned:      maps.Clone(s.banned),
		VotesNeeded: skipVotes,
	}
	st.ResultVotes = map[string]int{}
	for _, loser := range s.results {
		st.ResultVotes[loser]++
	}
	st.ResultNeeded = queue.VotesNeeded(s.engine.Teams() - 2)
	for id, d := range s.deadline {
		st.SecondsLeft[id] = max(0, int(math.Ceil(d.Sub(s.now()).Seconds())))
		st.Votes[id] = len(s.votes[id])
	}
	return st
}
