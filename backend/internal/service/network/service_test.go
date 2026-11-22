package network

import (
	"context"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type fakeNetworkStore struct {
	shared  []uuid.UUID
	members map[string]bool
	reports []domain.Report
}

func (f *fakeNetworkStore) membershipKey(communityID, userID uuid.UUID) string {
	return communityID.String() + ":" + userID.String()
}

func (f *fakeNetworkStore) ListMemberships(context.Context, uuid.UUID) ([]domain.CommunityMembership, error) {
	return nil, nil
}

func (f *fakeNetworkStore) FindCommunityByInviteHash(context.Context, string) (domain.Community, error) {
	return domain.Community{}, domain.NewError(domain.CodeInvalidInvite)
}

func (f *fakeNetworkStore) AddMembership(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

func (f *fakeNetworkStore) IsActiveMember(_ context.Context, communityID, userID uuid.UUID) (bool, error) {
	return f.members[f.membershipKey(communityID, userID)], nil
}

func (f *fakeNetworkStore) ListConnections(context.Context, uuid.UUID) ([]domain.ConnectionView, error) {
	return nil, nil
}

func (f *fakeNetworkStore) CreateConnection(context.Context, domain.Connection) (domain.Connection, error) {
	return domain.Connection{}, nil
}

func (f *fakeNetworkStore) AcceptConnection(context.Context, uuid.UUID, uuid.UUID, time.Time) (domain.Connection, error) {
	return domain.Connection{}, nil
}

func (f *fakeNetworkStore) DeclineConnection(context.Context, uuid.UUID, uuid.UUID, time.Time) (domain.Connection, error) {
	return domain.Connection{}, nil
}

func (f *fakeNetworkStore) DeleteConnection(context.Context, uuid.UUID, uuid.UUID) error { return nil }

func (f *fakeNetworkStore) AreConnected(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeNetworkStore) IsBlocked(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeNetworkStore) FindSharedCommunities(context.Context, uuid.UUID, uuid.UUID) ([]uuid.UUID, error) {
	return f.shared, nil
}

func (f *fakeNetworkStore) GetRequestCommunity(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, domain.NewError(domain.CodeNotFound)
}

func (f *fakeNetworkStore) GetMessageCommunity(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, domain.NewError(domain.CodeNotFound)
}

func (f *fakeNetworkStore) IsChatMember(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeNetworkStore) BlockUser(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

func (f *fakeNetworkStore) UnblockUser(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *fakeNetworkStore) CreateReport(_ context.Context, report domain.Report, _ time.Time) error {
	f.reports = append(f.reports, report)
	return nil
}

func (f *fakeNetworkStore) AppendAudit(context.Context, domain.AuditEvent) error { return nil }

func newNetworkTestService(store Store) *Service {
	service := NewService(store)
	service.now = func() time.Time { return time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC) }
	service.newID = func() uuid.UUID { return uuid.New() }
	return service
}

func TestReportWithoutExplicitCommunityRequiresSharedCommunity(t *testing.T) {
	service := newNetworkTestService(&fakeNetworkStore{})
	reporter, target := uuid.New(), uuid.New()
	if _, err := service.Report(context.Background(), reporter, uuid.Nil, "user", target, "Belästigung"); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() error = %v, want VALIDATION_ERROR", err)
	}
}

func TestReportRejectsAmbiguousSharedCommunities(t *testing.T) {
	communityA, communityB := uuid.New(), uuid.New()
	reporter, target := uuid.New(), uuid.New()
	store := &fakeNetworkStore{
		shared: []uuid.UUID{communityA, communityB},
		members: map[string]bool{
			communityA.String() + ":" + reporter.String(): true,
			communityA.String() + ":" + target.String():   true,
			communityB.String() + ":" + reporter.String(): true,
			communityB.String() + ":" + target.String():   true,
		},
	}
	service := newNetworkTestService(store)
	if _, err := service.Report(context.Background(), reporter, uuid.Nil, "user", target, "Belästigung"); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() error = %v, want VALIDATION_ERROR", err)
	}
}

func TestReportRequiresActiveCommunityMembers(t *testing.T) {
	communityID := uuid.New()
	reporter, target := uuid.New(), uuid.New()
	store := &fakeNetworkStore{members: map[string]bool{
		communityID.String() + ":" + reporter.String(): true,
	}}
	service := newNetworkTestService(store)
	if _, err := service.Report(context.Background(), reporter, communityID, "user", target, "Belästigung"); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() error = %v, want VALIDATION_ERROR", err)
	}
	if len(store.reports) != 0 {
		t.Fatalf("reports created = %d, want 0", len(store.reports))
	}
}

func TestReportCreatesScopedUserReport(t *testing.T) {
	communityID := uuid.New()
	reporter, target := uuid.New(), uuid.New()
	store := &fakeNetworkStore{members: map[string]bool{
		communityID.String() + ":" + reporter.String(): true,
		communityID.String() + ":" + target.String():   true,
	}}
	service := newNetworkTestService(store)
	report, err := service.Report(context.Background(), reporter, communityID, "user", target, "Belästigung im Chat")
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if report.CommunityID != communityID || report.Status != "open" {
		t.Fatalf("report = %+v", report)
	}
	if len(store.reports) != 1 {
		t.Fatalf("reports created = %d, want 1", len(store.reports))
	}
}

func TestReportRejectsInvalidTargetAndReason(t *testing.T) {
	service := newNetworkTestService(&fakeNetworkStore{})
	if _, err := service.Report(context.Background(), uuid.New(), uuid.New(), "chat", uuid.New(), "Belästigung"); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() invalid target error = %v, want VALIDATION_ERROR", err)
	}
	if _, err := service.Report(context.Background(), uuid.New(), uuid.New(), "user", uuid.New(), "zu"); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() short reason error = %v, want VALIDATION_ERROR", err)
	}
}

func TestReportRejectsUnknownRequestCommunity(t *testing.T) {
	service := newNetworkTestService(&fakeNetworkStore{})
	if _, err := service.Report(context.Background(), uuid.New(), uuid.New(), "request", uuid.New(), "Belästigung"); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatalf("Report() error = %v, want NOT_FOUND", err)
	}
}

func TestReportTrimsReason(t *testing.T) {
	communityID := uuid.New()
	reporter, target := uuid.New(), uuid.New()
	store := &fakeNetworkStore{members: map[string]bool{
		communityID.String() + ":" + reporter.String(): true,
		communityID.String() + ":" + target.String():   true,
	}}
	service := newNetworkTestService(store)
	if _, err := service.Report(context.Background(), reporter, communityID, "user", target, "  zu  "); domain.CodeOf(err) != domain.CodeValidation {
		t.Fatalf("Report() error = %v, want VALIDATION_ERROR", err)
	}
}
