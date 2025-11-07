<template>
  <button
    class="w-full flex items-center space-x-3 p-3 rounded-lg hover:bg-surface-50 transition-all duration-200 text-left group"
    @click="$emit('click', action)"
  >
    <!-- Icon -->
    <div :class="iconWrapperClasses" class="flex-shrink-0 w-10 h-10 rounded-lg flex items-center justify-center group-hover:scale-110 transition-transform">
      <UiIcon :name="action.icon" :size="20" :class="iconClasses" />
    </div>
    
    <!-- Content -->
    <div class="flex-1 min-w-0">
      <p class="text-sm font-medium text-surface-900 mb-0.5">
        {{ action.title }}
      </p>
      <p class="text-xs text-surface-500">
        {{ action.description }}
      </p>
    </div>
    
    <!-- Arrow -->
    <div class="flex-shrink-0">
      <UiIcon 
        name="chevron_right" 
        :size="16" 
        class="text-surface-400 group-hover:text-surface-600 group-hover:translate-x-1 transition-all" 
      />
    </div>
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from '../ui/UiIcon.vue'

export interface QuickAction {
  title: string
  description: string
  icon: string
  color: 'brand' | 'success' | 'warning' | 'error'
  action: string
}

export interface QuickActionItemProps {
  action: QuickAction
}

const props = defineProps<QuickActionItemProps>()

defineEmits<{
  click: [action: QuickAction]
}>()

const iconWrapperClasses = computed(() => {
  const colorMap = {
    brand: 'bg-brand-100',
    success: 'bg-success-100',
    warning: 'bg-warning-100',
    error: 'bg-error-100'
  }
  return colorMap[props.action.color]
})

const iconClasses = computed(() => {
  const colorMap = {
    brand: 'text-brand-600',
    success: 'text-success-600',
    warning: 'text-warning-600',
    error: 'text-error-600'
  }
  return colorMap[props.action.color]
})
</script>