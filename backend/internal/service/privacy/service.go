// Package privacy implements GDPR self-service export and account deletion.
package privacy

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for privacy operations.
type Store interface {
	ExportUserData(ctx context.Context, userID uuid.UUID, now time.Time) (domain.UserExport, error)
	AnonymizeAccount(ctx context.Context, userID uuid.UUID, now time.Time) error
}

// Service implements privacy use cases.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService wires a privacy service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Export returns the complete typed JSON export.
func (s *Service) Export(ctx context.Context, userID uuid.UUID) (domain.UserExport, error) {
	return s.store.ExportUserData(ctx, userID, s.now().UTC())
}

// Delete anonymizes the account and all personal data.
func (s *Service) Delete(ctx context.Context, userID uuid.UUID) error {
	return s.store.AnonymizeAccount(ctx, userID, s.now().UTC())
}
