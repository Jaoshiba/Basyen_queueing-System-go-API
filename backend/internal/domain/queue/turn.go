package queue

import (
	"errors"
	"slices"
)

var ErrNoNext = errors.New("ไม่มีทีมต่อจากนี้ในคิวเดียวกัน")

// Defer lets the next team of the same queue play first, with no penalty.
func (e *Engine) Defer(id string) error {
	if i := e.slot(id); i >= 0 {
		t := e.Court[i]
		if t.CheckedIn {
			return ErrNotReady
		}
		q := &e.New
		if t.Played {
			q = &e.Old
		}
		next := e.take(q)
		if next == nil {
			return ErrNoNext
		}
		e.Court[i] = next
		*q = slices.Insert(*q, 0, t)
		return nil
	}
	for _, q := range [][]*Team{e.New, e.Old} {
		if i := slices.IndexFunc(q, func(t *Team) bool { return t.ID == id }); i >= 0 {
			if i+1 >= len(q) {
				return ErrNoNext
			}
			q[i], q[i+1] = q[i+1], q[i]
			return nil
		}
	}
	return ErrNotFound
}

// Swap trades places with a team further back in the same queue.
func (e *Engine) Swap(id, other string) error {
	for _, q := range [][]*Team{e.New, e.Old} {
		i := slices.IndexFunc(q, func(t *Team) bool { return t.ID == id })
		j := slices.IndexFunc(q, func(t *Team) bool { return t.ID == other })
		if i >= 0 && j > i {
			q[i], q[j] = q[j], q[i]
			return nil
		}
	}
	return ErrNoNext
}

// Uncheck makes a team on court check in again.
func (e *Engine) Uncheck(id string) {
	if i := e.slot(id); i >= 0 {
		e.Court[i].CheckedIn = false
	}
}
