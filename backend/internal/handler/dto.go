package handler

import (
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
	"github.com/NicolasReiner/Connect/backend/internal/service/auth"
	"github.com/google/uuid"
)

type userDTO struct {
	ID              uuid.UUID         `json:"id"`
	Email           string            `json:"email"`
	DisplayName     string            `json:"display_name"`
	Status          domain.UserStatus `json:"status"`
	Locale          string            `json:"locale"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
}

type personDTO struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	Headline    string    `json:"headline,omitempty"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
}

type authResponse struct {
	AccessToken       string     `json:"access_token,omitempty"`
	RefreshToken      string     `json:"refresh_token,omitempty"`
	TokenType         string     `json:"token_type,omitempty"`
	AccessExpiresAt   *time.Time `json:"access_expires_at,omitempty"`
	RefreshExpiresAt  *time.Time `json:"refresh_expires_at,omitempty"`
	User              userDTO    `json:"user"`
	VerificationToken string     `json:"verification_token,omitempty"`
}

type skillDTO struct {
	ID    uuid.UUID         `json:"id"`
	Name  string            `json:"name"`
	Level domain.SkillLevel `json:"level,omitempty"`
	Years int               `json:"years,omitempty"`
}

type profileDTO struct {
	UserID       uuid.UUID  `json:"user_id"`
	DisplayName  string     `json:"display_name"`
	Headline     string     `json:"headline"`
	Bio          string     `json:"bio"`
	Timezone     string     `json:"timezone"`
	Availability string     `json:"availability"`
	AvatarURL    string     `json:"avatar_url"`
	OpenToIntros bool       `json:"open_to_intros"`
	Skills       []skillDTO `json:"skills"`
	Interests    []string   `json:"interests"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type consentDTO struct {
	Type          domain.ConsentType `json:"type"`
	Required      bool               `json:"required"`
	Active        bool               `json:"active"`
	PolicyVersion string             `json:"policy_version,omitempty"`
	GrantedAt     *time.Time         `json:"granted_at,omitempty"`
	RevokedAt     *time.Time         `json:"revoked_at,omitempty"`
}

type communityDTO struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type connectionDTO struct {
	ID          uuid.UUID               `json:"id"`
	Status      domain.ConnectionStatus `json:"status"`
	Peer        personDTO               `json:"peer"`
	RequestedBy uuid.UUID               `json:"requested_by"`
	Trusted     bool                    `json:"trusted"`
	CreatedAt   time.Time               `json:"created_at"`
	AcceptedAt  *time.Time              `json:"accepted_at,omitempty"`
}

type requestDTO struct {
	ID            uuid.UUID            `json:"id"`
	Status        domain.RequestStatus `json:"status"`
	Text          string               `json:"text"`
	MatchedSkills []string             `json:"matched_skills"`
	Clarification string               `json:"clarification,omitempty"`
	MutualContact *personDTO           `json:"mutual_contact,omitempty"`
	Target        *personDTO           `json:"target,omitempty"`
	IntroStatus   *domain.IntroStatus  `json:"intro_status,omitempty"`
	ChatID        *uuid.UUID           `json:"chat_id,omitempty"`
	ExpiresAt     *time.Time           `json:"expires_at,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
	Attempts      int                  `json:"attempts"`
}

type requestListItemDTO struct {
	ID        uuid.UUID            `json:"id"`
	Status    domain.RequestStatus `json:"status"`
	Text      string               `json:"text"`
	CreatedAt time.Time            `json:"created_at"`
	ExpiresAt *time.Time           `json:"expires_at,omitempty"`
}

type introRequestDTO struct {
	ID            uuid.UUID `json:"id"`
	Text          string    `json:"text"`
	MatchedSkills []string  `json:"matched_skills"`
}

