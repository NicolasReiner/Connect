// Package matching implements the explainable MVP matcher: skill aliases,
// weighted scoring and exactly one best mutual contact.
package matching

import (
	"context"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store provides the read models needed for matching.
type Store interface {
	CountActiveMembers(ctx context.Context, communityID uuid.UUID) (int, error)
	SearchSkills(ctx context.Context, query string, limit int) ([]domain.Skill, error)
	LoadTargetProfiles(ctx context.Context, communityID, requesterID, requestID uuid.UUID,
		excluded []uuid.UUID, policyVersion string, now time.Time, maxOpenIntros int) ([]domain.TargetProfile, error)
	ListAttemptedTargets(ctx context.Context, requestID uuid.UUID) ([]uuid.UUID, error)
	ListRecentlyRejectedTargets(ctx context.Context, requesterID uuid.UUID, since time.Time) ([]uuid.UUID, error)
}

// Config is the injected matching configuration.
type Config struct {
	Policy        domain.MatchingPolicy
	PolicyVersion string
	MaxOpenIntros int
}

// Service orchestrates loading, scoring and deterministic selection.
type Service struct {
	store Store
	cfg   Config
	now   func() time.Time
}

// NewService wires the matcher.
func NewService(store Store, cfg Config) *Service {
	return &Service{store: store, cfg: cfg, now: time.Now}
}

// SetClock injects a deterministic clock for tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Input describes one matching attempt.
type Input struct {
	RequesterID uuid.UUID
	CommunityID uuid.UUID
	RequestID   uuid.UUID
	Text        string
}

// Match returns the single best proposal or nil when no warm path exists.
func (s *Service) Match(ctx context.Context, input Input) (*domain.MatchResult, error) {
	now := s.now().UTC()
	size, err := s.store.CountActiveMembers(ctx, input.CommunityID)
	if err != nil {
		return nil, err
	}
	if size < s.cfg.Policy.MinCommunitySize {
		return nil, domain.NewError(domain.CodeCommunitySmall)
	}
	excluded, err := s.excludedTargets(ctx, input)
	if err != nil {
		return nil, err
	}
	catalog, err := s.store.SearchSkills(ctx, "", 5000)
	if err != nil {
		return nil, err
	}
	targets, err := s.store.LoadTargetProfiles(ctx, input.CommunityID, input.RequesterID,
		input.RequestID, excluded, s.cfg.PolicyVersion, now, s.cfg.MaxOpenIntros)
	if err != nil {
		return nil, err
	}
	return domain.RankCandidates(domain.MatchInput{
		RequestID: input.RequestID, RequesterID: input.RequesterID,
		CommunityID: input.CommunityID, Text: input.Text, Now: now,
		Targets: targets, Catalog: catalog,
	}, s.cfg.Policy), nil
}

func (s *Service) excludedTargets(ctx context.Context, input Input) ([]uuid.UUID, error) {
	attempted, err := s.store.ListAttemptedTargets(ctx, input.RequestID)
	if err != nil {
		return nil, err
	}
	since := s.now().UTC().Add(-s.cfg.Policy.RejectedCooldown)
	rejected, err := s.store.ListRecentlyRejectedTargets(ctx, input.RequesterID, since)
	if err != nil {
		return nil, err
	}
	seen := make(map[uuid.UUID]bool, len(attempted)+len(rejected))
	result := make([]uuid.UUID, 0, len(attempted)+len(rejected))
	for _, id := range append(attempted, rejected...) {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result, nil
}
