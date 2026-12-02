package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"notification-service/internal/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrInAppNotificationNotFound = errors.New("in-app notification not found")

type NotificationService struct {
	repository Repository
	email      EmailSender
}

func NewNotificationService(repository Repository, email EmailSender) *NotificationService {
	return &NotificationService{repository: repository, email: email}
}

func (s *NotificationService) Preference(ctx context.Context, userID string) (*models.Preference, error) {
	return s.repository.GetPreference(ctx, userID)
}

func (s *NotificationService) UpdatePreference(ctx context.Context, userID string, enabled bool) (*models.Preference, error) {
	preference := models.Preference{UserID: userID, EmailEnabled: enabled, UpdatedAt: time.Now().UTC()}
	if err := s.repository.SavePreference(ctx, preference); err != nil {
		return nil, err
	}
	return &preference, nil
}

func (s *NotificationService) History(ctx context.Context, userID string, page, size int) (*models.HistoryResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	items, total, err := s.repository.ListRecords(ctx, userID, page, size)
	if err != nil {
		return nil, err
	}
	return &models.HistoryResponse{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *NotificationService) InAppNotifications(ctx context.Context, userID string, size int) (*models.InAppListResponse, error) {
	if size < 1 || size > 20 {
		size = 5
	}
	items, err := s.repository.ListInAppNotifications(ctx, userID, size)
	if err != nil {
		return nil, err
	}
	unreadCount, err := s.repository.CountUnreadInAppNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &models.InAppListResponse{Items: items, UnreadCount: unreadCount}, nil
}

func (s *NotificationService) UnreadInAppCount(ctx context.Context, userID string) (int64, error) {
	return s.repository.CountUnreadInAppNotifications(ctx, userID)
}

func (s *NotificationService) MarkInAppRead(ctx context.Context, userID, id string) error {
	found, err := s.repository.MarkInAppNotificationRead(ctx, userID, id, time.Now().UTC())
	if err != nil {
		return err
	}
	if !found {
		return ErrInAppNotificationNotFound
	}
	return nil
}

func (s *NotificationService) MarkAllInAppRead(ctx context.Context, userID string) (int64, error) {
	return s.repository.MarkAllInAppNotificationsRead(ctx, userID, time.Now().UTC())
}

func (s *NotificationService) DeleteExpiredInApp(ctx context.Context, cutoff time.Time) (int64, error) {
	return s.repository.DeleteExpiredInAppNotifications(ctx, cutoff)
}

func (s *NotificationService) HandleUserCreated(ctx context.Context, event models.UserEvent) error {
	event.EventType = strings.TrimSpace(event.EventType)
	if event.EventType != "user.created.v1" || event.EventID == "" || event.UserID == "" || event.Email == "" {
		return errors.New("invalid user-created event")
	}
	message := "Your account has been created. Verify your email address to get started."
	if strings.TrimSpace(event.Name) != "" {
		message = "Welcome, " + strings.TrimSpace(event.Name) + ". Verify your email address to get started."
	}
	if err := s.createInAppNotification(ctx, event.EventID, event.EventType, event.UserID, "Welcome", message, event.Timestamp); err != nil {
		return err
	}
	preference, err := s.repository.GetPreference(ctx, event.UserID)
	if err != nil {
		return err
	}
	_, shouldDeliver, err := s.ensureRecord(ctx, event)
	if err != nil || !shouldDeliver {
		return err
	}
	if !preference.EmailEnabled {
		return s.repository.UpdateRecord(ctx, event.EventID, "skipped", "")
	}
	return s.deliverWelcome(ctx, event)
}

func (s *NotificationService) HandleAccountNotification(ctx context.Context, event models.AccountNotificationEvent) error {
	event.EventID = strings.TrimSpace(event.EventID)
	event.EventType = strings.TrimSpace(event.EventType)
	event.UserID = strings.TrimSpace(event.UserID)
	if event.EventID == "" || event.UserID == "" {
		return errors.New("invalid account notification event")
	}

	title, message, err := accountNotificationContent(event)
	if err != nil {
		return err
	}
	return s.createInAppNotification(ctx, event.EventID, event.EventType, event.UserID, title, message, event.Timestamp)
}

func accountNotificationContent(event models.AccountNotificationEvent) (string, string, error) {
	switch event.EventType {
	case "account.email_verified.v1":
		return "Email verified", "Your email address has been verified.", nil
	case "account.password_changed.v1":
		return "Password changed", "Your password was changed. Other active sessions were signed out.", nil
	case "account.password_reset.v1":
		return "Password reset", "Your password was reset. All active sessions were signed out.", nil
	case "account.profile_updated.v1":
		return "Profile updated", "Your account profile was updated.", nil
	case "account.email_changed.v1":
		return "Email address changed", "Your email address was changed. Verify it before signing in. Other active sessions were signed out.", nil
	case "account.role_changed.v1":
		return "Account permissions updated", "Your account permissions were changed. Active sessions were signed out.", nil
	case "account.status_changed.v1":
		if event.Status == "" {
			return "", "", errors.New("account status notification is missing the new status")
		}
		if event.Status == "suspended" {
			return "Account status updated", "Your account status changed to suspended. Active sessions were signed out.", nil
		}
		return "Account status updated", "Your account status changed to " + event.Status + ".", nil
	default:
		return "", "", errors.New("unsupported account notification event type")
	}
}

func (s *NotificationService) createInAppNotification(
	ctx context.Context,
	eventID, eventType, userID, title, message string,
	timestamp time.Time,
) error {
	createdAt := timestamp.UTC()
	if timestamp.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := s.repository.CreateInAppNotification(ctx, models.InAppNotification{
		ID: primitive.NewObjectID().Hex(), EventID: eventID, UserID: userID,
		Type: eventType, Title: title, Message: message, CreatedAt: createdAt,
	})
	return err
}

func (s *NotificationService) ensureRecord(ctx context.Context, event models.UserEvent) (models.Record, bool, error) {
	now := time.Now().UTC()
	record := models.Record{
		ID: primitive.NewObjectID().Hex(), EventID: event.EventID, UserID: event.UserID,
		Type: "welcome", Channel: "email", Status: "queued", CreatedAt: now,
		UpdatedAt: now, ExpireAt: now.Add(90 * 24 * time.Hour),
	}
	created, err := s.repository.CreateRecord(ctx, record)
	if err != nil {
		return models.Record{}, false, err
	}
	if !created {
		existing, getErr := s.repository.GetRecord(ctx, event.EventID)
		if getErr != nil {
			return models.Record{}, false, getErr
		}
		if existing.Status == "sent" || existing.Status == "skipped" {
			return *existing, false, nil
		}
		record = *existing
	}
	return record, true, nil
}

func (s *NotificationService) deliverWelcome(ctx context.Context, event models.UserEvent) error {
	var err error
	if s.email == nil {
		err = errors.New("email sender is unavailable")
	} else {
		for attempt := 0; attempt < 3; attempt++ {
			err = s.email.SendWelcome(ctx, event.Email, event.Name)
			if err == nil || ctx.Err() != nil {
				break
			}
			if attempt < 2 {
				select {
				case <-ctx.Done():
					err = ctx.Err()
				case <-time.After(time.Duration(attempt+1) * 250 * time.Millisecond):
				}
			}
		}
	}
	if err != nil {
		_ = s.repository.UpdateRecord(ctx, event.EventID, "failed", "delivery failed")
		return nil
	}
	return s.repository.UpdateRecord(ctx, event.EventID, "sent", "")
}
