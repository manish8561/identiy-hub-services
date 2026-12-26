package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"notification-service/internal/models"
)

type memoryRepository struct {
	preference *models.Preference
	records    map[string]models.Record
	inApp      map[string]models.InAppNotification
	userRoles  map[string]string
	hasAdmins  bool
	total      int64
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{
		records:   make(map[string]models.Record),
		inApp:     make(map[string]models.InAppNotification),
		userRoles: make(map[string]string),
	}
}

func TestInAppNotificationHistoryPaginatesRecipientNotifications(t *testing.T) {
	repository := newMemoryRepository()
	repository.userRoles["admin-1"] = "admin"
	for i := range 3 {
		id := fmt.Sprintf("notification-%d", i+1)
		repository.inApp[id] = models.InAppNotification{
			ID: id, EventID: id, UserID: "admin-1", CreatedAt: time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC),
		}
	}
	repository.inApp["admin-broadcast"] = models.InAppNotification{
		ID: "admin-broadcast", EventID: "admin-broadcast", AudienceRole: "admin",
		CreatedAt: time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC),
	}
	repository.inApp["other-user"] = models.InAppNotification{
		ID: "other-user", EventID: "other-user", UserID: "customer-1",
		CreatedAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
	}

	response, err := NewNotificationService(repository, nil).InAppNotificationHistory(
		context.Background(), "admin-1", 2, 2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if response.Total != 4 || response.Page != 2 || response.Size != 2 || len(response.Items) != 2 {
		t.Fatalf("unexpected paginated response: %+v", response)
	}
	if response.Items[0].ID != "notification-2" || response.Items[1].ID != "notification-1" {
		t.Fatalf("unexpected page contents: %+v", response.Items)
	}
	firstPage, err := NewNotificationService(repository, nil).InAppNotificationHistory(
		context.Background(), "admin-1", 1, 2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if firstPage.Items[0].ID != "admin-broadcast" || firstPage.Items[1].ID != "notification-3" {
		t.Fatalf("admin page omitted role-targeted notification: %+v", firstPage.Items)
	}
}

func (r *memoryRepository) HasActiveAdmins(context.Context) (bool, error) {
	return r.hasAdmins, nil
}

func (r *memoryRepository) GetUserRole(_ context.Context, userID string) (string, error) {
	if role, exists := r.userRoles[userID]; exists {
		return role, nil
	}
	return "customer", nil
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

func (r *memoryRepository) ListInAppNotifications(ctx context.Context, userID, role string, size int) ([]models.InAppNotification, error) {
	items, _, err := r.ListInAppNotificationHistory(ctx, userID, role, 1, size)
	return items, err
}

func (r *memoryRepository) ListInAppNotificationHistory(_ context.Context, userID, role string, page, size int) ([]models.InAppNotification, int64, error) {
	items := make([]models.InAppNotification, 0)
	for _, item := range r.inApp {
		if item.UserID == userID || role == "admin" && item.AudienceRole == "admin" {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	total := int64(len(items))
	if len(items) == 0 || page-1 > (len(items)-1)/size {
		return []models.InAppNotification{}, total, nil
	}
	start := (page - 1) * size
	end := min(start+size, len(items))
	return items[start:end], total, nil
}

func (r *memoryRepository) CountUnreadInAppNotifications(_ context.Context, userID, role string) (int64, error) {
	var count int64
	for _, item := range r.inApp {
		if (item.UserID == userID || role == "admin" && item.AudienceRole == "admin") && !item.IsRead {
			count++
		}
	}
	return count, nil
}

func (r *memoryRepository) MarkInAppNotificationRead(_ context.Context, userID, role, id string, readAt time.Time) (bool, error) {
	for eventID, item := range r.inApp {
		if (item.UserID == userID || role == "admin" && item.AudienceRole == "admin") && item.ID == id {
			item.IsRead = true
			item.ReadAt = &readAt
			r.inApp[eventID] = item
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryRepository) MarkAllInAppNotificationsRead(_ context.Context, userID, role string, readAt time.Time) (int64, error) {
	var updated int64
	for eventID, item := range r.inApp {
		if (item.UserID == userID || role == "admin" && item.AudienceRole == "admin") && !item.IsRead {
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
	if _, exists := repository.inApp["event-1:admin"]; exists {
		t.Fatal("did not expect an admin notification when there are no admins")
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

func TestHandleUserCreatedStoresOneAdminRoleNotification(t *testing.T) {
	repository := newMemoryRepository()
	repository.hasAdmins = true
	service := NewNotificationService(repository, &recordingEmailSender{})
	event := testEvent()

	for range 2 {
		if err := service.HandleUserCreated(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}

	notification, exists := repository.inApp[event.EventID+":admin"]
	if !exists {
		t.Fatal("expected a role-targeted registration notification")
	}
	if notification.UserID != "" || notification.AudienceRole != "admin" || notification.Title != "New user registered" {
		t.Fatalf("unexpected admin notification: %+v", notification)
	}
	if !strings.Contains(notification.Message, event.Name) || !strings.Contains(notification.Message, event.Email) {
		t.Fatalf("notification does not identify the new user: %q", notification.Message)
	}
	if got := len(repository.inApp); got != 2 {
		t.Fatalf("expected one welcome notification and one admin notification, got %d", got)
	}
}

func TestRoleTargetedNotificationsRemainPrivateToAdmins(t *testing.T) {
	repository := newMemoryRepository()
	repository.hasAdmins = true
	repository.userRoles["admin-1"] = "admin"
	repository.userRoles["user-1"] = "customer"
	service := NewNotificationService(repository, &recordingEmailSender{})

	if err := service.HandleUserCreated(context.Background(), testEvent()); err != nil {
		t.Fatal(err)
	}

	adminResponse, err := service.InAppNotifications(context.Background(), "admin-1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(adminResponse.Items) != 1 || adminResponse.Items[0].AudienceRole != "admin" {
		t.Fatalf("admin should receive the role-targeted alert, got %+v", adminResponse.Items)
	}

	customerResponse, err := service.InAppNotifications(context.Background(), "user-1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(customerResponse.Items) != 1 || customerResponse.Items[0].UserID != "user-1" {
		t.Fatalf("customer should receive only their private welcome notification, got %+v", customerResponse.Items)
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
	inAppResponse, err := service.InAppNotificationHistory(context.Background(), "user-1", 0, 500)
	if err != nil {
		t.Fatal(err)
	}
	if inAppResponse.Page != 1 || inAppResponse.Size != 20 {
		t.Fatalf("expected in-app page 1 size 20, got page %d size %d", inAppResponse.Page, inAppResponse.Size)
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
