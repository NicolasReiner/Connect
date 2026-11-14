package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func testPolicy() MatchingPolicy {
	return MatchingPolicy{
		WeightSkill: 0.60, WeightTrust: 0.25, WeightFreshness: 0.10,
		WeightCompleteness: 0.05, FreshnessHalfLife: 30 * 24 * time.Hour,
		ScoreVersion: "test", MaxAttempts: 3, MinCommunitySize: 10,
	}
}

func TestNormalizeText(t *testing.T) {
	cases := map[string]string{
		"  UI-Design  ":      "ui-design",
		"Grüße aus Köln":     "gruesse aus koeln",
		"STRASSE und Straße": "strasse und strasse",
		"Müller & Söhne":     "mueller & soehne",
	}
	for input, want := range cases {
		if got := NormalizeText(input); got != want {
			t.Errorf("NormalizeText(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDetectSkillsMatchesCanonicalNamesAndAliases(t *testing.T) {
	uiID, goID := uuid.New(), uuid.New()
	catalog := []Skill{
		{ID: uiID, CanonicalName: "UI Design", Aliases: []string{"UI-Design", "User Interface Design"}},
		{ID: goID, CanonicalName: "Go", Aliases: []string{"Golang"}},
	}
	detected := DetectSkills("Ich suche Feedback zu UI-Design und Golang.", catalog)
	if !detected[uiID] || !detected[goID] {
		t.Fatalf("detected = %v, want UI Design and Go", detected)
	}
	if got := DetectSkills("Ich schreibe HTML und Kaffee.", catalog); len(got) != 0 {
		t.Fatalf("false-positive detection: %v", got)
	}
}

func TestDetectSkillsDeduplicatesAliases(t *testing.T) {
	skillID := uuid.New()
	catalog := []Skill{{ID: skillID, CanonicalName: "React", Aliases: []string{"React.js"}}}
	detected := DetectSkills("React und React.js", catalog)
	if len(detected) != 1 || !detected[skillID] {
		t.Fatalf("detected = %v, want exactly one skill", detected)
	}
}

func TestSkillScorePrefersRareExpertSkill(t *testing.T) {
	uiID, otherID := uuid.New(), uuid.New()
	// Only the UI Design skill is detected: the expert level must produce a
	// higher ratio than the beginner level for the same skill list.
	detected := map[uuid.UUID]bool{uiID: true}
	expert, matched := skillScore([]UserSkill{
		{SkillID: uiID, Name: "UI Design", Level: LevelExpert},
		{SkillID: otherID, Name: "Figma", Level: LevelBeginner},
	}, detected, 10)
	if expert == 0 || len(matched) != 1 {
		t.Fatalf("expected a positive skill score for one matched skill, got %v %v", expert, matched)
	}
	beginner, _ := skillScore([]UserSkill{
		{SkillID: uiID, Name: "UI Design", Level: LevelBeginner},
		{SkillID: otherID, Name: "Figma", Level: LevelBeginner},
	}, detected, 10)
	if expert <= beginner {
		t.Fatalf("expert score %v should exceed beginner score %v", expert, beginner)
	}
}

func TestRankCandidatesSelectsBestTargetAndContact(t *testing.T) {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	requester := uuid.New()
	uiID := uuid.New()
	bestContact, otherContact := uuid.New(), uuid.New()
	bestTarget, weakTarget := uuid.New(), uuid.New()
	created := now.Add(-90 * 24 * time.Hour)
	input := MatchInput{
		RequesterID: requester, Text: "Ich suche UI-Design Feedback.",
		Now: now, Catalog: []Skill{{ID: uiID, CanonicalName: "UI Design"}},
		Targets: []TargetProfile{
			{
				UserID: weakTarget, DisplayName: "Weak", CreatedAt: created,
				LastActivityAt: now.Add(-24 * time.Hour), Completeness: 0.2, OpenToIntros: true,
				Skills: []UserSkill{{SkillID: uiID, Name: "UI Design", Level: LevelBeginner}},
				Contacts: []MutualContactCandidate{
					{UserID: otherContact, DisplayName: "Other", TrustScore: 0.1},
				},
			},
			{
				UserID: bestTarget, DisplayName: "Sam", CreatedAt: created,
				LastActivityAt: now.Add(-time.Hour), Completeness: 1, OpenToIntros: true,
				Skills: []UserSkill{{SkillID: uiID, Name: "UI Design", Level: LevelExpert}},
				Contacts: []MutualContactCandidate{
					{UserID: otherContact, DisplayName: "Other", TrustScore: 0.2},
					{UserID: bestContact, DisplayName: "Mia", TrustScore: 0.9},
				},
			},
		},
	}
	result := RankCandidates(input, testPolicy())
	if result == nil {
		t.Fatal("RankCandidates() = nil, want a match")
	}
	if result.TargetID != bestTarget {
		t.Errorf("TargetID = %s, want %s", result.TargetID, bestTarget)
	}
	if result.MutualContactID != bestContact {
		t.Errorf("MutualContactID = %s, want %s", result.MutualContactID, bestContact)
	}
	if result.ScoreVersion != "test" || result.Score <= 0 {
		t.Errorf("unexpected result metadata: %+v", result)
	}
	if len(result.Reasons) != 2 || len(result.MatchedSkills) != 1 {
		t.Errorf("unexpected explanation: %+v", result)
	}
}

func TestRankCandidatesReturnsNilWithoutSkillsOrContacts(t *testing.T) {
	now := time.Now().UTC()
	targetID, contactID, skillID := uuid.New(), uuid.New(), uuid.New()
	policy := testPolicy()
	base := TargetProfile{
		UserID: targetID, OpenToIntros: true, CreatedAt: now,
		LastActivityAt: now, Completeness: 1,
		Skills:   []UserSkill{{SkillID: skillID, Name: "UI Design", Level: LevelExpert}},
		Contacts: []MutualContactCandidate{{UserID: contactID, TrustScore: 1}},
	}
	catalog := []Skill{{ID: skillID, CanonicalName: "UI Design"}}

	cases := map[string]MatchInput{
		"no detected skill": {
			RequesterID: uuid.New(), Text: "Ich suche Kaffee.", Now: now,
			Catalog: catalog, Targets: []TargetProfile{base},
		},
		"no mutual contact": {
			RequesterID: uuid.New(), Text: "UI Design", Now: now,
			Catalog: catalog,
			Targets: []TargetProfile{{
				UserID: targetID, OpenToIntros: true, CreatedAt: now,
				LastActivityAt: now, Completeness: 1,
				Skills: []UserSkill{{SkillID: skillID, Name: "UI Design", Level: LevelExpert}},
			}},
		},
		"target opted out": {
			RequesterID: uuid.New(), Text: "UI Design", Now: now,
			Catalog: catalog,
			Targets: []TargetProfile{{
				UserID: targetID, OpenToIntros: false, CreatedAt: now,
				LastActivityAt: now, Completeness: 1, Skills: base.Skills, Contacts: base.Contacts,
			}},
		},
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if got := RankCandidates(input, policy); got != nil {
				t.Fatalf("RankCandidates() = %+v, want nil", got)
			}
		})
	}
}

func TestRankCandidatesIsDeterministicOnTie(t *testing.T) {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	skillID, contactID := uuid.New(), uuid.New()
	smaller, larger := uuid.MustParse("10000000-0000-4000-8000-000000000001"),
		uuid.MustParse("20000000-0000-4000-8000-000000000002")
	created := now.Add(-time.Hour)
	target := func(id uuid.UUID) TargetProfile {
		return TargetProfile{
			UserID: id, OpenToIntros: true, CreatedAt: created,
			LastActivityAt: now, Completeness: 1,
			Skills:   []UserSkill{{SkillID: skillID, Name: "UI Design", Level: LevelExpert}},
			Contacts: []MutualContactCandidate{{UserID: contactID, TrustScore: 0.8}},
		}
	}
	input := MatchInput{
		RequesterID: uuid.New(), Text: "UI Design", Now: now,
		Catalog: []Skill{{ID: skillID, CanonicalName: "UI Design"}},
		Targets: []TargetProfile{target(larger), target(smaller)},
	}
	result := RankCandidates(input, testPolicy())
	if result == nil || result.TargetID != smaller {
		t.Fatalf("tie-break result = %+v, want smaller target ID %s", result, smaller)
	}
}
