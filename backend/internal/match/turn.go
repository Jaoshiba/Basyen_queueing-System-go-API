package match

func (s *Service) Defer(id string) error {
	return s.do(func() error {
		if err := s.engine.Defer(id); err != nil {
			return err
		}
		s.endLoans([]string{id})
		return nil
	})
}

func (s *Service) Swap(id, other string) error {
	return s.do(func() error { return s.engine.Swap(id, other) })
}

// finish ends a game. Borrowed players leave, so a team that borrowed checks in again.
func (s *Service) finish(loser string) error {
	players := s.engine.View().Court
	if err := s.engine.Finish(loser); err != nil {
		return err
	}
	s.endLoans(players)
	return nil
}

func (s *Service) endLoans(ids []string) {
	if s.EndLoans == nil {
		return
	}
	for _, id := range s.EndLoans(ids) {
		s.engine.Uncheck(id)
	}
}