type introDTO struct {
	ID            uuid.UUID          `json:"id"`
	Status        domain.IntroStatus `json:"status"`
	Request       introRequestDTO    `json:"request"`
	Requester     *personDTO         `json:"requester,omitempty"`
	Target        *personDTO         `json:"target,omitempty"`
	Contact       *personDTO         `json:"contact,omitempty"`
	Reasons       []string           `json:"reasons,omitempty"`
	DeclineReason string             `json:"decline_reason,omitempty"`
	ChatID        *uuid.UUID         `json:"chat_id,omitempty"`
	ExpiresAt     time.Time          `json:"expires_at"`
	DecidedAt     *time.Time         `json:"decided_at,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
}

type introInboxDTO struct {
	ID            uuid.UUID          `json:"id"`
	Status        domain.IntroStatus `json:"status"`
	RequesterName string             `json:"requester_name"`
	TargetName    string             `json:"target_name"`
	RequestText   string             `json:"request_text"`
	CreatedAt     time.Time          `json:"created_at"`
	ExpiresAt     time.Time          `json:"expires_at"`
}

type participantDTO struct {
	UserID      uuid.UUID             `json:"user_id"`
	DisplayName string                `json:"display_name"`
	Headline    string                `json:"headline,omitempty"`
	AvatarURL   string                `json:"avatar_url,omitempty"`
	Role        domain.ChatMemberRole `json:"role"`
	Left        bool                  `json:"left"`
}

type chatListDTO struct {
	ID             uuid.UUID         `json:"id"`
	Status         domain.ChatStatus `json:"status"`
	RequestText    string            `json:"request_text"`
	Participants   []participantDTO  `json:"participants"`
	LastMessage    string            `json:"last_message"`
	LastActivityAt time.Time         `json:"last_activity_at"`
	Unread         int               `json:"unread"`
}

type chatDetailDTO struct {
	ID             uuid.UUID         `json:"id"`
	Status         domain.ChatStatus `json:"status"`
	RequestText    string            `json:"request_text"`
	Participants   []participantDTO  `json:"participants"`
	CreatedAt      time.Time         `json:"created_at"`
	ClosedAt       *time.Time        `json:"closed_at,omitempty"`
	LastActivityAt time.Time         `json:"last_activity_at"`
	Deal           *dealDTO          `json:"deal"`
}

type messageDTO struct {
	ID        uuid.UUID          `json:"id"`
	SenderID  *uuid.UUID         `json:"sender_id,omitempty"`
	Type      domain.MessageType `json:"type"`
	Body      string             `json:"body"`
	CreatedAt time.Time          `json:"created_at"`
}

type notificationDTO struct {
	ID         uuid.UUID               `json:"id"`
	Type       domain.NotificationType `json:"type"`
	EntityType string                  `json:"entity_type"`
	EntityID   uuid.UUID               `json:"entity_id"`
	Payload    map[string]string       `json:"payload"`
	Read       bool                    `json:"read"`
	CreatedAt  time.Time               `json:"created_at"`
}

type reportDTO struct {
	ID          uuid.UUID `json:"id"`
	CommunityID uuid.UUID `json:"community_id"`
	TargetType  string    `json:"target_type"`
	TargetID    uuid.UUID `json:"target_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type pageDTO[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

func toAuthDTO(result auth.AuthResult) authResponse {
	response := authResponse{User: toUserDTO(result.User), VerificationToken: result.VerificationToken}
	if result.AccessToken != "" {
		response.AccessToken = result.AccessToken
		response.RefreshToken = result.RefreshToken
		response.TokenType = "Bearer"
		access := result.AccessExpiresAt
		refresh := result.RefreshExpiresAt
		response.AccessExpiresAt = &access
		response.RefreshExpiresAt = &refresh
	}
	return response
}

func toUserDTO(user domain.User) userDTO {
	return userDTO{
		ID: user.ID, Email: user.Email, DisplayName: user.DisplayName,
		Status: user.Status, Locale: user.Locale,
		EmailVerifiedAt: user.EmailVerifiedAt, CreatedAt: user.CreatedAt,
	}
}

func toPersonDTO(summary domain.UserSummary) personDTO {
	return personDTO{
		ID: summary.ID, DisplayName: summary.DisplayName,
		Headline: summary.Headline, AvatarURL: summary.AvatarURL,
	}
}

func toProfileDTO(p domain.UserProfile) profileDTO {
	skills := make([]skillDTO, 0, len(p.Skills))
	for _, skill := range p.Skills {
		skills = append(skills, skillDTO{
			ID: skill.SkillID, Name: skill.Name, Level: skill.Level, Years: skill.Years,
		})
	}
	interests := p.Interests
	if interests == nil {
		interests = []string{}
	}
	return profileDTO{
		UserID: p.User.ID, DisplayName: p.User.DisplayName,
		Headline: p.Profile.Headline, Bio: p.Profile.Bio, Timezone: p.Profile.Timezone,
		Availability: p.Profile.Availability, AvatarURL: p.Profile.AvatarURL,
		OpenToIntros: p.Profile.OpenToIntros, Skills: skills,
		Interests: interests, UpdatedAt: p.Profile.UpdatedAt,
	}
}

func toConsentDTOs(statuses []domain.ConsentStatus) []consentDTO {
	result := make([]consentDTO, 0, len(statuses))
	for _, status := range statuses {
		result = append(result, consentDTO{
			Type: status.Type, Required: status.Required, Active: status.Active,
			PolicyVersion: status.PolicyVersion, GrantedAt: status.GrantedAt,
			RevokedAt: status.RevokedAt,
		})
	}
	return result
}

func toCommunityDTO(m domain.CommunityMembership) communityDTO {
	return communityDTO{
		ID: m.Community.ID, Name: m.Community.Name, Slug: m.Community.Slug,
		Role: m.Role, JoinedAt: m.JoinedAt,
	}
}

func toConnectionDTO(v domain.ConnectionView) connectionDTO {
	return connectionDTO{
		ID: v.ID, Status: v.Status, Peer: toPersonDTO(v.Peer),
		RequestedBy: v.RequestedBy, Trusted: v.Trusted,
		CreatedAt: v.CreatedAt, AcceptedAt: v.AcceptedAt,
	}
}

func toRequestDTO(detail domain.RequestDetail) requestDTO {
	response := requestDTO{
		ID: detail.Request.ID, Status: detail.Request.Status, Text: detail.Request.Text,
		MatchedSkills: nonNilStrings(detail.MatchedSkills),
		Clarification: detail.Clarification,
		ExpiresAt:     detail.Request.ExpiresAt, CreatedAt: detail.Request.CreatedAt,
		Attempts: detail.Request.Attempts, ChatID: detail.ChatID,
	}
	if detail.Contact != nil {
		contact := toPersonDTO(*detail.Contact)
		response.MutualContact = &contact
	}
	if detail.Target != nil {
		target := toPersonDTO(*detail.Target)
		response.Target = &target
	}
	if detail.Intro != nil {
		status := detail.Intro.Status
		response.IntroStatus = &status
	}
	return response
}

func toRequestListItemDTO(item domain.RequestListItem) requestListItemDTO {
	return requestListItemDTO{
		ID: item.ID, Status: item.Status, Text: item.Text,
		CreatedAt: item.CreatedAt, ExpiresAt: item.ExpiresAt,
	}
}

func toIntroDTO(detail domain.IntroDetail, viewerIsContact bool) introDTO {
	response := introDTO{
		ID: detail.Intro.ID, Status: detail.Intro.Status,
		Request: introRequestDTO{
			ID: detail.Request.ID, Text: detail.Request.Text,
			MatchedSkills: nonNilStrings(detail.MatchedSkills),
		},
		ChatID: detail.ChatID, ExpiresAt: detail.Intro.ExpiresAt,
		DecidedAt: detail.Intro.DecidedAt, CreatedAt: detail.Intro.CreatedAt,
	}
	contact := toPersonDTO(detail.Contact)
	response.Contact = &contact
	if viewerIsContact {
		requester := toPersonDTO(detail.Requester)
		target := toPersonDTO(detail.Target)
		response.Requester = &requester
		response.Target = &target
		response.Reasons = detail.Reasons
		response.DeclineReason = detail.Intro.DeclineReason
		// The contact is not a member of the resulting chat.
		response.ChatID = nil
		return response
	}
	if detail.Intro.Status == domain.IntroApproved {
		target := toPersonDTO(detail.Target)
		response.Target = &target
	}
	return response
}

func toIntroInboxDTO(item domain.IntroInboxItem) introInboxDTO {
	return introInboxDTO{
		ID: item.ID, Status: item.Status, RequesterName: item.RequesterName,
		TargetName: item.TargetName, RequestText: item.RequestText,
		CreatedAt: item.CreatedAt, ExpiresAt: item.ExpiresAt,
	}
}

func toParticipantDTOs(items []domain.ChatParticipant) []participantDTO {
	result := make([]participantDTO, 0, len(items))
	for _, p := range items {
		result = append(result, participantDTO{
			UserID: p.UserID, DisplayName: p.DisplayName, Headline: p.Headline,
			AvatarURL: p.AvatarURL, Role: p.Role, Left: p.LeftAt != nil,
		})
	}
	return result
}

func toChatListDTO(item domain.ChatListItem) chatListDTO {
	return chatListDTO{
		ID: item.ID, Status: item.Status, RequestText: item.RequestText,
		Participants: toParticipantDTOs(item.Participants), LastMessage: item.LastMessage,
		LastActivityAt: item.LastActivityAt, Unread: item.Unread,
	}
}

func toChatDetailDTO(detail domain.ChatDetail) chatDetailDTO {
	return chatDetailDTO{
		ID: detail.Chat.ID, Status: detail.Chat.Status, RequestText: detail.RequestText,
		Participants: toParticipantDTOs(detail.Participants),
		CreatedAt:    detail.Chat.CreatedAt, ClosedAt: detail.Chat.ClosedAt,
		LastActivityAt: detail.Chat.LastActivityAt, Deal: toDealDTO(detail.Deal),
	}
}

func toMessageDTO(message domain.Message) messageDTO {
	return messageDTO{
		ID: message.ID, SenderID: message.SenderID, Type: message.Type,
		Body: message.Body, CreatedAt: message.CreatedAt,
	}
}

func toNotificationDTO(n domain.Notification) notificationDTO {
	payload := n.Payload
	if payload == nil {
		payload = map[string]string{}
	}
	return notificationDTO{
		ID: n.ID, Type: n.Type, EntityType: n.EntityType, EntityID: n.EntityID,
		Payload: payload, Read: n.ReadAt != nil, CreatedAt: n.CreatedAt,
	}
}

func toReportDTO(report domain.Report) reportDTO {
	return reportDTO{
		ID: report.ID, CommunityID: report.CommunityID, TargetType: report.TargetType,
		TargetID: report.TargetID, Status: report.Status, CreatedAt: report.CreatedAt,
	}
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
