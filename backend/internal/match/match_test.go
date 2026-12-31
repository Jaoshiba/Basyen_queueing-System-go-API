package match

import (
	"slices"
	"testing"
	"time"
)

func TestOneVoteSkipsAfterTimeout(t *testing.T) {
	now := time.Now()
	s := New()
	s.now = func() time.Time { return now }
	for _, id := range []string{"A", "B", "C"} {
		s.Join(id)
	}
	if err := s.VoteSkip("B", "A"); err != ErrTooEarly {
		t.Fatalf("got %v, want ErrTooEarly", err)
	}
	now = now.Add(31 * time.Second)
	s.VoteSkip("B", "A")
	if !slices.Contains(s.State().Court, "C") {
		t.Fatalf("court = %v, want C", s.State().Court)
	}
}
