package handler

import (
	"net/http"
	"strings"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/service/profile"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type profileRequest struct {
	Headline     string `json:"headline"`
	Bio          string `json:"bio"`
	Timezone     string `json:"timezone"`
	Availability string `json:"availability"`
	AvatarURL    string `json:"avatar_url"`
	OpenToIntros bool   `json:"open_to_intros"`
}

type skillRequest struct {
	SkillID uuid.UUID `json:"skill_id"`
	Level   string    `json:"level"`
	Years   int       `json:"years"`
}

type skillsRequest struct {
	Skills    *[]skillRequest `json:"skills"`
	Interests *[]string       `json:"interests"`
}

type consentRequest struct {
	Type   string `json:"type"`
	Source string `json:"source"`
}

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	p, err := h.profile.Get(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProfileDTO(p))
}

func (h *Handler) putProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body profileRequest
	if !h.decode(w, r, &body) {
		return
	}
	p, err := h.profile.Update(r.Context(), userID, profile.UpdateInput{
		Headline: body.Headline, Bio: body.Bio, Timezone: body.Timezone,
		Availability: body.Availability, AvatarURL: body.AvatarURL,
		OpenToIntros: body.OpenToIntros,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProfileDTO(p))
}

func (h *Handler) getSkills(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	p, err := h.profile.Get(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	skills := make([]skillDTO, 0, len(p.Skills))
	for _, skill := range p.Skills {
		skills = append(skills, skillDTO{
			ID: skill.SkillID, Name: skill.Name, Level: skill.Level, Years: skill.Years,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"skills": skills, "interests": nonNilStrings(p.Interests),
	})
}

func (h *Handler) putSkills(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body skillsRequest
	if !h.decode(w, r, &body) {
		return
	}
	if body.Skills == nil && body.Interests == nil {
		h.writeError(w, r, domain.NewError(domain.CodeValidation))
		return
	}
	if body.Skills != nil {
		inputs := make([]profile.SkillInput, 0, len(*body.Skills))
		for _, skill := range *body.Skills {
			inputs = append(inputs, profile.SkillInput{
				SkillID: skill.SkillID, Level: domain.SkillLevel(strings.ToLower(skill.Level)),
				Years: skill.Years,
			})
		}
		if err := h.profile.ReplaceSkills(r.Context(), userID, inputs); err != nil {
			h.writeError(w, r, err)
			return
		}
	}
	if body.Interests != nil {
		if err := h.profile.ReplaceInterests(r.Context(), userID, *body.Interests); err != nil {
			h.writeError(w, r, err)
			return
		}
	}
	h.getSkills(w, r)
}

func (h *Handler) searchSkills(w http.ResponseWriter, r *http.Request) {
	if _, err := currentUser(r); err != nil {
		h.writeError(w, r, err)
		return
	}
	skills, err := h.profile.SearchSkills(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	items := make([]skillDTO, 0, len(skills))
	for _, skill := range skills {
		items = append(items, skillDTO{ID: skill.ID, Name: skill.CanonicalName})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) getConsents(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	statuses, err := h.consent.Status(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policy_version": h.consent.PolicyVersion(),
		"items":          toConsentDTOs(statuses),
	})
}

func (h *Handler) grantConsent(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var body consentRequest
	if !h.decode(w, r, &body) {
		return
	}
	consent, err := h.consent.Grant(r.Context(), userID,
		domain.ConsentType(body.Type), body.Source)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, consentDTO{
		Type: consent.Type, Required: consent.Type.Required(), Active: true,
		PolicyVersion: consent.PolicyVersion, GrantedAt: &consent.GrantedAt,
	})
}

func (h *Handler) revokeConsent(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	consentType := domain.ConsentType(strings.ToLower(chi.URLParam(r, "type")))
	if !domain.ValidConsentType(consentType) {
		h.writeError(w, r, domain.NewError(domain.CodeValidation))
		return
	}
	if err := h.consent.Revoke(r.Context(), userID, consentType); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data, err := h.privacy.Export(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="connect-export.json"`)
	writeJSON(w, http.StatusOK, data)
}

func (h *Handler) deleteMe(w http.ResponseWriter, r *http.Request) {
	userID, err := currentUser(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.privacy.Delete(r.Context(), userID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
