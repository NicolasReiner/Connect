package handler

import (
	"crypto/hmac"
	"net/http"
	"strings"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/google/uuid"
)

// loginPage renders the admin login form. It reuses the normal Connect
// credentials and only creates a short-lived session after a successful login.
func (h *AdminHandler) loginPage(w http.ResponseWriter, r *http.Request) {
	if raw, err := h.sessionCookie(r); err == nil {
		user, authErr := h.auth.AuthenticateSession(r.Context(), raw)
		if authErr == nil {
			admin, roleErr := h.service.HasAdminRole(r.Context(), user.ID)
			if roleErr == nil && admin {
				http.Redirect(w, r, "/admin", http.StatusSeeOther)
				return
			}
		}
		h.clearSessionCookie(w)
	}
	h.renderLogin(w, r, http.StatusOK, "", "")
}

func (h *AdminHandler) login(w http.ResponseWriter, r *http.Request) {
	if !h.sameOrigin(r) {
		h.renderLogin(w, r, http.StatusForbidden, "",
			"Die Anfrage stammt nicht von dieser Seite.")
		return
	}
	client := adminClientIP(r)
	if !h.loginLimiter.allow(client, time.Now()) {
		h.renderLogin(w, r, http.StatusTooManyRequests, "",
			"Zu viele Anmeldeversuche. Bitte warte einen Moment.")
		return
	}
	if err := r.ParseForm(); err != nil {
		h.renderLogin(w, r, http.StatusBadRequest, "",
			"Das Formular konnte nicht gelesen werden.")
		return
	}
	cookie, err := r.Cookie(loginCSRFCookie)
	provided := r.PostFormValue("csrf_token")
	if err != nil || provided == "" || !hmac.Equal([]byte(provided), []byte(cookie.Value)) {
		h.renderLogin(w, r, http.StatusForbidden, "",
			"Das Formular ist abgelaufen. Bitte lade die Seite neu.")
		return
	}
	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")
	if email == "" || password == "" {
		h.renderLogin(w, r, http.StatusBadRequest, email,
			"Bitte E-Mail und Passwort eingeben.")
		return
	}
	user, err := h.auth.VerifyCredentials(r.Context(), email, password)
	if err != nil {
		switch domain.CodeOf(err) {
		case domain.CodeInvalidCreds:
			h.renderLogin(w, r, http.StatusUnauthorized, email,
				"E-Mail oder Passwort ist falsch.")
		case domain.CodeForbidden, domain.CodeEmailUnverified:
			h.renderLogin(w, r, http.StatusForbidden, email,
				"Dieses Konto ist für die Anmeldung nicht freigeschaltet.")
		default:
			h.logger.Error("admin login failed", "error", err)
			h.renderLogin(w, r, http.StatusInternalServerError, email,
				"Die Anmeldung ist fehlgeschlagen.")
		}
		return
	}
	admin, err := h.service.HasAdminRole(r.Context(), user.ID)
	if err != nil {
		h.logger.Error("admin role check failed", "error", err)
		h.renderLogin(w, r, http.StatusInternalServerError, email,
			"Die Berechtigung konnte nicht geprüft werden.")
		return
	}
	if !admin {
		h.renderLogin(w, r, http.StatusForbidden, email,
			"Dieses Konto hat keine Admin-Berechtigung.")
		return
	}
	raw, expires, err := h.auth.CreateSession(r.Context(), user.ID, r.UserAgent(), h.cfg.AdminSessionTTL)
	if err != nil {
		h.logger.Error("admin session creation failed", "error", err)
		h.renderLogin(w, r, http.StatusInternalServerError, email,
			"Die Sitzung konnte nicht erstellt werden.")
		return
	}
	h.loginLimiter.reset(client)
	h.clearLoginCSRFCookie(w)
	h.setSessionCookie(w, raw, expires)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) logout(w http.ResponseWriter, r *http.Request) {
	raw := sessionTokenFrom(r.Context())
	if err := h.auth.Logout(r.Context(), raw); err != nil {
		h.logger.Error("admin logout failed", "error", err)
	}
	h.clearSessionCookie(w)
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (h *AdminHandler) index(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "index", adminIndexData{
		adminBase: h.baseData(r, "Administration", uuid.Nil),
	})
}

func (h *AdminHandler) invitePage(w http.ResponseWriter, r *http.Request) {
	communityID, err := pathUUID(r, "communityID")
	if err != nil {
		h.renderError(w, r, http.StatusBadRequest, "Ungültige Anfrage",
			"Die Community-ID ist ungültig.")
		return
	}
	info, err := h.service.Invite(r.Context(), adminUserID(r), communityID)
	if err != nil {
		h.renderServiceError(w, r, err)
		return
	}
	h.render(w, r, "invite", adminInviteData{
		adminBase: h.baseData(r, "Einladungscode", communityID),
		Info:      info,
	})
}

