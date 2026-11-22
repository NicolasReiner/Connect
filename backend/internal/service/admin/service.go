// Package admin implements the community-scoped administration use cases:
// invite rotation and report review. It deliberately exposes no member,
// profile, chat or intro data.
package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// Store is the persistence contract for administration.
type Store interface {
	ListAdminCommunities(ctx context.Context, userID uuid.UUID) ([]domain.Community, error)
	HasAdminRole(ctx context.Context, userID uuid.UUID) (bool, error)
	IsCommunityAdmin(ctx context.Context, userID, communityID uuid.UUID) (bool, error)
	GetCommunity(ctx context.Context, communityID uuid.UUID) (domain.Community, error)
	GetInviteInfo(ctx context.Context, communityID uuid.UUID) (domain.InviteInfo, error)
	RotateInvite(ctx context.Context, communityID, adminID uuid.UUID, hash string, now time.Time) (domain.InviteInfo, error)
	ListReports(ctx context.Context, communityID uuid.UUID, status string, before *time.Time, beforeID *uuid.UUID, limit int) ([]domain.AdminReport, error)
	GetReport(ctx context.Context, reportID uuid.UUID) (domain.AdminReport, error)
	GetReportTarget(ctx context.Context, report domain.AdminReport) (domain.ReportTarget, error)
	ResolveReport(ctx context.Context, reportID, adminID uuid.UUID, note string, now time.Time) (domain.AdminReport, bool, error)
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Service implements the admin use cases.
type Service struct {
	store   Store
	now     func() time.Time
	newID   func() uuid.UUID
	newCode func() (string, error)
}

// NewService wires an admin service.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now, newID: uuid.New, newCode: randomInviteCode}
}

// Communities returns the active communities the caller administers.
func (s *Service) Communities(ctx context.Context, adminID uuid.UUID) ([]domain.Community, error) {
	return s.store.ListAdminCommunities(ctx, adminID)
}

// HasAdminRole reports whether the caller administers at least one community.
func (s *Service) HasAdminRole(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.store.HasAdminRole(ctx, userID)
}

// Invite returns the invite metadata without the raw code.
func (s *Service) Invite(ctx context.Context, adminID, communityID uuid.UUID) (domain.InviteInfo, error) {
	if err := s.requireCommunityAdmin(ctx, adminID, communityID); err != nil {
		return domain.InviteInfo{}, err
	}
	info, err := s.store.GetInviteInfo(ctx, communityID)
	if err != nil {
		return domain.InviteInfo{}, err
	}
	if err := s.audit(ctx, adminID, communityID, "admin.invite_viewed", "community", communityID, nil); err != nil {
		return domain.InviteInfo{}, err
	}
	return info, nil
}

// RotateInvite replaces the invite code and returns the raw code exactly once.
func (s *Service) RotateInvite(ctx context.Context, adminID, communityID uuid.UUID) (domain.InviteInfo, error) {
	if err := s.requireCommunityAdmin(ctx, adminID, communityID); err != nil {
		return domain.InviteInfo{}, err
	}
	code, err := s.newCode()
	if err != nil {
		return domain.InviteInfo{}, err
	}
	info, err := s.store.RotateInvite(ctx, communityID, adminID, hashInviteCode(code), s.now().UTC())
	if err != nil {
		return domain.InviteInfo{}, err
	}
	info.Code = code
	return info, nil
}

// Reports returns one page of reports for a community and audits the access.
func (s *Service) Reports(ctx context.Context, adminID, communityID uuid.UUID, status, cursor string, limit int) (domain.AdminReportPage, error) {
	if err := s.requireCommunityAdmin(ctx, adminID, communityID); err != nil {
		return domain.AdminReportPage{}, err
	}
	status = strings.TrimSpace(status)
	switch status {
	case "", "open", "dismissed":
	default:
		return domain.AdminReportPage{}, domain.NewError(domain.CodeValidation)
	}
	if limit < 1 || limit > 100 {
		limit = 30
	}
	var before *time.Time
	var beforeID *uuid.UUID
	if cursor != "" {
		t, id, err := decodeCursor(cursor)
		if err != nil {
			return domain.AdminReportPage{}, domain.NewError(domain.CodeValidation)
		}
		before, beforeID = &t, &id
	}
	community, err := s.store.GetCommunity(ctx, communityID)
	if err != nil {
		return domain.AdminReportPage{}, err
	}
	reports, err := s.store.ListReports(ctx, communityID, status, before, beforeID, limit)
	if err != nil {
		return domain.AdminReportPage{}, err
	}
	next := ""
	if len(reports) == limit && len(reports) > 0 {
		last := reports[len(reports)-1]
		next = encodeCursor(last.CreatedAt, last.ID)
	}
	metadata := map[string]string{}
	if status != "" {
		metadata["status"] = status
	}
	if err := s.audit(ctx, adminID, communityID, "admin.reports_listed", "community", communityID, metadata); err != nil {
		return domain.AdminReportPage{}, err
	}
	return domain.AdminReportPage{Community: community, Reports: reports, NextCursor: next}, nil
}

