<template>
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-brand-50 via-white to-surface-50">
    <div class="max-w-md w-full space-y-8 p-8">
      <!-- Logo and Title -->
      <div class="text-center">
        <div class="mx-auto w-16 h-16 bg-gradient-to-br from-brand-500 to-brand-600 rounded-2xl flex items-center justify-center shadow-glow">
          <UiIcon name="heart" :size="32" class="text-white" />
        </div>
        <h2 class="mt-6 text-3xl font-display font-bold text-surface-900">
          Welcome back
        </h2>
        <p class="mt-2 text-surface-600">
          Sign in to your account to continue making an impact
        </p>
      </div>

      <!-- Login Form -->
      <UiCard padding="lg" class="animate-slide-up">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <div>
            <UiInput
              v-bind="form.getFieldProps('email')"
              label="Email address"
              type="email"
              placeholder="Enter your email"
              prefix-icon="user"
              required
            />
          </div>

          <div>
            <UiInput
              v-bind="form.getFieldProps('password')"
              label="Password"
              type="password"
              placeholder="Enter your password"
              prefix-icon="eye"
              required
            />
          </div>

          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <input
                id="remember-me"
                name="remember-me"
                type="checkbox"
                class="h-4 w-4 text-brand-600 focus:ring-brand-500 border-surface-300 rounded"
              />
              <label for="remember-me" class="ml-2 block text-sm text-surface-900">
                Remember me
              </label>
            </div>

            <div class="text-sm">
              <a href="#" class="font-medium text-brand-600 hover:text-brand-500 transition-colors">
                Forgot your password?
              </a>
            </div>
          </div>

          <div>
            <UiButton
              type="submit"
              variant="primary"
              size="lg"
              full-width
              :loading="authStore.isLoading"
              :disabled="!form.isValid || authStore.isLoading"
            >
              Sign in
            </UiButton>
          </div>

          <div class="text-center">
            <span class="text-surface-600">Don't have an account? </span>
            <router-link
              to="/auth/register"
              class="font-medium text-brand-600 hover:text-brand-500 transition-colors"
            >
              Sign up
            </router-link>
          </div>
        </form>
      </UiCard>

      <!-- Features -->
      <div class="text-center text-sm text-surface-500 animate-fade-in" style="animation-delay: 0.3s">
        <p>Join thousands of employees making a difference through corporate giving</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useForm } from '@/composables/useForm'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const router = useRouter()
const authStore = useAuthStore()

const form = useForm(
  {
    email: '',
    password: ''
  },
  {
    email: {
      rules: [
        { required: true, message: 'Email is required' },
        { email: true, message: 'Please enter a valid email address' }
      ],
      immediate: true
    },
    password: {
      rules: [
        { required: true, message: 'Password is required' },
        { minLength: 6, message: 'Password must be at least 6 characters' }
      ],
      immediate: true
    }
  }
)

const handleSubmit = async () => {
  try {
    await authStore.login(form.formData.email, form.formData.password)
    router.push('/dashboard')
  } catch (error) {
    // Error handled by auth store
  }
}
</script>