<template>
  <div class="relative" ref="dropdownRef">
    <!-- Trigger -->
    <div @click="toggle">
      <slot name="trigger" :isOpen="isOpen" />
    </div>
    
    <!-- Dropdown Menu -->
    <Transition name="dropdown">
      <div
        v-if="isOpen"
        :class="menuClasses"
        class="absolute z-50 mt-2 min-w-[12rem] rounded-xl bg-white shadow-large border border-surface-200 py-2"
        :style="positionStyle"
      >
        <slot />
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'

export interface DropdownProps {
  placement?: 'bottom-start' | 'bottom-end' | 'top-start' | 'top-end'
  offset?: number
  closeOnClick?: boolean
  closeOnClickOutside?: boolean
}

const props = withDefaults(defineProps<DropdownProps>(), {
  placement: 'bottom-start',
  offset: 8,
  closeOnClick: true,
  closeOnClickOutside: true
})

const emit = defineEmits<{
  open: []
  close: []
  toggle: [isOpen: boolean]
}>()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement>()

const menuClasses = computed(() => {
  const placementMap = {
    'bottom-start': 'left-0',
    'bottom-end': 'right-0',
    'top-start': 'left-0 bottom-full mb-2',
    'top-end': 'right-0 bottom-full mb-2'
  }
  return placementMap[props.placement]
})

const positionStyle = computed(() => {
  return {
    marginTop: props.placement.startsWith('top') ? '0' : `${props.offset}px`,
    marginBottom: props.placement.startsWith('top') ? `${props.offset}px` : '0'
  }
})

const toggle = () => {
  isOpen.value = !isOpen.value
  emit('toggle', isOpen.value)
  if (isOpen.value) {
    emit('open')
  } else {
    emit('close')
  }
}

const open = () => {
  if (!isOpen.value) {
    isOpen.value = true
    emit('open')
    emit('toggle', true)
  }
}

const close = () => {
  if (isOpen.value) {
    isOpen.value = false
    emit('close')
    emit('toggle', false)
  }
}

const handleClickOutside = (event: MouseEvent) => {
  if (props.closeOnClickOutside && dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    close()
  }
}

const handleItemClick = () => {
  if (props.closeOnClick) {
    close()
  }
}

watch(isOpen, (newValue) => {
  if (newValue) {
    document.addEventListener('click', handleClickOutside)
  } else {
    document.removeEventListener('click', handleClickOutside)
  }
})

onMounted(() => {
  if (isOpen.value) {
    document.addEventListener('click', handleClickOutside)
  }
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

defineExpose({
  open,
  close,
  toggle,
  isOpen
})
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.15s ease, transform 0.15s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-5px) scale(0.95);
}
</style>

