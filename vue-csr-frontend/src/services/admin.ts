import { apiClient } from './api'

export interface DashboardData {
  statistics: DashboardStatistics
  recent_activity: ActivityItem[]
  top_campaigns: CampaignSummary[]
  top_donors: DonorSummary[]
  chart_data: ChartData
}

export interface DashboardStatistics {
  total_users: number
  active_users: number
  total_campaigns: number
  active_campaigns: number
  pending_campaigns: number
  total_donations: number
  total_raised: number
  average_donation: number
  growth_rate: number
}

export interface ActivityItem {
  id: string
  type: string
  description: string
  user_name: string
  amount?: number
  created_at: string
}

export interface CampaignSummary {
  id: string
  title: string
  current_amount: number
  goal_amount: number
  donors_count: number
  progress: number
  days_left: number
}

export interface DonorSummary {
  id: string
  name: string
  total_donated: number
  donation_count: number
  department?: string
}

export interface ChartData {
  donations_over_time: TimeSeriesPoint[]
  campaigns_by_category: CategoryData[]
  user_growth_data: TimeSeriesPoint[]
  monthly_revenue: RevenueData[]
}

export interface TimeSeriesPoint {
  date: string
  value: number
  count: number
}

export interface CategoryData {
  category: string
  count: number
  amount: number
}

export interface RevenueData {
  month: string
  revenue: number
  goal: number
}

class AdminService {
  async getDashboardData(period = '30d'): Promise<DashboardData> {
    const response = await apiClient.get<DashboardData>(`/admin/dashboard?period=${period}`)
    return response.data
  }

  async getCampaignAnalytics(campaignId: string): Promise<any> {
    const response = await apiClient.get(`/admin/campaigns/${campaignId}/analytics`)
    return response.data
  }

  async getUserAnalytics(params: {
    page?: number
    per_page?: number
    search?: string
    role?: string
  } = {}): Promise<any> {
    const response = await apiClient.get('/admin/users', { params })
    return response.data
  }

  async approveCampaign(campaignId: string): Promise<void> {
    await apiClient.post(`/admin/campaigns/${campaignId}/approve`)
  }

  async rejectCampaign(campaignId: string, reason: string): Promise<void> {
    await apiClient.post(`/admin/campaigns/${campaignId}/reject`, { reason })
  }

  async getUserDetails(userId: string): Promise<any> {
    const response = await apiClient.get(`/admin/users/${userId}`)
    return response.data
  }

  async updateUserRole(userId: string, role: string): Promise<void> {
    await apiClient.patch(`/admin/users/${userId}/role`, { role })
  }

  async deactivateUser(userId: string): Promise<void> {
    await apiClient.patch(`/admin/users/${userId}/deactivate`)
  }

  async activateUser(userId: string): Promise<void> {
    await apiClient.patch(`/admin/users/${userId}/activate`)
  }

  async getSystemSettings(): Promise<any> {
    const response = await apiClient.get('/admin/settings')
    return response.data
  }

  async updateSystemSettings(settings: any): Promise<void> {
    await apiClient.put('/admin/settings', settings)
  }

  async exportData(type: 'users' | 'campaigns' | 'donations', format: 'csv' | 'pdf'): Promise<Blob> {
    const response = await apiClient.get(`/admin/export/${type}?format=${format}`, {
      responseType: 'blob'
    })
    return response.data
  }

  async generateReport(reportType: string, params: any): Promise<any> {
    const response = await apiClient.post(`/admin/reports/${reportType}`, params)
    return response.data
  }

  async getAuditLog(params: {
    page?: number
    per_page?: number
    user_id?: string
    action?: string
    date_from?: string
    date_to?: string
  } = {}): Promise<any> {
    const response = await apiClient.get('/admin/audit-log', { params })
    return response.data
  }
}

export const adminService = new AdminService()