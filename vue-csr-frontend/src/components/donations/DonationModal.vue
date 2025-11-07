<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto">
        <!-- Backdrop -->
        <div 
          class="fixed inset-0 bg-black bg-opacity-50 transition-opacity"
          @click="close"
        ></div>
        
        <!-- Modal -->
        <div class="flex min-h-full items-center justify-center p-4">
          <div class="relative w-full max-w-md transform overflow-hidden rounded-2xl bg-white shadow-2xl transition-all animate-scale-in">
            <!-- Header -->
            <div class="px-6 py-4 border-b border-surface-200">
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-semibold text-surface-900">
                  Support {{ campaign.title }}
                </h3>
                <button
                  @click="close"
                  class="text-surface-400 hover:text-surface-600 transition-colors"
                >
                  <UiIcon name="x" :size="20" />
                </button>
              </div>
            </div>
            
            <!-- Content -->
            <div class="px-6 py-6">
              <!-- Campaign Info -->
              <div class="mb-6 p-4 bg-surface-50 rounded-lg">
                <h4 class="font-medium text-surface-900 mb-1">{{ campaign.title }}</h4>
                <p class="text-sm text-surface-600 mb-3">{{ campaign.description }}</p>
                
                <!-- Progress -->
                <div class="space-y-2">
                  <div class="flex justify-between text-sm">
                    <span>${{ campaign.raised?.toLocaleString() || 0 }} raised</span>
                    <span>{{ progressPercentage }}% of ${{ campaign.goal_amount?.toLocaleString() || 0 }}</span>
                  </div>
                  <div class="w-full bg-surface-200 rounded-full h-2">
                    <div
                      class="bg-gradient-to-r from-brand-500 to-brand-400 h-2 rounded-full transition-all"
                      :style="{ width: `${Math.min(progressPercentage, 100)}%` }"
                    ></div>
                  </div>
                </div>
              </div>
              
              <!-- Donation Form -->
              <form @submit.prevent="handleSubmit" class="space-y-4">
                <!-- Amount Selection -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-3">
                    Donation Amount
                  </label>
                  
                  <!-- Quick Amount Buttons -->
                  <div class="grid grid-cols-3 gap-2 mb-3">
                    <button
                      v-for="amount in quickAmounts"
                      :key="amount"
                      type="button"
                      @click="selectAmount(amount)"
                      :class="[
                        'py-2 px-4 rounded-lg border transition-all text-sm font-medium',
                        form.formData.amount === amount
                          ? 'border-brand-500 bg-brand-50 text-brand-700'
                          : 'border-surface-300 hover:border-surface-400 text-surface-700'
                      ]"
                    >
                      ${{ amount }}
                    </button>
                  </div>
                  
                  <!-- Custom Amount -->
                  <UiInput
                    v-bind="form.getFieldProps('amount')"
                    type="number"
                    placeholder="Enter custom amount"
                    prefix-icon="dollar_sign"
                    min="1"
                    step="0.01"
                  />
                </div>
                
                <!-- Message -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Message (Optional)
                  </label>
                  <textarea
                    v-model="form.formData.message"
                    placeholder="Leave an encouraging message for the campaign..."
                    rows="3"
                    class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:ring-2 focus:ring-brand-500/20 focus:border-brand-500 resize-none"
                  ></textarea>
                </div>
                
                <!-- Payment Method -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Payment Method
                  </label>
                  <select
                    v-model="form.formData.payment_method"
                    class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:ring-2 focus:ring-brand-500/20 focus:border-brand-500"
                  >
                    <option value="credit_card">Credit Card</option>
                    <option value="debit_card">Debit Card</option>
                    <option value="paypal">PayPal</option>
                    <option value="mock">Mock Payment (Demo)</option>
                  </select>
                </div>
                
                <!-- Anonymous Option -->
                <div class="flex items-center">
                  <input
                    id="anonymous"
                    v-model="form.formData.is_anonymous"
                    type="checkbox"
                    class="h-4 w-4 text-brand-600 focus:ring-brand-500 border-surface-300 rounded"
                  />
                  <label for="anonymous" class="ml-2 text-sm text-surface-700">
                    Make this donation anonymous
                  </label>
                </div>
                
                <!-- Actions -->
                <div class="flex space-x-3 pt-4">
                  <UiButton
                    type="button"
                    variant="ghost"
                    @click="close"
                    class="flex-1"
                  >
                    Cancel
                  </UiButton>
                  <UiButton
                    type="submit"
                    variant="primary"
                    :loading="isSubmitting"
                    :disabled="!form.isValid || isSubmitting"
                    class="flex-1"
                  >
                    Donate ${{ form.formData.amount || 0 }}
                  </UiButton>
                </div>
              </form>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { donationAPI } from '@/services/api'
import { useNotificationStore } from '@/stores/notification'
import { useForm } from '@/composables/useForm'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

export interface Campaign {
  id: string
  title: string
  description: string
  goal_amount: number
  raised?: number
}

export interface DonationModalProps {
  isOpen: boolean
  campaign: Campaign
}

const props = defineProps<DonationModalProps>()

const emit = defineEmits<{
  close: []
  success: [donation: any]
}>()

const notificationStore = useNotificationStore()
const isSubmitting = ref(false)

const quickAmounts = [25, 50, 100]

const progressPercentage = computed(() => {
  if (!props.campaign.raised || !props.campaign.goal_amount) return 0
  return Math.round((props.campaign.raised / props.campaign.goal_amount) * 100)
})

const form = useForm(
  {
    amount: 0,
    message: '',
    payment_method: 'mock',
    is_anonymous: false
  },
  {
    amount: {
      rules: [
        { required: true, message: 'Amount is required' },
        { 
          custom: (value) => {
            if (value <= 0) return 'Amount must be greater than 0'
            if (value > 10000) return 'Amount cannot exceed $10,000'
            return null
          }
        }
      ]
    }
  }
)

const selectAmount = (amount: number) => {
  form.setField('amount', amount)
}

const handleSubmit = async () => {
  isSubmitting.value = true
  
  try {
    const donationData = {
      campaign_id: props.campaign.id,
      amount: form.formData.amount,
      currency: 'USD',
      payment_method: form.formData.payment_method,
      message: form.formData.message || undefined,
      is_anonymous: form.formData.is_anonymous
    }
    
    const donation = await donationAPI.create(donationData)
    
    notificationStore.success(
      'Donation Successful!',
      `Thank you for your $${form.formData.amount} donation to ${props.campaign.title}`
    )
    
    emit('success', donation)
    close()
  } catch (error: any) {
    notificationStore.error(
      'Donation Failed',
      error.response?.data?.error || 'Failed to process donation'
    )
  } finally {
    isSubmitting.value = false
  }
}

const close = () => {
  emit('close')
  form.reset()
}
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
</style>