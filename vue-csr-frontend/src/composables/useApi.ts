import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Ref } from 'vue'

export interface ApiState<T> {
  data: Ref<T | null>
  loading: Ref<boolean>
  error: Ref<string | null>
  isError: Ref<boolean>
  isSuccess: Ref<boolean>
  isLoading: Ref<boolean>
}

export interface ApiOptions {
  immediate?: boolean
  onSuccess?: (data: any) => void
  onError?: (error: any) => void
  loadingDelay?: number
}

export function useApi<T = any>(
  apiCall: () => Promise<T>,
  options: ApiOptions = {}
): ApiState<T> & {
  execute: () => Promise<T | null>
  refresh: () => Promise<T | null>
  reset: () => void
} {
  const { immediate = false, onSuccess, onError, loadingDelay = 0 } = options

  const data = ref<T | null>(null) as Ref<T | null>
  const loading = ref(false)
  const error = ref<string | null>(null)

  const isError = computed(() => error.value !== null)
  const isSuccess = computed(() => !loading.value && !error.value && data.value !== null)
  const isLoading = computed(() => loading.value)

  const execute = async (): Promise<T | null> => {
    try {
      error.value = null
      
      if (loadingDelay > 0) {
        setTimeout(() => {
          loading.value = true
        }, loadingDelay)
      } else {
        loading.value = true
      }

      const result = await apiCall()
      data.value = result
      
      onSuccess?.(result)
      return result
    } catch (err: any) {
      const errorMessage = err.response?.data?.message || err.message || 'An error occurred'
      error.value = errorMessage
      onError?.(err)
      return null
    } finally {
      loading.value = false
    }
  }

  const refresh = () => execute()

  const reset = () => {
    data.value = null
    loading.value = false
    error.value = null
  }

  if (immediate) {
    execute()
  }

  return {
    data,
    loading,
    error,
    isError,
    isSuccess,
    isLoading,
    execute,
    refresh,
    reset
  }
}

export function useApiWithAuth<T = any>(
  apiCall: () => Promise<T>,
  options: ApiOptions = {}
) {
  const authStore = useAuthStore()

  const authenticatedApiCall = async () => {
    if (!authStore.isAuthenticated) {
      throw new Error('User not authenticated')
    }
    return apiCall()
  }

  return useApi(authenticatedApiCall, options)
}

export function usePaginatedApi<T = any>(
  apiCall: (page: number, limit: number) => Promise<{ data: T[], total: number, page: number, totalPages: number }>,
  options: ApiOptions & { initialPage?: number; initialLimit?: number } = {}
) {
  const { initialPage = 1, initialLimit = 10 } = options
  
  const page = ref(initialPage)
  const limit = ref(initialLimit)
  const total = ref(0)
  const totalPages = ref(0)
  const items = ref<T[]>([]) as Ref<T[]>

  const paginatedApiCall = async () => {
    const result = await apiCall(page.value, limit.value)
    total.value = result.total
    totalPages.value = result.totalPages
    items.value = result.data
    return result
  }

  const api = useApi(paginatedApiCall, options)

  const nextPage = async () => {
    if (page.value < totalPages.value) {
      page.value++
      return api.execute()
    }
  }

  const prevPage = async () => {
    if (page.value > 1) {
      page.value--
      return api.execute()
    }
  }

  const goToPage = async (targetPage: number) => {
    if (targetPage >= 1 && targetPage <= totalPages.value) {
      page.value = targetPage
      return api.execute()
    }
  }

  const hasNextPage = computed(() => page.value < totalPages.value)
  const hasPrevPage = computed(() => page.value > 1)

  return {
    ...api,
    items,
    page,
    limit,
    total,
    totalPages,
    nextPage,
    prevPage,
    goToPage,
    hasNextPage,
    hasPrevPage
  }
}