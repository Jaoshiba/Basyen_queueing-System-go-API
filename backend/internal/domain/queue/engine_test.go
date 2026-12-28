package queue

import "testing"

func setup(ids ...string) *Engine {
	e := New()
	for _, id := range ids {
		e.Join(id)
	}
	return e
}

func play(t *testing.T, e *Engine, loser string) {
	t.Helper()
	for _, c := range e.Court {
		if c != nil {
			e.CheckIn(c.ID)
		}
	}
	if err := e.Finish(loser); err != nil {
		t.Fatal(err)
	}
}

func court(t *testing.T, e *Engine, a, b string) {
	t.Helper()
	got := map[string]bool{}
	for _, c := range e.Court {
		if c != nil {
			got[c.ID] = true
		}
	}
	if !got[a] || !got[b] {
		t.Fatalf("court = %v, want %s and %s", got, a, b)
	}
}

func TestSingleLossCallsNewWhenNoOtherOld(t *testing.T) {
	e := setup("A", "B", "C")
	play(t, e, "B")
	court(t, e, "A", "C")
}

func TestSingleLossCallsOldFirst(t *testing.T) {
	e := setup("A", "B", "C", "D")
	play(t, e, "B") // A-C
	play(t, e, "A") // C stays, B (old) before D (new)
	court(t, e, "C", "B")
}

func TestChampionLeavesThenReturnsFirst(t *testing.T) {
	e := setup("A", "B", "C", "D", "E")
	play(t, e, "B") // A-C
	play(t, e, "C") // A champion; B (old) + D (new)
	court(t, e, "B", "D")
	play(t, e, "D") // champion called first
	court(t, e, "B", "A")
}

func TestOnlyTwoTeamsRematch(t *testing.T) {
	e := setup("A", "B")
	play(t, e, "B")
	play(t, e, "B")
	court(t, e, "A", "B")
}

func TestNewBonusOnEmptyCourt(t *testing.T) {
	e := setup("A", "B", "C", "D", "E", "F")
	e.newBonus = true
	e.Court = [2]*Team{}
	e.Old = []*Team{{ID: "X", Ready: true, Played: true}}
	e.fill(true)
	court(t, e, "C", "D")
}

func TestSkipTwiceRemoves(t *testing.T) {
	e := setup("A", "B", "C")
	if err := e.Skip("B"); err != nil {
		t.Fatal(err)
	}
	court(t, e, "A", "C")
	e.Skip("C") // B returns
	e.Skip("B")
	if _, ok := e.teams["B"]; ok {
		t.Fatal("B should be removed")
	}
}
