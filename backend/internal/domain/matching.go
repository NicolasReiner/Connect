package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// MatchingPolicy is the configurable, explainable scoring policy.
type MatchingPolicy struct {
	WeightSkill        float64
	WeightTrust        float64
	WeightFreshness    float64
	WeightCompleteness float64
	FreshnessHalfLife  time.Duration
	ScoreVersion       string
	MaxAttempts        int
	RejectedCooldown   time.Duration
	IntroExpiry        time.Duration
	MinCommunitySize   int
}

// NormalizeText lowercases, trims and folds German umlauts for stable matching.
func NormalizeText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss")
	return replacer.Replace(s)
}

// DetectSkills maps free text to catalog skill IDs using canonical names and
// aliases. The returned slice is deduplicated and ordered by catalog position.
func DetectSkills(text string, catalog []Skill) map[uuid.UUID]bool {
	normalized := normalizeForDetection(text)
	detected := make(map[uuid.UUID]bool)
	for _, skill := range catalog {
		terms := append([]string{skill.CanonicalName}, skill.Aliases...)
		for _, term := range terms {
			needle := normalizeForDetection(term)
			if needle == "" {
				continue
			}
			if containsWord(normalized, needle) {
				detected[skill.ID] = true
				break
			}
		}
	}
	return detected
}

// normalizeForDetection additionally treats hyphens, underscores and slashes
// as word separators so "UI-Design", "UI_Design" and "UI Design" are equal.
func normalizeForDetection(s string) string {
	s = NormalizeText(s)
	s = strings.NewReplacer("-", " ", "_", " ", "/", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func containsWord(haystack, needle string) bool {
	idx := strings.Index(haystack, needle)
	for idx >= 0 {
		beforeOK := idx == 0 || !isWordChar(rune(haystack[idx-1]))
		end := idx + len(needle)
		afterOK := end == len(haystack) || !isWordChar(rune(haystack[end]))
		if beforeOK && afterOK {
			return true
		}
		next := strings.Index(haystack[idx+1:], needle)
		if next < 0 {
			break
		}
		idx += next + 1
	}
	return false
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// CandidateScore computes the weighted score for one target and picks its best
// mutual contact deterministically (trust desc, then user ID).
func CandidateScore(target TargetProfile, detected map[uuid.UUID]bool, totalTargets int, now time.Time, p MatchingPolicy) (score, trust float64, matched []string) {
	if len(detected) == 0 || len(target.Contacts) == 0 {
		return 0, 0, nil
	}
	skillScore, matched := skillScore(target.Skills, detected, totalTargets)
	if skillScore <= 0 {
		return 0, 0, nil
	}
	contact := bestContact(target.Contacts)
	trust = contact.TrustScore
	freshness := freshnessScore(target.LastActivityAt, now, p.FreshnessHalfLife)
	completeness := clamp01(target.Completeness)
	score = p.WeightSkill*skillScore + p.WeightTrust*trust +
		p.WeightFreshness*freshness + p.WeightCompleteness*completeness
	return round4(score), trust, matched
}

func skillScore(skills []UserSkill, detected map[uuid.UUID]bool, total int) (float64, []string) {
	if total < 1 {
		total = 1
	}
	var totalWeight, matchedWeight float64
	matched := make([]string, 0)
	for _, skill := range skills {
		// IDF approximation: rare skills contribute more. One matched skill out
		// of the catalog is worth more than a ubiquitous one.
		idf := math.Log(1 + float64(total)/float64(len(detected)))
		weight := idf * levelMultiplier(skill.Level)
		totalWeight += weight
		if detected[skill.SkillID] {
			matchedWeight += weight
			matched = append(matched, skill.Name)
		}
	}
	if totalWeight == 0 || matchedWeight == 0 {
		return 0, nil
	}
	sort.Strings(matched)
	return clamp01(matchedWeight / totalWeight), matched
}

func levelMultiplier(level SkillLevel) float64 {
	switch level {
	case LevelExpert:
		return 1.2
	case LevelBeginner:
		return 0.8
	default:
		return 1.0
	}
}

func bestContact(contacts []MutualContactCandidate) MutualContactCandidate {
	best := contacts[0]
	for _, c := range contacts[1:] {
		if c.TrustScore > best.TrustScore ||
			(c.TrustScore == best.TrustScore && c.UserID.String() < best.UserID.String()) {
			best = c
		}
	}
	return best
}

func freshnessScore(lastActivity, now time.Time, halfLife time.Duration) float64 {
	if halfLife <= 0 || lastActivity.IsZero() || lastActivity.After(now) {
		return 0
	}
	days := now.Sub(lastActivity).Hours() / 24
	halfDays := halfLife.Hours() / 24
	return clamp01(math.Exp(-math.Ln2 * days / halfDays))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// RankCandidates evaluates all targets and returns the single best match.
// Ties are broken deterministically: score desc, trust desc, target ID asc.
func RankCandidates(input MatchInput, policy MatchingPolicy) *MatchResult {
	type ranked struct {
		result   MatchResult
		trust    float64
		created  time.Time
		targetID uuid.UUID
	}
	var candidates []ranked
	detected := DetectSkills(input.Text, input.Catalog)
	if len(detected) == 0 {
		return nil
	}
	for _, target := range input.Targets {
		if target.UserID == input.RequesterID || !target.OpenToIntros {
			continue
		}
		score, trust, matched := CandidateScore(target, detected, len(input.Targets), input.Now, policy)
		if score <= 0 || len(matched) == 0 {
			continue
		}
		contact := bestContact(target.Contacts)
		reasons := []string{
			fmt.Sprintf("%s hat %s als Skill.", target.DisplayName, strings.Join(matched, ", ")),
			fmt.Sprintf("%s kennt beide Seiten und wurde als bester gemeinsamer Kontakt gewählt.", contact.DisplayName),
		}
		candidates = append(candidates, ranked{
			result: MatchResult{
				TargetID:        target.UserID,
				MutualContactID: contact.UserID,
				Score:           score,
				ScoreVersion:    policy.ScoreVersion,
				Reasons:         reasons,
				MatchedSkills:   matched,
			},
			trust:    trust,
			created:  target.CreatedAt,
			targetID: target.UserID,
		})
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.result.Score != b.result.Score {
			return a.result.Score > b.result.Score
		}
		if a.trust != b.trust {
			return a.trust > b.trust
		}
		if !a.created.Equal(b.created) {
			return a.created.Before(b.created)
		}
		return a.targetID.String() < b.targetID.String()
	})
	result := candidates[0].result
	return &result
}
