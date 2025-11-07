<template>
  <AppLayout
    page-title="Profile"
    page-description="Manage your account settings and view your CSR activity"
  >
    <div class="max-w-4xl mx-auto space-y-8">
      <!-- Profile Overview -->
      <UiCard>
        <template #header>
          <h3 class="text-lg font-semibold">Profile Overview</h3>
        </template>

        <div class="flex items-start space-x-6">
          <!-- Avatar -->
          <div class="flex-shrink-0">
            <div class="w-24 h-24 bg-gradient-to-br from-brand-400 to-brand-600 rounded-full flex items-center justify-center shadow-lg">
              <span class="text-white text-2xl font-bold">
                {{ userInitials }}
              </span>
            </div>
            <UiButton
              variant="secondary"
              size="sm"
              class="mt-3"
              @click="notificationStore.info('Coming Soon', 'Avatar upload feature coming soon!')"
            >
              Change Photo
            </UiButton>
          </div>

          <!-- User Info -->
          <div class="flex-1">
            <h2 class="text-2xl font-bold text-surface-900 mb-2">
              {{ authStore.user?.name }}
            </h2>
            <p class="text-surface-600 mb-4">{{ authStore.user?.email }}</p>
            
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div class="text-center p-4 bg-brand-50 rounded-lg">
                <div class="text-2xl font-bold text-brand-600">${{ userStats.totalDonated.toLocaleString() }}</div>
                <div class="text-sm text-surface-600">Total Donated</div>
              </div>
              <div class="text-center p-4 bg-success-50 rounded-lg">
                <div class="text-2xl font-bold text-success-600">{{ userStats.campaignsSupported }}</div>
                <div class="text-sm text-surface-600">Campaigns Supported</div>
              </div>
              <div class="text-center p-4 bg-warning-50 rounded-lg">
                <div class="text-2xl font-bold text-warning-600">{{ userStats.rank }}</div>
                <div class="text-sm text-surface-600">Company Rank</div>
              </div>
            </div>
          </div>
        </div>
      </UiCard>

      <!-- Account Settings -->
      <UiCard>
        <template #header>
          <h3 class="text-lg font-semibold">Account Settings</h3>
        </template>

        <form @submit.prevent="handleSaveProfile">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Basic Information -->
            <div class="space-y-4">
              <h4 class="font-medium text-surface-900">Basic Information</h4>
              
              <UiInput
                v-bind="profileForm.getFieldProps('name')"
                label="Full Name"
                required
              />
              
              <UiInput
                v-bind="profileForm.getFieldProps('email')"
                label="Email Address"
                type="email"
                required
                disabled
                hint="Contact IT to change your email address"
              />
              
              <div>
                <label class="block text-sm font-medium text-surface-700 mb-2">
                  Department
                </label>
                <select
                  v-model="profileForm.formData.department"
                  class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                >
                  <option value="">Select Department</option>
                  <option value="Engineering">Engineering</option>
                  <option value="Marketing">Marketing</option>
                  <option value="Sales">Sales</option>
                  <option value="HR">Human Resources</option>
                  <option value="Finance">Finance</option>
                  <option value="Operations">Operations</option>
                  <option value="Other">Other</option>
                </select>
              </div>
              
              <UiInput
                v-bind="profileForm.getFieldProps('jobTitle')"
                label="Job Title"
              />
            </div>

            <!-- Contact & Preferences -->
            <div class="space-y-4">
              <h4 class="font-medium text-surface-900">Contact & Preferences</h4>
              
              <UiInput
                v-bind="profileForm.getFieldProps('phone')"
                label="Phone Number"
                type="tel"
              />
              
              <UiInput
                v-bind="profileForm.getFieldProps('location')"
                label="Office Location"
                placeholder="e.g., New York, NY"
              />

              <!-- Notification Preferences -->
              <div class="space-y-3">
                <h5 class="text-sm font-medium text-surface-700">Notification Preferences</h5>
                
                <label class="flex items-center">
                  <input
                    v-model="profileForm.formData.notifications.campaigns"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <span class="ml-2 text-sm text-surface-700">New campaign notifications</span>
                </label>
                
                <label class="flex items-center">
                  <input
                    v-model="profileForm.formData.notifications.milestones"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <span class="ml-2 text-sm text-surface-700">Campaign milestone updates</span>
                </label>
                
                <label class="flex items-center">
                  <input
                    v-model="profileForm.formData.notifications.weekly"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <span class="ml-2 text-sm text-surface-700">Weekly CSR summary</span>
                </label>
                
                <label class="flex items-center">
                  <input
                    v-model="profileForm.formData.notifications.marketing"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <span class="ml-2 text-sm text-surface-700">Company announcements</span>
                </label>
              </div>
            </div>
          </div>

          <!-- Save Button -->
          <div class="flex justify-end pt-6 border-t border-surface-200 mt-6">
            <UiButton
              type="submit"
              variant="primary"
              :loading="profileForm.isSubmitting"
            >
              Save Changes
            </UiButton>
          </div>
        </form>
      </UiCard>

      <!-- Recent Activity -->
      <UiCard>
        <template #header>
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-semibold">Recent Activity</h3>
            <UiButton variant="ghost" size="sm" icon="download">
              Export
            </UiButton>
          </div>
        </template>

        <div class="space-y-4">
          <div
            v-for="activity in recentActivity"
            :key="activity.id"
            class="flex items-center justify-between p-4 border border-surface-200 rounded-lg"
          >
            <div class="flex items-center space-x-3">
              <div :class="getActivityIconClass(activity.type)" class="w-10 h-10 rounded-lg flex items-center justify-center">
                <UiIcon :name="getActivityIcon(activity.type)" :size="20" />
              </div>
              <div>
                <p class="text-sm font-medium text-surface-900">{{ activity.title }}</p>
                <p class="text-xs text-surface-500">{{ activity.date }}</p>
              </div>
            </div>
            <div v-if="activity.amount" class="text-right">
              <span class="text-sm font-semibold text-success-600">
                +${{ activity.amount.toLocaleString() }}
              </span>
            </div>
          </div>
        </div>

        <template #footer>
          <UiButton variant="ghost" size="sm" full-width>
            View All Activity
          </UiButton>
        </template>
      </UiCard>

      <!-- Security Settings -->
      <UiCard>
        <template #header>
          <h3 class="text-lg font-semibold">Security Settings</h3>
        </template>

        <div class="space-y-6">
          <!-- Change Password -->
          <div>
            <h4 class="font-medium text-surface-900 mb-4">Change Password</h4>
            <form @submit.prevent="handleChangePassword" class="space-y-4">
              <UiInput
                v-bind="passwordForm.getFieldProps('currentPassword')"
                label="Current Password"
                type="password"
                required
              />
              
              <UiInput
                v-bind="passwordForm.getFieldProps('newPassword')"
                label="New Password"
                type="password"
                required
              />
              
              <UiInput
                v-bind="passwordForm.getFieldProps('confirmPassword')"
                label="Confirm New Password"
                type="password"
                required
              />
              
              <UiButton
                type="submit"
                variant="secondary"
                :loading="passwordForm.isSubmitting"
                :disabled="!passwordForm.isValid"
              >
                Update Password
              </UiButton>
            </form>
          </div>

          <!-- Two-Factor Authentication -->
          <div class="border-t border-surface-200 pt-6">
            <div class="flex items-center justify-between">
              <div>
                <h4 class="font-medium text-surface-900">Two-Factor Authentication</h4>
                <p class="text-sm text-surface-600 mt-1">
                  Add an extra layer of security to your account
                </p>
              </div>
              <UiButton
                variant="secondary"
                @click="notificationStore.info('Coming Soon', '2FA setup coming soon!')"
              >
                Enable 2FA
              </UiButton>
            </div>
          </div>

          <!-- Account Deletion -->
          <div class="border-t border-surface-200 pt-6">
            <div class="flex items-center justify-between">
              <div>
                <h4 class="font-medium text-error-600">Delete Account</h4>
                <p class="text-sm text-surface-600 mt-1">
                  Permanently delete your account and all data
                </p>
              </div>
              <UiButton
                variant="ghost"
                class="text-error-600 hover:bg-error-50"
                @click="notificationStore.warning('Account Deletion', 'Contact IT support to delete your account.')"
              >
                Delete Account
              </UiButton>
            </div>
          </div>
        </div>
      </UiCard>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import { useForm } from '@/composables/useForm'
