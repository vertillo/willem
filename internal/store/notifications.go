package store

import (
	"context"
	"database/sql"
	"time"

	"willem/internal/library"
)

type Notification struct {
	Sequence    int64     `json:"sequence"`
	JobID       string    `json:"jobId"`
	Kind        string    `json:"kind"`
	Status      string    `json:"status"`
	CompletedAt time.Time `json:"completedAt"`
	Completed   int       `json:"completed"`
	Total       int       `json:"total"`
	Message     string    `json:"message"`
}

type NotificationPage struct {
	Items      []Notification `json:"items"`
	Unread     int            `json:"unread"`
	Latest     int64          `json:"latest"`
	NextBefore int64          `json:"nextBefore"`
}

const unreadNotifications = `SELECT count(*) FROM notifications
	WHERE sequence > (SELECT through FROM notification_reads WHERE id=1)`

func (s *Store) Notifications(ctx context.Context, before int64, limit int) (NotificationPage, error) {
	page := NotificationPage{Items: []Notification{}}
	if before < 0 || limit < 0 || limit > 100 {
		return page, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(max(sequence),0), ("+unreadNotifications+") FROM notifications").
		Scan(&page.Latest, &page.Unread); err != nil || limit == 0 {
		return page, err
	}
	if before == 0 {
		before = page.Latest + 1
	}
	rows, err := tx.QueryContext(ctx, `SELECT n.sequence, j.id, CASE j.kind WHEN 'changes' THEN 'move' ELSE j.kind END,
		j.status, n.completed_at, j.completed, j.total, j.message
		FROM notifications n JOIN jobs j ON j.id=n.job_id
		WHERE n.sequence < ? ORDER BY n.sequence DESC LIMIT ?`, before, limit+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(page.Items) == limit {
			page.NextBefore = page.Items[limit-1].Sequence
			break
		}
		var item Notification
		var completedAt int64
		if err := rows.Scan(&item.Sequence, &item.JobID, &item.Kind, &item.Status, &completedAt,
			&item.Completed, &item.Total, &item.Message); err != nil {
			return page, err
		}
		item.CompletedAt = time.Unix(completedAt, 0).UTC()
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}

func (s *Store) ReadNotifications(ctx context.Context, through int64) (int, error) {
	if through < 0 {
		return 0, library.ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	update, err := tx.ExecContext(ctx, `UPDATE notification_reads SET through=max(through, ?)
		WHERE id=1 AND ? <= (SELECT COALESCE(max(sequence),0) FROM notifications)`, through, through)
	if err != nil {
		return 0, err
	}
	changed, err := update.RowsAffected()
	if err != nil {
		return 0, err
	}
	if changed == 0 {
		return 0, library.ErrInvalid
	}
	var unread int
	if err := tx.QueryRowContext(ctx, unreadNotifications).Scan(&unread); err != nil {
		return 0, err
	}
	return unread, tx.Commit()
}
