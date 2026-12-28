package match

import (
	"errors"
	"slices"
	"time"

	"basyen/internal/domain/queue"
)

var (
	ErrLocked = errors.New("ทีมอยู่ในสนาม แก้สมาชิกไม่ได้")
	ErrBanned = errors.New("ทีมถูกเอาออกแล้ว เข้าคิวได้ใหม่พรุ่งนี้")
	ErrSelf   = errors.New("ต้องให้ทีมอื่นยืนยัน")
)

// The day changes at 04:00 Thai time, so late games are not cut off.
var thai = time.FixedZone("ICT", 7*60*60)

func dayOf(t time.Time) string { return t.In(thai).Add(-4 * time.Hour).Format(time.DateOnly) }

// Tick clears teams and queues when a new day starts. reset deletes stored teams.
func (s *Service) Tick(reset func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	today := dayOf(s.now())
	if s.day == today {
		return nil
	}
	if err := reset(); err != nil {
		return err
	}
	s.engine = queue.New()
	clear(s.deadline)
	clear(s.votes)
	clear(s.arrived)
	clear(s.banned)
	clear(s.results)
	s.day = today
	if s.store == nil {
		return nil
	}
	data, err := s.encode()
	if err != nil {
		return err
	}
	return s.store.Save(data)
}

// Enter puts the team returned by check into the queue.
func (s *Service) Enter(check func() (string, error)) error {
	return s.do(func() error {
		id, err := check()
		if err != nil {
			return err
		}
		if s.banned[id] {
			return ErrBanned
		}
		return s.engine.Join(id)
	})
}

// Locked runs a roster change only while the team is not on court.
func (s *Service) Locked(id string, change func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.Contains(s.engine.View().Court, id) {
		return ErrLocked
	}
	return change()
}

// Refresh applies member counts: disbanded teams leave, short teams wait.
func (s *Service) Refresh(counts func() (map[string]int, error)) error {
	return s.do(func() error {
		n, err := counts()
		if err != nil {
			return err
		}
		for _, id := range s.engine.IDs() {
			if c, ok := n[id]; ok {
				if err := s.engine.SetReady(id, c >= 3); err != nil {
					return err
				}
			} else {
				s.engine.Remove(id)
			}
		}
		return nil
	})
}

// Arrive is the called team saying it is here.
func (s *Service) Arrive(id string) error {
	return s.do(func() error {
		if _, ok := s.deadline[id]; !ok {
			return queue.ErrNotFound
		}
		s.arrived[id] = true
		return nil
	})
}

// Confirm is another team agreeing that the arrival is real.
func (s *Service) Confirm(target, by string) error {
	return s.do(func() error {
		if target == by || !s.engine.Has(by) {
			return ErrSelf
		}
		if !s.arrived[target] {
			return queue.ErrNotFound
		}
		return s.engine.CheckIn(target)
	})
}
