// Package request implements request validation, quotas, matching
// orchestration, status tracking, rematch and completion.
package request

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/service/matching"
	"github.com/google/uuid"
)

// Store is the persistence contract for requests.
type Store interface {
	SaveNewRequest(ctx context.Context, req domain.Request, candidate *domain.MatchCandidate, intro *domain.IntroRequest, notification *domain.Notification) error
	SaveRematch(ctx context.Context, req domain.Request, candidate domain.MatchCandidate, intro *domain.IntroRequest, notification domain.Notification) error
	UpdateRequestAttempt(ctx context.Context, id, requesterID uuid.UUID, from []domain.RequestStatus, to domain.RequestStatus, attempts int, expiresAt *time.Time, now time.Time) error
	GetRequest(ctx context.Context, id uuid.UUID) (domain.Request, error)
	ListRequests(ctx context.Context, requesterID uuid.UUID, limit int, before *time.Time) ([]domain.RequestListItem, error)
	CountOpenRequests(ctx context.Context, requesterID uuid.UUID) (int, error)
	CountRequestsSince(ctx context.Context, requesterID uuid.UUID, since time.Time) (int, error)
	GetLatestCandidate(ctx context.Context, requestID uuid.UUID) (*domain.MatchCandidate, error)
	GetIntroByCandidate(ctx context.Context, candidateID uuid.UUID) (*domain.IntroRequest, error)
	GetChatIDByIntro(ctx context.Context, introID uuid.UUID) (*uuid.UUID, error)
	GetUserSummary(ctx context.Context, userID uuid.UUID) (domain.UserSummary, error)
	CancelRequest(ctx context.Context, id, requesterID uuid.UUID, now time.Time) error
	CompleteRequest(ctx context.Context, id, requesterID uuid.UUID, now time.Time) error
	AppendAudit(ctx context.Context, event domain.AuditEvent) error
}

// Matcher is the narrow matching contract consumed here.
type Matcher interface {
	Match(ctx context.Context, input matching.Input) (*domain.MatchResult, error)
}

// ConsentChecker verifies required consents.
type ConsentChecker interface {
	HasRequiredConsents(ctx context.Context, userID uuid.UUID, types []domain.ConsentType, policyVersion string) (bool, error)
}

// CommunityChecker verifies community membership.
type CommunityChecker interface {
	IsActiveMember(ctx context.Context, communityID, userID uuid.UUID) (bool, error)
}

// Settings are request-relevant config values.
type Settings struct {
	PolicyVersion  string
	MaxLength      int
	OpenRequests   int
	RequestsPerDay int
	MaxAttempts    int
	IntroExpiry    time.Duration
}

// Service implements request use cases.
type Service struct {
	store     Store
	matcher   Matcher
	consents  ConsentChecker
	community CommunityChecker
	settings  Settings
	now       func() time.Time
	newID     func() uuid.UUID
}

// NewService wires a request service.
func NewService(store Store, matcher Matcher, consents ConsentChecker, community CommunityChecker, settings Settings) *Service {
	return &Service{
		store: store, matcher: matcher, consents: consents, community: community,
		settings: settings, now: time.Now, newID: uuid.New,
	}
}

// CreateInput is the one-sentence request payload.
type CreateInput struct {
	CommunityID uuid.UUID
	Text        string
}

var emailPattern = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)

