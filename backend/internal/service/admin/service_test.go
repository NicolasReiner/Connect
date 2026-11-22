package admin

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type fakeStore struct {
	communities      map[uuid.UUID]domain.Community
	hasAdminRole     map[uuid.UUID]bool
	communityAdmins  map[string]bool
	reports          map[uuid.UUID]domain.AdminReport
	targets          map[uuid.UUID]domain.ReportTarget
	audits           []domain.AuditEvent
	rotatedHashes    map[uuid.UUID]string
	resolveRace      bool
	resolveRaceState string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		communities:     make(map[uuid.UUID]domain.Community),
		hasAdminRole:    make(map[uuid.UUID]bool),
		communityAdmins: make(map[string]bool),
		reports:         make(map[uuid.UUID]domain.AdminReport),
		targets:         make(map[uuid.UUID]domain.ReportTarget),
		rotatedHashes:   make(map[uuid.UUID]string),
	}
}

func adminKey(userID, communityID uuid.UUID) string {
	return userID.String() + "|" + communityID.String()
}

func (f *fakeStore) ListAdminCommunities(_ context.Context, userID uuid.UUID) ([]domain.Community, error) {
	var result []domain.Community
	for id, community := range f.communities {
		if f.communityAdmins[adminKey(userID, id)] {
			result = append(result, community)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (f *fakeStore) HasAdminRole(_ context.Context, userID uuid.UUID) (bool, error) {
	return f.hasAdminRole[userID], nil
}

func (f *fakeStore) IsCommunityAdmin(_ context.Context, userID, communityID uuid.UUID) (bool, error) {
	return f.communityAdmins[adminKey(userID, communityID)], nil
}

func (f *fakeStore) GetCommunity(_ context.Context, communityID uuid.UUID) (domain.Community, error) {
	community, ok := f.communities[communityID]
	if !ok {
		return domain.Community{}, domain.NewError(domain.CodeNotFound)
	}
	return community, nil
}

func (f *fakeStore) GetInviteInfo(_ context.Context, communityID uuid.UUID) (domain.InviteInfo, error) {
	community, ok := f.communities[communityID]
	if !ok {
		return domain.InviteInfo{}, domain.NewError(domain.CodeNotFound)
	}
	return domain.InviteInfo{
		CommunityID: community.ID, CommunityName: community.Name,
		RotatedAt: community.InviteRotatedAt,
	}, nil
}

func (f *fakeStore) RotateInvite(_ context.Context, communityID, adminID uuid.UUID, hash string, now time.Time) (domain.InviteInfo, error) {
	community, ok := f.communities[communityID]
	if !ok {
		return domain.InviteInfo{}, domain.NewError(domain.CodeNotFound)
	}
	community.InviteRotatedAt = &now
	community.InviteRotatedBy = &adminID
	f.communities[communityID] = community
	f.rotatedHashes[communityID] = hash
	f.audits = append(f.audits, domain.AuditEvent{
		ID: uuid.New(), ActorID: &adminID, CommunityID: &communityID,
		Action: "admin.invite_rotated", EntityType: "community", EntityID: communityID,
		Metadata: map[string]string{}, CreatedAt: now,
	})
	return domain.InviteInfo{
		CommunityID: community.ID, CommunityName: community.Name, RotatedAt: &now,
	}, nil
}

func (f *fakeStore) ListReports(_ context.Context, communityID uuid.UUID, status string, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.AdminReport, error) {
	var result []domain.AdminReport
	for _, report := range f.reports {
		if report.CommunityID != communityID {
			continue
		}
		if status != "" && report.Status != status {
			continue
		}
		if before != nil && beforeID != nil {
			if !report.CreatedAt.Before(*before) &&
				!(report.CreatedAt.Equal(*before) && strings.Compare(report.ID.String(), beforeID.String()) < 0) {
				continue
			}
		}
		result = append(result, report)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].ID.String() > result[j].ID.String()
		}
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (f *fakeStore) GetReport(_ context.Context, reportID uuid.UUID) (domain.AdminReport, error) {
	report, ok := f.reports[reportID]
	if !ok {
		return domain.AdminReport{}, domain.NewError(domain.CodeNotFound)
	}
	return report, nil
}

func (f *fakeStore) GetReportTarget(_ context.Context, report domain.AdminReport) (domain.ReportTarget, error) {
	if target, ok := f.targets[report.TargetID]; ok {
		return target, nil
	}
	return domain.ReportTarget{Type: report.TargetType, Unavailable: true}, nil
}

func (f *fakeStore) ResolveReport(_ context.Context, reportID, adminID uuid.UUID, note string, now time.Time) (domain.AdminReport, bool, error) {
	report, ok := f.reports[reportID]
	if !ok {
		return domain.AdminReport{}, false, domain.NewError(domain.CodeNotFound)
	}
	if f.resolveRace {
		report.Status = f.resolveRaceState
		if report.Status == "dismissed" {
			report.Resolution = "dismissed"
			report.ResolvedAt = &now
			report.ResolvedBy = &adminID
		}
		f.reports[reportID] = report
		return report, false, nil
	}
	if report.Status != "open" {
		return report, false, nil
	}
	report.Status = "dismissed"
	report.Resolution = "dismissed"
	report.ResolutionNote = note
	report.ResolvedAt = &now
	report.ResolvedBy = &adminID
	f.reports[reportID] = report
	f.audits = append(f.audits, domain.AuditEvent{
		ID: uuid.New(), ActorID: &adminID, CommunityID: &report.CommunityID,
		Action: "admin.report_resolved", EntityType: "report", EntityID: report.ID,
		Metadata: map[string]string{"outcome": "dismissed"}, CreatedAt: now,
	})
	return report, true, nil
}

func (f *fakeStore) AppendAudit(_ context.Context, event domain.AuditEvent) error {
	f.audits = append(f.audits, event)
	return nil
}

func (f *fakeStore) countAudits(action string) int {
	count := 0
	for _, event := range f.audits {
		if event.Action == action {
			count++
		}
	}
	return count
}

func newTestService(store *fakeStore) *Service {
	service := NewService(store)
	service.now = func() time.Time { return time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC) }
	service.newCode = func() (string, error) { return "RAW-INVITE-CODE", nil }
	return service
}

func fixture(t *testing.T) (*fakeStore, *Service, uuid.UUID, uuid.UUID, uuid.UUID, domain.AdminReport) {
	t.Helper()
	store := newFakeStore()
	service := newTestService(store)
	communityA := uuid.New()
	communityB := uuid.New()
	adminA := uuid.New()
	adminB := uuid.New()
	reporter := uuid.New()
	target := uuid.New()
	now := service.now()
	store.communities[communityA] = domain.Community{ID: communityA, Name: "Community A", Status: "active"}
	store.communities[communityB] = domain.Community{ID: communityB, Name: "Community B", Status: "active"}
	store.hasAdminRole[adminA] = true
	store.hasAdminRole[adminB] = true
	store.communityAdmins[adminKey(adminA, communityA)] = true
	store.communityAdmins[adminKey(adminB, communityB)] = true
	report := domain.AdminReport{
		ID: uuid.New(), ReporterID: reporter, CommunityID: communityA,
		TargetType: "user", TargetID: target, Reason: "Belästigung im Chat",
		Status: "open", CreatedAt: now.Add(-time.Hour),
	}
	store.reports[report.ID] = report
	store.targets[target] = domain.ReportTarget{
		Type: "user", User: &domain.ReportedUser{ID: target, DisplayName: "Zielperson", Status: "active"},
	}
	return store, service, communityA, communityB, adminA, report
}

func TestCrossCommunityAccessIsNotFound(t *testing.T) {
	store, service, communityA, _, _, report := fixture(t)
	adminB := uuid.New()
	store.hasAdminRole[adminB] = true
	store.communityAdmins[adminKey(adminB, uuid.New())] = true

	if _, err := service.Report(context.Background(), adminB, report.ID); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("Report() error = %v, want NOT_FOUND", err)
	}
	if _, _, err := service.Resolve(context.Background(), adminB, report.ID, ""); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("Resolve() error = %v, want NOT_FOUND", err)
	}
	if _, err := service.Invite(context.Background(), adminB, communityA); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("Invite() error = %v, want NOT_FOUND", err)
	}
	if _, err := service.Reports(context.Background(), adminB, communityA, "", "", 10); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("Reports() error = %v, want NOT_FOUND", err)
	}
	if len(store.audits) != 0 {
		t.Fatalf("audit rows = %d, want 0 for denied access", len(store.audits))
	}
}

