package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"notification-service/internal/models"
)

type memoryRepository struct {
	preference *models.Preference
	records    map[string]models.Record
	inApp      map[string]models.InAppNotification
	total      int64
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{records: make(map[string]models.Record), inApp: make(map[string]models.InAppNotification)}
}

func (r *memoryRepository) GetPreference(_ context.Context, userID string) (*models.Preference, error) {
	if r.preference == nil {
		return &models.Preference{UserID: userID, EmailEnabled: true}, nil
	}
	return r.preference, nil
}

func (r *memoryRepository) SavePreference(_ context.Context, preference models.Preference) error {
	r.preference = &preference
	return nil
}

func (r *memoryRepository) CreateRecord(_ context.Context, record models.Record) (bool, error) {
	if _, exists := r.records[record.EventID]; exists {
		return false, nil
	}
	r.records[record.EventID] = record
	return true, nil
}

func (r *memoryRepository) UpdateRecord(_ context.Context, eventID, status, summary string) error {
	record, exists := r.records[eventID]
	if !exists {
		return errors.New("record not found")
	}
	record.Status = status
	record.ErrorSummary = summary
	record.UpdatedAt = time.Now().UTC()
	r.records[eventID] = record
	return nil
}

func (r *memoryRepository) GetRecord(_ context.Context, eventID string) (*models.Record, error) {
	record, exists := r.records[eventID]
	if !exists {
		return nil, errors.New("record not found")
	}
	return &record, nil
}

func (r *memoryRepository) ListRecords(_ context.Context, _ string, page, size int) ([]models.Record, int64, error) {
	return []models.Record{{ID: "record-1", Status: "sent"}}, r.total, nil
}

func (r *memoryRepository) CreateInAppNotification(_ context.Context, notification models.InAppNotification) (bool, error) {
	if _, exists := r.inApp[notification.EventID]; exists {
		return false, nil
	}
	r.inApp[notification.EventID] = notification
	return true, nil
}

