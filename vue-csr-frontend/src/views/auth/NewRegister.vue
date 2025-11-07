<template>
  <div class="min-h-screen bg-gradient-to-br from-brand-50 via-white to-surface-50 flex items-center justify-center p-4">
    <!-- Background Pattern -->
    <div class="absolute inset-0 opacity-50">
      <div class="absolute inset-0" style="background-image: url('data:image/svg+xml,%3Csvg width=%2260%22 height=%2260%22 viewBox=%220 0 60 60%22 xmlns=%22http://www.w3.org/2000/svg%22%3E%3Cg fill=%22none%22 fill-rule=%22evenodd%22%3E%3Cg fill=%22%23f1f5f9%22 fill-opacity=%220.4%22%3E%3Ccircle cx=%2230%22 cy=%2230%22 r=%221%22/%3E%3C/g%3E%3C/g%3E%3C/svg%3E');"></div>
    </div>
    
    <div class="relative w-full max-w-md">
      <!-- Logo & Header -->
      <div class="text-center mb-8">
        <div class="flex items-center justify-center space-x-3 mb-4">
          <div class="w-12 h-12 bg-gradient-to-br from-brand-500 to-brand-600 rounded-xl flex items-center justify-center shadow-glow">
            <UiIcon name="heart" :size="28" class="text-white" />
          </div>
          <span class="font-display text-2xl font-bold text-surface-900">
            ACME CSR
          </span>
        </div>
        <h1 class="text-2xl font-bold text-surface-900 mb-2">Join our community</h1>
        <p class="text-surface-600">Create your account and start making a difference today</p>
      </div>

      <!-- Registration Form -->
      <UiCard class="animate-scale-in">
        <form @submit.prevent="handleSubmit">
          <div class="space-y-6">
            <!-- Name Fields -->
            <div class="grid grid-cols-2 gap-4">
              <UiInput
                v-bind="form.getFieldProps('firstName')"
                label="First name"
                placeholder="John"
                required
                size="lg"
              />
              <UiInput
                v-bind="form.getFieldProps('lastName')"
                label="Last name"
                placeholder="Doe"
                required
                size="lg"
              />
            </div>

            <!-- Email Field -->
            <UiInput
              v-bind="form.getFieldProps('email')"
              label="Email address"
              type="email"
              placeholder="john.doe@company.com"
              prefix-icon="user"
              required
              size="lg"
              hint="Use your company email address"
            />

            <!-- Password Field -->
            <UiInput
              v-bind="form.getFieldProps('password')"
              label="Password"
              type="password"
              placeholder="Create a strong password"
              required
              size="lg"
            />

            <!-- Confirm Password Field -->
            <UiInput
              v-bind="form.getFieldProps('confirmPassword')"
              label="Confirm password"
              type="password"
              placeholder="Confirm your password"
              required
              size="lg"
            />

            <!-- Department Field -->
            <div>
              <label class="block text-sm font-medium text-surface-700 mb-1">
                Department
              </label>
              <select
                v-model="form.formData.department"
                class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                required
              >
                <option value="">Select your department</option>
                <option value="Engineering">Engineering</option>
                <option value="Marketing">Marketing</option>
                <option value="Sales">Sales</option>
                <option value="HR">Human Resources</option>
                <option value="Finance">Finance</option>
                <option value="Operations">Operations</option>
                <option value="Other">Other</option>
              </select>
            </div>

            <!-- Terms & Privacy -->
            <div class="space-y-3">
              <label class="flex items-start">
                <input
                  v-model="form.formData.agreeToTerms"
                  type="checkbox"
                  class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500 focus:ring-2 mt-0.5"
                  required
                />
                <span class="ml-2 text-sm text-surface-700">
                  I agree to the
                  <a href="#" class="text-brand-600 hover:text-brand-700 font-medium">Terms of Service</a>
                  and
                  <a href="#" class="text-brand-600 hover:text-brand-700 font-medium">Privacy Policy</a>
                </span>
              </label>
              
              <label class="flex items-start">
                <input
                  v-model="form.formData.subscribeToUpdates"
                  type="checkbox"
                  class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500 focus:ring-2 mt-0.5"
                />
                <span class="ml-2 text-sm text-surface-700">
                  I'd like to receive updates about campaigns and company CSR initiatives
                </span>
              </label>
            </div>

            <!-- Submit Button -->
            <UiButton
              type="submit"
              variant="primary"
              size="lg"
              full-width
              :loading="form.isSubmitting"
              :disabled="!form.isValid || !form.formData.agreeToTerms"
            >
              Create account
            </UiButton>
          </div>
        </form>

        <!-- Divider -->
        <div class="relative my-6">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-surface-200"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-2 bg-white text-surface-500">Or continue with</span>
          </div>
        </div>

        <!-- Social Registration -->
        <div class="grid grid-cols-2 gap-3">
          <UiButton
            variant="secondary"
            size="lg"
            full-width
            @click="notificationStore.info('SSO', 'Single Sign-On integration coming soon!')"
          >
            <svg class="w-5 h-5 mr-2" viewBox="0 0 24 24">
              <path fill="currentColor" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
              <path fill="currentColor" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
              <path fill="currentColor" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
              <path fill="currentColor" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
            </svg>
            Google
          </UiButton>
          <UiButton
            variant="secondary"
            size="lg"
            full-width
            @click="notificationStore.info('SSO', 'Microsoft SSO integration coming soon!')"
          >
            <svg class="w-5 h-5 mr-2" viewBox="0 0 24 24">
              <path fill="currentColor" d="M11.4 24H0V12.6h11.4V24zM24 24H12.6V12.6H24V24zM11.4 11.4H0V0h11.4v11.4zM24 11.4H12.6V0H24v11.4z"/>
            </svg>
            Microsoft
          </UiButton>
        </div>
      </UiCard>

      <!-- Sign In Link -->
      <div class="text-center mt-6">
        <p class="text-sm text-surface-600">
          Already have an account?
          <router-link
            to="/auth/login"
            class="text-brand-600 hover:text-brand-700 font-medium ml-1"
          >
            Sign in here
          </router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import { useForm } from '@/composables/useForm'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()

const form = useForm(
  {
    firstName: '',
    lastName: '',
    email: '',
    password: '',
    confirmPassword: '',
    department: '',
    agreeToTerms: false,
    subscribeToUpdates: true
  },
  {
    firstName: {
      rules: [
        { required: true, message: 'First name is required' },
        { minLength: 2, message: 'First name must be at least 2 characters' }
      ]
    },
    lastName: {
      rules: [
        { required: true, message: 'Last name is required' },
        { minLength: 2, message: 'Last name must be at least 2 characters' }
      ]
    },
    email: {
      rules: [
        { required: true, message: 'Email is required' },
        { email: true, message: 'Please enter a valid email address' }
      ]
    },
    password: {
      rules: [
        { required: true, message: 'Password is required' },
        { minLength: 8, message: 'Password must be at least 8 characters' },
        {
          pattern: /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/,
          message: 'Password must contain at least one uppercase letter, one lowercase letter, and one number'
        }
      ]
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
      ]
    }
  }
)

const handleSubmit = form.handleSubmit(async (data) => {
  try {
    await authStore.register({
      name: `${data.firstName} ${data.lastName}`,
      email: data.email,
      password: data.password,
      department: data.department,
      subscribeToUpdates: data.subscribeToUpdates
    })
    
    notificationStore.success('Welcome to ACME CSR!', 'Your account has been created successfully.')
    router.push('/dashboard')
  } catch (error: any) {
    notificationStore.error('Registration failed', error.message)
  }
})
</script>