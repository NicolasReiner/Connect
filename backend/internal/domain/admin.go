package domain

import (
	"time"

	"github.com/google/uuid"
)

// AdminReport is the community-scoped view of a trust-and-safety report.
// It deliberately excludes the reporter profile and any content not needed to
// decide the report.
type AdminReport struct {
	ID             uuid.UUID
	ReporterID     uuid.UUID
	CommunityID    uuid.UUID
	TargetType     string
	TargetID       uuid.UUID
	Reason         string
	Status         string
	CreatedAt      time.Time
	ResolvedAt     *time.Time
	ResolvedBy     *uuid.UUID
	Resolution     string
	ResolutionNote string
}

// ReportedRequest is the single request object a report may expose.
type ReportedRequest struct {
	ID        uuid.UUID
	Text      string
	Status    string
	CreatedAt time.Time
}

// ReportedUser is the minimal user object a report may expose.
type ReportedUser struct {
	ID          uuid.UUID
	DisplayName string
	Status      string
}

// ReportTarget contains exactly one reported object. Unsupported targets
// (chat messages in the MVP) are marked instead of being fetched.
type ReportTarget struct {
	Type        string
	Request     *ReportedRequest
	User        *ReportedUser
	Unavailable bool
	Unsupported bool
}

// AdminReportDetail bundles a report with its single reported object.
type AdminReportDetail struct {
	Report AdminReport
	Target ReportTarget
}

// AdminReportPage is one page of reports plus the community header data.
type AdminReportPage struct {
	Community  Community
	Reports    []AdminReport
	NextCursor string
}

// InviteInfo is the admin-facing metadata for a community invite. Code is only
// populated in the response that rotates the code.
type InviteInfo struct {
	CommunityID   uuid.UUID
	CommunityName string
	RotatedAt     *time.Time
	Code          string
}
