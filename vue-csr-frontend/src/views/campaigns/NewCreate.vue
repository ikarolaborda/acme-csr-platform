<template>
  <AppLayout
    page-title="Create Campaign"
    page-description="Start a new CSR initiative and rally your colleagues around a meaningful cause"
  >
    <div class="max-w-4xl mx-auto">
      <!-- Progress Steps -->
      <div class="mb-8">
        <div class="flex items-center justify-center space-x-8">
          <div
            v-for="(step, index) in steps"
            :key="step.id"
            class="flex items-center"
          >
            <div class="flex items-center">
              <div
                :class="[
                  'flex items-center justify-center w-10 h-10 rounded-full border-2 transition-all',
                  currentStep >= index + 1
                    ? 'border-brand-500 bg-brand-500 text-white'
                    : 'border-surface-300 bg-white text-surface-500'
                ]"
              >
                <UiIcon v-if="currentStep > index + 1" name="check" :size="20" />
                <span v-else class="text-sm font-medium">{{ index + 1 }}</span>
              </div>
              <div class="ml-3">
                <p
                  :class="[
                    'text-sm font-medium',
                    currentStep >= index + 1 ? 'text-surface-900' : 'text-surface-500'
                  ]"
                >
                  {{ step.title }}
                </p>
              </div>
            </div>
            <div
              v-if="index < steps.length - 1"
              :class="[
                'w-16 h-0.5 ml-8',
                currentStep > index + 1 ? 'bg-brand-500' : 'bg-surface-300'
              ]"
            ></div>
          </div>
        </div>
      </div>

      <!-- Form Steps -->
      <UiCard padding="xl">
        <form @submit.prevent="handleSubmit">
          <!-- Step 1: Basic Information -->
          <div v-if="currentStep === 1" class="space-y-6">
            <div>
              <h3 class="text-lg font-semibold text-surface-900 mb-4">Campaign Details</h3>
              
              <div class="space-y-6">
                <!-- Title -->
                <UiInput
                  v-model="form.formData.title"
                  label="Campaign Title"
                  placeholder="Enter a compelling title for your campaign"
                  :error="hasAttemptedSubmit ? form.errors.title : undefined"
                  required
                  size="lg"
                  hint="Choose a clear, inspiring title that describes your cause"
                  @blur="form.touch('title'); form.validate('title')"
                  @input="form.setField('title', ($event.target as HTMLInputElement).value); form.validate('title')"
                />

                <!-- Description -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Description *
                  </label>
                  <textarea
                    v-model="form.formData.description"
                    rows="4"
                    :class="[
                      'w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-brand-500/20 text-sm transition-colors',
                      hasAttemptedSubmit && form.errors.description
                        ? 'border-error-500 focus:border-error-500'
                        : 'border-surface-300 focus:border-brand-500'
                    ]"
                    placeholder="Describe your campaign, its goals, and the impact it will make..."
                    required
                    @blur="form.touch('description'); form.validate('description')"
                    @input="form.setField('description', ($event.target as HTMLTextAreaElement).value); form.validate('description')"
                  ></textarea>
                  <div class="flex justify-between items-center mt-1">
                    <p class="text-xs text-surface-500">
                      Explain why this cause matters and how donations will be used (min. 50 characters)
                    </p>
                    <p class="text-xs" :class="form.formData.description.length >= 50 ? 'text-success-600' : 'text-surface-400'">
                      {{ form.formData.description.length }}/50
                    </p>
                  </div>
                  <p v-if="hasAttemptedSubmit && form.errors.description" class="text-error-600 text-sm mt-1">
                    {{ form.errors.description }}
                  </p>
                </div>

                <!-- Category -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Category *
                  </label>
                  <select
                    v-model="form.formData.category"
                    :class="[
                      'w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-brand-500/20 text-sm transition-colors',
                      hasAttemptedSubmit && form.errors.category
                        ? 'border-error-500 focus:border-error-500'
                        : 'border-surface-300 focus:border-brand-500'
                    ]"
                    required
                    @blur="form.touch('category'); form.validate('category')"
                    @change="form.setField('category', ($event.target as HTMLSelectElement).value); form.validate('category')"
                  >
                    <option value="">Select a category</option>
                    <option value="Environment">Environment & Sustainability</option>
                    <option value="Education">Education & Learning</option>
                    <option value="Community">Community Development</option>
                    <option value="Health">Health & Wellness</option>
                    <option value="Emergency">Emergency Relief</option>
                    <option value="Social">Social Justice</option>
                    <option value="Animals">Animal Welfare</option>
                    <option value="Arts">Arts & Culture</option>
                  </select>
                  <p v-if="hasAttemptedSubmit && form.errors.category" class="text-error-600 text-sm mt-1">
                    {{ form.errors.category }}
                  </p>
                </div>

                <!-- Tags -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Tags
                  </label>
                  <div class="flex flex-wrap gap-2 mb-2">
                    <span
                      v-for="tag in form.formData.tags"
                      :key="tag"
                      class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-brand-100 text-brand-700"
                    >
                      {{ tag }}
                      <button
                        type="button"
                        @click="removeTag(tag)"
                        class="ml-1 hover:text-brand-900"
                      >
                        <UiIcon name="x" :size="12" />
                      </button>
                    </span>
                  </div>
                  <div class="flex space-x-2">
                    <UiInput
                      v-model="newTag"
                      placeholder="Add tags (e.g., local, urgent, education)"
                      size="sm"
                      @keydown.enter.prevent="addTag"
                    />
                    <UiButton
                      type="button"
                      variant="secondary"
                      size="sm"
                      @click="addTag"
                    >
                      Add
                    </UiButton>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 2: Goals & Timeline -->
          <div v-if="currentStep === 2" class="space-y-6">
            <div>
              <h3 class="text-lg font-semibold text-surface-900 mb-4">Goals & Timeline</h3>
              
              <div class="space-y-6">
                <!-- Funding Goal -->
                <UiInput
                  v-bind="form.getFieldProps('goal')"
                  label="Funding Goal"
                  type="number"
                  placeholder="25000"
                  prefix-icon="dollar_sign"
                  required
                  size="lg"
                  min="100"
                  step="50"
                  hint="Set a realistic goal based on your cause and expected participation"
                />

                <!-- End Date -->
                <UiInput
                  v-bind="form.getFieldProps('endDate')"
                  label="Campaign End Date"
                  type="date"
                  required
                  size="lg"
                  :min="minDate"
                  hint="Campaigns typically run for 30-90 days for optimal engagement"
                />

                <!-- Beneficiary -->
                <UiInput
                  v-bind="form.getFieldProps('beneficiary')"
                  label="Beneficiary Organization"
                  placeholder="e.g., Local Food Bank, Red Cross, etc."
                  required
                  size="lg"
                  hint="Who will receive the funds? Provide the official organization name"
                />

                <!-- Expected Impact -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Expected Impact
                  </label>
                  <textarea
                    v-model="form.formData.expectedImpact"
                    rows="3"
                    class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                    placeholder="Describe the specific impact your campaign will have..."
                  ></textarea>
                  <p class="text-xs text-surface-500 mt-1">
                    e.g., "Will provide clean water for 500 families" or "Fund 50 scholarships"
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 3: Media & Details -->
          <div v-if="currentStep === 3" class="space-y-6">
            <div>
              <h3 class="text-lg font-semibold text-surface-900 mb-4">Media & Additional Details</h3>
              
              <div class="space-y-6">
                <!-- Image Upload -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Campaign Image
                  </label>
                  <div class="border-2 border-dashed border-surface-300 rounded-lg p-6 text-center hover:border-surface-400 transition-colors cursor-pointer" @click="triggerFileInput">
                    <div v-if="!form.formData.imagePreview" class="space-y-2">
                      <UiIcon name="upload" :size="48" class="text-surface-400 mx-auto" />
                      <div>
                        <p class="text-sm text-surface-600">
                          <button type="button" class="text-brand-600 hover:text-brand-700 font-medium" @click.stop="triggerFileInput">
                            Click to upload
                          </button>
                          or drag and drop
                        </p>
                        <p class="text-xs text-surface-500">PNG, JPG up to 5MB</p>
                      </div>
                    </div>
                    <div v-else class="space-y-4">
                      <img
                        :src="form.formData.imagePreview"
                        alt="Campaign preview"
                        class="max-w-full h-48 object-cover rounded-lg mx-auto"
                      />
                      <UiButton
                        type="button"
                        variant="secondary"
                        size="sm"
                        @click="removeImage"
                      >
                        Remove Image
                      </UiButton>
                    </div>
                    <input
                      type="file"
                      accept="image/*"
                      class="hidden"
                      @change="handleImageUpload"
                      ref="imageInput"
                    />
                  </div>
                </div>

                <!-- Additional Resources -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Additional Resources (Optional)
                  </label>
                  <textarea
                    v-model="form.formData.additionalResources"
                    rows="3"
                    class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                    placeholder="Links to websites, documents, or other resources that provide more information..."
                  ></textarea>
                </div>

                <!-- Contact Information -->
                <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                  <UiInput
                    v-model="form.formData.contactEmail"
                    label="Contact Email"
                    type="email"
                    placeholder="campaign.contact@company.com"
                    size="lg"
                    hint="For questions about this campaign"
                    :error="hasAttemptedSubmit ? form.errors.contactEmail : undefined"
                    required
                    @blur="form.touch('contactEmail'); form.validate('contactEmail')"
                    @input="form.setField('contactEmail', ($event.target as HTMLInputElement).value); form.validate('contactEmail')"
                  />
                  
                  <UiInput
                    v-model="form.formData.contactPhone"
                    label="Contact Phone (Optional)"
                    type="tel"
                    placeholder="+1 (555) 123-4567"
                    size="lg"
                    @input="form.setField('contactPhone', ($event.target as HTMLInputElement).value)"
                  />
                </div>

                <!-- Team Members -->
                <div>
                  <label class="block text-sm font-medium text-surface-700 mb-2">
                    Team Members (Optional)
                  </label>
                  <p class="text-xs text-surface-500 mb-3">
                    Add colleagues who will help manage this campaign
                  </p>
                  <div class="space-y-2">
                    <div
                      v-for="(member, index) in form.formData.teamMembers"
                      :key="index"
                      class="flex items-center space-x-2"
                    >
                      <UiInput
                        v-model="member.email"
                        placeholder="colleague@company.com"
                        type="email"
                        size="sm"
                        class="flex-1"
                      />
                      <UiButton
                        type="button"
                        variant="ghost"
                        size="sm"
                        icon="x"
                        @click="removeTeamMember(index)"
                      />
                    </div>
                    <UiButton
                      type="button"
                      variant="secondary"
                      size="sm"
                      icon="plus"
                      @click="addTeamMember"
                    >
                      Add Team Member
                    </UiButton>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Navigation Buttons -->
          <div class="flex items-center justify-between pt-6 border-t border-surface-200 mt-8">
            <UiButton
              v-if="currentStep > 1"
              type="button"
              variant="secondary"
              @click="previousStep"
            >
              Previous
            </UiButton>
            <div v-else></div>

            <div class="flex items-center space-x-3">
              <UiButton
                type="button"
                variant="ghost"
                tag="router-link"
                to="/campaigns"
              >
                Cancel
              </UiButton>
              
              <UiButton
                v-if="currentStep < steps.length"
                type="button"
                variant="primary"
                @click="nextStep"
                :disabled="!isCurrentStepValid"
              >
                Next Step
              </UiButton>
              
              <UiButton
                v-else
                type="submit"
                variant="primary"
                :loading="isSubmitting"
                :disabled="!isCurrentStepValid"
              >
                Create Campaign
              </UiButton>
            </div>
          </div>
        </form>
      </UiCard>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import { useForm } from '@/composables/useForm'
