<template>
  <div :class="containerClasses">
    <div v-if="label || showPercentage" class="flex justify-between items-center mb-2">
      <span v-if="label" class="text-sm font-medium text-surface-700">
        {{ label }}
      </span>
      <span v-if="showPercentage" class="text-sm font-semibold" :class="percentageColorClass">
        {{ computedPercentage }}%
      </span>
    </div>
    
    <div :class="progressBarClasses" :aria-valuenow="value" :aria-valuemin="min" :aria-valuemax="max" role="progressbar">
      <div 
        :class="progressFillClasses"
        :style="{ width: `${computedPercentage}%` }"
      >
        <span v-if="animated" :class="shimmerClasses" />
      </div>
    </div>
    
    <div v-if="helper" class="mt-1 text-xs text-surface-600">
      {{ helper }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface ProgressProps {
  value: number
  max?: number
  min?: number
  variant?: 'default' | 'primary' | 'accent' | 'success' | 'warning' | 'error'
  size?: 'sm' | 'md' | 'lg' | 'xl'
  label?: string
  helper?: string
  showPercentage?: boolean
  animated?: boolean
  striped?: boolean
  rounded?: boolean
}

const props = withDefaults(defineProps<ProgressProps>(), {
  max: 100,
  min: 0,
  variant: 'primary',
  size: 'md',
  showPercentage: false,
  animated: false,
  striped: false,
  rounded: true
})

const computedPercentage = computed(() => {
  const range = props.max - props.min
  const adjustedValue = Math.min(Math.max(props.value, props.min), props.max) - props.min
  return Math.round((adjustedValue / range) * 100)
})

const containerClasses = computed(() => {
  return 'w-full'
})

const progressBarClasses = computed(() => {
  const classes = ['relative overflow-hidden bg-surface-200']
  
  // Size
  switch (props.size) {
    case 'sm':
      classes.push('h-1')
      break
    case 'md':
      classes.push('h-2')
      break
    case 'lg':
      classes.push('h-3')
      break
    case 'xl':
      classes.push('h-4')
      break
  }
  
  // Rounded
  classes.push(props.rounded ? 'rounded-full' : 'rounded-sm')
  
  return classes.join(' ')
})

const progressFillClasses = computed(() => {
  const classes = ['h-full', 'transition-all', 'duration-500', 'ease-out', 'relative']
  
  // Variant colors
  switch (props.variant) {
    case 'primary':
      classes.push('bg-gradient-to-r from-brand-500 to-brand-600')
      break
    case 'accent':
      classes.push('bg-gradient-to-r from-accent-500 to-accent-600')
      break
    case 'success':
      classes.push('bg-gradient-to-r from-success-500 to-success-600')
      break
    case 'warning':
      classes.push('bg-gradient-to-r from-warning-500 to-warning-600')
      break
    case 'error':
      classes.push('bg-gradient-to-r from-error-500 to-error-600')
      break
    default:
      classes.push('bg-surface-600')
  }
  
  // Striped
  if (props.striped) {
    classes.push('bg-stripes')
  }
  
  // Rounded
  classes.push(props.rounded ? 'rounded-full' : 'rounded-sm')
  
  return classes.join(' ')
})

const shimmerClasses = computed(() => {
  return 'absolute inset-0 animate-shimmer'
})

const percentageColorClass = computed(() => {
  if (computedPercentage.value >= 100) return 'text-success-700'
  if (computedPercentage.value >= 75) return 'text-brand-700'
  if (computedPercentage.value >= 50) return 'text-accent-700'
  if (computedPercentage.value >= 25) return 'text-warning-700'
  return 'text-error-700'
})
</script>

<style scoped>
.bg-stripes {
  background-image: linear-gradient(
    45deg,
    rgba(255, 255, 255, 0.15) 25%,
    transparent 25%,
    transparent 50%,
    rgba(255, 255, 255, 0.15) 50%,
    rgba(255, 255, 255, 0.15) 75%,
    transparent 75%,
    transparent
  );
  background-size: 1rem 1rem;
}
</style>

