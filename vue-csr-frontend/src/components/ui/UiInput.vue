<template>
  <div class="flex flex-col gap-1">
    <label v-if="label" :for="inputId" class="block text-sm font-medium text-surface-700">
      {{ label }}
      <span v-if="required" class="text-error-500 ml-1">*</span>
    </label>
    
    <div class="relative flex items-center">
      <div v-if="$slots.prefix || prefixIcon" class="absolute left-3 flex items-center pointer-events-none z-10">
        <slot name="prefix">
          <UiIcon v-if="prefixIcon" :name="prefixIcon" class="text-surface-500" />
        </slot>
      </div>
      
      <input
        :id="inputId"
        ref="inputRef"
        v-model="inputValue"
        :type="inputType"
        :placeholder="placeholder"
        :disabled="disabled"
        :readonly="readonly"
        :class="inputClasses"
        v-bind="$attrs"
        @focus="handleFocus"
        @blur="handleBlur"
        @input="handleInput"
        @keydown="handleKeydown"
      />
      
      <div v-if="$slots.suffix || suffixIcon || showPasswordToggle" class="absolute right-3 flex items-center gap-1 z-10">
        <button
          v-if="showPasswordToggle"
          type="button"
          class="text-surface-500 hover:text-surface-700 transition-colors"
          @click="togglePasswordVisibility"
        >
          <UiIcon :name="passwordVisible ? 'eye_off' : 'eye'" />
        </button>
        
        <slot name="suffix">
          <UiIcon v-if="suffixIcon" :name="suffixIcon" class="text-surface-500" />
        </slot>
      </div>
    </div>
    
    <div class="min-h-[1.25rem]">
      <p v-if="error" class="text-error-600 text-sm">{{ error }}</p>
      <p v-else-if="hint" class="text-surface-500 text-sm">{{ hint }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'
import UiIcon from './UiIcon.vue'

export interface InputProps {
  modelValue?: string | number
  label?: string
  placeholder?: string
  type?: 'text' | 'email' | 'password' | 'number' | 'tel' | 'url' | 'search'
  disabled?: boolean
  readonly?: boolean
  required?: boolean
  error?: string
  hint?: string
  prefixIcon?: string
  suffixIcon?: string
  size?: 'sm' | 'md' | 'lg'
  variant?: 'default' | 'filled' | 'outlined'
}

const props = withDefaults(defineProps<InputProps>(), {
  type: 'text',
  size: 'md',
  variant: 'default'
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
  focus: [event: FocusEvent]
  blur: [event: FocusEvent]
  input: [event: Event]
  keydown: [event: KeyboardEvent]
}>()

const inputRef = ref<HTMLInputElement>()
const isFocused = ref(false)
const passwordVisible = ref(false)

const inputId = computed(() => {
  return `input-${Math.random().toString(36).substr(2, 9)}`
})

const inputValue = computed({
  get: () => props.modelValue ?? '',
  set: (value) => emit('update:modelValue', value)
})

const inputType = computed(() => {
  if (props.type === 'password') {
    return passwordVisible.value ? 'text' : 'password'
  }
  return props.type
})

const showPasswordToggle = computed(() => {
  return props.type === 'password'
})

const inputClasses = computed(() => {
  const classes = [
    'w-full rounded-lg transition-all duration-200',
    'focus:outline-none focus:ring-2 focus:ring-brand-500/20'
  ]
  
  // Prefix/suffix padding
  const hasPrefix = props.prefixIcon || ('$slots' in (props as any) && (props as any).$slots?.prefix)
  const hasSuffix = props.suffixIcon || showPasswordToggle.value || ('$slots' in (props as any) && (props as any).$slots?.suffix)
  
  if (hasPrefix) {
    classes.push('pl-10')
  } else {
    // Default left padding
    switch (props.size) {
      case 'sm': classes.push('pl-3'); break
      case 'lg': classes.push('pl-4'); break
      default: classes.push('pl-3'); break
    }
  }
  
  if (hasSuffix) {
    classes.push('pr-10')
  } else {
    // Default right padding
    switch (props.size) {
      case 'sm': classes.push('pr-3'); break
      case 'lg': classes.push('pr-4'); break
      default: classes.push('pr-3'); break
    }
  }
  
  // Size classes (vertical padding and font size)
  switch (props.size) {
    case 'sm':
      classes.push('py-1.5 text-sm')
      break
    case 'lg':
      classes.push('py-3 text-base')
      break
    default:
      classes.push('py-2 text-sm')
  }
  
  // Variant classes
  switch (props.variant) {
    case 'filled':
      classes.push('bg-surface-100 border-transparent focus:bg-white focus:border-brand-500')
      break
    case 'outlined':
      classes.push('bg-transparent border-2 border-surface-300 focus:border-brand-500')
      break
    default:
      classes.push('bg-white border border-surface-300 focus:border-brand-500')
  }
  
  // State classes
  if (props.error) {
    classes.push('border-error-500 focus:border-error-500')
  }
  
  if (props.disabled) {
    classes.push('bg-surface-100 text-surface-500 cursor-not-allowed')
  }
  
  if (props.readonly) {
    classes.push('bg-surface-50 cursor-default')
  }
  
  return classes.join(' ')
})

const handleFocus = async (event: FocusEvent) => {
  isFocused.value = true
  emit('focus', event)
}

const handleBlur = (event: FocusEvent) => {
  isFocused.value = false
  emit('blur', event)
}

const handleInput = (event: Event) => {
  emit('input', event)
}

const handleKeydown = (event: KeyboardEvent) => {
  emit('keydown', event)
}

const togglePasswordVisibility = () => {
  passwordVisible.value = !passwordVisible.value
}

const focus = () => {
  nextTick(() => {
    inputRef.value?.focus()
  })
}

const blur = () => {
  inputRef.value?.blur()
}

defineExpose({
  focus,
  blur,
  inputRef
})
</script>