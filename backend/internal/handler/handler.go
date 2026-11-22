// Package handler maps HTTP requests to use cases and shapes role-aware DTOs.
// It contains no business logic.
package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/config"
	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Deps is the constructor injection bundle for the HTTP layer.
type Deps struct {
	Config        *config.Config
	Auth          AuthAPI
	Profile       ProfileService
	Consent       ConsentService
	Network       NetworkService
	Requests      RequestService
	Intros        IntroService
	Chats         ChatService
	Notifications NotificationService
	Privacy       PrivacyService
	Points        PointsService
	Deals         DealService
	Tokens        middleware.TokenVerifier
	Admin         *AdminHandler
	Logger        *slog.Logger
}

// Handler owns all HTTP endpoints.
type Handler struct {
	cfg           *config.Config
	auth          AuthAPI
	profile       ProfileService
	consent       ConsentService
	network       NetworkService
	requests      RequestService
	intros        IntroService
	chats         ChatService
	notifications NotificationService
	privacy       PrivacyService
	points        PointsService
	deals         DealService
	tokens        middleware.TokenVerifier
	admin         *AdminHandler
	logger        *slog.Logger
	hub           *chatHub
}

// New validates dependencies and constructs the handler.
func New(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	return &Handler{
		cfg: deps.Config, auth: deps.Auth, profile: deps.Profile, consent: deps.Consent,
		network: deps.Network, requests: deps.Requests, intros: deps.Intros,
		chats: deps.Chats, notifications: deps.Notifications, privacy: deps.Privacy,
		points: deps.Points, deals: deps.Deals, tokens: deps.Tokens, admin: deps.Admin,
		logger: deps.Logger, hub: newChatHub(),
	}
}

// Router builds the complete API route tree.
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(h.logger, h.msg(domain.CodeInternal)))
	r.Use(middleware.Logger(h.logger))
	r.Use(middleware.SecurityHeaders)
	r.Get("/healthz", h.health)
	if h.admin != nil {
		r.Mount("/admin", h.admin.Router())
	}
	r.Route("/api/v1", func(r chi.Router) {
		// CORS is deliberately scoped to the JSON API. The server-rendered
		// admin panel must not inherit the API's permissive policy.
		r.Use(middleware.CORS)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RateLimit(20, time.Minute, h.msg(domain.CodeRateLimited)))
			r.Post("/auth/register", h.register)
			r.Post("/auth/login", h.login)
			r.Post("/auth/verify-email", h.verifyEmail)
			r.Post("/auth/password-reset/request", h.requestPasswordReset)
			r.Post("/auth/password-reset/confirm", h.confirmPasswordReset)
			r.Post("/auth/refresh", h.refresh)
		})
		r.Get("/chats/{id}/ws", h.chatWS)
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.tokens, h.msg(domain.CodeUnauthorized)))
			r.Get("/me", h.me)
			r.Patch("/me", h.updateMe)
			r.Delete("/me", h.deleteMe)
			r.Get("/me/export", h.export)
			if h.cfg.Points.Enabled {
				h.pointRoutes(r)
			}
			r.Get("/me/profile", h.getProfile)
			r.Put("/me/profile", h.putProfile)
			r.Get("/me/skills", h.getSkills)
			r.Put("/me/skills", h.putSkills)
			r.Get("/me/consents", h.getConsents)
			r.Post("/me/consents", h.grantConsent)
			r.Delete("/me/consents/{type}", h.revokeConsent)
			r.Get("/skills", h.searchSkills)
			r.Post("/auth/logout", h.logout)
			r.Get("/communities", h.listCommunities)
			r.Post("/communities/join", h.joinCommunity)
			r.With(middleware.RateLimit(60, time.Minute, h.msg(domain.CodeRateLimited))).
				Get("/communities/{id}/members", h.searchMembers)
			r.Get("/connections", h.listConnections)
			r.Post("/connections/invitations", h.inviteConnection)
			r.Post("/connections/{id}/accept", h.acceptConnection)
			r.Post("/connections/{id}/decline", h.declineConnection)
			r.Delete("/connections/{id}", h.deleteConnection)
			r.Post("/blocks", h.blockUser)
			r.Delete("/blocks/{userId}", h.unblockUser)
			r.With(middleware.RateLimit(20, time.Minute, h.msg(domain.CodeRateLimited))).
				Post("/reports", h.createReport)
			r.With(middleware.RateLimit(10, time.Minute, h.msg(domain.CodeRateLimited))).
				Post("/requests", h.createRequest)
			r.Get("/requests", h.listRequests)
			r.Get("/requests/{id}", h.getRequest)
			r.Post("/requests/{id}/cancel", h.cancelRequest)
			r.Post("/requests/{id}/rematch", h.rematchRequest)
			r.Post("/requests/{id}/complete", h.completeRequest)
			r.Get("/intro-requests", h.listIntros)
			r.Get("/intro-requests/{id}", h.getIntro)
			r.With(middleware.RateLimit(30, time.Minute, h.msg(domain.CodeRateLimited))).
				Post("/intro-requests/{id}/approve", h.approveIntro)
			r.With(middleware.RateLimit(30, time.Minute, h.msg(domain.CodeRateLimited))).
				Post("/intro-requests/{id}/decline", h.declineIntro)
			r.Get("/chats", h.listChats)
			r.Get("/chats/{id}", h.getChat)
			r.Get("/chats/{id}/messages", h.listMessages)
			r.With(middleware.RateLimit(h.cfg.Quotas.MessagesPerMinute, time.Minute, h.msg(domain.CodeRateLimited))).
				Post("/chats/{id}/messages", h.sendMessage)
			r.Post("/chats/{id}/leave", h.leaveChat)
			r.Get("/notifications", h.listNotifications)
			r.Post("/notifications/{id}/read", h.markNotificationRead)
		})
	})
	return r
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok", "name": h.cfg.PlatformName,
	})
}

func (h *Handler) msg(code domain.ErrorCode) string {
	if message, ok := h.cfg.Messages[string(code)]; ok {
		return message
	}
	return h.cfg.Messages[string(domain.CodeInternal)]
}

// pointRoutes registers the virtual points and chat deal endpoints.
func (h *Handler) pointRoutes(r chi.Router) {
	r.Get("/me/points", h.getPoints)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RateLimit(30, time.Minute, h.msg(domain.CodeRateLimited)))
		r.Post("/chats/{id}/offers", h.createOffer)
		r.Post("/chats/{id}/complete", h.completeChat)
		r.Post("/chats/{id}/decline-job", h.declineJob)
		r.Post("/deals/{id}/accept", h.decideOffer(domain.DecisionAccept))
		r.Post("/deals/{id}/decline", h.decideOffer(domain.DecisionDecline))
		r.Post("/deals/{id}/withdraw", h.decideOffer(domain.DecisionWithdraw))
	})
}
