package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"

	"github.com/google/uuid"
)

type NotificationWriter interface {
	Create(context.Context, uuid.UUID, domain.Notification) error
}

type NotificationRepository interface {
	List(context.Context, uuid.UUID) ([]domain.Notification, error)
	Unread(context.Context, uuid.UUID) (int64, error)
	MarkRead(context.Context, uuid.UUID, uuid.UUID) error
	MarkAllRead(context.Context, uuid.UUID) error
}

type NotificationService struct {
	notifications NotificationRepository
}

func (s *NotificationService) List(ctx context.Context, userID uuid.UUID) ([]domain.Notification, int64, error) {
	items, err := s.notifications.List(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.notifications.Unread(ctx, userID)
	return items, count, err
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, id uuid.UUID) error {
	err := s.notifications.MarkRead(ctx, userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return errResourceNotFound
	}
	return err
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	return s.notifications.MarkAllRead(ctx, userID)
}
