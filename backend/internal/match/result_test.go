package match

import (
	"slices"
	"testing"
)

func TestResultVoteAndAdminRemove(t *testing.T) {
	s := New()
	for _, id := range []string{"1", "2", "3", "4"} {
		s.Join(id)
	}
	s.CheckIn("1")
	s.CheckIn("2")
	if s.VoteResult("2", "1") != ErrBadVoter {
		t.Fatal("a playing team must not vote")
	}
	s.VoteResult("2", "3")
	if !slices.Contains(s.State().Court, "2") {
		t.Fatal("ended with one vote")
	}
	s.VoteResult("2", "4")
	if c := s.State().Court; !slices.Equal(c, []string{"1", "3"}) {
		t.Fatalf("court = %v", c)
	}
	if err := s.AdminRemove("3"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(s.State().Court, "3") {
		t.Fatal("team 3 should be gone")
	}
}