// Create validates, matches and atomically stores a request with exactly one
// intro (or NO_MATCH).
func (s *Service) Create(ctx context.Context, requesterID uuid.UUID, input CreateInput) (domain.RequestDetail, error) {
	text, err := s.validateText(input.Text)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	ok, err := s.consents.HasRequiredConsents(ctx, requesterID, domain.RequiredConsentTypes, s.settings.PolicyVersion)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if !ok {
		return domain.RequestDetail{}, domain.NewError(domain.CodeConsentRequired)
	}
	if member, err := s.community.IsActiveMember(ctx, input.CommunityID, requesterID); err != nil {
		return domain.RequestDetail{}, err
	} else if !member {
		return domain.RequestDetail{}, domain.NewError(domain.CodeForbidden)
	}
	if err := s.checkQuotas(ctx, requesterID); err != nil {
		return domain.RequestDetail{}, err
	}
	now := s.now().UTC()
	request := domain.Request{
		ID: s.newID(), RequesterID: requesterID, CommunityID: input.CommunityID,
		Text: text, Status: domain.RequestMatching, Attempts: 1,
		CreatedAt: now, UpdatedAt: now,
	}
	match, matchErr := s.matcher.Match(ctx, matching.Input{
		RequesterID: requesterID, CommunityID: input.CommunityID,
		RequestID: request.ID, Text: text,
	})
	if matchErr != nil {
		return domain.RequestDetail{}, matchErr
	}
	var candidate *domain.MatchCandidate
	var intro *domain.IntroRequest
	var notification *domain.Notification
	if match == nil {
		request.Status = domain.RequestNoMatch
	} else {
		expires := now.Add(s.settings.IntroExpiry)
		request.Status = domain.RequestWaitingForIntro
		request.ExpiresAt = &expires
		candidate = &domain.MatchCandidate{
			ID: s.newID(), RequestID: request.ID, TargetID: match.TargetID,
			MutualContactID: match.MutualContactID, Score: match.Score,
			ScoreVersion: match.ScoreVersion, Reasons: match.Reasons,
			MatchedSkills: match.MatchedSkills, Status: "active", CreatedAt: now,
		}
		intro = &domain.IntroRequest{
			ID: s.newID(), RequestID: request.ID, CandidateID: candidate.ID,
			MutualContactID: match.MutualContactID, Status: domain.IntroPending,
			CreatedAt: now, ExpiresAt: expires,
		}
		notification = &domain.Notification{
			ID: s.newID(), UserID: match.MutualContactID,
			Type: domain.NotifyIntroCreated, EntityType: "intro_request",
			EntityID: intro.ID, CreatedAt: now,
			Payload: map[string]string{
				"intro_id": intro.ID.String(), "request_id": request.ID.String(),
			},
		}
	}
	if err := s.store.SaveNewRequest(ctx, request, candidate, intro, notification); err != nil {
		return domain.RequestDetail{}, err
	}
	s.audit(ctx, requesterID, "request.created", request.ID, map[string]string{"status": string(request.Status)})
	detail, err := s.detail(ctx, request)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if match == nil {
		// Keyword identification could not map the (e.g. speech recognized) text
		// onto any known skill. Instead of silently ending the attempt, ask the
		// requester for a more precise competency.
		detail.Clarification = s.clarifyRequest(text)
	}
	return detail, nil
}

// List returns the caller's requests.
func (s *Service) List(ctx context.Context, requesterID uuid.UUID, limit int, before *time.Time) ([]domain.RequestListItem, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	return s.store.ListRequests(ctx, requesterID, limit, before)
}

// Get returns the requester's role-aware detail. The target is only revealed
// after approval, never while waiting or after decline/expiry.
func (s *Service) Get(ctx context.Context, requesterID, requestID uuid.UUID) (domain.RequestDetail, error) {
	req, err := s.store.GetRequest(ctx, requestID)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if req.RequesterID != requesterID {
		return domain.RequestDetail{}, domain.NewError(domain.CodeForbidden)
	}
	return s.detail(ctx, req)
}

// Rematch starts the next attempt, up to the configured limit.
func (s *Service) Rematch(ctx context.Context, requesterID, requestID uuid.UUID) (domain.RequestDetail, error) {
	req, err := s.store.GetRequest(ctx, requestID)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if req.RequesterID != requesterID {
		return domain.RequestDetail{}, domain.NewError(domain.CodeForbidden)
	}
	if !req.Status.Rematchable() {
		return domain.RequestDetail{}, domain.NewError(domain.CodeConflict)
	}
	if req.Attempts >= s.settings.MaxAttempts {
		return domain.RequestDetail{}, domain.NewError(domain.CodeQuotaExceeded)
	}
	ok, err := s.consents.HasRequiredConsents(ctx, requesterID, domain.RequiredConsentTypes, s.settings.PolicyVersion)
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if !ok {
		return domain.RequestDetail{}, domain.NewError(domain.CodeConsentRequired)
	}
	now := s.now().UTC()
	attempts := req.Attempts + 1
	match, err := s.matcher.Match(ctx, matching.Input{
		RequesterID: requesterID, CommunityID: req.CommunityID,
		RequestID: req.ID, Text: req.Text,
	})
	if err != nil {
		return domain.RequestDetail{}, err
	}
	if match == nil {
		from := []domain.RequestStatus{domain.RequestNoMatch, domain.RequestIntroDeclined, domain.RequestExpired}
		if err := s.store.UpdateRequestAttempt(ctx, req.ID, requesterID, from,
			domain.RequestNoMatch, attempts, nil, now); err != nil {
			return domain.RequestDetail{}, err
		}
		s.audit(ctx, requesterID, "request.rematch_no_match", req.ID, nil)
		req.Status = domain.RequestNoMatch
		req.Attempts = attempts
		return s.detail(ctx, req)
	}
	expires := now.Add(s.settings.IntroExpiry)
	candidate := domain.MatchCandidate{
		ID: s.newID(), RequestID: req.ID, TargetID: match.TargetID,
		MutualContactID: match.MutualContactID, Score: match.Score,
		ScoreVersion: match.ScoreVersion, Reasons: match.Reasons,
		MatchedSkills: match.MatchedSkills, Status: "active", CreatedAt: now,
	}
	intro := &domain.IntroRequest{
		ID: s.newID(), RequestID: req.ID, CandidateID: candidate.ID,
		MutualContactID: match.MutualContactID, Status: domain.IntroPending,
		CreatedAt: now, ExpiresAt: expires,
	}
	req.Status = domain.RequestWaitingForIntro
	req.Attempts = attempts
	req.ExpiresAt = &expires
	req.UpdatedAt = now
	notification := domain.Notification{
		ID: s.newID(), UserID: match.MutualContactID, Type: domain.NotifyIntroCreated,
		EntityType: "intro_request", EntityID: intro.ID, CreatedAt: now,
		Payload: map[string]string{"intro_id": intro.ID.String(), "request_id": req.ID.String()},
	}
	if err := s.store.SaveRematch(ctx, req, candidate, intro, notification); err != nil {
		return domain.RequestDetail{}, err
	}
	s.audit(ctx, requesterID, "request.rematched", req.ID, nil)
	return s.detail(ctx, req)
}

