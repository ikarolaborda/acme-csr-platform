<template>
  <div :class="skeletonClasses" :style="skeletonStyle" class="animate-pulse bg-surface-200 rounded" />
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface SkeletonProps {
  width?: string | number
  height?: string | number
  variant?: 'text' | 'circular' | 'rectangular'
  lines?: number
}

const props = withDefaults(defineProps<SkeletonProps>(), {
  variant: 'rectangular',
  lines: 1
})

const skeletonClasses = computed(() => {
  const classes = []
  
  switch (props.variant) {
    case 'circular':
      classes.push('rounded-full')
      break
    case 'text':
      classes.push('rounded')
      break
    default:
      classes.push('rounded-lg')
  }
  
  return classes.join(' ')
})

const skeletonStyle = computed(() => {
  const style: Record<string, string> = {}
  
  if (props.width) {
    style.width = typeof props.width === 'number' ? `${props.width}px` : props.width
  }
  
  if (props.height) {
    style.height = typeof props.height === 'number' ? `${props.height}px` : props.height
  } else if (props.variant === 'text') {
    style.height = '1em'
  }
  
  return style
})
</script>

<style scoped>
@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

.animate-pulse {
  animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}
</style>

