// Package notification exposes the in-app notification center.
package notification

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for notifications.
type Store interface {
	ListNotifications(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.Notification, error)
	MarkNotificationRead(ctx context.Context, id, userID uuid.UUID, now time.Time) error
	CountUnreadNotifications(ctx context.Context, userID uuid.UUID) (int, error)
}

// Service implements notification use cases.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService wires a notification service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// List returns notifications newest first.
func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int, before *time.Time) ([]domain.Notification, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	return s.store.ListNotifications(ctx, userID, limit, before)
}

// MarkRead marks one owned notification as read.
func (s *Service) MarkRead(ctx context.Context, userID, id uuid.UUID) error {
	return s.store.MarkNotificationRead(ctx, id, userID, s.now().UTC())
}

// Unread returns the badge count.
func (s *Service) Unread(ctx context.Context, userID uuid.UUID) (int, error) {
	return s.store.CountUnreadNotifications(ctx, userID)
}
