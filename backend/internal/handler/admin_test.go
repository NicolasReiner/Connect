package handler

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/config"
	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

type fakeAdminService struct {
	communities []domain.Community
	hasRole     bool
	roleErr     error

	invite    domain.InviteInfo
	inviteErr error

	rotateInfo domain.InviteInfo
	rotateErr  error

	page       domain.AdminReportPage
	reportsErr error

	detail    domain.AdminReportDetail
	reportErr error

	resolveDetail  domain.AdminReportDetail
	resolveChanged bool
	resolveErr     error
	resolveNote    string

	calls []string
}

func (f *fakeAdminService) Communities(context.Context, uuid.UUID) ([]domain.Community, error) {
	f.calls = append(f.calls, "communities")
	return f.communities, nil
}

func (f *fakeAdminService) HasAdminRole(context.Context, uuid.UUID) (bool, error) {
	f.calls = append(f.calls, "has_admin_role")
	return f.hasRole, f.roleErr
}

func (f *fakeAdminService) Invite(context.Context, uuid.UUID, uuid.UUID) (domain.InviteInfo, error) {
	f.calls = append(f.calls, "invite")
	return f.invite, f.inviteErr
}

func (f *fakeAdminService) RotateInvite(context.Context, uuid.UUID, uuid.UUID) (domain.InviteInfo, error) {
	f.calls = append(f.calls, "rotate_invite")
	return f.rotateInfo, f.rotateErr
}

func (f *fakeAdminService) Reports(context.Context, uuid.UUID, uuid.UUID, string, string, int) (domain.AdminReportPage, error) {
	f.calls = append(f.calls, "reports")
	return f.page, f.reportsErr
}

func (f *fakeAdminService) Report(context.Context, uuid.UUID, uuid.UUID) (domain.AdminReportDetail, error) {
	f.calls = append(f.calls, "report")
	return f.detail, f.reportErr
}

func (f *fakeAdminService) Resolve(_ context.Context, _, _ uuid.UUID, note string) (domain.AdminReportDetail, bool, error) {
	f.calls = append(f.calls, "resolve")
	f.resolveNote = note
	return f.resolveDetail, f.resolveChanged, f.resolveErr
}

type fakeAdminAuth struct {
	user             domain.User
	verifyErr        error
	authenticateErr  error
	createErr        error
	logoutErr        error
	verifiedEmail    string
	verifiedPassword string
	createCalls      int
	logoutCalls      int
}

func (f *fakeAdminAuth) VerifyCredentials(_ context.Context, email, password string) (domain.User, error) {
	f.verifiedEmail = email
	f.verifiedPassword = password
	return f.user, f.verifyErr
}

func (f *fakeAdminAuth) CreateSession(context.Context, uuid.UUID, string, time.Duration) (string, time.Time, error) {
	f.createCalls++
	return "new-session-token", time.Now().Add(time.Hour), f.createErr
}

func (f *fakeAdminAuth) AuthenticateSession(_ context.Context, raw string) (domain.User, error) {
	if f.authenticateErr != nil {
		return domain.User{}, f.authenticateErr
	}
	if raw != "session-token" {
		return domain.User{}, domain.NewError(domain.CodeUnauthorized)
	}
	return f.user, nil
}

func (f *fakeAdminAuth) Logout(context.Context, string) error {
	f.logoutCalls++
	return f.logoutErr
}

func newAdminTestHandler(t *testing.T) (*AdminHandler, *fakeAdminService, *fakeAdminAuth, *config.Config) {
	t.Helper()
	cfg := &config.Config{
		JWTSecret:         "01234567890123456789012345678901",
		AdminSessionTTL:   8 * time.Hour,
		AdminCookieName:   "__Host-admin_session",
		AdminCookiePath:   "/",
		AdminCookieSecure: true,
		Messages:          map[string]string{},
	}
	service := &fakeAdminService{
		hasRole:     true,
		communities: []domain.Community{{ID: uuid.New(), Name: "Community A", Status: "active"}},
	}
	auth := &fakeAdminAuth{user: domain.User{
		ID: uuid.New(), DisplayName: "Admin Person", Status: domain.UserActive,
	}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewAdminHandler(AdminDeps{Config: cfg, Auth: auth, Service: service, Logger: logger})
	return h, service, auth, cfg
}

func serveAdmin(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, req)
	return recorder
}

func sessionRequest(method, path string, form url.Values) *http.Request {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.AddCookie(&http.Cookie{Name: "__Host-admin_session", Value: "session-token"})
	return req
}

func loginToken(t *testing.T, h *AdminHandler) string {
	t.Helper()
	recorder := serveAdmin(h.Router(), httptest.NewRequest(http.MethodGet, "/login", nil))
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == loginCSRFCookie {
			return cookie.Value
		}
	}
	t.Fatal("login CSRF cookie missing")
	return ""
}

