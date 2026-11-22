// Package domain contains the entities, value objects and error codes of
// Connect. It has no dependencies on transport or persistence packages.
package domain

import (
	"errors"
	"fmt"
)

// ErrorCode is a stable, machine-readable API error code.
type ErrorCode string

const (
	CodeValidation       ErrorCode = "VALIDATION_ERROR"
	CodeConsentRequired  ErrorCode = "CONSENT_REQUIRED"
	CodeQuotaExceeded    ErrorCode = "QUOTA_EXCEEDED"
	CodeNoMatch          ErrorCode = "NO_MATCH"
	CodeForbidden        ErrorCode = "FORBIDDEN"
	CodeIntroDecided     ErrorCode = "INTRO_ALREADY_DECIDED"
	CodeIntroExpired     ErrorCode = "INTRO_EXPIRED"
	CodeRateLimited      ErrorCode = "RATE_LIMITED"
	CodeNotFound         ErrorCode = "NOT_FOUND"
	CodeConflict         ErrorCode = "CONFLICT"
	CodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	CodeInvalidCreds     ErrorCode = "INVALID_CREDENTIALS"
	CodeEmailUnverified  ErrorCode = "EMAIL_NOT_VERIFIED"
	CodeUserExists       ErrorCode = "USER_EXISTS"
	CodeAlreadyMember    ErrorCode = "ALREADY_MEMBER"
	CodeAlreadyConnected ErrorCode = "ALREADY_CONNECTED"
	CodeBlocked          ErrorCode = "BLOCKED"
	CodeChatClosed       ErrorCode = "CHAT_CLOSED"
	CodeInvalidToken     ErrorCode = "INVALID_TOKEN"
	CodeInvalidInvite    ErrorCode = "INVALID_INVITE"
	CodeCommunitySmall   ErrorCode = "COMMUNITY_TOO_SMALL"
	CodeSelfAction       ErrorCode = "SELF_ACTION_NOT_ALLOWED"
	CodeInternal         ErrorCode = "INTERNAL"
	// CodeInsufficientPoints means the payer cannot cover an offer.
	CodeInsufficientPoints ErrorCode = "INSUFFICIENT_POINTS"
	// CodeDealInProgress blocks actions that would strand reserved points.
	CodeDealInProgress ErrorCode = "DEAL_IN_PROGRESS"
	// CodeOfferNotOpen means the offer was already decided or replaced.
	CodeOfferNotOpen ErrorCode = "OFFER_NOT_OPEN"
)

// AppError carries an API error code and an optional wrapped cause. Messages
// are resolved centrally by the transport layer.
type AppError struct {
	Code ErrorCode
	Err  error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.Err)
	}
	return string(e.Code)
}

func (e *AppError) Unwrap() error { return e.Err }

// NewError constructs an AppError without a cause.
func NewError(code ErrorCode) *AppError { return &AppError{Code: code} }

// WrapError constructs an AppError with a cause.
func WrapError(code ErrorCode, err error) *AppError { return &AppError{Code: code, Err: err} }

// CodeOf extracts the API code from an error chain.
func CodeOf(err error) ErrorCode {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return CodeInternal
}

// IsCode reports whether err carries the given API code.
func IsCode(err error, code ErrorCode) bool { return CodeOf(err) == code }
