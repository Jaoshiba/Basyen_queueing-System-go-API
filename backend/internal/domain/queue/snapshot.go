package queue

import "encoding/json"

type snapshot struct {
	Court    [2]*Team
	New, Old []*Team
	Champ    *Team
	Rested   bool
	Round    map[string]bool
	NewBonus bool
}

// Snapshot serialises the whole engine state.
func (e *Engine) Snapshot() ([]byte, error) {
	return json.Marshal(snapshot{e.Court, e.New, e.Old, e.Champ, e.rested, e.round, e.newBonus})
}

// Restore rebuilds an engine from Snapshot output.
func Restore(data []byte) (*Engine, error) {
	var s snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	e := &Engine{
		Court: s.Court, New: s.New, Old: s.Old, Champ: s.Champ,
		rested: s.Rested, round: s.Round, newBonus: s.NewBonus,
		teams: map[string]*Team{},
	}
	all := append([]*Team{s.Court[0], s.Court[1], s.Champ}, s.New...)
	for _, t := range append(all, s.Old...) {
		if t != nil {
			e.teams[t.ID] = t
		}
	}
	return e, nil
}
