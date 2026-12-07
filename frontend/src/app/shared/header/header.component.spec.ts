import { ComponentFixture, discardPeriodicTasks, fakeAsync, TestBed, tick } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { BehaviorSubject, of } from 'rxjs';

import { HeaderComponent } from './header.component';
import { AuthService } from '../../services/auth.service';
import { NotificationService } from '../../services/notification.service';
import { ToastService } from '../../services/toast.service';

describe('HeaderComponent', () => {
  let component: HeaderComponent;
  let fixture: ComponentFixture<HeaderComponent>;
  let authenticationState: BehaviorSubject<boolean>;
  let notificationService: jasmine.SpyObj<NotificationService>;

  beforeEach(async () => {
    authenticationState = new BehaviorSubject(false);
    notificationService = jasmine.createSpyObj<NotificationService>('NotificationService', [
      'getInAppNotifications',
      'markInAppNotificationRead',
      'markAllInAppNotificationsRead',
    ]);
    notificationService.getInAppNotifications.and.returnValue(of({ items: [], unreadCount: 0 }));
    notificationService.markInAppNotificationRead.and.returnValue(of({ status: 'success' }));
    notificationService.markAllInAppNotificationsRead.and.returnValue(of({ updated: 0 }));

    await TestBed.configureTestingModule({
      imports: [HeaderComponent],
      providers: [
        {
          provide: AuthService,
          useValue: {
            authenticationState$: authenticationState.asObservable(),
            checkAuth: () => of(false),
            isLoggedIn: () => false,
            clearSession: jasmine.createSpy('clearSession'),
            logout: () => of({ status: 'success' }),
          },
        },
        { provide: NotificationService, useValue: notificationService },
        {
          provide: ToastService,
          useValue: jasmine.createSpyObj<ToastService>('ToastService', [
            'error',
          ]),
        },
        provideRouter([]),
      ],
    })
    .compileComponents();

    fixture = TestBed.createComponent(HeaderComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('polls notifications while authenticated and stops after sign-out', fakeAsync(() => {
    authenticationState.next(true);
    expect(notificationService.getInAppNotifications).toHaveBeenCalledTimes(1);

    tick(30_000);
    expect(notificationService.getInAppNotifications).toHaveBeenCalledTimes(2);

    authenticationState.next(false);
    tick(60_000);
    expect(notificationService.getInAppNotifications).toHaveBeenCalledTimes(2);
    discardPeriodicTasks();
  }));
});
