export interface User {
  id: string
  name: string
  email: string
  employee_id?: string
  department?: string
  position?: string
  role: 'user' | 'admin' | 'super_admin'
  is_active: boolean
  phone?: string
  bio?: string
  avatar?: string
  avatar_url: string
  total_donated: number
  campaigns_count: number
  last_login_at?: string
  created_at: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  name: string
  email: string
  password: string
  employee_id?: string
  department?: string
  position?: string
  phone?: string
  bio?: string
}

export interface LoginResponse {
  user: User
  token: string
  refresh_token: string
  expires_at: string
}

export interface UpdateProfileRequest {
  name?: string
  email?: string
  employee_id?: string
  department?: string
  position?: string
  phone?: string
  bio?: string
  avatar?: string
}