import AppLayout from '@/components/layout/AppLayout.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const authStore = useAuthStore()
const notificationStore = useNotificationStore()

const userStats = ref({
  totalDonated: 2450,
  campaignsSupported: 8,
  rank: '#12'
})

const recentActivity = ref([
  {
    id: 1,
    type: 'donation',
    title: 'Donated to Clean Water Initiative',
    amount: 100,
    date: '2 hours ago'
  },
  {
    id: 2,
    type: 'campaign_created',
    title: 'Created Education for All campaign',
    date: '1 day ago'
  },
  {
    id: 3,
    type: 'milestone',
    title: 'Local Food Bank reached 80% funding',
    date: '2 days ago'
  },
  {
    id: 4,
    type: 'donation',
    title: 'Donated to Emergency Relief Fund',
    amount: 75,
    date: '3 days ago'
  }
])

const userInitials = computed(() => {
  if (!authStore.user?.name) return 'U'
  return authStore.user.name
    .split(' ')
    .map(word => word[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

// Profile Form
const profileForm = useForm(
  {
    name: authStore.user?.name || '',
    email: authStore.user?.email || '',
    department: authStore.user?.department || '',
    jobTitle: authStore.user?.jobTitle || '',
    phone: authStore.user?.phone || '',
    location: authStore.user?.location || '',
    notifications: {
      campaigns: true,
      milestones: true,
      weekly: true,
      marketing: false
    }
  },
  {
    name: {
      rules: [
        { required: true, message: 'Name is required' },
        { minLength: 2, message: 'Name must be at least 2 characters' }
      ]
    },
    email: {
      rules: [
        { required: true, message: 'Email is required' },
        { email: true, message: 'Please enter a valid email address' }
      ]
    }
  }
)

// Password Form
const passwordForm = useForm(
  {
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
  },
  {
    currentPassword: {
      rules: [
        { required: true, message: 'Current password is required' }
      ]
    },
    newPassword: {
      rules: [
        { required: true, message: 'New password is required' },
        { minLength: 8, message: 'Password must be at least 8 characters' },
        {
          pattern: /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/,
          message: 'Password must contain at least one uppercase, lowercase, and number'
        }
      ]
    },
    confirmPassword: {
      rules: [
        { required: true, message: 'Please confirm your password' },
        {
          custom: (value) => {
            if (value !== passwordForm.formData.newPassword) {
              return 'Passwords do not match'
            }
            return null
          }
        }
      ]
    }
  }
)

// Methods
const handleSaveProfile = profileForm.handleSubmit(async (data) => {
  try {
    await authStore.updateProfile(data)
    notificationStore.success('Profile Updated', 'Your profile has been updated successfully.')
  } catch (error: any) {
    notificationStore.error('Update Failed', error.message)
  }
})

const handleChangePassword = passwordForm.handleSubmit(async (data) => {
  try {
    // Simulate password change API call
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    notificationStore.success('Password Changed', 'Your password has been updated successfully.')
    passwordForm.reset()
  } catch (error: any) {
    notificationStore.error('Password Change Failed', 'Unable to change password. Please try again.')
  }
})

const getActivityIcon = (type: string) => {
  const iconMap: Record<string, string> = {
    donation: 'dollar_sign',
    campaign_created: 'plus',
    milestone: 'target',
    achievement: 'trending_up'
  }
  return iconMap[type] || 'info'
}

const getActivityIconClass = (type: string) => {
  const classMap: Record<string, string> = {
    donation: 'bg-success-100 text-success-600',
    campaign_created: 'bg-brand-100 text-brand-600',
    milestone: 'bg-warning-100 text-warning-600',
    achievement: 'bg-error-100 text-error-600'
  }
  return classMap[type] || 'bg-surface-100 text-surface-600'
}

onMounted(() => {
  // Load user stats and activity
  console.log('Profile loaded')
})
</script>