import { useCampaigns } from '@/composables/useCampaigns'
import AppLayout from '@/components/layout/AppLayout.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()
const { createCampaign } = useCampaigns()

const currentStep = ref(1)
const newTag = ref('')
const imageInput = ref<HTMLInputElement>()
const isSubmitting = ref(false)

// Track if the form has been submitted/validated at least once
const hasAttemptedSubmit = ref(false)

const steps = [
  { id: 1, title: 'Campaign Details' },
  { id: 2, title: 'Goals & Timeline' },
  { id: 3, title: 'Media & Details' }
]

const form = useForm(
  {
    title: '',
    description: '',
    category: '',
    tags: [],
    goal: '',
    endDate: '',
    beneficiary: '',
    expectedImpact: '',
    imagePreview: '',
    additionalResources: '',
    contactEmail: authStore.user?.email || '',
    contactPhone: '',
    teamMembers: []
  },
  {
    title: {
      rules: [
        { required: true, message: 'Campaign title is required' },
        { minLength: 10, message: 'Title must be at least 10 characters' },
        { maxLength: 100, message: 'Title must be less than 100 characters' }
      ]
    },
    description: {
      rules: [
        { required: true, message: 'Campaign description is required' },
        { minLength: 50, message: 'Description must be at least 50 characters' }
      ]
    },
    category: {
      rules: [
        { required: true, message: 'Please select a category' }
      ]
    },
    goal: {
      rules: [
        { required: true, message: 'Funding goal is required' },
        {
          custom: (value) => {
            if (!value || value === '') return null // Required validation handles empty
            const num = parseInt(value.toString())
            if (isNaN(num)) return 'Please enter a valid number'
            if (num < 100) return 'Minimum goal is $100'
            if (num > 1000000) return 'Maximum goal is $1,000,000'
            return null
          }
        }
      ]
    },
    endDate: {
      rules: [
        { required: true, message: 'End date is required' },
        {
          custom: (value) => {
            if (!value || value === '') return null // Required validation handles empty
            const endDate = new Date(value)
            if (isNaN(endDate.getTime())) return 'Please enter a valid date'
            const today = new Date()
            today.setHours(0, 0, 0, 0) // Reset time to start of day
            const minDate = new Date(today.getTime() + 7 * 24 * 60 * 60 * 1000) // 7 days from now
            const maxDate = new Date(today.getTime() + 365 * 24 * 60 * 60 * 1000) // 1 year from now
            
            if (endDate < minDate) return 'Campaign must run for at least 7 days'
            if (endDate > maxDate) return 'Campaign cannot run for more than 1 year'
            return null
          }
        }
      ]
    },
    beneficiary: {
      rules: [
        { required: true, message: 'Beneficiary organization is required' }
      ]
    },
    contactEmail: {
      immediate: true,
      rules: [
        { required: true, message: 'Contact email is required' },
        { email: true, message: 'Please enter a valid email address' }
      ]
    }
  }
)

