<template>
  <UiCard
    :class="cardClasses"
    hoverable
    padding="lg"
  >
    <div class="flex items-center justify-between">
      <div>
        <div :class="valueClasses" class="text-2xl lg:text-3xl font-bold mb-1">
          {{ value }}
        </div>
        <div class="text-sm text-surface-600">
          {{ label }}
        </div>
      </div>
      <div :class="iconWrapperClasses" class="w-12 h-12 rounded-xl flex items-center justify-center">
        <UiIcon :name="icon" :size="24" :class="iconClasses" />
      </div>
    </div>
    
    <div v-if="trend" class="mt-4 flex items-center text-sm">
      <UiIcon 
        :name="trend.direction === 'up' ? 'trending_up' : 'trending_down'" 
        :size="16" 
        :class="trend.direction === 'up' ? 'text-success-600' : 'text-error-600'"
      />
      <span :class="trend.direction === 'up' ? 'text-success-600' : 'text-error-600'" class="ml-1 font-medium">
        {{ trend.value }}%
      </span>
      <span class="text-surface-500 ml-1">vs last month</span>
    </div>
  </UiCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiCard from '../ui/UiCard.vue'
import UiIcon from '../ui/UiIcon.vue'

export interface StatsCardProps {
  value: string | number
  label: string
  icon: string
  color?: 'brand' | 'success' | 'warning' | 'error'
  trend?: {
    direction: 'up' | 'down'
    value: number
  }
}

const props = withDefaults(defineProps<StatsCardProps>(), {
  color: 'brand'
})

const cardClasses = computed(() => {
  const colorMap = {
    brand: 'border-l-4 border-brand-500',
    success: 'border-l-4 border-success-500',
    warning: 'border-l-4 border-warning-500',
    error: 'border-l-4 border-error-500'
  }
  return colorMap[props.color]
})

const valueClasses = computed(() => {
  const colorMap = {
    brand: 'text-brand-600',
    success: 'text-success-600',
    warning: 'text-warning-600',
    error: 'text-error-600'
  }
  return colorMap[props.color]
})

const iconWrapperClasses = computed(() => {
  const colorMap = {
    brand: 'bg-brand-100',
    success: 'bg-success-100',
    warning: 'bg-warning-100',
    error: 'bg-error-100'
  }
  return colorMap[props.color]
})

const iconClasses = computed(() => {
  const colorMap = {
    brand: 'text-brand-600',
    success: 'text-success-600',
    warning: 'text-warning-600',
    error: 'text-error-600'
  }
  return colorMap[props.color]
})
</script>