package models

import "time"

const (
	EventTypeAccountActionEmail     = "account.action_email.v1"
	AccountEmailActionVerify        = "verify_email"
	AccountEmailActionPasswordReset = "password_reset"
)

type UserEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Timestamp     time.Time `json:"timestamp"`
	TraceID       string    `json:"trace_id,omitempty"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	UserID        string    `json:"user_id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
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

type Preference struct {
	UserID       string    `json:"userId" bson:"_id"`
	EmailEnabled bool      `json:"emailEnabled" bson:"emailEnabled"`
	UpdatedAt    time.Time `json:"updatedAt" bson:"updatedAt"`
}

type Record struct {
	ID           string    `json:"id" bson:"_id"`
	EventID      string    `json:"-" bson:"eventId"`
	UserID       string    `json:"-" bson:"userId"`
	Type         string    `json:"type" bson:"type"`
	Channel      string    `json:"channel" bson:"channel"`
	Status       string    `json:"status" bson:"status"`
	CreatedAt    time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt" bson:"updatedAt"`
	ExpireAt     time.Time `json:"-" bson:"expireAt"`
	ErrorSummary string    `json:"errorSummary,omitempty" bson:"errorSummary,omitempty"`
}

type HistoryResponse struct {
	Items []Record `json:"items"`
	Total int64    `json:"total"`
	Page  int      `json:"page"`
	Size  int      `json:"size"`
}

type InAppNotification struct {
	ID           string     `json:"id" bson:"_id"`
	EventID      string     `json:"-" bson:"eventId"`
	UserID       string     `json:"-" bson:"userId"`
	AudienceRole string     `json:"-" bson:"audienceRole,omitempty"`
	Type         string     `json:"type" bson:"type"`
	Title        string     `json:"title" bson:"title"`
	Message      string     `json:"message" bson:"message"`
	IsRead       bool       `json:"isRead" bson:"isRead"`
	CreatedAt    time.Time  `json:"createdAt" bson:"createdAt"`
	ReadAt       *time.Time `json:"readAt,omitempty" bson:"readAt,omitempty"`
}

type InAppListResponse struct {
	Items       []InAppNotification `json:"items"`
	UnreadCount int64               `json:"unreadCount"`
}

type InAppHistoryResponse struct {
	Items       []InAppNotification `json:"items"`
	Total       int64               `json:"total"`
	Page        int                 `json:"page"`
	Size        int                 `json:"size"`
	UnreadCount int64               `json:"unreadCount"`
}
