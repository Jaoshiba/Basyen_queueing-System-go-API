package match

import (
	"errors"

	"basyen/internal/domain/queue"
)

var ErrNotPlaying = errors.New("ยังไม่มีเกมที่โหวตผลได้")

func (s *Service) playing() bool {
	v := s.engine.View()
	return len(v.Court) == 2 && len(v.CheckedIn) == 2
}

// VoteResult lets a team outside the game say which team lost.
func (s *Service) VoteResult(loser, voter string) error {
	return s.do(func() error {
		court := s.engine.View().Court
		if !s.playing() || (loser != court[0] && loser != court[1]) {
			return ErrNotPlaying
		}
		if voter == court[0] || voter == court[1] || !s.engine.Has(voter) {
			return ErrBadVoter
		}
		s.results[voter] = loser // one vote per team, may be changed
		n := 0
		for _, l := range s.results {
			if l == loser {
				n++
			}
		}
		if n < queue.VotesNeeded(s.engine.Teams()-2) {
			return nil
		}
		clear(s.results)
		return s.engine.Finish(loser)
	})
}

// AdminFinish ends the game even if a team never checked in.
func (s *Service) AdminFinish(loser string) error {
	return s.do(func() error {
		court := s.engine.View().Court
		if len(court) != 2 || (loser != court[0] && loser != court[1]) {
			return ErrNotPlaying
		}
		for _, id := range court {
			if err := s.engine.CheckIn(id); err != nil {
				return err
			}
		}
		clear(s.results)
		return s.engine.Finish(loser)
	})
}

func (s *Service) AdminCheckIn(id string) error { return s.CheckIn(id) }

// AdminRemove takes a team out of the court or queue.
func (s *Service) AdminRemove(id string) error {
	return s.do(func() error {
		clear(s.results)
		return s.engine.Kick(id)
	})
}

func (s *Service) AdminFront(id string) error {
	return s.do(func() error { return s.engine.Front(id) })
}

func (s *Service) AdminUnban(id string) error {
	return s.do(func() error {
		delete(s.banned, id)
		return nil
	})
}
