<template>
  <component
    :is="tag"
    :class="itemClasses"
    :href="tag === 'a' ? href : undefined"
    :to="tag === 'router-link' ? to : undefined"
    :disabled="disabled"
    @click="handleClick"
  >
    <UiIcon v-if="icon" :name="icon" :size="16" class="mr-2 flex-shrink-0" />
    <span class="flex-1">
      <slot />
    </span>
    <UiIcon v-if="chevron" name="chevron_right" :size="16" class="ml-2 flex-shrink-0 text-surface-400" />
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from './UiIcon.vue'

export interface DropdownItemProps {
  icon?: string
  chevron?: boolean
  variant?: 'default' | 'danger'
  disabled?: boolean
  tag?: 'button' | 'a' | 'router-link' | 'div'
  href?: string
  to?: string | object
}

const props = withDefaults(defineProps<DropdownItemProps>(), {
  variant: 'default',
  tag: 'button',
  chevron: false
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const itemClasses = computed(() => {
  const classes = [
    'flex items-center w-full px-4 py-2 text-sm transition-colors',
    'first:rounded-t-xl last:rounded-b-xl'
  ]
  
  if (props.disabled) {
    classes.push('opacity-50 cursor-not-allowed')
  } else {
    switch (props.variant) {
      case 'danger':
        classes.push('text-error-600 hover:bg-error-50 active:bg-error-100')
        break
      default:
        classes.push('text-surface-700 hover:bg-surface-100 active:bg-surface-200')
    }
  }
  
  return classes.join(' ')
})

const handleClick = (event: MouseEvent) => {
  if (!props.disabled) {
    emit('click', event)
  }
}
</script>

