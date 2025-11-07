<template>
  <UiModal
    :model-value="show"
    title="Make a Donation"
    size="md"
    @update:model-value="handleClose"
  >
    <template #header>
      <div>
        <h3 class="text-lg font-semibold text-surface-900">Make a Donation</h3>
        <p class="text-sm text-surface-600 mt-1">{{ campaign.title }}</p>
      </div>
    </template>

    <form @submit.prevent="handleSubmit">
              <!-- Campaign Progress -->
              <div class="mb-6">
                <div class="flex items-center justify-between text-sm mb-2">
                  <span class="font-medium text-surface-900">
                    ${{ campaign.raised.toLocaleString() }} raised
                  </span>
                  <span class="text-surface-500">
                    {{ progressPercentage }}% of ${{ campaign.goal.toLocaleString() }}
                  </span>
                </div>
                <UiProgress
                  :value="campaign.raised"
                  :max="campaign.goal"
                  variant="brand"
                  :height="8"
                />
              </div>

              <!-- Quick Amount Buttons -->
              <div class="mb-6">
                <label class="block text-sm font-medium text-surface-700 mb-3">
                  Quick amounts
                </label>
                <div class="grid grid-cols-4 gap-2">
                  <button
                    v-for="amount in quickAmounts"
                    :key="amount"
                    type="button"
                    :class="[
                      'p-3 text-sm font-medium rounded-lg border transition-all',
                      form.formData.amount === amount
                        ? 'border-brand-500 bg-brand-50 text-brand-700'
                        : 'border-surface-300 hover:border-surface-400 text-surface-700'
                    ]"
                    @click="form.formData.amount = amount"
                  >
                    ${{ amount }}
                  </button>
                </div>
              </div>

              <!-- Custom Amount -->
              <div class="mb-6">
                <UiInput
                  v-bind="form.getFieldProps('amount')"
                  label="Amount"
                  type="number"
                  placeholder="Enter custom amount"
                  prefix-icon="dollar_sign"
                  min="1"
                  step="1"
                  required
                />
              </div>

              <!-- Payment Method -->
              <div class="mb-6">
                <label class="block text-sm font-medium text-surface-700 mb-3">
                  Payment method
                </label>
                <div class="space-y-2">
                  <label class="flex items-center p-3 border border-surface-300 rounded-lg hover:border-surface-400 cursor-pointer">
                    <input
                      v-model="form.formData.paymentMethod"
                      type="radio"
                      value="card"
                      class="w-4 h-4 text-brand-600 border-surface-300 focus:ring-brand-500"
                    />
                    <div class="ml-3 flex items-center">
                      <svg class="w-8 h-5 mr-3" viewBox="0 0 32 20" fill="currentColor">
                        <rect width="32" height="20" rx="4" class="text-surface-400" />
                        <rect x="2" y="4" width="28" height="2" class="text-white" />
                        <rect x="2" y="10" width="8" height="2" class="text-white" />
                      </svg>
                      <span class="text-sm font-medium">Credit/Debit Card</span>
                    </div>
                  </label>
                  
                  <label class="flex items-center p-3 border border-surface-300 rounded-lg hover:border-surface-400 cursor-pointer">
                    <input
                      v-model="form.formData.paymentMethod"
                      type="radio"
                      value="payroll"
                      class="w-4 h-4 text-brand-600 border-surface-300 focus:ring-brand-500"
                    />
                    <div class="ml-3 flex items-center">
                      <div class="w-8 h-5 bg-brand-100 rounded mr-3 flex items-center justify-center">
                        <UiIcon name="dollar_sign" :size="12" class="text-brand-600" />
                      </div>
                      <div>
                        <span class="text-sm font-medium">Payroll Deduction</span>
                        <p class="text-xs text-surface-500">Deduct from next paycheck</p>
                      </div>
                    </div>
                  </label>
                </div>
              </div>

              <!-- Anonymous Option -->
              <div class="mb-6">
                <label class="flex items-center">
                  <input
                    v-model="form.formData.anonymous"
                    type="checkbox"
                    class="w-4 h-4 text-brand-600 border-surface-300 rounded focus:ring-brand-500"
                  />
                  <span class="ml-2 text-sm text-surface-700">
                    Make this donation anonymous
                  </span>
                </label>
              </div>

              <!-- Message -->
              <div class="mb-6">
                <label class="block text-sm font-medium text-surface-700 mb-2">
                  Message (optional)
                </label>
                <textarea
                  v-model="form.formData.message"
                  rows="3"
                  class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                  placeholder="Leave an encouraging message for other supporters..."
                ></textarea>
              </div>

              <!-- Company Matching Info -->
              <div class="mb-6 p-4 bg-success-50 rounded-lg border border-success-200">
                <div class="flex items-start">
                  <UiIcon name="heart" :size="20" class="text-success-600 mt-0.5 mr-3" />
                  <div>
                    <p class="text-sm font-medium text-success-800">Company Matching</p>
                    <p class="text-xs text-success-700 mt-1">
                      ACME Corp will match your donation up to ${{ form.formData.amount * 2 }}, 
                      doubling your impact!
                    </p>
                  </div>
                </div>
              </div>

              <!-- Security Note -->
              <p class="text-xs text-surface-500 text-center mt-4">
                🔒 Your payment information is secure and encrypted
              </p>
            </form>

    <template #footer>
      <UiButton variant="ghost" @click="handleClose">
        Cancel
      </UiButton>
      <UiButton
        variant="primary"
        :loading="form.isSubmitting"
        :disabled="!form.isValid"
        @click="handleSubmit"
      >
        Donate ${{ form.formData.amount || 0 }}
      </UiButton>
    </template>
  </UiModal>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useForm } from '@/composables/useForm'
import { useNotificationStore } from '@/stores/notification'
import UiIcon from '../ui/UiIcon.vue'
import UiInput from '../ui/UiInput.vue'
import UiButton from '../ui/UiButton.vue'
import UiModal from '../ui/UiModal.vue'
import UiProgress from '../ui/UiProgress.vue'

export interface DonationModalProps {
  campaign: any
  show: boolean
}

const props = defineProps<DonationModalProps>()

const emit = defineEmits<{
  close: []
  success: [donation: any]
}>()

const notificationStore = useNotificationStore()

const quickAmounts = [25, 50, 100, 250]

const form = useForm(
  {
    amount: 50,
    paymentMethod: 'card',
    anonymous: false,
    message: ''
  },
  {
    amount: {
      rules: [
        { required: true, message: 'Amount is required' },
        {
          custom: (value) => {
            if (value < 1) return 'Minimum donation is $1'
            if (value > 10000) return 'Maximum donation is $10,000'
            return null
          }
        }
      ]
    }
  }
)

const progressPercentage = computed(() => {
  return Math.round((props.campaign.raised / props.campaign.goal) * 100)
})

const handleClose = () => {
  emit('close')
}

const handleSubmit = form.handleSubmit(async (data) => {
  try {
    // Simulate payment processing
    await new Promise(resolve => setTimeout(resolve, 2000))
    
    const donation = {
      campaignId: props.campaign.id,
      amount: data.amount,
      paymentMethod: data.paymentMethod,
      anonymous: data.anonymous,
      message: data.message,
      timestamp: new Date().toISOString()
    }
    
    emit('success', donation)
    handleClose()
  } catch (error) {
    notificationStore.error('Donation Failed', 'There was an error processing your donation. Please try again.')
  }
})
</script>