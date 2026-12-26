import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface NotificationPreference {
  userId: string;
  emailEnabled: boolean;
  updatedAt: string;
}

export interface NotificationRecord {
  id: string;
  type: string;
  channel: string;
  status: 'queued' | 'sent' | 'failed' | 'skipped';
  createdAt: string;
  updatedAt: string;
  errorSummary?: string;
}

export interface NotificationHistory {
  items: NotificationRecord[];
  total: number;
  page: number;
  size: number;
}

export interface InAppNotification {
  id: string;
  type: string;
  title: string;
  message: string;
  isRead: boolean;
  createdAt: string;
  readAt?: string;
}

export interface InAppNotificationList {
  items: InAppNotification[];
  unreadCount: number;
}

export interface InAppNotificationHistory {
  items: InAppNotification[];
  total: number;
  page: number;
  size: number;
  unreadCount: number;
}

@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly apiUrl = `${environment.apiUrl}/notifications`;
  private readonly httpOptions = { withCredentials: true };

  constructor(private readonly http: HttpClient) {}

  getPreference(): Observable<NotificationPreference> {
    return this.http.get<NotificationPreference>(
      `${this.apiUrl}/preferences`,
      this.httpOptions,
    );
  }

  updatePreference(emailEnabled: boolean): Observable<NotificationPreference> {
    return this.http.put<NotificationPreference>(
      `${this.apiUrl}/preferences`,
      { emailEnabled },
      this.httpOptions,
    );
  }

  getHistory(page = 1, size = 10): Observable<NotificationHistory> {
    return this.http.get<NotificationHistory>(`${this.apiUrl}/history`, {
      ...this.httpOptions,
      params: { page: page.toString(), size: size.toString() },
    });
  }

  getInAppNotifications(size = 5): Observable<InAppNotificationList> {
    return this.http.get<InAppNotificationList>(`${this.apiUrl}/in-app`, {
      ...this.httpOptions,
      params: { size: size.toString() },
    });
  }

  getInAppNotificationHistory(
    page = 1,
    size = 20,
  ): Observable<InAppNotificationHistory> {
    return this.http.get<InAppNotificationHistory>(
      `${this.apiUrl}/in-app/history`,
      {
        ...this.httpOptions,
        params: { page: page.toString(), size: size.toString() },
      },
    );
  }

  getUnreadCount(): Observable<{ unreadCount: number }> {
    return this.http.get<{ unreadCount: number }>(
      `${this.apiUrl}/in-app/unread-count`,
      this.httpOptions,
    );
  }

  markInAppNotificationRead(id: string): Observable<{ status: string }> {
    return this.http.patch<{ status: string }>(
      `${this.apiUrl}/in-app/${encodeURIComponent(id)}/read`,
      {},
      this.httpOptions,
    );
  }

  markAllInAppNotificationsRead(): Observable<{ updated: number }> {
    return this.http.put<{ updated: number }>(
      `${this.apiUrl}/in-app/read-all`,
      {},
      this.httpOptions,
    );
  }
}
