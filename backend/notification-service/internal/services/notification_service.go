package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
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
	role, err := s.repository.GetUserRole(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load notification recipient role: %w", err)
	}
	items, err := s.repository.ListInAppNotifications(ctx, userID, role, size)
	if err != nil {
		return nil, err
	}
	unreadCount, err := s.repository.CountUnreadInAppNotifications(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	return &models.InAppListResponse{Items: items, UnreadCount: unreadCount}, nil
}

func (s *NotificationService) InAppNotificationHistory(ctx context.Context, userID string, page, size int) (*models.InAppHistoryResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	role, err := s.repository.GetUserRole(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load notification recipient role: %w", err)
	}
	items, total, err := s.repository.ListInAppNotificationHistory(ctx, userID, role, page, size)
	if err != nil {
		return nil, err
	}
	unreadCount, err := s.repository.CountUnreadInAppNotifications(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	return &models.InAppHistoryResponse{
		Items: items, Total: total, Page: page, Size: size, UnreadCount: unreadCount,
	}, nil
}

func (s *NotificationService) UnreadInAppCount(ctx context.Context, userID string) (int64, error) {
	role, err := s.repository.GetUserRole(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("load notification recipient role: %w", err)
	}
	return s.repository.CountUnreadInAppNotifications(ctx, userID, role)
}

func (s *NotificationService) MarkInAppRead(ctx context.Context, userID, id string) error {
	role, err := s.repository.GetUserRole(ctx, userID)
	if err != nil {
		return fmt.Errorf("load notification recipient role: %w", err)
	}
	found, err := s.repository.MarkInAppNotificationRead(ctx, userID, role, id, time.Now().UTC())
	if err != nil {
		return err
	}
	if !found {
		return ErrInAppNotificationNotFound
	}
	return nil
}

func (s *NotificationService) MarkAllInAppRead(ctx context.Context, userID string) (int64, error) {
	role, err := s.repository.GetUserRole(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("load notification recipient role: %w", err)
	}
	return s.repository.MarkAllInAppNotificationsRead(ctx, userID, role, time.Now().UTC())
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
	if err := s.createInAppNotification(ctx, event.EventID, event.EventType, event.UserID, "", "Welcome", message, event.Timestamp); err != nil {
		return err
	}
	adminMessage := "A new user has registered."
	if name := strings.TrimSpace(event.Name); name != "" {
		adminMessage = fmt.Sprintf("%s (%s) has registered.", name, event.Email)
	}
	hasAdmins, err := s.repository.HasActiveAdmins(ctx)
	if err != nil {
		return fmt.Errorf("find administrators for registration notification: %w", err)
	}
	if hasAdmins {
		if err := s.createInAppNotification(
			ctx,
			event.EventID+":admin",
			event.EventType,
			"",
			"admin",
			"New user registered",
			adminMessage,
			event.Timestamp,
		); err != nil {
			return err
		}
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
	if event.EventType == models.EventTypeAccountActionEmail {
		return s.HandleAccountActionEmail(ctx, event)
	}

	title, message, err := accountNotificationContent(event)
	if err != nil {
		return err
	}
	return s.createInAppNotification(ctx, event.EventID, event.EventType, event.UserID, "", title, message, event.Timestamp)
}

func (s *NotificationService) HandleAccountActionEmail(ctx context.Context, event models.AccountNotificationEvent) error {
	event.EventID = strings.TrimSpace(event.EventID)
	event.EventType = strings.TrimSpace(event.EventType)
	event.UserID = strings.TrimSpace(event.UserID)
	event.Email = strings.TrimSpace(event.Email)
	event.ActionURL = strings.TrimSpace(event.ActionURL)
	if event.EventType != models.EventTypeAccountActionEmail || event.EventID == "" || event.UserID == "" || event.Email == "" {
		return errors.New("invalid account action email event")
	}
	link, err := url.ParseRequestURI(event.ActionURL)
	if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" {
		return errors.New("account action email has an invalid action URL")
	}

	var subject, action string
	switch event.Action {
	case models.AccountEmailActionVerify:
		subject, action = "Verify your email address", "verify your email address"
	case models.AccountEmailActionPasswordReset:
		subject, action = "Reset your password", "reset your password"
	default:
		return errors.New("unsupported account action email")
	}

	_, shouldDeliver, err := s.ensureDeliveryRecord(ctx, event.EventID, event.UserID, event.Action)
	if err != nil || !shouldDeliver {
		return err
	}
	name := strings.TrimSpace(event.Name)
	if name == "" {
		name = "there"
	}
	body := fmt.Sprintf(
		"Hello %s,\n\nUse the following link to %s:\n%s\n\nThis link expires soon. If you did not request this, you can ignore this email.\n",
		name, action, event.ActionURL,
	)
	if err := s.deliverEmail(ctx, event.EventID, event.Email, subject, body); err != nil {
		return err
	}
	return nil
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
	eventID, eventType, userID, audienceRole, title, message string,
	timestamp time.Time,
) error {
	createdAt := timestamp.UTC()
	if timestamp.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := s.repository.CreateInAppNotification(ctx, models.InAppNotification{
		ID: primitive.NewObjectID().Hex(), EventID: eventID, UserID: userID,
		AudienceRole: audienceRole, Type: eventType, Title: title, Message: message, CreatedAt: createdAt,
	})
	return err
}

func (s *NotificationService) ensureRecord(ctx context.Context, event models.UserEvent) (models.Record, bool, error) {
	return s.ensureDeliveryRecord(ctx, event.EventID, event.UserID, "welcome")
}

func (s *NotificationService) ensureDeliveryRecord(ctx context.Context, eventID, userID, notificationType string) (models.Record, bool, error) {
	now := time.Now().UTC()
	record := models.Record{
		ID: primitive.NewObjectID().Hex(), EventID: eventID, UserID: userID,
		Type: notificationType, Channel: "email", Status: "queued", CreatedAt: now,
		UpdatedAt: now, ExpireAt: now.Add(90 * 24 * time.Hour),
	}
	created, err := s.repository.CreateRecord(ctx, record)
	if err != nil {
		return models.Record{}, false, err
	}
	if !created {
		existing, getErr := s.repository.GetRecord(ctx, eventID)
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
	name := strings.TrimSpace(event.Name)
	if name == "" {
		name = "there"
	}
	body := fmt.Sprintf("Hello %s,\n\nWelcome! Your account is ready.\n", name)
	return s.deliverEmail(ctx, event.EventID, event.Email, "Welcome", body)
}

func (s *NotificationService) deliverEmail(ctx context.Context, eventID, recipient, subject, body string) error {
	var err error
	if s.email == nil {
		err = errors.New("email sender is unavailable")
	} else {
		for attempt := 0; attempt < 3; attempt++ {
			err = s.email.Send(ctx, recipient, subject, body)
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
		updateErr := s.repository.UpdateRecord(ctx, eventID, "failed", "delivery failed")
		return errors.Join(fmt.Errorf("send email: %w", err), updateErr)
	}
	if err := s.repository.UpdateRecord(ctx, eventID, "sent", ""); err != nil {
		return fmt.Errorf("record email delivery: %w", err)
	}
	return nil
}