func (h *AdminHandler) rotateInvite(w http.ResponseWriter, r *http.Request) {
	communityID, err := pathUUID(r, "communityID")
	if err != nil {
		h.renderError(w, r, http.StatusBadRequest, "Ungültige Anfrage",
			"Die Community-ID ist ungültig.")
		return
	}
	info, err := h.service.RotateInvite(r.Context(), adminUserID(r), communityID)
	if err != nil {
		h.renderServiceError(w, r, err)
		return
	}
	h.render(w, r, "invite", adminInviteData{
		adminBase: h.baseData(r, "Einladungscode", communityID),
		Info:      info,
		RawCode:   info.Code,
	})
}

func (h *AdminHandler) reportsPage(w http.ResponseWriter, r *http.Request) {
	communityID, err := pathUUID(r, "communityID")
	if err != nil {
		h.renderError(w, r, http.StatusBadRequest, "Ungültige Anfrage",
			"Die Community-ID ist ungültig.")
		return
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	cursor := strings.TrimSpace(r.URL.Query().Get("cursor"))
	limit := queryLimit(r, 30, 100)
	page, err := h.service.Reports(r.Context(), adminUserID(r), communityID, status, cursor, limit)
	if err != nil {
		h.renderServiceError(w, r, err)
		return
	}
	h.render(w, r, "reports", adminReportsData{
		adminBase: h.baseData(r, "Meldungen", communityID),
		Page:      page,
		Status:    status,
		Limit:     limit,
	})
}

func (h *AdminHandler) reportPage(w http.ResponseWriter, r *http.Request) {
	reportID, err := pathUUID(r, "reportID")
	if err != nil {
		h.renderError(w, r, http.StatusBadRequest, "Ungültige Anfrage",
			"Die Meldungs-ID ist ungültig.")
		return
	}
	detail, err := h.service.Report(r.Context(), adminUserID(r), reportID)
	if err != nil {
		h.renderServiceError(w, r, err)
		return
	}
	h.render(w, r, "report", adminReportData{
		adminBase: h.baseData(r, "Meldung", detail.Report.CommunityID),
		Detail:    detail,
	})
}

// resolveReport dismisses an open report. It renders the current state with
// 200 on both the first and repeated dismissal; a conflicting state is 409.
func (h *AdminHandler) resolveReport(w http.ResponseWriter, r *http.Request) {
	reportID, err := pathUUID(r, "reportID")
	if err != nil {
		h.renderError(w, r, http.StatusBadRequest, "Ungültige Anfrage",
			"Die Meldungs-ID ist ungültig.")
		return
	}
	note := strings.TrimSpace(r.PostFormValue("note"))
	detail, changed, err := h.service.Resolve(r.Context(), adminUserID(r), reportID, note)
	if err != nil {
		h.renderServiceError(w, r, err)
		return
	}
	h.render(w, r, "report", adminReportData{
		adminBase: h.baseData(r, "Meldung", detail.Report.CommunityID),
		Detail:    detail,
		Resolved:  changed,
		Note:      note,
	})
}

func (h *AdminHandler) renderLogin(w http.ResponseWriter, r *http.Request, status int, email, message string) {
	token, err := newLoginCSRFToken()
	if err != nil {
		h.logger.Error("login csrf token generation failed", "error", err)
		h.renderError(w, r, http.StatusInternalServerError, "Interner Fehler",
			"Die Anmeldeseite konnte nicht geladen werden.")
		return
	}
	h.setLoginCSRFCookie(w, token)
	h.renderStatus(w, r, status, "login", adminLoginData{
		adminBase:      adminBase{Title: "Anmelden", Error: message},
		LoginCSRFToken: token,
		Email:          email,
	})
}

func (h *AdminHandler) renderServiceError(w http.ResponseWriter, r *http.Request, err error) {
	code := domain.CodeOf(err)
	status := statusFor(code)
	if status == http.StatusInternalServerError {
		h.logger.Error("admin request failed", "error", err)
	}
	heading, message := adminErrorMessage(code)
	h.renderError(w, r, status, heading, message)
}

func adminErrorMessage(code domain.ErrorCode) (string, string) {
	switch code {
	case domain.CodeValidation:
		return "Ungültige Eingabe", "Bitte prüfe deine Eingaben."
	case domain.CodeNotFound:
		return "Nicht gefunden", "Die angeforderte Seite oder Meldung existiert nicht."
	case domain.CodeForbidden, domain.CodeUnauthorized:
		return "Zugriff verweigert", "Du hast keine Berechtigung für diese Aktion."
	case domain.CodeConflict:
		return "Konflikt", "Die Meldung wurde bereits anders bearbeitet."
	default:
		return "Interner Fehler", "Bitte versuche es später erneut."
	}
}
