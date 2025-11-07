import { apiClient } from './api'
import type { LoginRequest, RegisterRequest, LoginResponse, User, UpdateProfileRequest } from '@/types/auth'

class AuthService {
  private authToken: string | null = null

  setAuthToken(token: string | null) {
    this.authToken = token
    if (token) {
      apiClient.defaults.headers.common['Authorization'] = `Bearer ${token}`
    } else {
      delete apiClient.defaults.headers.common['Authorization']
    }
  }

  async login(credentials: LoginRequest): Promise<LoginResponse> {
    const response = await apiClient.post<LoginResponse>('/auth/login', credentials)
    return response.data
  }

  async register(userData: RegisterRequest): Promise<LoginResponse> {
    const response = await apiClient.post<LoginResponse>('/auth/register', userData)
    return response.data
  }

  async getProfile(): Promise<User> {
    const response = await apiClient.get<User>('/auth/profile')
    return response.data
  }

  async updateProfile(userData: UpdateProfileRequest): Promise<User> {
    const response = await apiClient.put<User>('/auth/profile', userData)
    return response.data
  }

  async logout(): Promise<void> {
    try {
      await apiClient.post('/auth/logout')
    } catch (error) {
      // Even if logout fails on server, we still clear local data
      console.warn('Logout request failed:', error)
    }
  }

  isTokenExpired(token: string): boolean {
    try {
      const payload = JSON.parse(atob(token.split('.')[1]))
      const currentTime = Date.now() / 1000
      return payload.exp < currentTime
    } catch (error) {
      return true
    }
  }
}

export const authService = new AuthService()