import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';

import { NotificationsComponent } from './notifications.component';
import { NotificationService } from '../services/notification.service';

describe('NotificationsComponent', () => {
  let component: NotificationsComponent;
  let fixture: ComponentFixture<NotificationsComponent>;
  let notificationService: jasmine.SpyObj<NotificationService>;

  beforeEach(async () => {
    notificationService = jasmine.createSpyObj<NotificationService>(
      'NotificationService',
      [
        'getInAppNotificationHistory',
        'markInAppNotificationRead',
        'markAllInAppNotificationsRead',
      ],
    );
    notificationService.getInAppNotificationHistory.and.returnValue(
      of({ items: [], total: 0, page: 1, size: 20, unreadCount: 0 }),
    );
    notificationService.markInAppNotificationRead.and.returnValue(
      of({ status: 'success' }),
    );
    notificationService.markAllInAppNotificationsRead.and.returnValue(
      of({ updated: 0 }),
    );

    await TestBed.configureTestingModule({
      imports: [NotificationsComponent],
      providers: [{ provide: NotificationService, useValue: notificationService }],
    }).compileComponents();

    fixture = TestBed.createComponent(NotificationsComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('loads a paginated notification list and requests the next page', () => {
    expect(notificationService.getInAppNotificationHistory).toHaveBeenCalledWith(1, 20);
    component.history = {
      items: [],
      total: 21,
      page: 1,
      size: 20,
      unreadCount: 0,
    };

    component.loadPage(2);

    expect(notificationService.getInAppNotificationHistory).toHaveBeenCalledWith(2, 20);
  });

  it('marks the selected notification read and updates the unread count', () => {
    const notification = {
      id: 'notification-1',
      type: 'account.profile_updated.v1',
      title: 'Profile updated',
      message: 'Your profile was updated.',
      isRead: false,
      createdAt: '',
    };
    component.history = {
      items: [notification],
      total: 1,
      page: 1,
      size: 20,
      unreadCount: 1,
    };

    component.markAsRead(notification);

    expect(component.history.items[0].isRead).toBeTrue();
    expect(component.history.unreadCount).toBe(0);
  });
});
