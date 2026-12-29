package team

import "context"

// AddFeedback saves the message, at most one per user per minute.
// It returns how many messages arrived in the last 24 hours.
func (s *Service) AddFeedback(ctx context.Context, user int64, message string) (today int, err error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO feedback (user_id, message)
		SELECT $1::bigint, $2::text WHERE NOT EXISTS (
			SELECT 1 FROM feedback WHERE user_id = $1 AND created_at > now() - interval '1 minute')`,
		user, message)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, err
	} else if n == 0 {
		return 0, Error("เพิ่งส่งไป รอ 1 นาทีแล้วส่งใหม่")
	}
	err = s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM feedback WHERE created_at > now() - interval '24 hours'`).Scan(&today)
	return today, err
}
