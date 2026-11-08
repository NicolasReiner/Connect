package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func semanticPolicy() MatchingPolicy {
	p := testPolicy()
	p.SemanticScoreVersion = "embed-test"
	p.MinSimilarity = 0.4
	p.SkillSimilarity = 0.4
	return p
}

func semanticTarget(id uuid.UUID, contactTrust float64) TargetProfile {
	return TargetProfile{
		UserID: id, DisplayName: "Sam", Headline: "UX Designerin",
		CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), OpenToIntros: true,
		Skills: []UserSkill{{Name: "UI Design", Level: LevelExpert}, {Name: "Go", Level: LevelBeginner}},
		Contacts: []MutualContactCandidate{{
			UserID: uuid.MustParse("00000000-0000-0000-0000-0000000000c1"), DisplayName: "Mia", TrustScore: contactTrust,
		}},
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name string
		a, b []float32
		want float64
	}{
		{"identical", []float32{1, 2, 3}, []float32{1, 2, 3}, 1},
		{"orthogonal", []float32{1, 0}, []float32{0, 1}, 0},
		{"opposite", []float32{1, 0}, []float32{-1, 0}, -1},
		{"scale invariant", []float32{1, 1}, []float32{5, 5}, 1},
		{"length mismatch", []float32{1, 2}, []float32{1}, 0},
		{"zero vector", []float32{0, 0}, []float32{1, 1}, 0},
		{"empty", nil, nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, CosineSimilarity(tt.a, tt.b), 1e-9)
		})
	}
}

func TestProfileFields(t *testing.T) {
	tests := []struct {
		name   string
		target TargetProfile
		want   []string
	}{
		{"empty profile", TargetProfile{DisplayName: "Sam", Headline: "  "}, []string{}},
		{
			"all fields, name excluded",
			TargetProfile{
				DisplayName: "Sam", Headline: " UX Designerin ", Bio: "Baut Apps.",
				Skills:    []UserSkill{{Name: "UI Design", Level: LevelExpert}, {Name: "Figma"}},
				Interests: []string{"Mobile", "Barrierefreiheit"},
			},
			[]string{"UX Designerin", "Baut Apps.", "UI Design, Figma", "Mobile, Barrierefreiheit"},
		},
		{"skills only", TargetProfile{Skills: []UserSkill{{Name: "Go"}}}, []string{"Go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ProfileFields(tt.target))
		})
	}
}

func TestRankSemanticPicksMostRelevantTarget(t *testing.T) {
	designer := uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	backend := uuid.MustParse("00000000-0000-0000-0000-0000000000a2")
	input := MatchInput{
		Now:     time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Targets: []TargetProfile{semanticTarget(designer, 0.5), semanticTarget(backend, 0.5)},
	}
	signals := map[uuid.UUID]SemanticSignals{
		designer: {Relevance: 0.7, SkillSimilarity: map[string]float64{"UI Design": 0.9, "Go": 0.1}},
		backend:  {Relevance: 0.45},
	}

	result := RankSemantic(input, signals, semanticPolicy())

	require.NotNil(t, result)
	assert.Equal(t, designer, result.TargetID)
	assert.Equal(t, "embed-test", result.ScoreVersion)
	assert.Equal(t, []string{"UI Design"}, result.MatchedSkills)
	assert.Contains(t, result.Reasons[0], "UI Design")
}

func TestRankSemanticFilters(t *testing.T) {
	requester := uuid.MustParse("00000000-0000-0000-0000-0000000000f1")
	target := uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	tests := []struct {
		name   string
		mutate func(*TargetProfile)
		signal *SemanticSignals
	}{
		{"below similarity threshold", nil, &SemanticSignals{Relevance: 0.39}},
		{"no signal computed", nil, nil},
		{"no mutual contact", func(p *TargetProfile) { p.Contacts = nil }, &SemanticSignals{Relevance: 0.9}},
		{"closed to intros", func(p *TargetProfile) { p.OpenToIntros = false }, &SemanticSignals{Relevance: 0.9}},
		{"requester themself", func(p *TargetProfile) { p.UserID = requester }, &SemanticSignals{Relevance: 0.9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profile := semanticTarget(target, 0.5)
			if tt.mutate != nil {
				tt.mutate(&profile)
			}
			signals := map[uuid.UUID]SemanticSignals{}
			if tt.signal != nil {
				signals[profile.UserID] = *tt.signal
			}
			input := MatchInput{RequesterID: requester, Targets: []TargetProfile{profile}}
			assert.Nil(t, RankSemantic(input, signals, semanticPolicy()))
		})
	}
}

func TestRankSemanticWithoutCitedSkillsStillExplains(t *testing.T) {
	target := uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	input := MatchInput{Targets: []TargetProfile{semanticTarget(target, 0.5)}}
	signals := map[uuid.UUID]SemanticSignals{target: {Relevance: 0.6}}

	result := RankSemantic(input, signals, semanticPolicy())

	require.NotNil(t, result)
	assert.Empty(t, result.MatchedSkills)
	assert.Contains(t, result.Reasons[0], "passt inhaltlich")
}

func TestRankSemanticTrustBreaksRelevanceTie(t *testing.T) {
	low := uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	high := uuid.MustParse("00000000-0000-0000-0000-0000000000a2")
	input := MatchInput{Targets: []TargetProfile{semanticTarget(low, 0.2), semanticTarget(high, 0.9)}}
	signals := map[uuid.UUID]SemanticSignals{low: {Relevance: 0.6}, high: {Relevance: 0.6}}

	result := RankSemantic(input, signals, semanticPolicy())

	require.NotNil(t, result)
	assert.Equal(t, high, result.TargetID)
}

func TestNormalizedRelevance(t *testing.T) {
	tests := []struct {
		name                  string
		similarity, threshold float64
		want                  float64
	}{
		{"at threshold", 0.4, 0.4, 0},
		{"perfect", 1, 0.4, 1},
		{"midpoint", 0.7, 0.4, 0.5},
		{"below threshold clamps", 0.1, 0.4, 0},
		{"threshold of one", 0.8, 1, 0.8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, normalizedRelevance(tt.similarity, tt.threshold), 1e-9)
		})
	}
}
