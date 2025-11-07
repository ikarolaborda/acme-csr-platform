<template>
  <div :class="avatarClasses" :style="avatarStyle">
    <img
      v-if="src && !error"
      :src="src"
      :alt="alt"
      class="w-full h-full object-cover"
      @error="error = true"
    />
    <span v-else-if="initials" class="text-sm font-medium">
      {{ initials }}
    </span>
    <UiIcon v-else name="user" :size="iconSize" class="text-surface-400" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import UiIcon from './UiIcon.vue'

export interface AvatarProps {
  src?: string
  alt?: string
  name?: string
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  variant?: 'circle' | 'square'
  color?: 'brand' | 'success' | 'warning' | 'error'
}

const props = withDefaults(defineProps<AvatarProps>(), {
  size: 'md',
  variant: 'circle',
  color: 'brand'
})

const error = ref(false)

const initials = computed(() => {
  if (!props.name) return ''
  return props.name
    .split(' ')
    .map(word => word[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

const sizeMap = {
  xs: { size: 24, icon: 12 },
  sm: { size: 32, icon: 16 },
  md: { size: 40, icon: 20 },
  lg: { size: 48, icon: 24 },
  xl: { size: 64, icon: 32 }
}

const iconSize = computed(() => sizeMap[props.size].icon)

const avatarClasses = computed(() => {
  const classes = [
    'inline-flex items-center justify-center flex-shrink-0 font-medium text-white overflow-hidden',
    'bg-gradient-to-br'
  ]
  
  // Size classes
  const sizeClassMap = {
    xs: 'w-6 h-6',
    sm: 'w-8 h-8',
    md: 'w-10 h-10',
    lg: 'w-12 h-12',
    xl: 'w-16 h-16'
  }
  classes.push(sizeClassMap[props.size])
  
  // Variant
  if (props.variant === 'circle') {
    classes.push('rounded-full')
  } else {
    classes.push('rounded-lg')
  }
  
  // Color gradient
  const colorMap = {
    brand: 'from-brand-500 to-brand-600',
    success: 'from-success-500 to-success-600',
    warning: 'from-warning-500 to-warning-600',
    error: 'from-error-500 to-error-600'
  }
  classes.push(colorMap[props.color])
  
  return classes.join(' ')
})

const avatarStyle = computed(() => {
  // Return empty style since we're using Tailwind classes
  return {}
})
</script>

