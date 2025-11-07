import { ref } from 'vue'
import { api } from '@/api/client'

export interface PlatformStats {
  totalCampaigns: number
  activeCampaigns: number
  completedCampaigns: number
  totalRaised: number
  totalDonors: number
  averageGoal: number
  averageRaised: number
  topCategory: string
}

export function useStats() {
  const stats = ref<PlatformStats>({
    totalCampaigns: 0,
    activeCampaigns: 0,
    completedCampaigns: 0,
    totalRaised: 0,
    totalDonors: 0,
    averageGoal: 0,
    averageRaised: 0,
    topCategory: ''
  })
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const loadStats = async () => {
    try {
      isLoading.value = true
      error.value = null
      
      // Try to get stats from dedicated statistics endpoint first
      try {
        const response = await api.get('/admin/dashboard?period=30d')
        if (response.data.statistics) {
          const apiStats = response.data.statistics
          stats.value = {
            totalCampaigns: apiStats.total_campaigns || 0,
            activeCampaigns: apiStats.active_campaigns || 0,
            completedCampaigns: apiStats.completed_campaigns || 0,
            totalRaised: apiStats.total_raised || 0,
            totalDonors: apiStats.total_donations || 0,
            averageGoal: apiStats.average_goal || 0,
            averageRaised: apiStats.average_raised || 0,
            topCategory: apiStats.top_category || 'Other'
          }
          return
        }
      } catch (adminError) {
        // Admin endpoint not available or user doesn't have access, fallback to calculating from campaigns
        console.info('Admin stats not available, calculating from campaigns data')
      }
      
      // Fallback: Calculate from campaigns data
      const response = await api.get('/campaigns')
      const campaigns = response.data.campaigns || []
      
      stats.value = {
        totalCampaigns: campaigns.length,
        activeCampaigns: campaigns.filter((c: any) => c.status === 'active').length,
        completedCampaigns: campaigns.filter((c: any) => c.status === 'completed').length,
        totalRaised: campaigns.reduce((sum: number, c: any) => sum + (c.raised || c.current_amount || 0), 0),
        totalDonors: campaigns.reduce((sum: number, c: any) => sum + (c.supporters || c.donors_count || 0), 0),
        averageGoal: campaigns.length > 0 
          ? campaigns.reduce((sum: number, c: any) => sum + (c.goal || c.goal_amount || 0), 0) / campaigns.length 
          : 0,
        averageRaised: campaigns.length > 0 
          ? campaigns.reduce((sum: number, c: any) => sum + (c.raised || c.current_amount || 0), 0) / campaigns.length 
          : 0,
        topCategory: getTopCategory(campaigns)
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to load statistics'
      console.error('Failed to load stats:', err)
      
      // Use mock data as final fallback
      stats.value = {
        totalCampaigns: 42,
        activeCampaigns: 28,
        completedCampaigns: 14,
        totalRaised: 125750,
        totalDonors: 328,
        averageGoal: 50000,
        averageRaised: 35000,
        topCategory: 'Environment'
      }
    } finally {
      isLoading.value = false
    }
  }

  const getTopCategory = (campaigns: any[]): string => {
    const categoryCounts: Record<string, number> = {}
    
    campaigns.forEach(campaign => {
      const category = campaign.category || 'Other'
      categoryCounts[category] = (categoryCounts[category] || 0) + 1
    })
    
    let topCategory = 'Other'
    let maxCount = 0
    
    Object.entries(categoryCounts).forEach(([category, count]) => {
      if (count > maxCount) {
        maxCount = count
        topCategory = category
      }
    })
    
    return topCategory
  }

  return {
    stats,
    isLoading,
    error,
    loadStats
  }
}

