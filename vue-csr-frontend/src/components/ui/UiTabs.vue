<template>
  <div class="w-full">
    <!-- Tab List -->
    <div :class="tabListClasses" class="border-b border-surface-200" role="tablist">
      <button
        v-for="tab in tabs"
        :key="tab.value"
        :class="getTabClasses(tab.value)"
        class="px-4 py-2 text-sm font-medium transition-colors relative"
        role="tab"
        :aria-selected="modelValue === tab.value"
        @click="selectTab(tab.value)"
      >
        <UiIcon v-if="tab.icon" :name="tab.icon" :size="16" class="mr-2" />
        {{ tab.label }}
        <span
          v-if="modelValue === tab.value"
          class="absolute bottom-0 left-0 right-0 h-0.5 bg-brand-600 rounded-t"
        />
      </button>
    </div>
    
    <!-- Tab Panels -->
    <div class="mt-4">
      <slot :activeTab="modelValue" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from './UiIcon.vue'

export interface Tab {
  value: string
  label: string
  icon?: string
}

export interface TabsProps {
  modelValue: string
  tabs: Tab[]
  variant?: 'default' | 'pills'
  fullWidth?: boolean
}

const props = withDefaults(defineProps<TabsProps>(), {
  variant: 'default',
  fullWidth: false
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  change: [value: string]
}>()

const tabListClasses = computed(() => {
  const classes = ['flex']
  
  if (props.variant === 'pills') {
    classes.push('gap-2')
  } else {
    classes.push('gap-1')
  }
  
  if (props.fullWidth) {
    classes.push('w-full')
  }
  
  return classes.join(' ')
})

const getTabClasses = (value: string) => {
  const isActive = props.modelValue === value
  const classes = []
  
  if (props.variant === 'pills') {
    classes.push('rounded-lg')
    if (isActive) {
      classes.push('bg-brand-100 text-brand-700')
    } else {
      classes.push('text-surface-600 hover:text-surface-900 hover:bg-surface-100')
    }
  } else {
    if (isActive) {
      classes.push('text-brand-600 border-b-2 border-brand-600')
    } else {
      classes.push('text-surface-600 hover:text-surface-900')
    }
  }
  
  return classes.join(' ')
}

const selectTab = (value: string) => {
  emit('update:modelValue', value)
  emit('change', value)
}
</script>

