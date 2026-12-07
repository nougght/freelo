package repository

import (
	"backend/internal/domain"
	"context"

	"github.com/google/uuid"
)

type NotificationRepository struct{ db db }

func (r *NotificationRepository) Create(ctx context.Context, userID uuid.UUID, notice domain.Notification) error {
	_, err := r.db.conn(ctx).Exec(ctx,
		"INSERT INTO notifications (user_id, actor_id, kind, subject, target_id) VALUES ($1, $2, $3, $4, $5)",
		userID, notice.ActorID, notice.Kind, notice.Subject, notice.TargetID)
	return err
}

func (r *NotificationRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Notification, error) {
	return collectRows[domain.Notification](r.db.conn(ctx).Query(ctx, `
		SELECT id, actor_id, kind, subject, target_id, created_at, read_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 50`, userID))
}

func (r *NotificationRepository) Unread(ctx context.Context, userID uuid.UUID) (int64, error) {
	type unread struct{ Count int64 }
	value, err := collectOne[unread](r.db.conn(ctx).Query(ctx,
		"SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL", userID))
	return value.Count, err
}

func (r *NotificationRepository) MarkRead(ctx context.Context, userID, id uuid.UUID) error {
	found, err := r.db.conn(ctx).Exec(ctx,
		"UPDATE notifications SET read_at = COALESCE(read_at, now()) WHERE user_id = $1 AND id = $2", userID, id)
	if err == nil && found.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.conn(ctx).Exec(ctx,
		"UPDATE notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL", userID)
	return err
}
