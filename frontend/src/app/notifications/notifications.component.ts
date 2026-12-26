import { CommonModule } from '@angular/common';
import { Component, OnInit } from '@angular/core';
import { getAuthErrorMessage } from '../services/auth.service';
import {
  InAppNotification,
  InAppNotificationHistory,
  NotificationService,
} from '../services/notification.service';

@Component({
  selector: 'app-notifications',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './notifications.component.html',
})
export class NotificationsComponent implements OnInit {
  history?: InAppNotificationHistory;
  loading = false;
  errorMessage = '';
  private readonly pageSize = 20;

  get pageCount(): number {
    return this.history
      ? Math.max(1, Math.ceil(this.history.total / this.history.size))
      : 1;
  }

  constructor(private readonly notificationService: NotificationService) {}

  ngOnInit(): void {
    this.loadPage(1);
  }

  loadPage(page: number): void {
    if (this.loading || page < 1 || (this.history && page > this.pageCount)) {
      return;
    }
    this.loading = true;
    this.errorMessage = '';
    this.notificationService
      .getInAppNotificationHistory(page, this.pageSize)
      .subscribe({
        next: (history) => {
          this.history = history;
          this.loading = false;
        },
        error: (error: unknown) => {
          this.errorMessage = getAuthErrorMessage(
            error,
            'Could not load notifications.',
          );
          this.loading = false;
        },
      });
  }

  markAsRead(notification: InAppNotification): void {
    if (notification.isRead) {
      return;
    }
    this.notificationService.markInAppNotificationRead(notification.id).subscribe({
      next: () => {
        if (!this.history) {
          return;
        }
        this.history = {
          ...this.history,
          items: this.history.items.map((item) =>
            item.id === notification.id ? { ...item, isRead: true } : item,
          ),
          unreadCount: Math.max(0, this.history.unreadCount - 1),
        };
      },
      error: (error: unknown) => {
        this.errorMessage = getAuthErrorMessage(
          error,
          'Could not mark this notification as read.',
        );
      },
    });
  }

  markAllAsRead(): void {
    if (!this.history || this.history.unreadCount === 0) {
      return;
    }
    this.notificationService.markAllInAppNotificationsRead().subscribe({
      next: () => {
        if (!this.history) {
          return;
        }
        this.history = {
          ...this.history,
          items: this.history.items.map((item) => ({ ...item, isRead: true })),
          unreadCount: 0,
        };
      },
      error: (error: unknown) => {
        this.errorMessage = getAuthErrorMessage(
          error,
          'Could not mark notifications as read.',
        );
      },
    });
  }
}
