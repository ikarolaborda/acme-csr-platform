import { ref, reactive, computed, watch } from 'vue'
import type { Ref } from 'vue'

export interface ValidationRule {
  required?: boolean
  minLength?: number
  maxLength?: number
  pattern?: RegExp
  email?: boolean
  custom?: (value: any) => string | null
  message?: string
}

export interface FieldConfig {
  rules?: ValidationRule[]
  immediate?: boolean
}

export interface FormConfig {
  [key: string]: FieldConfig
}

export function useForm<T extends Record<string, any>>(
  initialValues: T,
  config: FormConfig = {}
) {
  const formData = reactive({ ...initialValues }) as T
  const errors = reactive<Record<string, string>>({})
  const touched = reactive<Record<string, boolean>>({})
  const validated = reactive<Record<string, boolean>>({})
  const isSubmitting = ref(false)

  // Initialize all configured fields as explicitly not touched and not validated
  Object.keys(config).forEach(field => {
    touched[field] = false
    validated[field] = false
  })

  // Validation functions
  const validateField = (field: string, value: any): string | null => {
    const fieldConfig = config[field]
    if (!fieldConfig?.rules) return null

    for (const rule of fieldConfig.rules) {
      // Required validation
      if (rule.required) {
        // Check for empty string, null, undefined, or empty array
        if (value === null || value === undefined || 
            (typeof value === 'string' && value.trim() === '') ||
            (Array.isArray(value) && value.length === 0)) {
          return rule.message || `${field} is required`
        }
      }

      // Skip other validations if value is empty and not required
      // But allow 0 and false as valid values
      if (value === null || value === undefined || 
          (typeof value === 'string' && value.trim() === '') ||
          (Array.isArray(value) && value.length === 0)) {
        continue
      }

      // String length validations
      if (typeof value === 'string') {
        if (rule.minLength && value.length < rule.minLength) {
          return rule.message || `${field} must be at least ${rule.minLength} characters`
        }
        if (rule.maxLength && value.length > rule.maxLength) {
          return rule.message || `${field} must be no more than ${rule.maxLength} characters`
        }
      }

      // Pattern validation
      if (rule.pattern && !rule.pattern.test(value.toString())) {
        return rule.message || `${field} format is invalid`
      }

      // Email validation
      if (rule.email) {
        const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
        if (!emailPattern.test(value.toString())) {
          return rule.message || 'Please enter a valid email address'
        }
      }

      // Custom validation
      if (rule.custom) {
        // Only run custom validation if value exists (required validation already handled empty values)
        if (value !== null && value !== undefined && value !== '') {
          const customError = rule.custom(value)
          if (customError) {
            return customError
          }
        }
      }
    }

    return null
  }

  const validate = (field?: string): boolean => {
    if (field) {
      const error = validateField(field, formData[field])
      validated[field] = true // Mark field as validated
      if (error) {
        errors[field] = error
      } else {
        delete errors[field]
      }
      return !error
    }

    // Validate all fields
    let isValid = true
    Object.keys(config).forEach(fieldName => {
      const error = validateField(fieldName, formData[fieldName])
      validated[fieldName] = true // Mark field as validated
      if (error) {
        errors[fieldName] = error
        isValid = false
      } else {
        delete errors[fieldName]
      }
    })

    return isValid
  }

  const touch = (field: string) => {
    touched[field] = true
  }

  const touchAll = () => {
    Object.keys(formData).forEach(field => {
      touched[field] = true
    })
  }

  const reset = () => {
    Object.assign(formData, initialValues)
    Object.keys(errors).forEach(key => delete errors[key])
    Object.keys(touched).forEach(key => delete touched[key])
    Object.keys(validated).forEach(key => delete validated[key])
    isSubmitting.value = false
  }

  const setField = (field: string, value: any) => {
    formData[field] = value
    if (touched[field] || config[field]?.immediate) {
      validate(field)
    }
  }

  const setErrors = (newErrors: Record<string, string>) => {
    Object.assign(errors, newErrors)
  }

  const clearErrors = () => {
    Object.keys(errors).forEach(key => delete errors[key])
  }

  // Watch for changes and validate if immediate is true OR field is touched
  Object.keys(config).forEach(field => {
    if (config[field]?.immediate) {
      watch(
        () => formData[field],
        () => {
          if (touched[field]) {
            validate(field)
          }
        }
      )
    }
  })

  // Computed properties
  const isValid = computed(() => Object.keys(errors).length === 0)
  const isDirty = computed(() => {
    return Object.keys(formData).some(key => 
      formData[key] !== initialValues[key]
    )
  })
  const hasErrors = computed(() => Object.keys(errors).length > 0)

  // Helper to get visible errors (only for touched fields)
  const visibleErrors = computed(() => {
    const visible: Record<string, string> = {}
    Object.keys(errors).forEach(key => {
      if (touched[key]) {
        visible[key] = errors[key]
      }
    })
    return visible
  })

  // Submit handler
  const handleSubmit = async (submitFn: (data: T) => Promise<any> | any) => {
    touchAll()
    
    if (!validate()) {
      console.warn('Form validation failed', errors)
      return Promise.resolve(null) // Return null instead of rejecting
    }

    isSubmitting.value = true
    try {
      const result = await submitFn(formData)
      return result
    } finally {
      isSubmitting.value = false
    }
  }

  return {
    // Form data
    formData,
    errors,
    touched,
    validated,
    isSubmitting,
    
    // Computed
    isValid,
    isDirty,
    hasErrors,
    
    // Methods
    validate,
    touch,
    touchAll,
    reset,
    setField,
    setErrors,
    clearErrors,
    handleSubmit,
    
    // Field helpers
    getFieldProps: (field: string) => ({
      modelValue: formData[field],
      'onUpdate:modelValue': (value: any) => setField(field, value),
      error: visibleErrors.value[field],
      onBlur: () => {
        touch(field)
        validate(field)
      }
    })
  }
}