func TestAdminRequiresSessionAndServesLogin(t *testing.T) {
	h, _, _, _ := newAdminTestHandler(t)
	recorder := serveAdmin(h.Router(), httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET / = %d %q, want 303 /admin/login", recorder.Code, recorder.Header().Get("Location"))
	}

	login := serveAdmin(h.Router(), httptest.NewRequest(http.MethodGet, "/login", nil))
	if login.Code != http.StatusOK {
		t.Fatalf("GET /login = %d", login.Code)
	}
	if !strings.Contains(login.Body.String(), "Anmelden") {
		t.Fatalf("login body missing form: %s", login.Body.String())
	}
	if !strings.Contains(login.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("CSP = %q", login.Header().Get("Content-Security-Policy"))
	}
	if login.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", login.Header().Get("Cache-Control"))
	}
}

func TestAdminRejectsAuthenticatedNonAdmin(t *testing.T) {
	h, service, _, _ := newAdminTestHandler(t)
	service.hasRole = false
	recorder := serveAdmin(h.Router(), sessionRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("GET / = %d, want 403", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "keine Admin-Berechtigung") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestAdminCrossCommunityIsNotFound(t *testing.T) {
	h, service, _, _ := newAdminTestHandler(t)
	reportID := uuid.New()
	service.reportErr = domain.NewError(domain.CodeNotFound)
	recorder := serveAdmin(h.Router(), sessionRequest(http.MethodGet, "/reports/"+reportID.String(), nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("GET report = %d, want 404", recorder.Code)
	}

	communityID := uuid.New()
	service.inviteErr = domain.NewError(domain.CodeNotFound)
	recorder = serveAdmin(h.Router(), sessionRequest(http.MethodGet, "/communities/"+communityID.String()+"/invite", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("GET invite = %d, want 404", recorder.Code)
	}
}

func TestAdminCSRFRequired(t *testing.T) {
	h, service, _, _ := newAdminTestHandler(t)
	reportID := uuid.New()
	service.resolveDetail = domain.AdminReportDetail{Report: domain.AdminReport{
		ID: reportID, CommunityID: uuid.New(), ReporterID: uuid.New(),
		TargetType: "user", TargetID: uuid.New(), Reason: "Grund", Status: "dismissed",
		CreatedAt: time.Now(),
	}}

	recorder := serveAdmin(h.Router(), sessionRequest(http.MethodPost,
		"/reports/"+reportID.String()+"/resolve", url.Values{"note": {"x"}}))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("resolve without CSRF = %d, want 403", recorder.Code)
	}
	if service.resolveNote != "" {
		t.Fatal("resolve service must not be called without CSRF")
	}

	form := url.Values{"note": {"geprüft"}, "csrf_token": {"wrong"}}
	recorder = serveAdmin(h.Router(), sessionRequest(http.MethodPost,
		"/reports/"+reportID.String()+"/resolve", form))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("resolve with wrong CSRF = %d, want 403", recorder.Code)
	}

	form.Set("csrf_token", h.csrfToken("session-token"))
	recorder = serveAdmin(h.Router(), sessionRequest(http.MethodPost,
		"/reports/"+reportID.String()+"/resolve", form))
	if recorder.Code != http.StatusOK {
		t.Fatalf("resolve with CSRF = %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	if service.resolveNote != "geprüft" {
		t.Fatalf("resolve note = %q", service.resolveNote)
	}

	recorder = serveAdmin(h.Router(), sessionRequest(http.MethodPost, "/logout", url.Values{}))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("logout without CSRF = %d, want 403", recorder.Code)
	}
}

func TestAdminLoginSetsSecureCookie(t *testing.T) {
	h, _, auth, _ := newAdminTestHandler(t)
	token := loginToken(t, h)
	form := url.Values{
		"email": {"admin@example.com"}, "password": {"secret"},
		"csrf_token": {token},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: loginCSRFCookie, Value: token})
	recorder := serveAdmin(h.Router(), req)
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("POST /login = %d, want 303: %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Location") != "/admin" {
		t.Fatalf("Location = %q", recorder.Header().Get("Location"))
	}
	var sessionCookie *http.Cookie
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "__Host-admin_session" {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil {
		t.Fatal("session cookie missing")
	}
	if sessionCookie.Value != "new-session-token" || !sessionCookie.HttpOnly ||
		!sessionCookie.Secure || sessionCookie.SameSite != http.SameSiteLaxMode ||
		sessionCookie.Path != "/" {
		t.Fatalf("session cookie = %+v", sessionCookie)
	}
	if auth.verifiedEmail != "admin@example.com" || auth.verifiedPassword != "secret" {
		t.Fatalf("credentials = %q / %q", auth.verifiedEmail, auth.verifiedPassword)
	}
	if auth.createCalls != 1 {
		t.Fatalf("CreateSession calls = %d", auth.createCalls)
	}
}

func TestAdminLoginRejectsNonAdmin(t *testing.T) {
	h, service, auth, _ := newAdminTestHandler(t)
	service.hasRole = false
	token := loginToken(t, h)
	form := url.Values{
		"email": {"member@example.com"}, "password": {"secret"},
		"csrf_token": {token},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: loginCSRFCookie, Value: token})
	recorder := serveAdmin(h.Router(), req)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("POST /login = %d, want 403", recorder.Code)
	}
	if auth.createCalls != 0 {
		t.Fatalf("CreateSession calls = %d, want 0", auth.createCalls)
	}
	if !strings.Contains(recorder.Body.String(), "keine Admin-Berechtigung") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestAdminLoginRejectsMissingCSRF(t *testing.T) {
	h, _, auth, _ := newAdminTestHandler(t)
	form := url.Values{"email": {"admin@example.com"}, "password": {"secret"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := serveAdmin(h.Router(), req)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("POST /login = %d, want 403", recorder.Code)
	}
	if auth.createCalls != 0 {
		t.Fatalf("CreateSession calls = %d, want 0", auth.createCalls)
	}
}

func TestAdminLoginRateLimit(t *testing.T) {
	h, _, auth, _ := newAdminTestHandler(t)
	auth.verifyErr = domain.NewError(domain.CodeInvalidCreds)
	for attempt := 0; attempt < 5; attempt++ {
		token := loginToken(t, h)
		form := url.Values{
			"email": {"admin@example.com"}, "password": {"wrong"},
			"csrf_token": {token},
		}
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: loginCSRFCookie, Value: token})
		recorder := serveAdmin(h.Router(), req)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401", attempt, recorder.Code)
		}
	}
	token := loginToken(t, h)
	form := url.Values{
		"email": {"admin@example.com"}, "password": {"wrong"},
		"csrf_token": {token},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: loginCSRFCookie, Value: token})
	recorder := serveAdmin(h.Router(), req)
	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limited attempt = %d, want 429", recorder.Code)
	}
}

