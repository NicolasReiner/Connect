package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	code := domain.CodeOf(err)
	status := statusFor(code)
	if status == http.StatusInternalServerError {
		h.logger.Error("request failed", "request_id", middleware.RequestIDFrom(r.Context()),
			"error", err.Error())
	}
	writeJSON(w, status, errorEnvelope{Error: errorBody{
		Code: string(code), Message: h.msg(code),
		RequestID: middleware.RequestIDFrom(r.Context()),
	}})
}

func statusFor(code domain.ErrorCode) int {
	switch code {
	case domain.CodeValidation, domain.CodeSelfAction:
		return http.StatusBadRequest
	case domain.CodeUnauthorized, domain.CodeInvalidCreds, domain.CodeEmailUnverified,
		domain.CodeInvalidToken:
		return http.StatusUnauthorized
	case domain.CodeForbidden, domain.CodeBlocked:
		return http.StatusForbidden
	case domain.CodeNotFound:
		return http.StatusNotFound
	case domain.CodeConflict, domain.CodeAlreadyMember, domain.CodeAlreadyConnected,
		domain.CodeIntroDecided, domain.CodeChatClosed, domain.CodeUserExists,
		domain.CodeDealInProgress, domain.CodeOfferNotOpen:
		return http.StatusConflict
	case domain.CodeIntroExpired:
		return http.StatusGone
	case domain.CodeConsentRequired:
		return http.StatusPreconditionFailed
	case domain.CodeQuotaExceeded, domain.CodeRateLimited:
		return http.StatusTooManyRequests
	case domain.CodeNoMatch, domain.CodeCommunitySmall, domain.CodeInvalidInvite,
		domain.CodeInsufficientPoints:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		h.writeError(w, r, domain.WrapError(domain.CodeValidation, err))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		h.writeError(w, r, domain.NewError(domain.CodeValidation))
		return false
	}
	return true
}

func pathUUID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		return uuid.Nil, domain.NewError(domain.CodeValidation)
	}
	return id, nil
}

func queryLimit(r *http.Request, fallback, max int) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}

func queryTime(r *http.Request, name string) (*time.Time, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, domain.NewError(domain.CodeValidation)
	}
	return &value, nil
}

func currentUser(r *http.Request) (uuid.UUID, error) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		return uuid.Nil, domain.NewError(domain.CodeUnauthorized)
	}
	return id, nil
}
