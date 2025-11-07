<template>
  <div class="flex items-start space-x-4 p-3 rounded-lg hover:bg-surface-50 transition-colors">
    <!-- Icon -->
    <div :class="iconWrapperClasses" class="flex-shrink-0 w-10 h-10 rounded-lg flex items-center justify-center">
      <UiIcon :name="activity.icon" :size="20" :class="iconClasses" />
    </div>
    
    <!-- Content -->
    <div class="flex-1 min-w-0">
      <div class="flex items-start justify-between">
        <div class="flex-1">
          <p class="text-sm font-medium text-surface-900 mb-1">
            {{ activity.title }}
          </p>
          <p class="text-xs text-surface-500">
            {{ activity.date }}
          </p>
        </div>
        
        <!-- Amount (if applicable) -->
        <div v-if="activity.amount" class="text-right ml-4">
          <span class="text-sm font-semibold text-success-600">
            +${{ activity.amount.toLocaleString() }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from '../ui/UiIcon.vue'

export interface Activity {
  id: number
  type: string
  title: string
  date: string
  icon: string
  amount?: number
}

export interface ActivityItemProps {
  activity: Activity
}

const props = defineProps<ActivityItemProps>()

const iconWrapperClasses = computed(() => {
  const typeMap: Record<string, string> = {
    donation: 'bg-success-100',
    campaign_created: 'bg-brand-100',
    milestone: 'bg-warning-100',
    achievement: 'bg-error-100'
  }
  return typeMap[props.activity.type] || 'bg-surface-100'
})

const iconClasses = computed(() => {
  const typeMap: Record<string, string> = {
    donation: 'text-success-600',
    campaign_created: 'text-brand-600',
    milestone: 'text-warning-600',
    achievement: 'text-error-600'
  }
  return typeMap[props.activity.type] || 'text-surface-600'
})
</script>