func TestAdminReportDetailHidesPersonalData(t *testing.T) {
	h, service, _, _ := newAdminTestHandler(t)
	reportID := uuid.New()
	reporterID := uuid.New()
	targetID := uuid.New()
	service.detail = domain.AdminReportDetail{
		Report: domain.AdminReport{
			ID: reportID, CommunityID: uuid.New(), ReporterID: reporterID,
			TargetType: "user", TargetID: targetID, Reason: "Unangemessenes Verhalten",
			Status: "open", CreatedAt: time.Now(),
		},
		Target: domain.ReportTarget{Type: "user", User: &domain.ReportedUser{
			ID: targetID, DisplayName: "Zielperson", Status: "active",
		}},
	}
	recorder := serveAdmin(h.Router(), sessionRequest(http.MethodGet, "/reports/"+reportID.String(), nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET report = %d: %s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, reporterID.String()) {
		t.Fatal("reporter user ID missing")
	}
	for _, forbidden := range []string{
		"admin@example.com", "reporter@example.com", "Zielperson@example.com",
		"headline", "timezone", "skills", "connections",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("admin report body leaks %q", forbidden)
		}
	}
}

func TestAdminInviteRawCodeOnlyOnRotation(t *testing.T) {
	h, service, _, _ := newAdminTestHandler(t)
	communityID := uuid.New()
	service.invite = domain.InviteInfo{CommunityID: communityID, CommunityName: "Community A"}
	recorder := serveAdmin(h.Router(), sessionRequest(http.MethodGet, "/communities/"+communityID.String()+"/invite", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET invite = %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "RAW-INVITE-CODE") {
		t.Fatal("GET invite must not expose a raw code")
	}

	service.rotateInfo = domain.InviteInfo{
		CommunityID: communityID, CommunityName: "Community A", Code: "RAW-INVITE-CODE",
	}
	form := url.Values{"csrf_token": {h.csrfToken("session-token")}}
	recorder = serveAdmin(h.Router(), sessionRequest(http.MethodPost,
		"/communities/"+communityID.String()+"/invite/rotate", form))
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST rotate = %d: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "RAW-INVITE-CODE") {
		t.Fatal("rotation response must show the raw code once")
	}
}

func TestAdminRoutesDoNotInheritAPICORS(t *testing.T) {
	adminHandler, _, _, cfg := newAdminTestHandler(t)
	parent := New(Deps{
		Config: cfg, Admin: adminHandler,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	router := parent.Router()

	req := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	req.Header.Set("Origin", "https://evil.example")
	recorder := serveAdmin(router, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /admin/login = %d", recorder.Code)
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("admin response has CORS header %q", recorder.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest(http.MethodOptions, "/admin/communities/"+uuid.NewString()+"/reports", nil)
	req.Header.Set("Origin", "https://evil.example")
	recorder = serveAdmin(router, req)
	if recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("admin OPTIONS has CORS header %q", recorder.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://app.example")
	recorder = serveAdmin(router, req)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("API OPTIONS = %d, want 204", recorder.Code)
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("API CORS header = %q, want *", recorder.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestAdminInvalidPathIDsAreRejected(t *testing.T) {
	h, _, _, _ := newAdminTestHandler(t)
	for _, path := range []string{"/reports/not-a-uuid", "/communities/not-a-uuid/invite"} {
		recorder := serveAdmin(h.Router(), sessionRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400", path, recorder.Code)
		}
	}
}