const minDate = computed(() => {
  const today = new Date()
  const minDate = new Date(today.getTime() + 7 * 24 * 60 * 60 * 1000)
  return minDate.toISOString().split('T')[0]
})

const isCurrentStepValid = computed(() => {
  switch (currentStep.value) {
    case 1:
      // Check if fields are filled and meet minimum requirements
      const hasTitle = form.formData.title && form.formData.title.trim().length >= 10
      const hasDescription = form.formData.description && form.formData.description.trim().length >= 50
      const hasCategory = !!form.formData.category
      // Also check if there are no validation errors for these fields
      const noErrors = !form.errors.title && !form.errors.description && !form.errors.category
      return hasTitle && hasDescription && hasCategory && noErrors
    case 2:
      const goalNum = form.formData.goal ? parseInt(form.formData.goal.toString()) : 0
      const hasGoal = goalNum >= 100 && goalNum <= 1000000
      const hasEndDate = !!form.formData.endDate
      const hasBeneficiary = !!form.formData.beneficiary && form.formData.beneficiary.trim().length > 0
      const noErrors2 = !form.errors.goal && !form.errors.endDate && !form.errors.beneficiary
      return hasGoal && hasEndDate && hasBeneficiary && noErrors2
    case 3:
      const hasEmail = !!form.formData.contactEmail && form.formData.contactEmail.trim().length > 0
      const emailValid = form.formData.contactEmail ? /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.formData.contactEmail) : false
      const noErrors3 = !form.errors.contactEmail
      return hasEmail && emailValid && noErrors3
    default:
      return false
  }
})

