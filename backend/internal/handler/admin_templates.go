package handler

import (
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/middleware"
	"github.com/google/uuid"
)

//go:embed templates/admin/*.html
var adminTemplatesFS embed.FS

//go:embed static/admin.css
var adminStaticFS embed.FS

type adminBase struct {
	Title             string
	User              *domain.User
	CSRFToken         string
	AdminCommunities  []domain.Community
	ActiveCommunityID uuid.UUID
	Flash             string
	Error             string
}

type adminLoginData struct {
	adminBase
	LoginCSRFToken string
	Email          string
}

type adminIndexData struct {
	adminBase
}

type adminInviteData struct {
	adminBase
	Info    domain.InviteInfo
	RawCode string
}

type adminReportsData struct {
	adminBase
	Page   domain.AdminReportPage
	Status string
	Limit  int
}

type adminReportData struct {
	adminBase
	Detail   domain.AdminReportDetail
	Resolved bool
	Note     string
}

type adminErrorData struct {
	adminBase
	Status  int
	Heading string
	Message string
}

var berlinLocation = func() *time.Location {
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return time.UTC
	}
	return location
}()

func adminTemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"formatTime": func(t time.Time) string {
			return t.In(berlinLocation).Format("02.01.2006 15:04")
		},
		"formatTimePtr": func(t *time.Time) string {
			if t == nil {
				return "—"
			}
			return t.In(berlinLocation).Format("02.01.2006 15:04")
		},
		"truncate": func(value string, max int) string {
			runes := []rune(value)
			if len(runes) <= max {
				return value
			}
			return string(runes[:max]) + "…"
		},
		"statusLabel": func(status string) string {
			switch status {
			case "open":
				return "Offen"
			case "dismissed":
				return "Erledigt"
			default:
				return status
			}
		},
		"targetTypeLabel": func(targetType string) string {
			switch targetType {
			case "user":
				return "Nutzerprofil"
			case "request":
				return "Anfrage"
			case "message":
				return "Chat-Nachricht"
			default:
				return targetType
			}
		},
		"resolutionLabel": func(resolution string) string {
			switch resolution {
			case "dismissed":
				return "Verworfen"
			default:
				return resolution
			}
		},
		"shortID": func(id uuid.UUID) string {
			value := id.String()
			if len(value) > 8 {
				return value[:8]
			}
			return value
		},
	}
}

func parseAdminTemplates() map[string]*template.Template {
	pages := []string{"login", "index", "invite", "reports", "report", "error"}
	result := make(map[string]*template.Template, len(pages))
	for _, page := range pages {
		result[page] = template.Must(template.New("layout").
			Funcs(adminTemplateFuncs()).
			ParseFS(adminTemplatesFS,
				"templates/admin/layout.html",
				"templates/admin/"+page+".html"))
	}
	return result
}

func (h *AdminHandler) render(w http.ResponseWriter, r *http.Request, page string, data any) {
	h.renderStatus(w, r, http.StatusOK, page, data)
}

func (h *AdminHandler) renderStatus(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := h.templates[page].ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("admin template render failed",
			"request_id", middleware.RequestIDFrom(r.Context()),
			"page", page, "error", err)
	}
}

func (h *AdminHandler) renderError(w http.ResponseWriter, r *http.Request, status int, heading, message string) {
	data := adminErrorData{
		adminBase: h.baseData(r, heading, uuid.Nil),
		Status:    status, Heading: heading, Message: message,
	}
	h.renderStatus(w, r, status, "error", data)
}

func (h *AdminHandler) baseData(r *http.Request, title string, activeCommunityID uuid.UUID) adminBase {
	base := adminBase{Title: title, ActiveCommunityID: activeCommunityID}
	if user, ok := adminUserFrom(r.Context()); ok {
		base.User = &user
		base.CSRFToken = h.csrfToken(sessionTokenFrom(r.Context()))
		communities, err := h.service.Communities(r.Context(), user.ID)
		if err != nil {
			h.logger.Error("admin community navigation failed",
				"request_id", middleware.RequestIDFrom(r.Context()), "error", err)
		} else {
			base.AdminCommunities = communities
		}
	}
	return base
}

func adminLogger(logger *slog.Logger) *slog.Logger {
	if logger == nil {
		return slog.Default()
	}
	return logger
}

func adminStaticSubFS() fs.FS {
	sub, err := fs.Sub(adminStaticFS, "static")
	if err != nil {
		panic("admin static assets: " + err.Error())
	}
	return sub
}
