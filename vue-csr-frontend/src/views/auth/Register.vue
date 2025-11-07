<template>
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-brand-50 via-white to-surface-50">
    <div class="max-w-md w-full space-y-8 p-8">
      <!-- Logo and Title -->
      <div class="text-center">
        <div class="mx-auto w-16 h-16 bg-gradient-to-br from-brand-500 to-brand-600 rounded-2xl flex items-center justify-center shadow-glow">
          <UiIcon name="heart" :size="32" class="text-white" />
        </div>
        <h2 class="mt-6 text-3xl font-display font-bold text-surface-900">
          Create your account
        </h2>
        <p class="mt-2 text-surface-600">
          Join your team in making a positive impact through corporate giving
        </p>
      </div>

      <!-- Registration Form -->
      <UiCard padding="lg" class="animate-slide-up">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <div>
            <UiInput
              v-bind="form.getFieldProps('name')"
              label="Full name"
              type="text"
              placeholder="Enter your full name"
              prefix-icon="user"
              required
            />
          </div>

          <div>
            <UiInput
              v-bind="form.getFieldProps('email')"
              label="Email address"
              type="email"
              placeholder="Enter your work email"
              prefix-icon="user"
              required
            />
          </div>

          <div>
            <UiInput
              v-bind="form.getFieldProps('password')"
              label="Password"
              type="password"
              placeholder="Create a secure password"
              prefix-icon="eye"
              required
            />
          </div>

          <div>
            <UiInput
              v-bind="form.getFieldProps('confirmPassword')"
              label="Confirm password"
              type="password"
              placeholder="Confirm your password"
              prefix-icon="eye"
              required
            />
          </div>

          <div class="flex items-center">
            <input
              id="agree-terms"
              name="agree-terms"
              type="checkbox"
              v-model="agreedToTerms"
              class="h-4 w-4 text-brand-600 focus:ring-brand-500 border-surface-300 rounded"
              required
            />
            <label for="agree-terms" class="ml-2 block text-sm text-surface-900">
              I agree to the 
              <a href="#" class="text-brand-600 hover:text-brand-500">Terms of Service</a> 
              and 
              <a href="#" class="text-brand-600 hover:text-brand-500">Privacy Policy</a>
            </label>
          </div>

          <div>
            <UiButton
              type="submit"
              variant="primary"
              size="lg"
              full-width
              :loading="authStore.isLoading"
              :disabled="!form.isValid || !agreedToTerms || authStore.isLoading"
            >
              Create account
            </UiButton>
          </div>

          <div class="text-center">
            <span class="text-surface-600">Already have an account? </span>
            <router-link
              to="/auth/login"
              class="font-medium text-brand-600 hover:text-brand-500 transition-colors"
            >
              Sign in
            </router-link>
          </div>
        </form>
      </UiCard>

      <!-- Security Info -->
      <div class="text-center text-sm text-surface-500 animate-fade-in" style="animation-delay: 0.3s">
        <p>🔒 Your data is encrypted and secure. We never share your information.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useForm } from '@/composables/useForm'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const router = useRouter()
const authStore = useAuthStore()
const agreedToTerms = ref(false)

const form = useForm(
  {
    name: '',
    email: '',
    password: '',
    confirmPassword: ''
  },
  {
    name: {
      rules: [
        { required: true, message: 'Full name is required' },
        { minLength: 2, message: 'Name must be at least 2 characters' }
      ],
      immediate: true
    },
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
        { minLength: 8, message: 'Password must be at least 8 characters' },
        { 
          pattern: /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/, 
          message: 'Password must contain uppercase, lowercase, and numbers' 
        }
      ],
      immediate: true
    },
    confirmPassword: {
      rules: [
        { required: true, message: 'Please confirm your password' },
        { 
          custom: (value) => {
            if (value !== form.formData.password) {
              return 'Passwords do not match'
            }
            return null
          }
        }
      ],
      immediate: false
    }
  }
)

const handleSubmit = async () => {
  try {
    await authStore.register(
      form.formData.name,
      form.formData.email,
      form.formData.password
    )
    router.push('/dashboard')
  } catch (error) {
    // Error handled by auth store
  }
}
</script>