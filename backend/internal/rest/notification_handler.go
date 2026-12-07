package rest

import (
	"backend/internal/rest/gen"
	"backend/internal/service"
	"context"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func (h *NotificationHandler) ListNotifications(ctx context.Context, _ gen.ListNotificationsRequestObject) (gen.ListNotificationsResponseObject, error) {
	items, unread, err := h.service.List(ctx, currentUserID(ctx))
	if err != nil {
		return nil, err
	}
	result := gen.ListNotifications200JSONResponse{Unread: unread, Items: make([]gen.Notification, 0, len(items))}
	for _, item := range items {
		result.Items = append(result.Items, gen.Notification{
			Id: item.ID, ActorId: item.ActorID, Kind: gen.NotificationKind(item.Kind), Subject: item.Subject, TargetId: item.TargetID,
			CreatedAt: item.CreatedAt, ReadAt: item.ReadAt,
		})
	}
	return result, nil
}

func (h *NotificationHandler) MarkNotificationRead(ctx context.Context, request gen.MarkNotificationReadRequestObject) (gen.MarkNotificationReadResponseObject, error) {
	if err := h.service.MarkRead(ctx, currentUserID(ctx), request.Id); err != nil {
		return nil, err
	}
	return gen.MarkNotificationRead204Response{}, nil
}

func (h *NotificationHandler) MarkAllNotificationsRead(ctx context.Context, _ gen.MarkAllNotificationsReadRequestObject) (gen.MarkAllNotificationsReadResponseObject, error) {
	if err := h.service.MarkAllRead(ctx, currentUserID(ctx)); err != nil {
		return nil, err
	}
	return gen.MarkAllNotificationsRead204Response{}, nil
}
