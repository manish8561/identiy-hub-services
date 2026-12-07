import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface UserProfile {
  id: string;
  name: string;
  email: string;
  role?: string;
  status?: string;
  emailVerified?: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface UserListResponse {
  users: UserProfile[] | null;
  total: number;
  totalCount?: number;
  page: number;
  size: number;
}

export interface UpdateUserRequest {
  name: string;
  email: string;
  role: string;
}

@Injectable({
  providedIn: 'root'
})
export class UserService {
  private apiUrl = environment.apiUrl;
  private readonly httpOptions = { withCredentials: true };

  constructor(private http: HttpClient) { }

  getProfile(userId: string): Observable<UserProfile> {
    return this.http.get<UserProfile>(
      `${this.apiUrl}/users/profile/${userId}`,
      this.httpOptions
    );
  }

  getCurrentUserProfile(): Observable<UserProfile> {
    return this.http.get<UserProfile>(
      `${this.apiUrl}/users/me`,
      this.httpOptions
    );
  }

  listUsers(page: number = 1, size: number = 10): Observable<UserListResponse> {
    return this.http.get<UserListResponse>(
      `${this.apiUrl}/users/list`,
      {
        ...this.httpOptions,
        params: { page: page.toString(), size: size.toString() }
      }
    );
  }

  updateProfile(userId: string, profileData: UpdateUserRequest): Observable<UserProfile> {
    return this.http.put<UserProfile>(
      `${this.apiUrl}/users/profile/${userId}`,
      profileData,
      this.httpOptions
    );
  }

  deleteProfile(userId: string): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(
      `${this.apiUrl}/users/profile/${userId}`,
      this.httpOptions
    );
  }
}
