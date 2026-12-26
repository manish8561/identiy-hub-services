package services

import (
	"context"
	"time"

	"notification-service/internal/models"
)

type Repository interface {
	HasActiveAdmins(context.Context) (bool, error)
	GetUserRole(context.Context, string) (string, error)
	GetPreference(context.Context, string) (*models.Preference, error)
	SavePreference(context.Context, models.Preference) error
	CreateRecord(context.Context, models.Record) (bool, error)
	UpdateRecord(context.Context, string, string, string) error
	GetRecord(context.Context, string) (*models.Record, error)
	ListRecords(context.Context, string, int, int) ([]models.Record, int64, error)
	CreateInAppNotification(context.Context, models.InAppNotification) (bool, error)
	ListInAppNotifications(context.Context, string, string, int) ([]models.InAppNotification, error)
	ListInAppNotificationHistory(context.Context, string, string, int, int) ([]models.InAppNotification, int64, error)
	CountUnreadInAppNotifications(context.Context, string, string) (int64, error)
	MarkInAppNotificationRead(context.Context, string, string, string, time.Time) (bool, error)
	MarkAllInAppNotificationsRead(context.Context, string, string, time.Time) (int64, error)
	DeleteExpiredInAppNotifications(context.Context, time.Time) (int64, error)
}

type EmailSender interface {
	Send(context.Context, string, string, string) error
}