func TestReportViewAuditsWithoutReason(t *testing.T) {
	store, service, _, _, adminA, report := fixture(t)
	detail, err := service.Report(context.Background(), adminA, report.ID)
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if detail.Report.ID != report.ID || detail.Target.User == nil {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	if got := store.countAudits("admin.report_viewed"); got != 1 {
		t.Fatalf("admin.report_viewed rows = %d, want 1", got)
	}
	for _, event := range store.audits {
		if event.CommunityID == nil || *event.CommunityID != report.CommunityID {
			t.Fatalf("audit community = %v, want %s", event.CommunityID, report.CommunityID)
		}
		for key, value := range event.Metadata {
			if strings.Contains(strings.ToLower(key), "reason") || strings.Contains(value, report.Reason) {
				t.Fatalf("audit metadata leaks report reason: %v", event.Metadata)
			}
		}
	}
}

func TestInviteRotationReturnsRawCodeExactlyOnce(t *testing.T) {
	store, service, communityA, _, adminA, _ := fixture(t)

	before, err := service.Invite(context.Background(), adminA, communityA)
	if err != nil {
		t.Fatalf("Invite() error = %v", err)
	}
	if before.Code != "" {
		t.Fatalf("Invite() code = %q, want empty before rotation", before.Code)
	}

	rotated, err := service.RotateInvite(context.Background(), adminA, communityA)
	if err != nil {
		t.Fatalf("RotateInvite() error = %v", err)
	}
	if rotated.Code != "RAW-INVITE-CODE" {
		t.Fatalf("RotateInvite() code = %q", rotated.Code)
	}
	if store.rotatedHashes[communityA] != hashInviteCode("RAW-INVITE-CODE") {
		t.Fatalf("stored hash = %q", store.rotatedHashes[communityA])
	}
	if rotated.RotatedAt == nil {
		t.Fatal("RotateInvite() did not set rotated_at")
	}
	if got := store.countAudits("admin.invite_rotated"); got != 1 {
		t.Fatalf("admin.invite_rotated rows = %d, want 1", got)
	}

	after, err := service.Invite(context.Background(), adminA, communityA)
	if err != nil {
		t.Fatalf("Invite() after rotation error = %v", err)
	}
	if after.Code != "" {
		t.Fatalf("Invite() after rotation returned code %q, want empty", after.Code)
	}
	for _, event := range store.audits {
		if strings.Contains(event.Action, "invite") && len(event.Metadata) != 0 {
			t.Fatalf("invite audit metadata = %v, want empty", event.Metadata)
		}
		if event.Action == "admin.invite_rotated" &&
			(event.CommunityID == nil || *event.CommunityID != communityA) {
			t.Fatalf("rotation audit community = %v", event.CommunityID)
		}
	}
}

func TestResolveIsIdempotentAndAuditsOnce(t *testing.T) {
	store, service, _, _, adminA, report := fixture(t)
	detail, changed, err := service.Resolve(context.Background(), adminA, report.ID, "  geprüft  ")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !changed || detail.Report.Status != "dismissed" || detail.Report.Resolution != "dismissed" {
		t.Fatalf("Resolve() = %+v changed=%v", detail, changed)
	}
	if detail.Report.ResolutionNote != "geprüft" {
		t.Fatalf("resolution note = %q", detail.Report.ResolutionNote)
	}
	if got := store.countAudits("admin.report_resolved"); got != 1 {
		t.Fatalf("admin.report_resolved rows = %d, want 1", got)
	}

	repeated, changed, err := service.Resolve(context.Background(), adminA, report.ID, "again")
	if err != nil {
		t.Fatalf("second Resolve() error = %v", err)
	}
	if changed || repeated.Report.Status != "dismissed" {
		t.Fatalf("second Resolve() = %+v changed=%v", repeated, changed)
	}
	if got := store.countAudits("admin.report_resolved"); got != 1 {
		t.Fatalf("admin.report_resolved rows after repeat = %d, want 1", got)
	}
	for _, event := range store.audits {
		if event.Action == "admin.report_resolved" {
			if event.Metadata["outcome"] != "dismissed" {
				t.Fatalf("resolution audit metadata = %v", event.Metadata)
			}
			if strings.Contains(strings.Join(values(event.Metadata), " "), "geprüft") {
				t.Fatalf("resolution audit leaks note: %v", event.Metadata)
			}
		}
	}
}

func TestResolveConflictsAndValidation(t *testing.T) {
	store, service, _, _, adminA, report := fixture(t)
	report.Status = "escalated"
	store.reports[report.ID] = report
	if _, _, err := service.Resolve(context.Background(), adminA, report.ID, ""); domain.CodeOf(err) != domain.CodeConflict {
		t.Fatalf("Resolve() error = %v, want CONFLICT", err)
	}

	report.Status = "open"
	store.reports[report.ID] = report
	tooLong := strings.Repeat("x", 501)
	if _, _, err := service.Resolve(context.Background(), adminA, report.ID, tooLong); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Resolve() long note error = %v, want VALIDATION_ERROR", err)
	}
	if len(store.audits) != 0 {
		t.Fatalf("audit rows = %d, want 0", len(store.audits))
	}
}

