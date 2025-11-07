import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { api } from '@/api/client'

export const useFavoritesStore = defineStore('favorites', () => {
  // State
  const favoriteCampaignIds = ref<Set<string>>(new Set())
  const isLoading = ref(false)

  // Getters
  const isFavorite = computed(() => (campaignId: string) => {
    return favoriteCampaignIds.value.has(campaignId)
  })

  const favoriteCount = computed(() => favoriteCampaignIds.value.size)

  // Actions
  async function loadFavorites() {
    try {
      isLoading.value = true
      
      // Try to load from API first
      try {
        const response = await api.get('/user/favorites')
        if (response.data.campaign_ids || response.data.campaignIds) {
          const ids = response.data.campaign_ids || response.data.campaignIds
          favoriteCampaignIds.value = new Set(ids.map((id: any) => String(id)))
          
          // Sync to localStorage for offline support
          localStorage.setItem('favoriteCampaigns', JSON.stringify(Array.from(favoriteCampaignIds.value)))
          return
        }
      } catch (apiError) {
        console.info('Favorites API not available, using localStorage')
      }
      
      // Fallback to localStorage
      const stored = localStorage.getItem('favoriteCampaigns')
      if (stored) {
        favoriteCampaignIds.value = new Set(JSON.parse(stored))
      }
    } catch (error) {
      console.error('Failed to load favorites:', error)
    } finally {
      isLoading.value = false
    }
  }

  async function toggleFavorite(campaignId: string) {
    try {
      const isFav = favoriteCampaignIds.value.has(campaignId)
      
      // Optimistically update UI
      if (isFav) {
        favoriteCampaignIds.value.delete(campaignId)
      } else {
        favoriteCampaignIds.value.add(campaignId)
      }
      
      // Persist to localStorage immediately
      localStorage.setItem(
        'favoriteCampaigns',
        JSON.stringify(Array.from(favoriteCampaignIds.value))
      )
      
      // Try to sync with API
      try {
        if (isFav) {
          // Remove from favorites
          await api.delete(`/user/favorites/${campaignId}`)
        } else {
          // Add to favorites
          await api.post('/user/favorites', { campaign_id: campaignId })
        }
      } catch (apiError) {
        console.warn('Failed to sync favorite with API, changes saved locally:', apiError)
        // Don't revert the change - localStorage is the source of truth
      }
      
      return !isFav // Return new favorite state
    } catch (error) {
      console.error('Failed to toggle favorite:', error)
      throw error
    }
  }

  async function addFavorite(campaignId: string) {
    if (!favoriteCampaignIds.value.has(campaignId)) {
      await toggleFavorite(campaignId)
    }
  }

  async function removeFavorite(campaignId: string) {
    if (favoriteCampaignIds.value.has(campaignId)) {
      await toggleFavorite(campaignId)
    }
  }

  function clearFavorites() {
    favoriteCampaignIds.value.clear()
    localStorage.removeItem('favoriteCampaigns')
  }

  return {
    // State
    favoriteCampaignIds,
    isLoading,
    
    // Getters
    isFavorite,
    favoriteCount,
    
    // Actions
    loadFavorites,
    toggleFavorite,
    addFavorite,
    removeFavorite,
    clearFavorites
  }
})

