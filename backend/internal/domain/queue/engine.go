// Package queue holds the court rules. It has no HTTP or database code.
// Engine is not safe for concurrent use: the caller must lock.
package queue

import (
	"errors"
	"slices"
)

var (
	ErrDuplicate = errors.New("team already registered")
	ErrNotFound  = errors.New("team not found")
	ErrNotReady  = errors.New("both teams must be checked in")
)

// With fewer teams the winner simply stays on.
const minTeamsForChampion = 5

type Team struct {
	ID        string
	Ready     bool // has 3 players
	Played    bool
	CheckedIn bool
	Streak    int
	Skips     int
}

type Engine struct {
	Court     [2]*Team
	New, Old  []*Team
	Champ     *Team
	rested    bool            // a game has finished since the champion left
	round     map[string]bool // old teams still waiting for a turn; nil = no round
	newBonus  bool            // next empty court takes 2 new teams
	teams     map[string]*Team
}

func New() *Engine { return &Engine{teams: map[string]*Team{}} }

func (e *Engine) Join(id string) error {
	if _, ok := e.teams[id]; ok {
		return ErrDuplicate
	}
	t := &Team{ID: id, Ready: true}
	e.teams[id] = t
	e.New = append(e.New, t)
	e.fill(true)
	e.settle()
	return nil
}

// SetReady keeps the team's place; unready teams are passed over.
func (e *Engine) SetReady(id string, ready bool) error {
	t, ok := e.teams[id]
	if !ok {
		return ErrNotFound
	}
	t.Ready = ready
	e.fill(true)
	e.settle()
	return nil
}

// CheckIn is called after another team has confirmed the arrival.
func (e *Engine) CheckIn(id string) error {
	i := e.slot(id)
	if i < 0 {
		return ErrNotFound
	}
	e.Court[i].CheckedIn = true
	return nil
}

// VotesNeeded is min(2, eligible voting teams). Zero means no vote is possible.
func VotesNeeded(eligible int) int { return max(0, min(2, eligible)) }

// Skip removes a called team that never checked in.
func (e *Engine) Skip(id string) error {
	i := e.slot(id)
	if i < 0 || e.Court[i].CheckedIn {
		return ErrNotFound
	}
	t := e.Court[i]
	e.Court[i] = nil
	t.Skips++
	e.fill(false) // others first
	if t.Skips >= 2 {
		delete(e.teams, t.ID)
		delete(e.round, t.ID)
	} else {
		e.enqueue(t)
	}
	e.fill(true)
	e.settle()
	return nil
}

// Finish records the game result.
func (e *Engine) Finish(loserID string) error {
	i := e.slot(loserID)
	if i < 0 {
		return ErrNotFound
	}
	loser, winner := e.Court[i], e.Court[1-i]
	if winner == nil || !loser.CheckedIn || !winner.CheckedIn {
		return ErrNotReady
	}
	if e.Champ != nil {
		e.rested = true
	}
	loser.Streak, loser.Played, winner.Played = 0, true, true
	loser.CheckedIn = false
	e.Court[i] = nil
	winner.Streak++
	if winner.Streak >= 2 && len(e.teams) >= minTeamsForChampion {
		winner.Streak, winner.CheckedIn = 0, false
		e.Court[1-i] = nil
		if e.Champ != nil { // previous champion was never ready
			e.enqueue(e.Champ)
		}
		e.Champ, e.rested = winner, false
		delete(e.round, winner.ID)
	}
	e.fill(false) // pick replacements before the loser rejoins
	e.enqueue(loser)
	e.fill(true)
	e.settle()
	return nil
}

func (e *Engine) slot(id string) int {
	for i, t := range e.Court {
		if t != nil && t.ID == id {
			return i
		}
	}
	return -1
}

func (e *Engine) enqueue(t *Team) {
	if t.Played {
		e.Old = append(e.Old, t)
	} else {
		e.New = append(e.New, t)
	}
}

func ready(q []*Team) (n int) {
	for _, t := range q {
		if t.Ready {
			n++
		}
	}
	return n
}

// take removes and returns the first ready team in q.
func (e *Engine) take(q *[]*Team) *Team {
	i := slices.IndexFunc(*q, func(t *Team) bool { return t.Ready })
	if i < 0 {
		return nil
	}
	t := (*q)[i]
	*q = slices.Delete(*q, i, i+1)
	delete(e.round, t.ID)
	return t
}

func (e *Engine) put(t *Team) {
	if t == nil {
		return
	}
	if e.Court[0] == nil {
		e.Court[0] = t
	} else {
		e.Court[1] = t
	}
}

func (e *Engine) full() bool { return e.Court[0] != nil && e.Court[1] != nil }

func (e *Engine) champWaiting() bool {
	return e.Champ != nil && e.Champ.Ready
}

func (e *Engine) callChamp() {
	e.put(e.Champ)
	e.Champ = nil
}

func (e *Engine) fill(allowResting bool) {
	if e.full() {
		return
	}
	empty := e.Court[0] == nil && e.Court[1] == nil
	if empty {
		n := ready(e.New) + ready(e.Old)
		if e.champWaiting() && (e.rested || allowResting) {
			n++
		}
		if n < 2 {
			return
		}
	}
	if e.champWaiting() && e.rested {
		e.callChamp()
		empty = false
	}
	if empty {
		switch {
		case e.newBonus && ready(e.New) >= 2:
			e.newBonus = false
			e.put(e.take(&e.New))
			e.put(e.take(&e.New))
		case ready(e.New) > 0 && ready(e.Old) > 0:
			e.put(e.take(&e.Old))
			e.put(e.take(&e.New))
		}
	}
	// Single slot, or only one kind left: old first, then new.
	for _, q := range []*[]*Team{&e.Old, &e.New} {
		for !e.full() && ready(*q) > 0 {
			e.put(e.take(q))
		}
	}
	// A resting champion plays only if nobody else can.
	if allowResting && !e.full() && e.champWaiting() {
		e.callChamp()
	}
}

// settle closes a finished old-team round and starts the next one.
func (e *Engine) settle() {
	if e.round != nil {
		for _, t := range e.Old {
			if t.Ready && e.round[t.ID] {
				return // someone is still waiting for a turn
			}
		}
		if len(e.New) > len(e.Old) {
			e.newBonus = true
		}
		e.round = nil
	}
	if len(e.Old) > 0 {
		e.round = map[string]bool{}
		for _, t := range e.Old {
			e.round[t.ID] = true
		}
	}
}
