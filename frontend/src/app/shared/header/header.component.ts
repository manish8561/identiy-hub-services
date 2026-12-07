import { Component, DestroyRef, HostListener, OnDestroy, OnInit } from '@angular/core';
import { RouterLink, RouterLinkActive, Router } from '@angular/router';
import {
  AuthService,
  getAuthErrorMessage,
} from '../../services/auth.service';
import { CommonModule } from '@angular/common';
import { NotificationService, InAppNotification } from '../../services/notification.service';
import { ToastService } from '../../services/toast.service';
import { HttpErrorResponse } from '@angular/common/http';
import { EMPTY, Subscription, interval } from 'rxjs';
import { catchError, startWith, switchMap } from 'rxjs/operators';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';

@Component({
  selector: 'app-header',
  imports: [RouterLink, RouterLinkActive, CommonModule],
  templateUrl: './header.component.html',
  styleUrl: './header.component.scss',
})
export class HeaderComponent implements OnInit, OnDestroy {
  isDropdownOpen = false;
  isNotificationsOpen = false;
  isAuthenticated = false;
  profile: { name?: string } | null = null;
  notifications: InAppNotification[] = [];
  unreadCount = 0;
  notificationError = '';
  private pollingSubscription: Subscription | null = null;

  constructor(
    private router: Router,
    private authService: AuthService,
    private notificationService: NotificationService,
    private readonly toastService: ToastService,
    private destroyRef: DestroyRef,
  ) {}

  ngOnInit(): void {
    this.authService.authenticationState$
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((isLoggedIn) => {
        this.isAuthenticated = isLoggedIn;
        if (isLoggedIn) {
          this.startPolling();
        } else {
          this.stopPolling();
        }
      });
    this.authService.checkAuth().subscribe();
  }

  ngOnDestroy(): void {
    this.stopPolling();
  }

  private startPolling(): void {
    if (this.pollingSubscription) {
      return;
    }
    this.pollingSubscription = interval(30_000)
      .pipe(
        startWith(0),
        switchMap(() =>
          this.notificationService.getInAppNotifications(5).pipe(
            catchError((error: unknown) => {
              this.notificationError = getAuthErrorMessage(
                error,
                'Could not load notifications.',
              );
              if (error instanceof HttpErrorResponse && error.status === 401) {
                this.authService.clearSession();
              }
              return EMPTY;
            }),
          ),
        ),
      )
      .subscribe((response) => {
        this.notifications = response.items;
        this.unreadCount = response.unreadCount;
        this.notificationError = '';
      });
  }

  private stopPolling(): void {
    this.pollingSubscription?.unsubscribe();
    this.pollingSubscription = null;
    this.notifications = [];
    this.unreadCount = 0;
    this.notificationError = '';
    this.isNotificationsOpen = false;
  }

  toggleNotifications(): void {
    this.isNotificationsOpen = !this.isNotificationsOpen;
    this.isDropdownOpen = false;
  }

  markAsRead(notification: InAppNotification): void {
    if (notification.isRead) {
      return;
    }
    this.notificationService.markInAppNotificationRead(notification.id).subscribe({
      next: () => {
        this.notifications = this.notifications.map((item) =>
          item.id === notification.id ? { ...item, isRead: true } : item,
        );
        this.unreadCount = Math.max(0, this.unreadCount - 1);
        this.notificationError = '';
      },
      error: (error: unknown) => {
        this.notificationError = getAuthErrorMessage(
          error,
          'Could not mark this notification as read.',
        );
      },
    });
  }

  markAllAsRead(): void {
    this.notificationService.markAllInAppNotificationsRead().subscribe({
      next: () => {
        this.notifications = this.notifications.map((item) => ({ ...item, isRead: true }));
        this.unreadCount = 0;
        this.notificationError = '';
      },
      error: (error: unknown) => {
        this.notificationError = getAuthErrorMessage(
          error,
          'Could not mark notifications as read.',
        );
      },
    });
  }

  @HostListener('document:click', ['$event'])
  onDocumentClick(event: Event) {
    const target = event.target as HTMLElement;
    if (!target.closest('.profile-dropdown')) {
      this.isDropdownOpen = false;
    }
    if (!target.closest('.notification-dropdown')) {
      this.isNotificationsOpen = false;
    }
  }

  toggleDropdown() {
    this.isDropdownOpen = !this.isDropdownOpen;

    if (this.isDropdownOpen && !this.profile && this.authService.isLoggedIn()) {
      this.authService.getProfile().subscribe({
        next: (profile) => {
          this.profile = profile;
        },
        error: (error: unknown) => {
          this.profile = null;
          this.toastService.error(
            getAuthErrorMessage(error, 'Could not load your profile.'),
          );
        },
      });
    }
  }

  getUserInitials(): string {
    if (this.profile?.name) {
      return this.profile.name
        .split(' ')
        .map((n: string) => n[0])
        .join('')
        .toUpperCase();
    }
    return 'U';
  }

  getUserName(): string {
    return this.profile?.name ?? 'User';
  }

  logout() {
    this.authService.logout().subscribe({
      next: () => {
        this.isDropdownOpen = false;
        this.isNotificationsOpen = false;
        this.router.navigate(['/login']);
      },
      error: (error: unknown) => {
        this.isDropdownOpen = false;
        this.isNotificationsOpen = false;
        this.toastService.error(
          getAuthErrorMessage(error, 'Could not sign out.'),
        );
        this.router.navigate(['/login']);
      },
    });
  }
}
