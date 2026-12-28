package match

import (
	"errors"
	"slices"
	"testing"
)

type memory struct {
	data []byte
	fail bool
}

func (m *memory) Load() ([]byte, error) { return m.data, nil }

func (m *memory) Save(d []byte) error {
	if m.fail {
		return errors.New("db down")
	}
	m.data = d
	return nil
}

func TestStateSurvivesRestartAndRollsBack(t *testing.T) {
	m := &memory{}
	s, _ := Open(m)
	for _, id := range []string{"A", "B", "C"} {
		s.Join(id)
	}
	s, err := Open(m)
	if err != nil {
		t.Fatal(err)
	}
	st := s.State()
	if !slices.Equal(st.Court, []string{"A", "B"}) || !slices.Equal(st.New, []string{"C"}) {
		t.Fatalf("restored %+v", st.View)
	}
	m.fail = true
	if s.Join("D") == nil || len(s.State().New) != 1 {
		t.Fatal("failed save must not change the state")
	}
}
