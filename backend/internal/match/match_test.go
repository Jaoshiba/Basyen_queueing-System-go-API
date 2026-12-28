package match

import (
	"slices"
	"testing"
	"time"
)

func TestSkipNeedsTimeoutAndTwoVotes(t *testing.T) {
	now := time.Now()
	s := New()
	s.now = func() time.Time { return now }
	for _, id := range []string{"A", "B", "C"} {
		s.Join(id)
	}
	if err := s.VoteSkip("B", "A"); err != ErrTooEarly {
		t.Fatalf("got %v, want ErrTooEarly", err)
	}
	now = now.Add(61 * time.Second)
	s.VoteSkip("B", "A")
	s.VoteSkip("B", "A") // same team counts once
	if !slices.Contains(s.State().Court, "B") {
		t.Fatal("skipped with one vote")
	}
	s.VoteSkip("B", "C")
	if !slices.Contains(s.State().Court, "C") {
		t.Fatalf("court = %v, want C", s.State().Court)
	}
}