// Cancel cancels an owned request in an active state.
func (s *Service) Cancel(ctx context.Context, requesterID, requestID uuid.UUID) error {
	if err := s.store.CancelRequest(ctx, requestID, requesterID, s.now().UTC()); err != nil {
		return err
	}
	s.audit(ctx, requesterID, "request.cancelled", requestID, nil)
	return nil
}

// Complete marks an active chat request as done.
func (s *Service) Complete(ctx context.Context, requesterID, requestID uuid.UUID) error {
	if err := s.store.CompleteRequest(ctx, requestID, requesterID, s.now().UTC()); err != nil {
		return err
	}
	s.audit(ctx, requesterID, "request.completed", requestID, nil)
	return nil
}

func (s *Service) detail(ctx context.Context, req domain.Request) (domain.RequestDetail, error) {
	detail := domain.RequestDetail{Request: req}
	candidate, err := s.store.GetLatestCandidate(ctx, req.ID)
	if err != nil || candidate == nil {
		return detail, err
	}
	detail.Candidate = candidate
	detail.MatchedSkills = candidate.MatchedSkills
	intro, err := s.store.GetIntroByCandidate(ctx, candidate.ID)
	if err != nil {
		return detail, err
	}
	detail.Intro = intro
	if intro != nil {
		chatID, err := s.store.GetChatIDByIntro(ctx, intro.ID)
		if err != nil {
			return detail, err
		}
		detail.ChatID = chatID
	}
	contact, err := s.store.GetUserSummary(ctx, candidate.MutualContactID)
	if err != nil {
		return detail, err
	}
	detail.Contact = &contact
	if revealsTarget(req.Status) {
		target, err := s.store.GetUserSummary(ctx, candidate.TargetID)
		if err != nil {
			return detail, err
		}
		detail.Target = &target
	}
	return detail, nil
}

func revealsTarget(status domain.RequestStatus) bool {
	switch status {
	case domain.RequestChatActive, domain.RequestCompleted, domain.RequestClosedByTarget:
		return true
	}
	return false
}

// clarifyRequest builds the system question for requests whose text could not
// be mapped onto any known skill by keyword identification, for example vague
// speech input. The requester can then refine the request via a rematch.
func (s *Service) clarifyRequest(text string) string {
	return fmt.Sprintf(
		"Wir konnten aus deinem Anliegen keine passenden Kompetenzen ablegen. "+
			"Was genau suchst du – zum Beispiel UI Design, Backend oder Finanzen? Dein Satz: %s",
		text,
	)
}

func (s *Service) validateText(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(text)
	if length < 1 || length > s.settings.MaxLength {
		return "", domain.NewError(domain.CodeValidation)
	}
	for _, r := range text {
		if unicode.IsControl(r) {
			return "", domain.NewError(domain.CodeValidation)
		}
	}
	lower := strings.ToLower(text)
	if strings.Contains(lower, "http://") || strings.Contains(lower, "https://") ||
		strings.Contains(lower, "www.") || strings.Contains(lower, "mailto:") ||
		emailPattern.MatchString(text) {
		return "", domain.NewError(domain.CodeValidation)
	}
	return text, nil
}

func (s *Service) checkQuotas(ctx context.Context, requesterID uuid.UUID) error {
	open, err := s.store.CountOpenRequests(ctx, requesterID)
	if err != nil {
		return err
	}
	if open >= s.settings.OpenRequests {
		return domain.NewError(domain.CodeQuotaExceeded)
	}
	today, err := s.store.CountRequestsSince(ctx, requesterID, s.now().UTC().Add(-24*time.Hour))
	if err != nil {
		return err
	}
	if today >= s.settings.RequestsPerDay {
		return domain.NewError(domain.CodeQuotaExceeded)
	}
	return nil
}

func (s *Service) audit(ctx context.Context, actorID uuid.UUID, action string, requestID uuid.UUID, metadata map[string]string) {
	if metadata == nil {
		metadata = map[string]string{}
	}
	_ = s.store.AppendAudit(ctx, domain.AuditEvent{
		ID: s.newID(), ActorID: &actorID, Action: action, EntityType: "request",
		EntityID: requestID, CreatedAt: s.now().UTC(), Metadata: metadata,
	})
}