func TestResolveRaceUsesCurrentState(t *testing.T) {
	store, service, _, _, adminA, report := fixture(t)
	store.resolveRace = true
	store.resolveRaceState = "dismissed"
	detail, changed, err := service.Resolve(context.Background(), adminA, report.ID, "")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if changed || detail.Report.Status != "dismissed" {
		t.Fatalf("race Resolve() = %+v changed=%v", detail, changed)
	}

	report.Status = "open"
	store.reports[report.ID] = report
	store.resolveRaceState = "escalated"
	if _, _, err := service.Resolve(context.Background(), adminA, report.ID, ""); domain.CodeOf(err) != domain.CodeConflict {
		t.Fatalf("race conflict error = %v, want CONFLICT", err)
	}
}

func TestReportsAreCommunityScopedAndPaginated(t *testing.T) {
	store, service, communityA, communityB, adminA, reportA := fixture(t)
	now := service.now()
	older := reportA
	older.ID = uuid.New()
	older.CreatedAt = now.Add(-2 * time.Hour)
	store.reports[older.ID] = older
	foreign := domain.AdminReport{
		ID: uuid.New(), ReporterID: uuid.New(), CommunityID: communityB,
		TargetType: "user", TargetID: uuid.New(), Reason: "andere Community",
		Status: "open", CreatedAt: now,
	}
	store.reports[foreign.ID] = foreign

	page, err := service.Reports(context.Background(), adminA, communityA, "", "", 1)
	if err != nil {
		t.Fatalf("Reports() error = %v", err)
	}
	if len(page.Reports) != 1 || page.Reports[0].ID != reportA.ID {
		t.Fatalf("first page = %+v", page.Reports)
	}
	if page.NextCursor == "" {
		t.Fatal("expected a next cursor")
	}
	if page.Community.ID != communityA {
		t.Fatalf("page community = %s", page.Community.ID)
	}

	second, err := service.Reports(context.Background(), adminA, communityA, "", page.NextCursor, 1)
	if err != nil {
		t.Fatalf("second Reports() error = %v", err)
	}
	if len(second.Reports) != 1 || second.Reports[0].ID != older.ID {
		t.Fatalf("second page = %+v", second.Reports)
	}

	open, err := service.Reports(context.Background(), adminA, communityA, "open", "", 10)
	if err != nil {
		t.Fatalf("filtered Reports() error = %v", err)
	}
	for _, report := range open.Reports {
		if report.CommunityID != communityA {
			t.Fatalf("leaked report from %s", report.CommunityID)
		}
		if report.Status != "open" {
			t.Fatalf("filter leaked status %s", report.Status)
		}
	}
	if got := store.countAudits("admin.reports_listed"); got != 3 {
		t.Fatalf("admin.reports_listed rows = %d, want 3", got)
	}
}

