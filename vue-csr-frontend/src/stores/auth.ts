import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authService } from '@/services/auth'
import type { User, LoginRequest, RegisterRequest } from '@/types/auth'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin' || user.value?.role === 'super_admin')
  const isSuperAdmin = computed(() => user.value?.role === 'super_admin')

  const initializeAuth = () => {
    const storedToken = localStorage.getItem('auth_token')
    const storedUser = localStorage.getItem('user_data')
    
    if (storedToken && storedUser) {
      try {
        token.value = storedToken
        user.value = JSON.parse(storedUser)
        authService.setAuthToken(storedToken)
      } catch (err) {
        // Clear invalid stored data
        logout()
      }
    }
  }

  const login = async (credentials: LoginRequest) => {
    try {
      isLoading.value = true
      error.value = null

      const response = await authService.login(credentials)
      
      token.value = response.token
      user.value = response.user
      
      // Store in localStorage
      localStorage.setItem('auth_token', response.token)
      localStorage.setItem('user_data', JSON.stringify(response.user))
      
      // Set token for future requests
      authService.setAuthToken(response.token)
      
      return response
    } catch (err: any) {
      error.value = err.response?.data?.message || 'Login failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  const register = async (userData: RegisterRequest) => {
    try {
      isLoading.value = true
      error.value = null

      const response = await authService.register(userData)
      
      token.value = response.token
      user.value = response.user
      
      // Store in localStorage
      localStorage.setItem('auth_token', response.token)
      localStorage.setItem('user_data', JSON.stringify(response.user))
      
      // Set token for future requests
      authService.setAuthToken(response.token)
      
      return response
    } catch (err: any) {
      error.value = err.response?.data?.message || 'Registration failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  const logout = () => {
    user.value = null
    token.value = null
    error.value = null
    
    // Clear localStorage
    localStorage.removeItem('auth_token')
    localStorage.removeItem('user_data')
    
    // Clear auth token from service
    authService.setAuthToken(null)
  }

  const updateProfile = async (userData: Partial<User>) => {
    try {
      isLoading.value = true
      error.value = null

      const updatedUser = await authService.updateProfile(userData)
      user.value = updatedUser
      
      // Update stored user data
      localStorage.setItem('user_data', JSON.stringify(updatedUser))
      
      return updatedUser
    } catch (err: any) {
      error.value = err.response?.data?.message || 'Profile update failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  const refreshProfile = async () => {
    try {
      const profile = await authService.getProfile()
      user.value = profile
      localStorage.setItem('user_data', JSON.stringify(profile))
      return profile
    } catch (err) {
      // If profile fetch fails, likely token is invalid
      logout()
      throw err
    }
  }

  const clearError = () => {
    error.value = null
  }

  return {
    // State
    user,
    token,
    isLoading,
    error,
    
    // Getters
    isAuthenticated,
    isAdmin,
    isSuperAdmin,
    
    // Actions
    initializeAuth,
    login,
    register,
    logout,
    updateProfile,
    refreshProfile,
    clearError
  }
})