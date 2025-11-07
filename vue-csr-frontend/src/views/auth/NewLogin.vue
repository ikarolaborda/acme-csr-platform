<template>
  <div class="min-h-screen relative overflow-hidden flex items-center justify-center p-4">
    <!-- Animated Background -->
    <div class="absolute inset-0 bg-gradient-to-br from-brand-600 via-brand-700 to-accent-600">
      <div class="absolute inset-0 opacity-30">
        <div class="absolute top-0 left-0 w-96 h-96 bg-brand-400 rounded-full mix-blend-multiply filter blur-3xl animate-float"></div>
        <div class="absolute top-0 right-0 w-96 h-96 bg-accent-400 rounded-full mix-blend-multiply filter blur-3xl animate-float" style="animation-delay: 2s;"></div>
        <div class="absolute bottom-0 left-1/2 w-96 h-96 bg-brand-300 rounded-full mix-blend-multiply filter blur-3xl animate-float" style="animation-delay: 4s;"></div>
      </div>
    </div>

    <!-- Login Card -->
    <div class="relative w-full max-w-md animate-scale-in">
      <UiCard variant="glass" padding="xl">
        <template #default>
          <div class="text-center mb-8">
            <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-white/20 backdrop-blur-sm mb-4 animate-float">
              <UiIcon name="heart" class="w-8 h-8 text-white" />
            </div>
            <h1 class="text-3xl font-bold text-white mb-2">
              Welcome Back
            </h1>
            <p class="text-white/80">
              Sign in to continue to ACME CSR Platform
            </p>
          </div>

          <form @submit.prevent="handleSubmit" class="space-y-5">
            <div>
              <label for="email" class="block text-sm font-medium text-white/90 mb-2">
                Email Address
              </label>
              <UiInput
                id="email"
                v-model="formData.email"
                type="email"
                placeholder="you@example.com"
                :error="errors.email"
                :disabled="loading"
                prefix-icon="user"
                required
              />
            </div>

            <div>
              <div class="flex items-center justify-between mb-2">
                <label for="password" class="block text-sm font-medium text-white/90">
                  Password
                </label>
                <router-link
                  to="/auth/forgot-password"
                  class="text-sm text-white/80 hover:text-white transition-colors"
                >
                  Forgot?
                </router-link>
              </div>
              <UiInput
                id="password"
                v-model="formData.password"
                type="password"
                placeholder="Enter your password"
                :error="errors.password"
                :disabled="loading"
                required
              />
            </div>

            <div class="flex items-center">
              <input
                id="remember"
                v-model="formData.remember"
                type="checkbox"
                class="w-4 h-4 rounded border-white/30 bg-white/10 text-brand-600 focus:ring-2 focus:ring-white/50 focus:ring-offset-0"
              />
              <label for="remember" class="ml-2 text-sm text-white/80">
                Remember me for 30 days
              </label>
            </div>

            <UiButton
              type="submit"
              variant="primary"
              size="lg"
              fullWidth
              :loading="loading"
              :disabled="loading"
            >
              {{ loading ? 'Signing in...' : 'Sign In' }}
            </UiButton>

            <div v-if="errorMessage" class="p-4 rounded-lg bg-error-500/20 border border-error-500/50">
              <p class="text-sm text-white">{{ errorMessage }}</p>
            </div>
          </form>

          <div class="mt-6 text-center">
            <p class="text-sm text-white/80">
              Don't have an account?
              <router-link
                to="/auth/register"
                class="font-medium text-white hover:underline"
              >
                Sign up
              </router-link>
            </p>
          </div>
        </template>
      </UiCard>

      <!-- Back to Home -->
      <div class="mt-6 text-center">
        <router-link
          to="/"
          class="inline-flex items-center gap-2 text-sm text-white/80 hover:text-white transition-colors"
        >
          <UiIcon name="arrow-left" class="w-4 h-4" />
          Back to Home
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import UiCard from '@/components/ui/UiCard.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()

const loading = ref(false)
const errorMessage = ref('')

const formData = reactive({
  email: '',
  password: '',
  remember: false
})

const errors = reactive({
  email: '',
  password: ''
})

const validateForm = () => {
  let isValid = true
  errors.email = ''
  errors.password = ''

  if (!formData.email) {
    errors.email = 'Email is required'
    isValid = false
  } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
    errors.email = 'Please enter a valid email'
    isValid = false
  }

  if (!formData.password) {
    errors.password = 'Password is required'
    isValid = false
  } else if (formData.password.length < 6) {
    errors.password = 'Password must be at least 6 characters'
    isValid = false
  }

  return isValid
}

const handleSubmit = async () => {
  errorMessage.value = ''
  
  if (!validateForm()) {
    return
  }

  try {
    loading.value = true
    
    await authStore.login({
      email: formData.email,
      password: formData.password
    })

    notificationStore.success('Welcome back!', 'You have successfully logged in.')
    
    // Redirect to dashboard or intended route
    const redirect = router.currentRoute.value.query.redirect as string
    router.push(redirect || '/dashboard')
  } catch (error: any) {
    errorMessage.value = error.response?.data?.message || 'Invalid email or password. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>
