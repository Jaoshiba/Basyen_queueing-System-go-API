package queue

import "slices"

// Kick removes a team wherever it is, including from the court.
func (e *Engine) Kick(id string) error {
	if !e.Has(id) {
		return ErrNotFound
	}
	if i := e.slot(id); i >= 0 {
		e.Court[i] = nil
	}
	e.Remove(id)
	return nil
}

// Front moves a queued team to the head of its queue.
func (e *Engine) Front(id string) error {
	for _, q := range []*[]*Team{&e.New, &e.Old} {
		if i := slices.IndexFunc(*q, func(t *Team) bool { return t.ID == id }); i >= 0 {
			t := (*q)[i]
			*q = slices.Insert(slices.Delete(*q, i, i+1), 0, t)
			return nil
		}
	}
	return ErrNotFound
}
