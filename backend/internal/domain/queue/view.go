package queue

// View is a read-only copy of the state for clients.
type View struct {
	Court []string `json:"court"`
	New   []string `json:"newQueue"`
	Old   []string `json:"oldQueue"`
	Champ     string   `json:"champ"`
	CheckedIn []string `json:"checkedIn"`
}

func ids(q []*Team) []string {
	out := []string{}
	for _, t := range q {
		if t != nil {
			out = append(out, t.ID)
		}
	}
	return out
}

func (e *Engine) View() View {
	v := View{Court: ids(e.Court[:]), New: ids(e.New), Old: ids(e.Old), CheckedIn: []string{}}
	for _, t := range e.Court {
		if t != nil && t.CheckedIn {
			v.CheckedIn = append(v.CheckedIn, t.ID)
		}
	}
	if e.Champ != nil {
		v.Champ = e.Champ.ID
	}
	return v
}
