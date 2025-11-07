<template>
  <UiCard
    hoverable
    clickable
    padding="none"
    class="overflow-hidden group transition-all duration-300 hover:-translate-y-1 hover:shadow-large"
    @click="$emit('click', campaign)"
  >
    <!-- Campaign Image -->
    <div class="relative h-48 bg-gradient-to-br from-surface-100 to-surface-200 overflow-hidden">
      <img
        v-if="campaign.image"
        :src="campaign.image"
        :alt="campaign.title"
        class="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
      />
      <div v-else class="w-full h-full flex items-center justify-center">
        <UiIcon name="heart" :size="48" class="text-surface-400" />
      </div>
      
      <!-- Category Badge -->
      <div class="absolute top-3 left-3">
        <UiBadge
          :variant="getCategoryVariant(campaign.category)"
          size="sm"
          rounded
          class="backdrop-blur-sm bg-white/90"
        >
          {{ campaign.category }}
        </UiBadge>
      </div>
      
      <!-- Days Remaining -->
      <div class="absolute top-3 right-3">
        <span class="bg-white/90 backdrop-blur-sm text-surface-700 px-3 py-1 rounded-full text-xs font-medium">
          {{ daysRemaining }} days left
        </span>
      </div>
    </div>
    
    <!-- Campaign Content -->
    <div class="p-6">
      <!-- Title & Description -->
      <div class="mb-4">
        <h3 class="text-lg font-semibold text-surface-900 mb-2 line-clamp-2 group-hover:text-brand-600 transition-colors">
          {{ campaign.title }}
        </h3>
        <p class="text-surface-600 text-sm line-clamp-2">
          {{ campaign.description }}
        </p>
      </div>
      
      <!-- Progress -->
      <div class="mb-4">
        <div class="flex items-center justify-between text-sm mb-2">
          <span class="font-medium text-surface-900">
            ${{ campaign.raised.toLocaleString() }} raised
          </span>
          <span class="text-surface-500">
            {{ progressPercentage }}% of ${{ campaign.goal.toLocaleString() }}
          </span>
        </div>
        <UiProgress
          :value="campaign.raised"
          :max="campaign.goal"
          :variant="getProgressVariant(progressPercentage)"
          :height="8"
        />
      </div>
      
      <!-- Supporters & Actions -->
      <div class="flex items-center justify-between">
        <div class="flex items-center text-sm text-surface-600">
          <UiIcon name="users" :size="16" class="mr-1" />
          <span>{{ campaign.supporters }} supporters</span>
        </div>
        
        <div class="flex items-center space-x-2">
          <UiButton
            variant="ghost"
            size="sm"
            icon="heart"
            @click.stop="toggleFavorite"
            :class="isFavorited ? 'text-error-600 hover:text-error-700' : 'text-surface-500'"
          />
          
          <UiButton
            variant="primary"
            size="sm"
            @click.stop="$emit('donate', campaign)"
          >
            Donate
          </UiButton>
        </div>
      </div>
    </div>
  </UiCard>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useFavoritesStore } from '@/stores/favorites'
import UiCard from '../ui/UiCard.vue'
import UiIcon from '../ui/UiIcon.vue'
import UiButton from '../ui/UiButton.vue'
import UiBadge from '../ui/UiBadge.vue'
import UiProgress from '../ui/UiProgress.vue'

export interface Campaign {
  id: number
  title: string
  description: string
  goal: number
  raised: number
  supporters: number
  category: string
  endDate: string
  image?: string
}

export interface CampaignCardProps {
  campaign: Campaign
}

const props = defineProps<CampaignCardProps>()

const emit = defineEmits<{
  click: [campaign: Campaign]
  donate: [campaign: Campaign]
  favorite: [campaign: Campaign, favorited: boolean]
}>()

const favoritesStore = useFavoritesStore()

// Get favorite status from store
const isFavorited = computed(() => favoritesStore.isFavorite(String(props.campaign.id)))

const progressPercentage = computed(() => {
  return Math.round((props.campaign.raised / props.campaign.goal) * 100)
})

const daysRemaining = computed(() => {
  const endDate = new Date(props.campaign.endDate)
  const today = new Date()
  const diffTime = endDate.getTime() - today.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  return Math.max(0, diffDays)
})

const getCategoryVariant = (category: string): 'default' | 'primary' | 'success' | 'warning' | 'error' => {
  const categoryMap: Record<string, 'default' | 'primary' | 'success' | 'warning' | 'error'> = {
    'Environment': 'success',
    'Education': 'primary',
    'Community': 'warning',
    'Health': 'error'
  }
  return categoryMap[category] || 'default'
}

const getProgressVariant = (percentage: number): 'default' | 'success' | 'warning' | 'error' | 'brand' => {
  if (percentage >= 100) {
    return 'success'
  } else if (percentage >= 75) {
    return 'brand'
  } else if (percentage >= 50) {
    return 'warning'
  } else {
    return 'default'
  }
}

const toggleFavorite = async () => {
  try {
    const newFavoriteState = await favoritesStore.toggleFavorite(String(props.campaign.id))
    emit('favorite', props.campaign, newFavoriteState)
  } catch (error) {
    console.error('Failed to toggle favorite:', error)
  }
}

// Load favorites on mount
onMounted(() => {
  favoritesStore.loadFavorites()
})
</script>