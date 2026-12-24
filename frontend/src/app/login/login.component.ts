import { ChangeDetectorRef, Component, OnInit } from '@angular/core';
import { Router, RouterModule } from '@angular/router';
import {
  FormBuilder,
  FormGroup,
  Validators,
  ReactiveFormsModule,
} from '@angular/forms';
import { CommonModule } from '@angular/common';
import {
  AuthService,
  getAuthErrorMessage,
  LoginRequest,
} from '../services/auth.service';
import { ToastService } from '../services/toast.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule, CommonModule, RouterModule],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent implements OnInit {
  loginForm: FormGroup;
  errorMessage: string = '';
  actionMessage = '';
  resetRequested = false;
  verificationResent = false;

  constructor(
    private fb: FormBuilder,
    private authService: AuthService,
    private router: Router,
    private changeDetector: ChangeDetectorRef,
    private toastService: ToastService,
  ) {
    this.loginForm = this.fb.group({
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(6)]],
    });
  }

  ngOnInit(): void {
    this.authService.checkAuth().subscribe((isLoggedIn) => {
      if (isLoggedIn) {
        this.router.navigate(['/dashboard']);
      }
    });
  }

  onSubmit() {
    if (this.loginForm.valid) {
      this.errorMessage = '';
      this.actionMessage = '';
      this.changeDetector.markForCheck();
      const credentials: LoginRequest = this.loginForm.value;
      this.authService.login(credentials).subscribe({
        next: (response) => {
          if (response.status === 'success') {
            this.toastService.success('Login successful!');
            this.router.navigate(['/dashboard']);
          } else {
            const message = getAuthErrorMessage(
              response,
              'Login failed. Please try again.',
            );
            this.showError(message);
            this.toastService.error(message);
          }
        },
        error: (error: unknown) => {
          const message = getAuthErrorMessage(
            error,
            'Login failed. Please try again.',
          );
          this.showError(message);
          this.toastService.error(message);
        },
      });
    }
  }

  requestPasswordReset(): void {
    const email = this.loginForm.controls['email'].value as string;
    if (this.loginForm.controls['email'].invalid) {
      this.loginForm.controls['email'].markAsTouched();
      return;
    }
    this.authService.requestPasswordReset(email).subscribe({
      next: () => {
        this.actionMessage =
          'If an account exists for that email, password reset instructions have been sent.';
        this.resetRequested = true;
      },
      error: (error: unknown) => {
        this.toastService.error(
          getAuthErrorMessage(error, 'Could not request a password reset.'),
        );
      },
    });
  }

  resendVerification(): void {
    const email = this.loginForm.controls['email'].value as string;
    if (this.loginForm.controls['email'].invalid) {
      this.loginForm.controls['email'].markAsTouched();
      return;
    }
    this.authService.resendVerification(email).subscribe({
      next: () => {
        this.actionMessage =
          'If the account needs verification, a verification email has been sent.';
        this.verificationResent = true;
      },
      error: (error: unknown) => {
        this.toastService.error(
          getAuthErrorMessage(error, 'Could not resend the verification email.'),
        );
      },
    });
  }

  private showError(message: string): void {
    this.errorMessage = message;
    this.changeDetector.markForCheck();
  }
}
