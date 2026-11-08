package domain

import (
	"math"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// SemanticSignals are the embedding similarities computed for one target.
// They are produced outside the domain (by an embedding model) so that the
// ranking itself stays pure and testable.
type SemanticSignals struct {
	// Relevance is the highest similarity between the request and any one
	// profile field (see ProfileFields).
	Relevance float64
	// SkillSimilarity maps a skill name to its similarity with the request.
	SkillSimilarity map[string]float64
}

// ProfileFields returns the texts that represent a target for embedding,
// one per facet: headline, bio, skills, interests. A one-sentence request
// usually matches a single facet; embedding the whole profile as one text
// dilutes that signal (measured: the obvious designer scored 0.38 as one
// document but 0.56 on the skills field alone). Display name and contact
// data are left out so they cannot influence relevance.
func ProfileFields(target TargetProfile) []string {
	fields := make([]string, 0, 4)
	if headline := strings.TrimSpace(target.Headline); headline != "" {
		fields = append(fields, headline)
	}
	if bio := strings.TrimSpace(target.Bio); bio != "" {
		fields = append(fields, bio)
	}
	if len(target.Skills) > 0 {
		names := make([]string, 0, len(target.Skills))
		for _, skill := range target.Skills {
			names = append(names, skill.Name)
		}
		fields = append(fields, strings.Join(names, ", "))
	}
	if len(target.Interests) > 0 {
		fields = append(fields, strings.Join(target.Interests, ", "))
	}
	return fields
}

// CosineSimilarity returns the cosine of the angle between a and b, or 0 when
// the vectors differ in length or either one is zero.
func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// RankSemantic scores targets by embedding relevance instead of literal
// skill names, keeping the trust, freshness and completeness components of
// the explainable score. Targets below policy.MinSimilarity are dropped.
func RankSemantic(input MatchInput, signals map[uuid.UUID]SemanticSignals, policy MatchingPolicy) *MatchResult {
	var candidates []rankedCandidate
	for _, target := range input.Targets {
		if !eligibleTarget(target, input.RequesterID) {
			continue
		}
		signal, ok := signals[target.UserID]
		if !ok || signal.Relevance < policy.MinSimilarity {
			continue
		}
		contact := bestContact(target.Contacts)
		score := policy.WeightSkill*normalizedRelevance(signal.Relevance, policy.MinSimilarity) +
			policy.WeightTrust*contact.TrustScore +
			policy.WeightFreshness*freshnessScore(target.LastActivityAt, input.Now, policy.FreshnessHalfLife) +
			policy.WeightCompleteness*clamp01(target.Completeness)
		matched := citedSkills(target.Skills, signal.SkillSimilarity, policy.SkillSimilarity)
		candidates = append(candidates, newRankedCandidate(
			target, round4(score), contact.TrustScore, matched, policy.SemanticScoreVersion))
	}
	return selectBest(candidates)
}

// normalizedRelevance maps [threshold, 1] onto [0, 1] so a barely relevant
// profile does not get most of the skill weight just for passing the bar.
func normalizedRelevance(similarity, threshold float64) float64 {
	if threshold >= 1 {
		return clamp01(similarity)
	}
	return clamp01((similarity - threshold) / (1 - threshold))
}

func citedSkills(skills []UserSkill, similarity map[string]float64, threshold float64) []string {
	cited := make([]string, 0)
	for _, skill := range skills {
		if similarity[skill.Name] >= threshold {
			cited = append(cited, skill.Name)
		}
	}
	sort.Strings(cited)
	return cited
}