// Methods
const nextStep = () => {
  hasAttemptedSubmit.value = true
  
  // Validate current step fields before proceeding
  let stepFields: string[] = []
  switch (currentStep.value) {
    case 1:
      stepFields = ['title', 'description', 'category']
      break
    case 2:
      stepFields = ['goal', 'endDate', 'beneficiary']
      break
    case 3:
      stepFields = ['contactEmail']
      break
  }
  
  // Validate all fields for current step
  let isValid = true
  stepFields.forEach(field => {
    form.touch(field)
    if (!form.validate(field)) {
      isValid = false
    }
  })
  
  if (isValid && currentStep.value < steps.length) {
    currentStep.value++
    hasAttemptedSubmit.value = false // Reset for next step
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

const addTag = () => {
  if (newTag.value && !form.formData.tags.includes(newTag.value)) {
    form.formData.tags.push(newTag.value.trim())
    newTag.value = ''
  }
}

const removeTag = (tag: string) => {
  const index = form.formData.tags.indexOf(tag)
  if (index > -1) {
    form.formData.tags.splice(index, 1)
  }
}

const handleImageUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) {
    if (file.size > 5 * 1024 * 1024) { // 5MB limit
      notificationStore.error('File too large', 'Please choose an image under 5MB')
      return
    }
    
    const reader = new FileReader()
    reader.onload = (e) => {
      form.formData.imagePreview = e.target?.result as string
    }
    reader.readAsDataURL(file)
  }
}

