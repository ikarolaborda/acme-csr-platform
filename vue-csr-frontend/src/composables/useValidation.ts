import { ref, reactive } from 'vue'

export interface ValidationRule {
  required?: boolean | string
  minLength?: number | { value: number; message: string }
  maxLength?: number | { value: number; message: string }
  pattern?: { value: RegExp; message: string }
  email?: boolean | string
  custom?: (value: any) => boolean | string
}

export interface FieldConfig {
  value: any
  rules?: ValidationRule
}

export function useValidation<T extends Record<string, FieldConfig>>(config: T) {
  const values = reactive<Record<string, any>>({})
  const errors = reactive<Record<string, string>>({})
  const touched = reactive<Record<string, boolean>>({})
  const isValid = ref(true)

  // Initialize values
  Object.keys(config).forEach((key) => {
    values[key] = config[key].value
    errors[key] = ''
    touched[key] = false
  })

  const validateField = (field: keyof T, value: any): string => {
    const rules = config[field].rules
    if (!rules) return ''

    // Required validation
    if (rules.required) {
      if (value === null || value === undefined || value === '') {
        return typeof rules.required === 'string' 
          ? rules.required 
          : 'This field is required'
      }
    }

    // Email validation
    if (rules.email && value) {
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
      if (!emailRegex.test(value)) {
        return typeof rules.email === 'string' 
          ? rules.email 
          : 'Please enter a valid email address'
      }
    }

    // Min length validation
    if (rules.minLength && value) {
      const minLength = typeof rules.minLength === 'number' 
        ? rules.minLength 
        : rules.minLength.value
      
      if (value.length < minLength) {
        return typeof rules.minLength === 'object' 
          ? rules.minLength.message 
          : `Must be at least ${minLength} characters`
      }
    }

    // Max length validation
    if (rules.maxLength && value) {
      const maxLength = typeof rules.maxLength === 'number' 
        ? rules.maxLength 
        : rules.maxLength.value
      
      if (value.length > maxLength) {
        return typeof rules.maxLength === 'object' 
          ? rules.maxLength.message 
          : `Must be no more than ${maxLength} characters`
      }
    }

    // Pattern validation
    if (rules.pattern && value) {
      if (!rules.pattern.value.test(value)) {
        return rules.pattern.message
      }
    }

    // Custom validation
    if (rules.custom && value) {
      const result = rules.custom(value)
      if (typeof result === 'string') {
        return result
      }
      if (result === false) {
        return 'Validation failed'
      }
    }

    return ''
  }

  const validate = (field?: keyof T): boolean => {
    if (field) {
      errors[field as string] = validateField(field, values[field as string])
      return !errors[field as string]
    }

    // Validate all fields
    let valid = true
    Object.keys(config).forEach((key) => {
      const error = validateField(key as keyof T, values[key])
      errors[key] = error
      if (error) valid = false
    })
    
    isValid.value = valid
    return valid
  }

  const touch = (field: keyof T) => {
    touched[field as string] = true
  }

  const reset = () => {
    Object.keys(config).forEach((key) => {
      values[key] = config[key].value
      errors[key] = ''
      touched[key] = false
    })
    isValid.value = true
  }

  const setValues = (newValues: Partial<Record<keyof T, any>>) => {
    Object.keys(newValues).forEach((key) => {
      if (key in values) {
        values[key] = newValues[key as keyof T]
      }
    })
  }

  const setErrors = (newErrors: Partial<Record<keyof T, string>>) => {
    Object.keys(newErrors).forEach((key) => {
      if (key in errors) {
        errors[key] = newErrors[key as keyof T] || ''
      }
    })
  }

  return {
    values,
    errors,
    touched,
    isValid,
    validate,
    touch,
    reset,
    setValues,
    setErrors
  }
}

