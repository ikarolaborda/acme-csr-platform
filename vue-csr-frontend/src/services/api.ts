import axios from 'axios'

// API Configuration
const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

// Create axios instance
const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor to add auth token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Response interceptor for error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Clear token and redirect to login
      localStorage.removeItem('token')
      window.location.href = '/auth/login'
    }
    return Promise.reject(error)
  }
)

// API Functions

// Authentication
export const authAPI = {
  login: async (credentials: { email: string; password: string }) => {
    const response = await api.post('/auth/login', credentials)
    return response.data
  },

  register: async (userData: { name: string; email: string; password: string }) => {
    const response = await api.post('/auth/register', userData)
    return response.data
  },

  getProfile: async () => {
    const response = await api.get('/auth/profile')
    return response.data
  },

  updateProfile: async (userData: { name?: string; email?: string }) => {
    const response = await api.put('/auth/profile', userData)
    return response.data
  },

  changePassword: async (passwordData: { current_password: string; new_password: string }) => {
    const response = await api.post('/auth/change-password', passwordData)
    return response.data
  },

  logout: async () => {
    const response = await api.post('/auth/logout')
    localStorage.removeItem('token')
    return response.data
  },
}

// Campaigns
export const campaignAPI = {
  getAll: async (params?: {
    limit?: number
    offset?: number
    status?: string
    category?: string
    search?: string
  }) => {
    const response = await api.get('/campaigns', { params })
    return response.data
  },

  getById: async (id: string) => {
    const response = await api.get(`/campaigns/${id}`)
    return response.data
  },

  create: async (campaignData: {
    title: string
    description: string
    category: string
    goal_amount: number
    currency?: string
    end_date: string
    images?: string[]
    tags?: string[]
  }) => {
    const response = await api.post('/campaigns', campaignData)
    return response.data
  },

  update: async (id: string, campaignData: Partial<{
    title: string
    description: string
    category: string
    goal_amount: number
    end_date: string
    images: string[]
    tags: string[]
  }>) => {
    const response = await api.put(`/campaigns/${id}`, campaignData)
    return response.data
  },

  delete: async (id: string) => {
    const response = await api.delete(`/campaigns/${id}`)
    return response.data
  },
}

// Donations
export const donationAPI = {
  create: async (donationData: {
    campaign_id: string
    amount: number
    currency: string
    payment_method: string
    message?: string
    is_anonymous?: boolean
  }) => {
    const response = await api.post('/donations', donationData)
    return response.data
  },

  getById: async (id: string) => {
    const response = await api.get(`/donations/${id}`)
    return response.data
  },

  getUserDonations: async (params?: { limit?: number; offset?: number }) => {
    const response = await api.get('/donations/user/me', { params })
    return response.data
  },

  getCampaignDonations: async (campaignId: string, params?: { limit?: number; offset?: number }) => {
    const response = await api.get(`/donations/campaigns/${campaignId}`, { params })
    return response.data
  },

  getUserStats: async () => {
    const response = await api.get('/donations/user/me/stats')
    return response.data
  },

  getCampaignStats: async (campaignId: string) => {
    const response = await api.get(`/donations/campaigns/${campaignId}/stats`)
    return response.data
  },
}

// Health check
export const healthAPI = {
  check: async () => {
    const response = await api.get('/health')
    return response.data
  },
}

export default api

// Also export as apiClient for backward compatibility
export const apiClient = api