<template>
  <component
    :is="tag"
    :class="cardClasses"
    :to="tag === 'router-link' ? to : undefined"
    :href="tag === 'a' ? href : undefined"
    @click="handleClick"
  >
    <!-- Optional image header -->
    <div v-if="$slots.image" class="relative overflow-hidden" :class="imageClasses">
      <slot name="image" />
    </div>
    
    <!-- Card header -->
    <div v-if="$slots.header || title" class="mb-4 pb-3 border-b border-surface-200 last:mb-0 last:pb-0 last:border-b-0">
      <slot name="header">
        <h3 v-if="title" class="text-lg font-semibold text-surface-900">
          {{ title }}
        </h3>
      </slot>
    </div>
    
    <!-- Card body -->
    <div v-if="$slots.default" class="flex-1">
      <slot />
    </div>
    
    <!-- Card footer -->
    <div v-if="$slots.footer" class="mt-4 pt-3 border-t border-surface-200 first:mt-0 first:pt-0 first:border-t-0">
      <slot name="footer" />
    </div>
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface CardProps {
  title?: string
  variant?: 'default' | 'outlined' | 'elevated' | 'flat' | 'glass'
  padding?: 'none' | 'sm' | 'md' | 'lg' | 'xl'
  hoverable?: boolean
  clickable?: boolean
  tag?: 'div' | 'article' | 'section' | 'router-link' | 'a'
  to?: string | object
  href?: string
  imageHeight?: string
}

const props = withDefaults(defineProps<CardProps>(), {
  variant: 'default',
  padding: 'md',
  hoverable: false,
  clickable: false,
  tag: 'div',
  imageHeight: 'h-48'
})

const emit = defineEmits<{
  click: [event: Event]
}>()

const cardClasses = computed(() => {
  const classes = ['card', 'transition-all', 'duration-300']
  
  // Variant classes
  switch (props.variant) {
    case 'outlined':
      classes.push('border-2 border-surface-300 bg-white shadow-none')
      break
    case 'elevated':
      classes.push('shadow-large border-0')
      break
    case 'flat':
      classes.push('shadow-none border-0 bg-surface-100')
      break
    case 'glass':
      classes.push(
        'bg-white/70 backdrop-blur-xl',
        'border border-white/20',
        'shadow-xl shadow-surface-500/10'
      )
      break
    default:
      classes.push('card') // Default styling from CSS
  }
  
  // Padding classes
  switch (props.padding) {
    case 'none':
      classes.push('p-0')
      break
    case 'sm':
      classes.push('p-3')
      break
    case 'lg':
      classes.push('p-6')
      break
    case 'xl':
      classes.push('p-8')
      break
    default:
      // md padding is default in CSS
  }
  
  // Interactive states
  if (props.hoverable) {
    classes.push('hover:shadow-medium hover:border-surface-300 hover:-translate-y-1')
  }
  
  if (props.clickable || props.tag === 'router-link' || props.tag === 'a') {
    classes.push('cursor-pointer hover:shadow-medium active:scale-[0.98] hover:-translate-y-1')
  }
  
  return classes.join(' ')
})

const imageClasses = computed(() => {
  return props.imageHeight
})

const handleClick = (event: Event) => {
  if (props.clickable || props.tag === 'router-link' || props.tag === 'a') {
    emit('click', event)
  }
}
</script>