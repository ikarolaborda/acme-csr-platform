import { ref, unref, type Ref } from 'vue'
import type { MaybeRef } from 'vue'

export interface UseFetchOptions<T> {
  immediate?: boolean
  onSuccess?: (data: T) => void
  onError?: (error: Error) => void
}

export function useFetch<T = any>(
  url: MaybeRef<string>,
  options: UseFetchOptions<T> = {}
) {
  const data = ref<T | null>(null) as Ref<T | null>
  const error = ref<Error | null>(null)
  const loading = ref(false)
  const { immediate = true, onSuccess, onError } = options

  const execute = async () => {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(unref(url), {
        headers: {
          'Content-Type': 'application/json',
          // Add auth token if available
          ...(localStorage.getItem('auth_token') && {
            'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
          })
        }
      })

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const result = await response.json()
      data.value = result
      
      if (onSuccess) {
        onSuccess(result)
      }

      return result
    } catch (err) {
      error.value = err as Error
      
      if (onError) {
        onError(err as Error)
      }
      
      throw err
    } finally {
      loading.value = false
    }
  }

  if (immediate) {
    execute()
  }

  return {
    data,
    error,
    loading,
    execute,
    refresh: execute
  }
}

export function usePost<T = any, D = any>(
  url: MaybeRef<string>,
  body: MaybeRef<D>,
  options: UseFetchOptions<T> = {}
) {
  const data = ref<T | null>(null) as Ref<T | null>
  const error = ref<Error | null>(null)
  const loading = ref(false)
  const { onSuccess, onError } = options

  const execute = async (bodyOverride?: D) => {
    loading.value = true
    error.value = null

    try {
      const response = await fetch(unref(url), {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(localStorage.getItem('auth_token') && {
            'Authorization': `Bearer ${localStorage.getItem('auth_token')}`
          })
        },
        body: JSON.stringify(bodyOverride || unref(body))
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || `HTTP error! status: ${response.status}`)
      }

      const result = await response.json()
      data.value = result
      
      if (onSuccess) {
        onSuccess(result)
      }

      return result
    } catch (err) {
      error.value = err as Error
      
      if (onError) {
        onError(err as Error)
      }
      
      throw err
    } finally {
      loading.value = false
    }
  }

  return {
    data,
    error,
    loading,
    execute
  }
}

