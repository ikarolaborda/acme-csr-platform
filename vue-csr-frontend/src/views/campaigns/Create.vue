<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-4xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h1 class="text-xl font-semibold text-gray-900">Create New Campaign</h1>
          <p class="text-sm text-gray-600">Start a new CSR initiative for your organization</p>
        </div>
        
        <form @submit.prevent="handleSubmit" class="p-6 space-y-6">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Campaign Title</label>
            <input
              v-model="form.title"
              type="text"
              required
              class="w-full border border-gray-300 rounded-md px-3 py-2"
              placeholder="Enter campaign title"
            >
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Category</label>
            <select v-model="form.category" required class="w-full border border-gray-300 rounded-md px-3 py-2">
              <option value="">Select Category</option>
              <option value="environment">Environment</option>
              <option value="education">Education</option>
              <option value="health">Health</option>
              <option value="community">Community</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Goal Amount ($)</label>
            <input
              v-model.number="form.goal_amount"
              type="number"
              required
              min="1"
              class="w-full border border-gray-300 rounded-md px-3 py-2"
            >
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Description</label>
            <textarea
              v-model="form.description"
              required
              rows="4"
              class="w-full border border-gray-300 rounded-md px-3 py-2"
              placeholder="Describe your campaign..."
            ></textarea>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Start Date</label>
              <input
                v-model="form.start_date"
                type="date"
                required
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">End Date</label>
              <input
                v-model="form.end_date"
                type="date"
                required
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
          </div>

          <div class="flex justify-end space-x-3">
            <router-link
              to="/campaigns"
              class="px-4 py-2 border border-gray-300 rounded-md text-gray-700 hover:bg-gray-50"
            >
              Cancel
            </router-link>
            <button
              type="submit"
              class="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="isSubmitting"
            >
              {{ isSubmitting ? 'Creating...' : 'Create Campaign' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useCampaigns } from '@/composables/useCampaigns'
import { useNotificationStore } from '@/stores/notification'

const router = useRouter()
const { createCampaign } = useCampaigns()
const notificationStore = useNotificationStore()

const form = ref({
  title: '',
  category: '',
  goal_amount: 0,
  description: '',
  start_date: '',
  end_date: ''
})

const isSubmitting = ref(false)

const handleSubmit = async () => {
  try {
    isSubmitting.value = true
    
    // Call API to create campaign
    await createCampaign({
      title: form.value.title,
      category: form.value.category,
      goal_amount: form.value.goal_amount,
      description: form.value.description,
      start_date: form.value.start_date,
      end_date: form.value.end_date
    })
    
    notificationStore.success('Campaign Created', 'Your campaign has been created successfully!')
    router.push('/campaigns')
  } catch (error: any) {
    notificationStore.error('Creation Failed', error.message || 'Failed to create campaign')
  } finally {
    isSubmitting.value = false
  }
}
</script>