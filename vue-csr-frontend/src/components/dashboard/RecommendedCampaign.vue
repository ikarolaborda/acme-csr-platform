<template>
  <div class="border border-surface-200 rounded-lg p-4 hover:border-surface-300 transition-colors">
    <!-- Header -->
    <div class="flex items-start justify-between mb-3">
      <div class="flex-1">
        <h4 class="text-sm font-medium text-surface-900 mb-1 line-clamp-1">
          {{ campaign.title }}
        </h4>
        <p class="text-xs text-surface-500 line-clamp-2">
          {{ campaign.description }}
        </p>
      </div>
      <span :class="categoryClasses" class="ml-2 px-2 py-1 rounded-full text-xs font-medium flex-shrink-0">
        {{ campaign.category }}
      </span>
    </div>
    
    <!-- Progress -->
    <div class="mb-3">
      <div class="flex items-center justify-between text-xs mb-1">
        <span class="font-medium">${{ campaign.raised.toLocaleString() }}</span>
        <span class="text-surface-500">{{ progressPercentage }}%</span>
      </div>
      
      <div class="w-full bg-surface-200 rounded-full h-1.5">
        <div
          class="bg-gradient-to-r from-brand-500 to-brand-400 h-1.5 rounded-full transition-all duration-500"
          :style="{ width: `${Math.min(progressPercentage, 100)}%` }"
        ></div>
      </div>
    </div>
    
    <!-- Action -->
    <UiButton
      variant="primary"
      size="sm"
      full-width
      @click="$emit('donate', campaign)"
    >
      Donate Now
    </UiButton>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiButton from '../ui/UiButton.vue'

export interface RecommendedCampaignData {
  id: number
  title: string
  description: string
  goal: number
  raised: number
  category: string
}

export interface RecommendedCampaignProps {
  campaign: RecommendedCampaignData
}

const props = defineProps<RecommendedCampaignProps>()

defineEmits<{
  donate: [campaign: RecommendedCampaignData]
}>()

const progressPercentage = computed(() => {
  return Math.round((props.campaign.raised / props.campaign.goal) * 100)
})

const categoryClasses = computed(() => {
  const categoryMap: Record<string, string> = {
    'Environment': 'bg-success-100 text-success-700',
    'Education': 'bg-brand-100 text-brand-700',
    'Community': 'bg-warning-100 text-warning-700',
    'Health': 'bg-error-100 text-error-700',
    'Emergency': 'bg-error-100 text-error-700'
  }
  return categoryMap[props.campaign.category] || 'bg-surface-100 text-surface-700'
})
</script>