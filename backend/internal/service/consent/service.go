// Package consent manages granular, versioned GDPR permissions and their
// consequences for waiting intros.
package consent

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for consents.
type Store interface {
	ListConsents(ctx context.Context, userID uuid.UUID) ([]domain.Consent, error)
	GrantConsent(ctx context.Context, c domain.Consent) error
	RevokeConsent(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType, now time.Time) (bool, error)
	ApplyConsentRevocation(ctx context.Context, userID uuid.UUID, now time.Time) error
	HasRequiredConsents(ctx context.Context, userID uuid.UUID, types []domain.ConsentType, policyVersion string) (bool, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Service implements consent use cases.
type Service struct {
	store         Store
	policyVersion string
	now           func() time.Time
	newID         func() uuid.UUID
}

// NewService wires a consent service.
func NewService(store Store, policyVersion string) *Service {
	return &Service{store: store, policyVersion: policyVersion, now: time.Now, newID: uuid.New}
}

// List returns the latest record per consent type.
func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Consent, error) {
	return s.store.ListConsents(ctx, userID)
}

// Status builds a complete catalog with effective state.
func (s *Service) Status(ctx context.Context, userID uuid.UUID) ([]domain.ConsentStatus, error) {
	consents, err := s.store.ListConsents(ctx, userID)
	if err != nil {
		return nil, err
	}
	latest := make(map[domain.ConsentType]domain.Consent)
	for _, c := range consents {
		latest[c.Type] = c
	}
	types := []domain.ConsentType{
		domain.ConsentProfileProcessing,
		domain.ConsentNetworkProcessing,
		domain.ConsentEmailNotifications,
		domain.ConsentProfileDiscoverability,
	}
	statuses := make([]domain.ConsentStatus, 0, len(types))
	for _, consentType := range types {
		status := domain.ConsentStatus{Type: consentType, Required: consentType.Required()}
		if c, ok := latest[consentType]; ok {
			status.PolicyVersion = c.PolicyVersion
			status.Active = c.Active()
			granted := c.GrantedAt
			status.GrantedAt = &granted
			status.RevokedAt = c.RevokedAt
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

// Grant records a new consent for the current policy version.
func (s *Service) Grant(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType, source string) (domain.Consent, error) {
	if !domain.ValidConsentType(consentType) {
		return domain.Consent{}, domain.NewError(domain.CodeValidation)
	}
	if source != "onboarding" && source != "settings" {
		source = "settings"
	}
	now := s.now().UTC()
	c := domain.Consent{
		ID: s.newID(), UserID: userID, Type: consentType,
		PolicyVersion: s.policyVersion, GrantedAt: now, Source: source,
	}
	if err := s.store.GrantConsent(ctx, c); err != nil {
		return domain.Consent{}, err
	}
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &userID, Action: "consent.granted",
		EntityType: "consent", EntityID: c.ID, CreatedAt: now,
		Metadata: map[string]string{"type": string(consentType), "version": s.policyVersion},
	})
	return c, nil
}

// Revoke withdraws a consent and cancels affected waiting intros.
func (s *Service) Revoke(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType) error {
	if !domain.ValidConsentType(consentType) {
		return domain.NewError(domain.CodeValidation)
	}
	now := s.now().UTC()
	if _, err := s.store.RevokeConsent(ctx, userID, consentType, now); err != nil {
		return err
	}
	if err := s.store.ApplyConsentRevocation(ctx, userID, now); err != nil {
		return err
	}
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &userID, Action: "consent.revoked",
		EntityType: "user", EntityID: userID, CreatedAt: now,
		Metadata: map[string]string{"type": string(consentType)},
	})
	return nil
}

// HasRequired reports whether both matching consents are active.
func (s *Service) HasRequired(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.store.HasRequiredConsents(ctx, userID, domain.RequiredConsentTypes, s.policyVersion)
}

// PolicyVersion exposes the current version for the API.
func (s *Service) PolicyVersion() string { return s.policyVersion }
