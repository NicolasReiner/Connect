// Package profile owns editable profile data, skills, interests and member
// discovery within a community.
package profile

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for profiles.
type Store interface {
	GetProfileBundle(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error)
	UpsertProfile(ctx context.Context, p domain.Profile) error
	ReplaceSkills(ctx context.Context, userID uuid.UUID, skills []domain.UserSkill) error
	ReplaceInterests(ctx context.Context, userID uuid.UUID, labels []string) error
	SearchSkills(ctx context.Context, query string, limit int) ([]domain.Skill, error)
	GetSkillsByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Skill, error)
	SearchMembers(ctx context.Context, communityID, requesterID uuid.UUID, query string, limit int) ([]domain.UserSummary, error)
	IsActiveMember(ctx context.Context, communityID, userID uuid.UUID) (bool, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Service implements profile use cases.
type Service struct {
	store Store
	now   func() time.Time
	newID func() uuid.UUID
	audit bool
}

// NewService wires a profile service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now, newID: uuid.New, audit: true}
}

// UpdateInput is the editable profile payload.
type UpdateInput struct {
	Headline     string
	Bio          string
	Timezone     string
	Availability string
	AvatarURL    string
	OpenToIntros bool
}

// SkillInput selects one catalog skill.
type SkillInput struct {
	SkillID uuid.UUID
	Level   domain.SkillLevel
	Years   int
}

// Get returns the full profile bundle.
func (s *Service) Get(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error) {
	return s.store.GetProfileBundle(ctx, userID)
}

// Update validates and persists profile fields.
func (s *Service) Update(ctx context.Context, userID uuid.UUID, input UpdateInput) (domain.UserProfile, error) {
	if err := validateProfile(input); err != nil {
		return domain.UserProfile{}, err
	}
	now := s.now().UTC()
	p := domain.Profile{
		UserID: userID, Headline: strings.TrimSpace(input.Headline),
		Bio: strings.TrimSpace(input.Bio), Timezone: input.Timezone,
		Availability: strings.TrimSpace(input.Availability),
		AvatarURL:    strings.TrimSpace(input.AvatarURL),
		OpenToIntros: input.OpenToIntros, UpdatedAt: now,
	}
	if err := s.store.UpsertProfile(ctx, p); err != nil {
		return domain.UserProfile{}, err
	}
	return s.store.GetProfileBundle(ctx, userID)
}

// ReplaceSkills validates the catalog and replaces the full skill set.
func (s *Service) ReplaceSkills(ctx context.Context, userID uuid.UUID, inputs []SkillInput) error {
	if len(inputs) < 1 || len(inputs) > 30 {
		return domain.NewError(domain.CodeValidation)
	}
	seen := make(map[uuid.UUID]bool)
	ids := make([]uuid.UUID, 0, len(inputs))
	for _, input := range inputs {
		if seen[input.SkillID] || !validLevel(input.Level) || input.Years < 0 || input.Years > 60 {
			return domain.NewError(domain.CodeValidation)
		}
		seen[input.SkillID] = true
		ids = append(ids, input.SkillID)
	}
	catalog, err := s.store.GetSkillsByIDs(ctx, ids)
	if err != nil {
		return err
	}
	if len(catalog) != len(ids) {
		return domain.NewError(domain.CodeValidation)
	}
	names := make(map[uuid.UUID]string, len(catalog))
	for _, skill := range catalog {
		names[skill.ID] = skill.CanonicalName
	}
	skills := make([]domain.UserSkill, 0, len(inputs))
	for _, input := range inputs {
		skills = append(skills, domain.UserSkill{
			SkillID: input.SkillID, Name: names[input.SkillID],
			Level: input.Level, Years: input.Years,
		})
	}
	return s.store.ReplaceSkills(ctx, userID, skills)
}

// ReplaceInterests normalizes and replaces free-text interests.
func (s *Service) ReplaceInterests(ctx context.Context, userID uuid.UUID, labels []string) error {
	if len(labels) > 20 {
		return domain.NewError(domain.CodeValidation)
	}
	seen := make(map[string]bool)
	clean := make([]string, 0, len(labels))
	for _, label := range labels {
		label = strings.TrimSpace(label)
		lower := strings.ToLower(label)
		if utf8.RuneCountInString(label) < 2 || utf8.RuneCountInString(label) > 40 ||
			seen[lower] || strings.Contains(label, "://") {
			return domain.NewError(domain.CodeValidation)
		}
		seen[lower] = true
		clean = append(clean, label)
	}
	return s.store.ReplaceInterests(ctx, userID, clean)
}

// SearchSkills searches the controlled skill catalog.
func (s *Service) SearchSkills(ctx context.Context, query string) ([]domain.Skill, error) {
	return s.store.SearchSkills(ctx, strings.TrimSpace(query), 30)
}

// SearchMembers finds discoverable members of a community the caller belongs to.
func (s *Service) SearchMembers(ctx context.Context, communityID, requesterID uuid.UUID, query string) ([]domain.UserSummary, error) {
	member, err := s.store.IsActiveMember(ctx, communityID, requesterID)
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, domain.NewError(domain.CodeForbidden)
	}
	if utf8.RuneCountInString(query) > 80 {
		return nil, domain.NewError(domain.CodeValidation)
	}
	return s.store.SearchMembers(ctx, communityID, requesterID, strings.TrimSpace(query), 20)
}

func validateProfile(input UpdateInput) error {
	if utf8.RuneCountInString(strings.TrimSpace(input.Headline)) > 160 ||
		utf8.RuneCountInString(strings.TrimSpace(input.Bio)) > 1000 ||
		utf8.RuneCountInString(strings.TrimSpace(input.Availability)) > 120 {
		return domain.NewError(domain.CodeValidation)
	}
	if input.Timezone == "" {
		return domain.NewError(domain.CodeValidation)
	}
	if _, err := time.LoadLocation(input.Timezone); err != nil {
		return domain.NewError(domain.CodeValidation)
	}
	if input.AvatarURL != "" {
		parsed, err := url.Parse(input.AvatarURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
			len(input.AvatarURL) > 500 {
			return domain.NewError(domain.CodeValidation)
		}
	}
	return nil
}

func validLevel(level domain.SkillLevel) bool {
	return level == domain.LevelBeginner || level == domain.LevelIntermediate ||
		level == domain.LevelExpert
}
