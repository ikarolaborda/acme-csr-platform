<template>
  <div class="group relative overflow-hidden">
    <UiCard
      hoverable
      padding="lg"
      class="h-full transition-all duration-300 group-hover:shadow-large group-hover:-translate-y-1"
    >
      <div class="flex flex-col h-full">
        <!-- Icon -->
        <div :class="iconWrapperClasses" class="w-16 h-16 rounded-2xl flex items-center justify-center mb-6">
          <UiIcon :name="icon" :size="28" :class="iconClasses" />
        </div>
        
        <!-- Content -->
        <div class="flex-1">
          <h3 class="text-xl font-semibold text-surface-900 mb-3">
            {{ title }}
          </h3>
          <p class="text-surface-600 leading-relaxed">
            {{ description }}
          </p>
        </div>
        
        <!-- Optional CTA -->
        <div v-if="ctaText" class="mt-6">
          <button :class="ctaClasses" class="group/cta flex items-center text-sm font-medium transition-colors">
            {{ ctaText }}
            <UiIcon 
              name="chevron_right" 
              :size="16" 
              class="ml-1 transition-transform group-hover/cta:translate-x-1" 
            />
          </button>
        </div>
      </div>
      
      <!-- Decorative gradient -->
      <div :class="gradientClasses" class="absolute inset-0 opacity-0 group-hover:opacity-5 transition-opacity duration-300"></div>
    </UiCard>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiCard from '../ui/UiCard.vue'
import UiIcon from '../ui/UiIcon.vue'

export interface FeatureCardProps {
  icon: string
  title: string
  description: string
  color?: 'brand' | 'success' | 'warning' | 'error'
  ctaText?: string
  ctaAction?: () => void
}

const props = withDefaults(defineProps<FeatureCardProps>(), {
  color: 'brand'
})

const emit = defineEmits<{
  cta: []
}>()

const iconWrapperClasses = computed(() => {
  const colorMap = {
    brand: 'bg-gradient-to-br from-brand-100 to-brand-50',
    success: 'bg-gradient-to-br from-success-100 to-success-50',
    warning: 'bg-gradient-to-br from-warning-100 to-warning-50',
    error: 'bg-gradient-to-br from-error-100 to-error-50'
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

const ctaClasses = computed(() => {
  const colorMap = {
    brand: 'text-brand-600 hover:text-brand-700',
    success: 'text-success-600 hover:text-success-700',
    warning: 'text-warning-600 hover:text-warning-700',
    error: 'text-error-600 hover:text-error-700'
  }
  return colorMap[props.color]
})

const gradientClasses = computed(() => {
  const colorMap = {
    brand: 'bg-gradient-to-br from-brand-500 to-brand-600',
    success: 'bg-gradient-to-br from-success-500 to-success-600',
    warning: 'bg-gradient-to-br from-warning-500 to-warning-600',
    error: 'bg-gradient-to-br from-error-500 to-error-600'
  }
  return colorMap[props.color]
})

const handleCta = () => {
  if (props.ctaAction) {
    props.ctaAction()
  }
  emit('cta')
}
</script>