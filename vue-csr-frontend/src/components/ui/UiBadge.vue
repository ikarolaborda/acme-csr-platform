<template>
  <span :class="badgeClasses">
    <UiIcon v-if="icon && iconPosition === 'left'" :name="icon" :class="iconClasses" />
    <slot />
    <UiIcon v-if="icon && iconPosition === 'right'" :name="icon" :class="iconClasses" />
    <button
      v-if="removable"
      @click="handleRemove"
      class="ml-1 -mr-0.5 hover:bg-black/10 rounded-full p-0.5 transition-colors"
      type="button"
      aria-label="Remove"
    >
      <UiIcon name="x" :class="iconClasses" />
    </button>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from './UiIcon.vue'

export interface BadgeProps {
  variant?: 'default' | 'primary' | 'accent' | 'success' | 'warning' | 'error' | 'info'
  size?: 'sm' | 'md' | 'lg'
  rounded?: boolean
  dot?: boolean
  icon?: string
  iconPosition?: 'left' | 'right'
  removable?: boolean
  outline?: boolean
}

const props = withDefaults(defineProps<BadgeProps>(), {
  variant: 'default',
  size: 'md',
  rounded: false,
  dot: false,
  iconPosition: 'left',
  removable: false,
  outline: false
})

const emit = defineEmits<{
  remove: []
}>()

const handleRemove = () => {
  emit('remove')
}

const badgeClasses = computed(() => {
  const classes = [
    'inline-flex items-center justify-center gap-1',
    'font-medium whitespace-nowrap',
    'transition-all duration-200'
  ]
  
  // Size classes
  switch (props.size) {
    case 'sm':
      classes.push('px-2 py-0.5 text-xs')
      break
    case 'md':
      classes.push('px-2.5 py-1 text-sm')
      break
    case 'lg':
      classes.push('px-3 py-1.5 text-base')
      break
  }
  
  // Variant classes
  if (props.outline) {
    switch (props.variant) {
      case 'primary':
        classes.push('bg-transparent border border-brand-600 text-brand-700')
        break
      case 'accent':
        classes.push('bg-transparent border border-accent-600 text-accent-700')
        break
      case 'success':
        classes.push('bg-transparent border border-success-600 text-success-700')
        break
      case 'warning':
        classes.push('bg-transparent border border-warning-600 text-warning-700')
        break
      case 'error':
        classes.push('bg-transparent border border-error-600 text-error-700')
        break
      case 'info':
        classes.push('bg-transparent border border-surface-600 text-surface-700')
        break
      default:
        classes.push('bg-transparent border border-surface-300 text-surface-700')
    }
  } else {
    switch (props.variant) {
      case 'primary':
        classes.push('bg-brand-100 text-brand-800')
        break
      case 'accent':
        classes.push('bg-accent-100 text-accent-800')
        break
      case 'success':
        classes.push('bg-success-100 text-success-800')
        break
      case 'warning':
        classes.push('bg-warning-100 text-warning-800')
        break
      case 'error':
        classes.push('bg-error-100 text-error-800')
        break
      case 'info':
        classes.push('bg-surface-100 text-surface-800')
        break
      default:
        classes.push('bg-surface-100 text-surface-700')
    }
  }
  
  // Rounded
  classes.push(props.rounded ? 'rounded-full' : 'rounded-md')
  
  return classes.join(' ')
})

const iconClasses = computed(() => {
  const classes = []
  
  switch (props.size) {
    case 'sm':
      classes.push('w-3 h-3')
      break
    case 'md':
      classes.push('w-3.5 h-3.5')
      break
    case 'lg':
      classes.push('w-4 h-4')
      break
  }
  
  return classes.join(' ')
})
</script>

