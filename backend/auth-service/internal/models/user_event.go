package models

import "time"

const (
	EventTypeUserCreated = "user.created.v1"
	EventTypeUserUpdated = "user.updated.v1"
	EventTypeUserDeleted = "user.deleted.v1"

	EventTypeAccountEmailVerified   = "account.email_verified.v1"
	EventTypeAccountPasswordChanged = "account.password_changed.v1"
	EventTypeAccountPasswordReset   = "account.password_reset.v1"
	EventTypeAccountProfileUpdated  = "account.profile_updated.v1"
	EventTypeAccountEmailChanged    = "account.email_changed.v1"
	EventTypeAccountRoleChanged     = "account.role_changed.v1"
	EventTypeAccountStatusChanged   = "account.status_changed.v1"
	EventTypeAccountActionEmail     = "account.action_email.v1"

	AccountEmailActionVerify        = "verify_email"
	AccountEmailActionPasswordReset = "password_reset"
)

// UserEvent represents user lifecycle changes published to Kafka.
type UserEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Timestamp     time.Time `json:"timestamp"`
	TraceID       string    `json:"trace_id,omitempty"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	UserID        string    `json:"user_id"`
	Email         string    `json:"email,omitempty"`
	Name          string    `json:"name,omitempty"`
	Status        string    `json:"status,omitempty"`
	Role          string    `json:"role,omitempty"`
	EmailVerified *bool     `json:"email_verified,omitempty"`
	AdminUserIDs  []string  `json:"admin_user_ids,omitempty"`
}

type AccountNotificationEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Timestamp     time.Time `json:"timestamp"`
	TraceID       string    `json:"trace_id,omitempty"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	UserID        string    `json:"user_id"`
	Status        string    `json:"status,omitempty"`
	Email         string    `json:"email,omitempty"`
	Name          string    `json:"name,omitempty"`
	Action        string    `json:"action,omitempty"`
	ActionURL     string    `json:"action_url,omitempty"`
}