func TestReportsRejectsInvalidStatus(t *testing.T) {
	_, service, communityA, _, adminA, _ := fixture(t)
	if _, err := service.Reports(context.Background(), adminA, communityA, "escalated", "", 10); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Reports() error = %v, want VALIDATION_ERROR", err)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	now := time.Date(2026, 11, 22, 12, 0, 0, 123456789, time.UTC)
	id := uuid.New()
	decodedTime, decodedID, err := decodeCursor(encodeCursor(now, id))
	if err != nil {
		t.Fatalf("decodeCursor() error = %v", err)
	}
	if !decodedTime.Equal(now) || decodedID != id {
		t.Fatalf("round trip = %s %s", decodedTime, decodedID)
	}
	if _, _, err := decodeCursor("not-base64"); err == nil {
		t.Fatal("decodeCursor() accepted garbage")
	}
}

func TestCommunitiesAndRole(t *testing.T) {
	store, service, communityA, _, adminA, _ := fixture(t)
	communities, err := service.Communities(context.Background(), adminA)
	if err != nil {
		t.Fatalf("Communities() error = %v", err)
	}
	if len(communities) != 1 || communities[0].ID != communityA {
		t.Fatalf("Communities() = %+v", communities)
	}
	if ok, err := service.HasAdminRole(context.Background(), adminA); err != nil || !ok {
		t.Fatalf("HasAdminRole() = %v, %v", ok, err)
	}
	if ok, err := service.HasAdminRole(context.Background(), uuid.New()); err != nil || ok {
		t.Fatalf("HasAdminRole() unknown = %v, %v", ok, err)
	}
	store.hasAdminRole[adminA] = false
	if ok, _ := service.HasAdminRole(context.Background(), adminA); ok {
		t.Fatal("HasAdminRole() should follow the store")
	}
}

func values(metadata map[string]string) []string {
	result := make([]string, 0, len(metadata))
	for _, value := range metadata {
		result = append(result, value)
	}
	return result
}
