package handler

import (
	"net/http"
	"strings"

	"github.com/NicolasReiner/Connect/backend/internal/service/auth"
)

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenRequest struct {
	Token string `json:"token"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type resetRequest struct {
	Email string `json:"email"`
}

type resetConfirmRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var body registerRequest
	if !h.decode(w, r, &body) {
		return
	}
	result, err := h.auth.Register(r.Context(), auth.RegisterInput{
		Email: body.Email, Password: body.Password, DisplayName: body.DisplayName,
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	status := http.StatusCreated
	writeJSON(w, status, toAuthDTO(result))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var body loginRequest
	if !h.decode(w, r, &body) {
		return
	}
	result, err := h.auth.Login(r.Context(), body.Email, body.Password, r.UserAgent())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAuthDTO(result))
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var body tokenRequest
	if !h.decode(w, r, &body) {
		return
	}
	result, err := h.auth.VerifyEmail(r.Context(), body.Token, r.UserAgent())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAuthDTO(result))
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var body refreshRequest
	if !h.decode(w, r, &body) {
		return
	}
	result, err := h.auth.Refresh(r.Context(), body.RefreshToken, r.UserAgent())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAuthDTO(result))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var body refreshRequest
	if !h.decode(w, r, &body) {
		return
	}
	if err := h.auth.Logout(r.Context(), body.RefreshToken); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) requestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var body resetRequest
	if !h.decode(w, r, &body) {
		return
	}
	token, err := h.auth.RequestPasswordReset(r.Context(), strings.TrimSpace(body.Email))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"dev_token": token})
}

func (h *Handler) confirmPasswordReset(w http.ResponseWriter, r *http.Request) {
	var body resetConfirmRequest
	if !h.decode(w, r, &body) {
		return
	}
	if err := h.auth.ConfirmPasswordReset(r.Context(), body.Token, body.NewPassword); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	user, err := h.auth.Me(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(user))
}

type updateMeRequest struct {
	DisplayName string `json:"display_name"`
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body updateMeRequest
	if !h.decode(w, r, &body) {
		return
	}
	user, err := h.auth.UpdateDisplayName(r.Context(), userID, body.DisplayName)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(user))
}
