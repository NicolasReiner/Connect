package matching

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	designerID = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	founderID  = uuid.MustParse("00000000-0000-0000-0000-0000000000a2")
	contactID  = uuid.MustParse("00000000-0000-0000-0000-0000000000c1")
	uiSkillID  = uuid.MustParse("00000000-0000-0000-0000-0000000000d1")
)

type fakeStore struct {
	members int
	targets []domain.TargetProfile
	err     error
}

func (f *fakeStore) CountActiveMembers(context.Context, uuid.UUID) (int, error) {
	return f.members, f.err
}

func (f *fakeStore) SearchSkills(context.Context, string, int) ([]domain.Skill, error) {
	return []domain.Skill{{ID: uiSkillID, CanonicalName: "UI Design"}}, nil
}

func (f *fakeStore) LoadTargetProfiles(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID, string, time.Time, int) ([]domain.TargetProfile, error) {
	return f.targets, nil
}

func (f *fakeStore) ListAttemptedTargets(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeStore) ListRecentlyRejectedTargets(context.Context, uuid.UUID, time.Time) ([]uuid.UUID, error) {
	return nil, nil
}

// keywordEmbedder maps each text to a 2-d vector: design texts point one
// way, founding texts the other. It stands in for a real model.
type keywordEmbedder struct {
	calls int
	texts []string
	err   error
}

func (k *keywordEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	k.calls++
	k.texts = append(k.texts, texts...)
	if k.err != nil {
		return nil, k.err
	}
	vectors := make([][]float32, len(texts))
	for i, text := range texts {
		switch {
		case contains(text, "Design", "Gestaltung"):
			vectors[i] = []float32{1, 0}
		case contains(text, "Gründ", "Finanz"):
			vectors[i] = []float32{0, 1}
		default:
			vectors[i] = []float32{0.5, 0.5}
		}
	}
	return vectors, nil
}

func contains(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func target(id uuid.UUID, headline string, skill string) domain.TargetProfile {
	return domain.TargetProfile{
		UserID: id, DisplayName: headline, Headline: headline, OpenToIntros: true,
		Skills:   []domain.UserSkill{{SkillID: uiSkillID, Name: skill, Level: domain.LevelExpert}},
		Contacts: []domain.MutualContactCandidate{{UserID: contactID, DisplayName: "Mia", TrustScore: 0.5}},
	}
}

func newTestService(store Store, embedder Embedder) *Service {
	policy := domain.MatchingPolicy{
		WeightSkill: 0.6, WeightTrust: 0.25, WeightFreshness: 0.1, WeightCompleteness: 0.05,
		FreshnessHalfLife: 30 * 24 * time.Hour, ScoreVersion: "kw", SemanticScoreVersion: "embed",
		MinCommunitySize: 1, MinSimilarity: 0.4, SkillSimilarity: 0.4,
	}
	service := NewService(store, embedder, Config{Policy: policy}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	service.SetClock(func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) })
	return service
}

func designAndFounder() *fakeStore {
	return &fakeStore{members: 10, targets: []domain.TargetProfile{
		target(designerID, "Designerin für Apps", "UI Design"),
		target(founderID, "Gründer und Business Angel", "Fundraising"),
	}}
}

func TestMatchFindsParaphrasedRequestSemantically(t *testing.T) {
	// "Gestaltung" names no catalog skill, so the keyword matcher finds
	// nothing; the embedding still links it to the designer.
	embedder := &keywordEmbedder{}
	service := newTestService(designAndFounder(), embedder)

	result, err := service.Match(context.Background(), Input{Text: "Hilfe bei der Gestaltung meiner App"})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, designerID, result.TargetID)
	assert.Equal(t, contactID, result.MutualContactID)
	assert.Equal(t, "embed", result.ScoreVersion)
	assert.Equal(t, []string{"UI Design"}, result.MatchedSkills)
	assert.Equal(t, 1, embedder.calls, "request, profiles and skills go in one batch")
}

func TestMatchRoutesFoundingRequestToFounder(t *testing.T) {
	service := newTestService(designAndFounder(), &keywordEmbedder{})

	result, err := service.Match(context.Background(), Input{Text: "Wer hilft mir bei der Finanzierung?"})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, founderID, result.TargetID)
}

func TestMatchFallsBackToKeywordsWhenModelIsDown(t *testing.T) {
	tests := []struct {
		name     string
		embedder Embedder
	}{
		{"no embedder configured", nil},
		{"embedder errors", &keywordEmbedder{err: errors.New("connection refused")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService(designAndFounder(), tt.embedder)

			result, err := service.Match(context.Background(), Input{Text: "Ich suche Hilfe bei UI-Design"})

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, designerID, result.TargetID)
			assert.Equal(t, "kw", result.ScoreVersion)
		})
	}
}

func TestMatchRejectsSmallCommunity(t *testing.T) {
	store := designAndFounder()
	store.members = 0
	embedder := &keywordEmbedder{}

	_, err := newTestService(store, embedder).Match(context.Background(), Input{Text: "Design"})

	assert.Equal(t, domain.CodeCommunitySmall, domain.CodeOf(err))
	assert.Zero(t, embedder.calls)
}

func TestMatchWithoutTargetsSkipsModel(t *testing.T) {
	embedder := &keywordEmbedder{}

	result, err := newTestService(&fakeStore{members: 10}, embedder).Match(context.Background(), Input{Text: "Design"})

	require.NoError(t, err)
	assert.Nil(t, result)
	assert.Zero(t, embedder.calls)
}

func TestMatchPropagatesStoreErrors(t *testing.T) {
	store := &fakeStore{err: errors.New("db down")}

	_, err := newTestService(store, &keywordEmbedder{}).Match(context.Background(), Input{Text: "x"})

	assert.EqualError(t, err, "db down")
}

func TestCachedEmbedder(t *testing.T) {
	inner := &keywordEmbedder{}
	cache := NewCachedEmbedder(inner, 10)

	first, err := cache.Embed(context.Background(), []string{"Design", "Gründung", "Design"})
	require.NoError(t, err)
	second, err := cache.Embed(context.Background(), []string{"Gründung", "neu"})
	require.NoError(t, err)

	assert.Equal(t, [][]float32{{1, 0}, {0, 1}, {1, 0}}, first)
	assert.Equal(t, [][]float32{{0, 1}, {0.5, 0.5}}, second)
	assert.ElementsMatch(t, []string{"Design", "Gründung", "neu"}, inner.texts,
		"duplicates and cached texts are not re-embedded")
}

func TestCachedEmbedderEvictsWhenFull(t *testing.T) {
	inner := &keywordEmbedder{}
	cache := NewCachedEmbedder(inner, 2)

	_, _ = cache.Embed(context.Background(), []string{"a", "b"})
	_, _ = cache.Embed(context.Background(), []string{"c"})
	_, _ = cache.Embed(context.Background(), []string{"a"})

	assert.Equal(t, 3, inner.calls)
	assert.Equal(t, "a", inner.texts[len(inner.texts)-1], "a was evicted and embedded again")
}

func TestCachedEmbedderErrors(t *testing.T) {
	tests := []struct {
		name  string
		inner Embedder
	}{
		{"inner error", &keywordEmbedder{err: errors.New("down")}},
		{"wrong vector count", shortEmbedder{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewCachedEmbedder(tt.inner, 10).Embed(context.Background(), []string{"a", "b"})
			assert.Error(t, err)
		})
	}
}

type shortEmbedder struct{}

func (shortEmbedder) Embed(context.Context, []string) ([][]float32, error) {
	return [][]float32{{1}}, nil
}
