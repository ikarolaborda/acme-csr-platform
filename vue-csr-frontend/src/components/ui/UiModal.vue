<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-300"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-200"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm"
        @click.self="handleBackdropClick"
      >
        <Transition
          enter-active-class="transition-all duration-300"
          enter-from-class="opacity-0 scale-95"
          enter-to-class="opacity-100 scale-100"
          leave-active-class="transition-all duration-200"
          leave-from-class="opacity-100 scale-100"
          leave-to-class="opacity-0 scale-95"
        >
          <div
            v-if="modelValue"
            :class="modalClasses"
            role="dialog"
            aria-modal="true"
            :aria-labelledby="title ? 'modal-title' : undefined"
          >
            <!-- Header -->
            <div v-if="$slots.header || title || showClose" :class="headerClasses">
              <slot name="header">
                <h3 v-if="title" id="modal-title" :class="titleClasses">
                  {{ title }}
                </h3>
              </slot>
              <button
                v-if="showClose"
                @click="handleClose"
                class="absolute top-4 right-4 p-1 rounded-lg hover:bg-surface-100 transition-colors"
                type="button"
                aria-label="Close modal"
              >
                <UiIcon name="x" class="w-5 h-5 text-surface-600" />
              </button>
            </div>

            <!-- Body -->
            <div :class="bodyClasses">
              <slot />
            </div>

            <!-- Footer -->
            <div v-if="$slots.footer" :class="footerClasses">
              <slot name="footer" />
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, watch, onMounted, onUnmounted } from 'vue'
import UiIcon from './UiIcon.vue'

export interface ModalProps {
  modelValue: boolean
  title?: string
  size?: 'sm' | 'md' | 'lg' | 'xl' | '2xl' | 'full'
  showClose?: boolean
  closeOnBackdrop?: boolean
  closeOnEscape?: boolean
  persistent?: boolean
  scrollable?: boolean
}

const props = withDefaults(defineProps<ModalProps>(), {
  size: 'md',
  showClose: true,
  closeOnBackdrop: true,
  closeOnEscape: true,
  persistent: false,
  scrollable: true
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  close: []
}>()

const modalClasses = computed(() => {
  const classes = [
    'relative bg-white rounded-2xl shadow-2xl',
    'max-h-[90vh] w-full',
    'animate-scale-in'
  ]
  
  // Size
  switch (props.size) {
    case 'sm':
      classes.push('max-w-sm')
      break
    case 'md':
      classes.push('max-w-md')
      break
    case 'lg':
      classes.push('max-w-lg')
      break
    case 'xl':
      classes.push('max-w-xl')
      break
    case '2xl':
      classes.push('max-w-2xl')
      break
    case 'full':
      classes.push('max-w-7xl')
      break
  }
  
  // Scrollable
  if (props.scrollable) {
    classes.push('flex flex-col')
  }
  
  return classes.join(' ')
})

const headerClasses = computed(() => {
  const classes = ['relative px-6 pt-6 pb-4']
  
  if (!props.scrollable) {
    classes.push('border-b border-surface-200')
  }
  
  return classes.join(' ')
})

const titleClasses = computed(() => {
  return 'text-xl font-semibold text-surface-900 pr-8'
})

const bodyClasses = computed(() => {
  const classes = ['px-6 py-4']
  
  if (props.scrollable) {
    classes.push('overflow-y-auto flex-1')
  }
  
  return classes.join(' ')
})

const footerClasses = computed(() => {
  const classes = ['px-6 pb-6 pt-4']
  
  if (!props.scrollable) {
    classes.push('border-t border-surface-200')
  }
  
  return classes.join(' ')
})

const handleClose = () => {
  if (!props.persistent) {
    emit('update:modelValue', false)
    emit('close')
  }
}

const handleBackdropClick = () => {
  if (props.closeOnBackdrop && !props.persistent) {
    handleClose()
  }
}

const handleEscape = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && props.closeOnEscape && !props.persistent && props.modelValue) {
    handleClose()
  }
}

// Lock body scroll when modal is open
watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    document.body.style.overflow = 'hidden'
  } else {
    document.body.style.overflow = ''
  }
})

onMounted(() => {
  document.addEventListener('keydown', handleEscape)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleEscape)
  document.body.style.overflow = ''
})
</script>

