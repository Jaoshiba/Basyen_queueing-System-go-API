package queue

import "testing"

func TestDeferAndSwap(t *testing.T) {
	e := setup("A", "B", "C", "D", "E")
	if err := e.Defer("B"); err != nil {
		t.Fatal(err)
	}
	court(t, e, "A", "C")
	if e.New[0].ID != "B" {
		t.Fatal("B should be next")
	}
	if err := e.Swap("B", "E"); err != nil || e.New[0].ID != "E" {
		t.Fatal("swap failed", err)
	}
}
