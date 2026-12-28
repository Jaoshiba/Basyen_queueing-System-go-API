package match

import (
	"testing"
	"time"
)

func TestConfirmAndDailyReset(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, thai)
	s := New()
	s.now = func() time.Time { return now }
	noop := func() error { return nil }
	s.Tick(noop)
	s.Join("1")
	s.Join("2")
	s.Arrive("1")
	if s.Confirm("1", "1") != ErrSelf {
		t.Fatal("a team must not confirm itself")
	}
	if err := s.Confirm("1", "2"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(24 * time.Hour)
	s.Tick(noop)
	if len(s.State().Court) != 0 {
		t.Fatal("new day must be empty")
	}
}
