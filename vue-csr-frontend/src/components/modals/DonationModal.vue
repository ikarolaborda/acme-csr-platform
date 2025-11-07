<template>
  <teleport to="body">
    <Transition name="modal">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-50 overflow-y-auto"
        @click.self="close"
      >
        <div class="flex min-h-full items-center justify-center p-4">
          <!-- Backdrop -->
          <div
            class="fixed inset-0 bg-surface-900/50 backdrop-blur-sm transition-opacity"
            @click="close"
          ></div>
          
          <!-- Modal Content -->
          <div
            class="relative bg-white rounded-2xl shadow-2xl max-w-md w-full p-6 transform transition-all"
            @click.stop
          >
            <!-- Close Button -->
            <button
              @click="close"
              class="absolute top-4 right-4 p-2 rounded-lg text-surface-500 hover:text-surface-700 hover:bg-surface-100 transition-colors"
            >
              <UiIcon name="x" :size="20" />
            </button>
            
            <!-- Header -->
            <div class="mb-6">
              <h2 class="text-2xl font-bold text-surface-900 mb-2">
                Make a Donation
              </h2>
              <p class="text-surface-600">
                Supporting: <span class="font-medium text-surface-900">{{ campaign?.title }}</span>
              </p>
            </div>
            
            <!-- Campaign Progress -->
            <div v-if="campaign" class="mb-6 p-4 bg-surface-50 rounded-lg">
              <div class="flex justify-between text-sm mb-2">
                <span class="font-medium text-surface-700">Campaign Progress</span>
                <span class="text-surface-600">{{ progressPercentage }}%</span>
              </div>
              <UiProgress
                :value="campaign.raised"
                :max="campaign.goal"
                variant="brand"
                :height="6"
              />
              <div class="flex justify-between text-xs text-surface-500 mt-2">
                <span>${{ campaign.raised.toLocaleString() }} raised</span>
                <span>Goal: ${{ campaign.goal.toLocaleString() }}</span>
              </div>
            </div>
            
            <!-- Donation Form -->
            <form @submit.prevent="handleSubmit">
              <div class="space-y-4">
                <!-- Amount Selection -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-3">
                    Select Amount
                  </label>
                  <div class="grid grid-cols-3 gap-2 mb-3">
                    <button
                      v-for="preset in presetAmounts"
                      :key="preset"
                      type="button"
                      @click="amount = preset"
                      :class="[
                        'px-4 py-3 rounded-lg font-medium text-sm transition-all',
                        amount === preset
                          ? 'bg-brand-500 text-white'
                          : 'bg-surface-100 text-surface-700 hover:bg-surface-200'
                      ]"
                    >
                      ${{ preset }}
                    </button>
                  </div>
                  
                  <!-- Custom Amount -->
                  <UiInput
                    v-model="amount"
                    type="number"
                    placeholder="Enter custom amount"
                    prefix-icon="dollar_sign"
                    min="1"
                    step="1"
                  />
                </div>
                
                <!-- Message -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Message (Optional)
                  </label>
                  <textarea
                    v-model="message"
                    rows="3"
                    class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                    placeholder="Leave a message of support..."
                  ></textarea>
                </div>
                
                <!-- Anonymous Donation -->
                <div class="flex items-center">
                  <input
                    id="anonymous"
                    v-model="isAnonymous"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <label for="anonymous" class="ml-2 text-sm text-surface-700">
                    Make this donation anonymous
                  </label>
                </div>
              </div>
              
              <!-- Action Buttons -->
              <div class="flex space-x-3 mt-6">
                <UiButton
                  type="button"
                  variant="secondary"
                  class="flex-1"
                  @click="close"
                >
                  Cancel
                </UiButton>
                <UiButton
                  type="submit"
                  variant="primary"
                  class="flex-1"
                  :loading="isSubmitting"
                  :disabled="!amount || amount < 1"
                >
                  Donate ${{ amount || 0 }}
                </UiButton>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Transition>
  </teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useNotificationStore } from '@/stores/notification'
import { api } from '@/api/client'
import UiIcon from '../ui/UiIcon.vue'
import UiButton from '../ui/UiButton.vue'
import UiInput from '../ui/UiInput.vue'
import UiProgress from '../ui/UiProgress.vue'

interface Campaign {
  id: number
  title: string
  goal: number
  raised: number
  [key: string]: any
}

interface DonationModalProps {
  isOpen: boolean
  campaign: Campaign | null
}

const props = defineProps<DonationModalProps>()
const emit = defineEmits<{
  close: []
  success: [donation: any]
}>()

const notificationStore = useNotificationStore()

// Form state
const amount = ref<number | null>(null)
const message = ref('')
const isAnonymous = ref(false)
const isSubmitting = ref(false)

// Preset amounts
const presetAmounts = [25, 50, 100, 250, 500, 1000]

// Computed
const progressPercentage = computed(() => {
  if (!props.campaign) return 0
  return Math.round((props.campaign.raised / props.campaign.goal) * 100)
})

// Methods
const close = () => {
  if (!isSubmitting.value) {
    emit('close')
  }
}

const handleSubmit = async () => {
  if (!props.campaign || !amount.value || amount.value < 1) return
  
  try {
    isSubmitting.value = true
    
    // Make actual API call to create donation
    const response = await api.post('/donations', {
      campaign_id: props.campaign.id,
      amount: amount.value,
      currency: 'USD',
      message: message.value || undefined,
      is_anonymous: isAnonymous.value,
      payment_token: 'mock_token_' + Date.now() // In production, this would come from payment processor
    })
    
    const donation = {
      id: response.data.id || response.data.donation_id || Date.now(),
      campaignId: props.campaign.id,
      amount: amount.value,
      message: message.value,
      isAnonymous: isAnonymous.value,
      createdAt: response.data.created_at || new Date().toISOString()
    }
    
    notificationStore.success('Donation Successful', `Thank you for donating $${amount.value} to ${props.campaign.title}!`)
    
    emit('success', donation)
    resetForm()
    close()
  } catch (error: any) {
    console.error('Donation error:', error)
    notificationStore.error('Donation Failed', error.response?.data?.error || error.message || 'Failed to process donation')
  } finally {
    isSubmitting.value = false
  }
}

const resetForm = () => {
  amount.value = null
  message.value = ''
  isAnonymous.value = false
}

// Reset form when modal opens/closes
watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    resetForm()
  }
})
</script>

<style scoped>
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.3s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-active .relative,
.modal-leave-active .relative {
  transition: all 0.3s ease;
}

.modal-enter-from .relative,
.modal-leave-to .relative {
  transform: scale(0.95) translateY(20px);
  opacity: 0;
}
</style>

