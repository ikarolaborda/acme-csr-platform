<template>
  <component
    :is="tag"
    :class="buttonClasses"
    :disabled="disabled || loading"
    :type="tag === 'button' ? type : undefined"
    :href="tag === 'a' ? href : undefined"
    :to="tag === 'router-link' ? to : undefined"
    @click="handleClick"
  >
    <UiIcon v-if="loading" name="loader" class="animate-spin" />
    <UiIcon v-else-if="icon && iconPosition === 'left'" :name="icon" />
    
    <span v-if="$slots.default">
      <slot />
    </span>
    
    <UiIcon v-if="icon && iconPosition === 'right' && !loading" :name="icon" />
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from './UiIcon.vue'

export interface ButtonProps {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'success' | 'accent' | 'outline'
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  disabled?: boolean
  loading?: boolean
  icon?: string
  iconPosition?: 'left' | 'right'
  tag?: 'button' | 'a' | 'router-link'
  type?: 'button' | 'submit' | 'reset'
  href?: string
  to?: string | object
  fullWidth?: boolean
  rounded?: 'sm' | 'md' | 'lg' | 'full' | boolean
  shadow?: boolean
  gradient?: boolean
}

const props = withDefaults(defineProps<ButtonProps>(), {
  variant: 'primary',
  size: 'md',
  disabled: false,
  loading: false,
  iconPosition: 'left',
  tag: 'button',
  type: 'button',
  fullWidth: false,
  rounded: false,
  shadow: true,
  gradient: false
})

const emit = defineEmits<{
  click: [event: Event]
}>()

const handleClick = (event: Event) => {
  if (!props.disabled && !props.loading) {
    emit('click', event)
  }
}

const buttonClasses = computed(() => {
  const classes = [
    'inline-flex items-center justify-center gap-2',
    'font-medium transition-all duration-250',
    'focus:outline-none focus-visible:ring-2 focus-visible:ring-offset-2',
    'disabled:opacity-50 disabled:cursor-not-allowed disabled:pointer-events-none'
  ]
  
  // Variant classes
  switch (props.variant) {
    case 'primary':
      if (props.gradient) {
        classes.push(
          'bg-gradient-to-r from-brand-600 to-brand-700',
          'hover:from-brand-700 hover:to-brand-800',
          'text-white focus-visible:ring-brand-500'
        )
      } else {
        classes.push(
          'bg-brand-600 hover:bg-brand-700 active:bg-brand-800',
          'text-white focus-visible:ring-brand-500'
        )
      }
      break
    case 'accent':
      if (props.gradient) {
        classes.push(
          'bg-gradient-to-r from-accent-500 to-accent-600',
          'hover:from-accent-600 hover:to-accent-700',
          'text-white focus-visible:ring-accent-500'
        )
      } else {
        classes.push(
          'bg-accent-500 hover:bg-accent-600 active:bg-accent-700',
          'text-white focus-visible:ring-accent-500'
        )
      }
      break
    case 'secondary':
      classes.push(
        'bg-surface-100 hover:bg-surface-200 active:bg-surface-300',
        'text-surface-900 border border-surface-300',
        'focus-visible:ring-surface-500'
      )
      break
    case 'outline':
      classes.push(
        'bg-transparent hover:bg-brand-50 active:bg-brand-100',
        'text-brand-700 border-2 border-brand-600 hover:border-brand-700',
        'focus-visible:ring-brand-500'
      )
      break
    case 'ghost':
      classes.push(
        'bg-transparent hover:bg-surface-100 active:bg-surface-200',
        'text-surface-700 hover:text-surface-900',
        'focus-visible:ring-surface-500'
      )
      break
    case 'danger':
      classes.push(
        'bg-error-600 hover:bg-error-700 active:bg-error-800',
        'text-white focus-visible:ring-error-500'
      )
      break
    case 'success':
      classes.push(
        'bg-success-600 hover:bg-success-700 active:bg-success-800',
        'text-white focus-visible:ring-success-500'
      )
      break
  }
  
  // Size classes
  switch (props.size) {
    case 'xs':
      classes.push('px-2.5 py-1.5 text-xs gap-1')
      break
    case 'sm':
      classes.push('px-3 py-2 text-sm gap-1.5')
      break
    case 'md':
      classes.push('px-4 py-2.5 text-sm gap-2')
      break
    case 'lg':
      classes.push('px-5 py-3 text-base gap-2')
      break
    case 'xl':
      classes.push('px-6 py-3.5 text-lg gap-2.5')
      break
  }
  
  // Border radius
  if (typeof props.rounded === 'boolean') {
    classes.push(props.rounded ? 'rounded-full' : 'rounded-lg')
  } else {
    switch (props.rounded) {
      case 'sm':
        classes.push('rounded-sm')
        break
      case 'md':
        classes.push('rounded-md')
        break
      case 'lg':
        classes.push('rounded-lg')
        break
      case 'full':
        classes.push('rounded-full')
        break
    }
  }
  
  // Shadow
  if (props.shadow && !props.disabled && !props.loading) {
    classes.push('shadow-sm hover:shadow-md active:shadow-sm')
  }
  
  // Full width
  if (props.fullWidth) {
    classes.push('w-full')
  }
  
  // Hover transform
  if (!props.disabled && !props.loading) {
    classes.push('hover:-translate-y-0.5 active:translate-y-0')
  }
  
  return classes.join(' ')
})
</script>