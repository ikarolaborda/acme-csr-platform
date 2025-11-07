import { ref, computed } from 'vue'
import { campaignAPI } from '@/services/api'
import { useNotificationStore } from '@/stores/notification'

export function useCampaigns() {
  const campaigns = ref([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const notificationStore = useNotificationStore()

  const loadCampaigns = async (params?: {
    limit?: number
    offset?: number
    status?: string
    category?: string
    search?: string
  }) => {
    loading.value = true
    error.value = null
    
    try {
      const data = await campaignAPI.getAll(params)
      campaigns.value = data.campaigns || []
      return data
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to load campaigns'
      notificationStore.error('Error', error.value)
      throw err
    } finally {
      loading.value = false
    }
  }

  const createCampaign = async (campaignData: {
    title: string
    description: string
    category: string
    goal_amount: number
    end_date: string
    images?: string[]
    tags?: string[]
  }) => {
    loading.value = true
    
    try {
      const campaign = await campaignAPI.create(campaignData)
      notificationStore.success('Campaign Created', 'Your campaign has been submitted for review')
      return campaign
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to create campaign'
      notificationStore.error('Creation Failed', error.value)
      throw err
    } finally {
      loading.value = false
    }
  }

  const activeCampaigns = computed(() => 
    campaigns.value.filter((c: any) => c.status === 'active')
  )

  const featuredCampaigns = computed(() => 
    campaigns.value.filter((c: any) => c.is_featured)
  )

  return {
    campaigns,
    loading,
    error,
    activeCampaigns,
    featuredCampaigns,
    loadCampaigns,
    createCampaign
  }
}