// Report returns one report and exactly its reported object, audited.
func (s *Service) Report(ctx context.Context, adminID, reportID uuid.UUID) (domain.AdminReportDetail, error) {
	report, err := s.store.GetReport(ctx, reportID)
	if err != nil {
		return domain.AdminReportDetail{}, err
	}
	if ok, err := s.store.IsCommunityAdmin(ctx, adminID, report.CommunityID); err != nil {
		return domain.AdminReportDetail{}, err
	} else if !ok {
		return domain.AdminReportDetail{}, domain.NewError(domain.CodeNotFound)
	}
	target, err := s.store.GetReportTarget(ctx, report)
	if err != nil {
		return domain.AdminReportDetail{}, err
	}
	if err := s.audit(ctx, adminID, report.CommunityID, "admin.report_viewed", "report", report.ID,
		map[string]string{"target_type": report.TargetType}); err != nil {
		return domain.AdminReportDetail{}, err
	}
	return domain.AdminReportDetail{Report: report, Target: target}, nil
}

// Resolve dismisses an open report. Repeated dismissal is idempotent and does
// not create a second resolution audit event. The returned detail lets the
// handler render the result without issuing an extra audited read.
func (s *Service) Resolve(ctx context.Context, adminID, reportID uuid.UUID, note string) (domain.AdminReportDetail, bool, error) {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return domain.AdminReportDetail{}, false, domain.NewError(domain.CodeValidation)
	}
	report, err := s.store.GetReport(ctx, reportID)
	if err != nil {
		return domain.AdminReportDetail{}, false, err
	}
	if ok, err := s.store.IsCommunityAdmin(ctx, adminID, report.CommunityID); err != nil {
		return domain.AdminReportDetail{}, false, err
	} else if !ok {
		return domain.AdminReportDetail{}, false, domain.NewError(domain.CodeNotFound)
	}
	if report.Status == "dismissed" {
		detail, err := s.detail(ctx, report)
		return detail, false, err
	}
	if report.Status != "open" {
		return domain.AdminReportDetail{}, false, domain.NewError(domain.CodeConflict)
	}
	resolved, changed, err := s.store.ResolveReport(ctx, reportID, adminID, note, s.now().UTC())
	if err != nil {
		return domain.AdminReportDetail{}, false, err
	}
	if changed {
		detail, err := s.detail(ctx, resolved)
		return detail, true, err
	}
	current, err := s.store.GetReport(ctx, reportID)
	if err != nil {
		return domain.AdminReportDetail{}, false, err
	}
	if current.Status == "dismissed" {
		detail, err := s.detail(ctx, current)
		return detail, false, err
	}
	return domain.AdminReportDetail{}, false, domain.NewError(domain.CodeConflict)
}

func (s *Service) detail(ctx context.Context, report domain.AdminReport) (domain.AdminReportDetail, error) {
	target, err := s.store.GetReportTarget(ctx, report)
	if err != nil {
		return domain.AdminReportDetail{}, err
	}
	return domain.AdminReportDetail{Report: report, Target: target}, nil
}

func (s *Service) requireCommunityAdmin(ctx context.Context, adminID, communityID uuid.UUID) error {
	ok, err := s.store.IsCommunityAdmin(ctx, adminID, communityID)
	if err != nil {
		return err
	}
	if !ok {
		// A community admin must not learn whether another community exists.
		return domain.NewError(domain.CodeNotFound)
	}
	return nil
}

func (s *Service) audit(ctx context.Context, adminID, communityID uuid.UUID, action, entityType string, entityID uuid.UUID, metadata map[string]string) error {
	if metadata == nil {
		metadata = map[string]string{}
	}
	return s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &adminID, CommunityID: &communityID,
		Action: action, EntityType: entityType, EntityID: entityID,
		Metadata: metadata, CreatedAt: s.now().UTC(),
	})
}

func randomInviteCode() (string, error) {
	buffer := make([]byte, 20)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashInviteCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(
		[]byte(t.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return t, id, nil
}
