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
  RegisterRequest,
} from '../services/auth.service';
import { ToastService } from '../services/toast.service';

@Component({
  selector: 'app-register',
  standalone: true,
  imports: [ReactiveFormsModule, CommonModule, RouterModule],
  templateUrl: './register.component.html',
  styleUrl: './register.component.scss',
})
export class RegisterComponent implements OnInit {
  registerForm: FormGroup;
  errorMessage: string = '';
  registrationMessage = '';

  constructor(
    private fb: FormBuilder,
    private authService: AuthService,
    private router: Router,
    private changeDetector: ChangeDetectorRef,
    private toastService: ToastService,
  ) {
    this.registerForm = this.fb.group(
      {
        name: ['', Validators.required],
        email: ['', [Validators.required, Validators.email]],
        password: ['', [Validators.required, Validators.minLength(6)]],
        confirmPassword: ['', Validators.required],
      },
      {
        validator: this.passwordMatchValidator,
      },
    );
  }

  ngOnInit(): void {
    this.authService.checkAuth().subscribe((isLoggedIn) => {
      if (isLoggedIn) {
        this.router.navigate(['/dashboard']);
      }
    });
  }

  passwordMatchValidator(form: FormGroup) {
    const password = form.get('password');
    const confirmPassword = form.get('confirmPassword');
    if (
      password &&
      confirmPassword &&
      password.value !== confirmPassword.value
    ) {
      return { mismatch: true };
    }
    return null;
  }

  onSubmit() {
    if (this.registerForm.valid) {
      this.errorMessage = '';
      this.registrationMessage = '';
      this.changeDetector.markForCheck();
      const userData: RegisterRequest = this.registerForm.value;
      this.authService.register(userData).subscribe({
        next: (response) => {
          if (response.status === 'success') {
            this.registrationMessage =
              response.message ??
              'Registration successful. Check your email to verify your account.';
            this.registerForm.reset();
          } else {
            const message = getAuthErrorMessage(
              response,
              'Registration failed. Please try again.',
            );
            this.showError(message);
            this.toastService.error(message);
          }
        },
        error: (error: unknown) => {
          const message = getAuthErrorMessage(
            error,
            'Registration failed. Please try again.',
          );
          this.showError(message);
          this.toastService.error(message);
        },
      });
    }
  }

  private showError(message: string): void {
    this.errorMessage = message;
    this.changeDetector.markForCheck();
  }
}