func (r *memoryRepository) ListInAppNotifications(_ context.Context, userID string, size int) ([]models.InAppNotification, error) {
	items := make([]models.InAppNotification, 0)
	for _, item := range r.inApp {
		if item.UserID == userID && len(items) < size {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *memoryRepository) CountUnreadInAppNotifications(_ context.Context, userID string) (int64, error) {
	var count int64
	for _, item := range r.inApp {
		if item.UserID == userID && !item.IsRead {
			count++
		}
	}
	return count, nil
}

func (r *memoryRepository) MarkInAppNotificationRead(_ context.Context, userID, id string, readAt time.Time) (bool, error) {
	for eventID, item := range r.inApp {
		if item.UserID == userID && item.ID == id {
			item.IsRead = true
			item.ReadAt = &readAt
			r.inApp[eventID] = item
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryRepository) MarkAllInAppNotificationsRead(_ context.Context, userID string, readAt time.Time) (int64, error) {
	var updated int64
	for eventID, item := range r.inApp {
		if item.UserID == userID && !item.IsRead {
			item.IsRead = true
			item.ReadAt = &readAt
			r.inApp[eventID] = item
			updated++
		}
	}
	return updated, nil
}

func (r *memoryRepository) DeleteExpiredInAppNotifications(_ context.Context, cutoff time.Time) (int64, error) {
	var deleted int64
	for eventID, item := range r.inApp {
		if item.CreatedAt.Before(cutoff) {
			delete(r.inApp, eventID)
			deleted++
		}
	}
	return deleted, nil
}

type recordingEmailSender struct {
	calls     int
	recipient string
	subject   string
	body      string
	err       error
}

func (s *recordingEmailSender) Send(_ context.Context, recipient, subject, body string) error {
	s.calls++
	s.recipient = recipient
	s.subject = subject
	s.body = body
	return s.err
}

func testEvent() models.UserEvent {
	return models.UserEvent{EventID: "event-1", EventType: "user.created.v1", UserID: "user-1", Email: "user@example.com", Name: "Ada"}
}

func TestHandleUserCreatedHonorsDisabledPreference(t *testing.T) {
	repository := newMemoryRepository()
	repository.preference = &models.Preference{UserID: "user-1", EmailEnabled: false}
	sender := &recordingEmailSender{}
	service := NewNotificationService(repository, sender)

	if err := service.HandleUserCreated(context.Background(), testEvent()); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 0 {
		t.Fatalf("expected no email sends, got %d", sender.calls)
	}
	if got := repository.records["event-1"].Status; got != "skipped" {
		t.Fatalf("expected skipped status, got %q", got)
	}
	if _, exists := repository.inApp["event-1"]; !exists {
		t.Fatal("expected in-app registration notification")
	}
}

func TestHandleUserCreatedSendsOnceForDuplicateEvent(t *testing.T) {
	repository := newMemoryRepository()
	sender := &recordingEmailSender{}
	service := NewNotificationService(repository, sender)

	for range 2 {
		if err := service.HandleUserCreated(context.Background(), testEvent()); err != nil {
			t.Fatal(err)
		}
	}
	if sender.calls != 1 {
		t.Fatalf("expected one email send, got %d", sender.calls)
	}
	if got := repository.records["event-1"].Status; got != "sent" {
		t.Fatalf("expected sent status, got %q", got)
	}
}

func TestHandleUserCreatedNotifiesAdminsOncePerRecipient(t *testing.T) {
	repository := newMemoryRepository()
	service := NewNotificationService(repository, &recordingEmailSender{})
	event := testEvent()
	event.AdminUserIDs = []string{"admin-1", "admin-2", "admin-1", event.UserID, ""}

	for range 2 {
		if err := service.HandleUserCreated(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}

	for _, adminID := range []string{"admin-1", "admin-2"} {
		notification, exists := repository.inApp[event.EventID+":"+adminID]
		if !exists {
			t.Fatalf("expected registration notification for %s", adminID)
		}
		if notification.UserID != adminID || notification.Title != "New user registered" {
			t.Fatalf("unexpected admin notification: %+v", notification)
		}
		if !strings.Contains(notification.Message, event.Name) || !strings.Contains(notification.Message, event.Email) {
			t.Fatalf("notification does not identify the new user: %q", notification.Message)
		}
	}
	if got := len(repository.inApp); got != 3 {
		t.Fatalf("expected one welcome notification and two admin notifications, got %d", got)
	}
}

func TestHandleUserCreatedRetriesAndRecordsFailure(t *testing.T) {
	repository := newMemoryRepository()
	sender := &recordingEmailSender{err: errors.New("smtp unavailable")}
	service := NewNotificationService(repository, sender)

	if err := service.HandleUserCreated(context.Background(), testEvent()); err == nil {
		t.Fatal("expected delivery failure")
	}
	if sender.calls != 3 {
		t.Fatalf("expected three bounded attempts, got %d", sender.calls)
	}
	if got := repository.records["event-1"].Status; got != "failed" {
		t.Fatalf("expected failed status, got %q", got)
	}
}

func TestHandleAccountActionEmailSendsAndDeduplicates(t *testing.T) {
	repository := newMemoryRepository()
	sender := &recordingEmailSender{}
	service := NewNotificationService(repository, sender)
	event := models.AccountNotificationEvent{
		EventID: "verify-email-1", EventType: models.EventTypeAccountActionEmail,
		UserID: "user-1", Email: "user@example.com", Name: "Ada",
		Action: models.AccountEmailActionVerify, ActionURL: "https://app.example.test/verify-email?token=abc",
	}

	for range 2 {
		if err := service.HandleAccountNotification(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	if sender.calls != 1 {
		t.Fatalf("expected one email send after duplicate event, got %d", sender.calls)
	}
	if sender.recipient != event.Email || sender.subject != "Verify your email address" {
		t.Fatalf("unexpected email destination or subject: %+v", sender)
	}
	if !strings.Contains(sender.body, event.ActionURL) || !strings.Contains(sender.body, "Hello Ada") {
		t.Fatalf("email body does not contain action details: %q", sender.body)
	}
	if got := repository.records[event.EventID].Status; got != "sent" {
		t.Fatalf("expected sent status, got %q", got)
	}
	if len(repository.inApp) != 0 {
		t.Fatalf("action email event should not create in-app notification, got %d", len(repository.inApp))
	}
}

func TestHandleAccountActionEmailRejectsInvalidLink(t *testing.T) {
	service := NewNotificationService(newMemoryRepository(), &recordingEmailSender{})
	event := models.AccountNotificationEvent{
		EventID: "reset-1", EventType: models.EventTypeAccountActionEmail,
		UserID: "user-1", Email: "user@example.com",
		Action: models.AccountEmailActionPasswordReset, ActionURL: "javascript:alert(1)",
	}
	if err := service.HandleAccountNotification(context.Background(), event); err == nil {
		t.Fatal("expected invalid action URL error")
	}
}

func TestHandleAccountActionEmailSendsPasswordReset(t *testing.T) {
	sender := &recordingEmailSender{}
	service := NewNotificationService(newMemoryRepository(), sender)
	event := models.AccountNotificationEvent{
		EventID: "password-reset-1", EventType: models.EventTypeAccountActionEmail,
		UserID: "user-1", Email: "user@example.com",
		Action: models.AccountEmailActionPasswordReset, ActionURL: "https://app.example.test/reset-password?token=abc",
	}

	if err := service.HandleAccountNotification(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if sender.subject != "Reset your password" || !strings.Contains(sender.body, event.ActionURL) {
		t.Fatalf("unexpected password reset email: %+v", sender)
	}
}

func TestHistoryNormalizesPagination(t *testing.T) {
	service := NewNotificationService(newMemoryRepository(), nil)
	response, err := service.History(context.Background(), "user-1", 0, 500)
	if err != nil {
		t.Fatal(err)
	}
	if response.Page != 1 || response.Size != 20 {
		t.Fatalf("expected page 1 size 20, got page %d size %d", response.Page, response.Size)
	}
}

func TestHandleAccountNotificationCreatesOnlyOneInAppNotification(t *testing.T) {
	repository := newMemoryRepository()
	service := NewNotificationService(repository, nil)
	event := models.AccountNotificationEvent{
		EventID: "password-change-1", EventType: "account.password_changed.v1",
		UserID: "user-1", Timestamp: time.Now().UTC(),
	}

	for range 2 {
		if err := service.HandleAccountNotification(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(repository.inApp); got != 1 {
		t.Fatalf("expected one notification after event redelivery, got %d", got)
	}
	item := repository.inApp[event.EventID]
	if item.Title != "Password changed" || !strings.Contains(item.Message, "signed out") {
		t.Fatalf("unexpected notification content: %+v", item)
	}
}

func TestMarkInAppReadIsScopedToRecipient(t *testing.T) {
	repository := newMemoryRepository()
	repository.inApp["event-1"] = models.InAppNotification{
		ID: "notification-1", EventID: "event-1", UserID: "user-1",
	}
	service := NewNotificationService(repository, nil)

	if err := service.MarkInAppRead(context.Background(), "other-user", "notification-1"); !errors.Is(err, ErrInAppNotificationNotFound) {
		t.Fatalf("expected notification not found for another user, got %v", err)
	}
	if err := service.MarkInAppRead(context.Background(), "user-1", "notification-1"); err != nil {
		t.Fatal(err)
	}
	if !repository.inApp["event-1"].IsRead {
		t.Fatal("expected notification to be marked read")
	}
}

func TestDeleteExpiredInAppNotifications(t *testing.T) {
	cutoff := time.Now().UTC().AddDate(0, -6, 0)
	repository := newMemoryRepository()
	repository.inApp["expired"] = models.InAppNotification{
		ID: "old", EventID: "expired", UserID: "user-1", CreatedAt: cutoff.Add(-time.Second),
	}
	repository.inApp["current"] = models.InAppNotification{
		ID: "new", EventID: "current", UserID: "user-1", CreatedAt: cutoff,
	}

	deleted, err := NewNotificationService(repository, nil).DeleteExpiredInApp(context.Background(), cutoff)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Fatalf("expected one expired notification deleted, got %d", deleted)
	}
	if _, exists := repository.inApp["current"]; !exists {
		t.Fatal("expected notification at cutoff to be retained")
	}
}

func TestMarkAllInAppReadIsUserScoped(t *testing.T) {
	repository := newMemoryRepository()
	repository.inApp["first"] = models.InAppNotification{ID: "first", EventID: "first", UserID: "user-1"}
	repository.inApp["second"] = models.InAppNotification{ID: "second", EventID: "second", UserID: "user-1"}
	repository.inApp["other"] = models.InAppNotification{ID: "other", EventID: "other", UserID: "user-2"}

	updated, err := NewNotificationService(repository, nil).MarkAllInAppRead(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if updated != 2 {
		t.Fatalf("expected two notifications updated, got %d", updated)
	}
	if repository.inApp["other"].IsRead {
		t.Fatal("mark-all-read modified another user's notification")
	}
}
