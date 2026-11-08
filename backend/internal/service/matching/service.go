// Package matching implements the explainable matcher. It ranks targets by
// semantic similarity from a local embedding model and falls back to the
// keyword matcher when no model is configured or reachable.
package matching

import (
	"context"
	"log/slog"
	"math"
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

// Embedder turns texts into vectors, one per input, in input order.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// Config is the injected matching configuration.
type Config struct {
	Policy        domain.MatchingPolicy
	PolicyVersion string
	MaxOpenIntros int
}

// Service orchestrates loading, scoring and deterministic selection.
type Service struct {
	store    Store
	embedder Embedder
	cfg      Config
	logger   *slog.Logger
	now      func() time.Time
}

// NewService wires the matcher. A nil embedder selects the keyword matcher.
func NewService(store Store, embedder Embedder, cfg Config, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{store: store, embedder: embedder, cfg: cfg, logger: logger, now: time.Now}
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
	matchInput, err := s.load(ctx, input)
	if err != nil {
		return nil, err
	}
	if s.embedder == nil || len(matchInput.Targets) == 0 {
		return domain.RankCandidates(matchInput, s.cfg.Policy), nil
	}
	signals, err := s.semanticSignals(ctx, matchInput)
	if err != nil {
		// Matching must keep working if the local model is down; the keyword
		// matcher is less forgiving but still correct.
		s.logger.Warn("embedding unavailable, using keyword matcher", "error", err.Error())
		return domain.RankCandidates(matchInput, s.cfg.Policy), nil
	}
	return domain.RankSemantic(matchInput, signals, s.cfg.Policy), nil
}

func (s *Service) load(ctx context.Context, input Input) (domain.MatchInput, error) {
	now := s.now().UTC()
	size, err := s.store.CountActiveMembers(ctx, input.CommunityID)
	if err != nil {
		return domain.MatchInput{}, err
	}
	if size < s.cfg.Policy.MinCommunitySize {
		return domain.MatchInput{}, domain.NewError(domain.CodeCommunitySmall)
	}
	excluded, err := s.excludedTargets(ctx, input)
	if err != nil {
		return domain.MatchInput{}, err
	}
	catalog, err := s.store.SearchSkills(ctx, "", 5000)
	if err != nil {
		return domain.MatchInput{}, err
	}
	targets, err := s.store.LoadTargetProfiles(ctx, input.CommunityID, input.RequesterID,
		input.RequestID, excluded, s.cfg.PolicyVersion, now, s.cfg.MaxOpenIntros)
	if err != nil {
		return domain.MatchInput{}, err
	}
	return domain.MatchInput{
		RequestID: input.RequestID, RequesterID: input.RequesterID,
		CommunityID: input.CommunityID, Text: input.Text, Now: now,
		Targets: targets, Catalog: catalog,
	}, nil
}

// semanticSignals embeds the request, every profile field and every
// distinct skill name in a single batch and derives the similarities.
func (s *Service) semanticSignals(ctx context.Context, input domain.MatchInput) (map[uuid.UUID]domain.SemanticSignals, error) {
	texts := []string{input.Text}
	fieldIndex := make(map[uuid.UUID][]int, len(input.Targets))
	for _, target := range input.Targets {
		for _, field := range domain.ProfileFields(target) {
			fieldIndex[target.UserID] = append(fieldIndex[target.UserID], len(texts))
			texts = append(texts, field)
		}
	}
	skillIndex := make(map[string]int)
	for _, target := range input.Targets {
		for _, skill := range target.Skills {
			if _, seen := skillIndex[skill.Name]; !seen {
				skillIndex[skill.Name] = len(texts)
				texts = append(texts, skill.Name)
			}
		}
	}
	vectors, err := s.embedder.Embed(ctx, texts)
	if err != nil {
		return nil, err
	}
	if len(vectors) != len(texts) {
		return nil, errVectorCount
	}
	query := vectors[0]
	skillSimilarity := make(map[string]float64, len(skillIndex))
	for name, idx := range skillIndex {
		skillSimilarity[name] = domain.CosineSimilarity(query, vectors[idx])
	}
	signals := make(map[uuid.UUID]domain.SemanticSignals, len(input.Targets))
	for _, target := range input.Targets {
		best := 0.0
		for _, idx := range fieldIndex[target.UserID] {
			best = math.Max(best, domain.CosineSimilarity(query, vectors[idx]))
		}
		signals[target.UserID] = domain.SemanticSignals{Relevance: best, SkillSimilarity: skillSimilarity}
	}
	return signals, nil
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
