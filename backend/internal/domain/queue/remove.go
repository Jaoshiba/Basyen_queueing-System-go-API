package queue

import "slices"

// IDs lists every registered team.
func (e *Engine) IDs() (out []string) {
	for id := range e.teams {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// Remove takes a team that is not on court out of the system.
func (e *Engine) Remove(id string) {
	if e.slot(id) >= 0 {
		return
	}
	same := func(t *Team) bool { return t.ID == id }
	e.New = slices.DeleteFunc(e.New, same)
	e.Old = slices.DeleteFunc(e.Old, same)
	if e.Champ != nil && e.Champ.ID == id {
		e.Champ = nil
	}
	delete(e.teams, id)
	delete(e.round, id)
	e.fill(true)
	e.settle()
}