const removeImage = () => {
  form.formData.imagePreview = ''
  if (imageInput.value) {
    imageInput.value.value = ''
  }
}

const triggerFileInput = () => {
  imageInput.value?.click()
}

const addTeamMember = () => {
  form.formData.teamMembers.push({ email: '' })
}

const removeTeamMember = (index: number) => {
  form.formData.teamMembers.splice(index, 1)
}

const handleSubmit = async () => {
  // Only validate current step before submitting
  if (!isCurrentStepValid.value) {
    notificationStore.error('Validation Error', 'Please fill in all required fields correctly.')
    return
  }

  isSubmitting.value = true
  
  try {
    // Prepare campaign data for API (convert field names to match backend expectations)
    const campaignData = {
      title: form.formData.title,
      description: form.formData.description,
      category: form.formData.category.toLowerCase().replace(' & ', '_').replace(' ', '_'),
      goal_amount: parseInt(form.formData.goal.toString()),
      currency: 'USD',
      end_date: form.formData.endDate,
      tags: form.formData.tags,
      images: form.formData.imagePreview ? [form.formData.imagePreview] : []
    }
    
    // Call the API to create the campaign
    await createCampaign(campaignData)
    
    // Success notification is handled by useCampaigns composable
    router.push('/campaigns')
  } catch (error: any) {
    // Error notification is handled by useCampaigns composable
    console.error('Failed to create campaign:', error)
  } finally {
    isSubmitting.value = false
  }
}

// Watch for step changes - validate email when entering step 3
watch(currentStep, (newStep) => {
  if (newStep === 3 && form.formData.contactEmail) {
    // Validate the pre-filled email when entering step 3
    nextTick(() => {
      form.touch('contactEmail')
      form.validate('contactEmail')
    })
  }
})

onMounted(() => {
  // Set default contact email to user's email
  if (authStore.user?.email && !form.formData.contactEmail) {
    form.formData.contactEmail = authStore.user.email
  }
})
</script>