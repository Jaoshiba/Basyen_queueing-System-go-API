package httpapi

import (
	"testing"
	"time"
)

func TestLimiterResetsEachMinute(t *testing.T) {
	l, now := &limiter{}, time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	for range perMinute {
		if !l.allow("a", now) {
			t.Fatal("blocked too early")
		}
	}
	if l.allow("a", now) || !l.allow("b", now) || !l.allow("a", now.Add(time.Minute)) {
		t.Fatal("wrong limit")
	}
}
