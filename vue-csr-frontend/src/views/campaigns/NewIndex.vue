<template>
  <AppLayout
    page-title="Campaigns"
    page-description="Support meaningful causes and make a difference in your community"
  >
    <template #actions>
      <div class="flex items-center space-x-3">
        <UiButton
          variant="ghost"
          icon="filter"
          @click="showFilters = !showFilters"
        >
          Filters
        </UiButton>
        <UiButton
          v-if="authStore.isAuthenticated"
          variant="primary"
          icon="plus"
          tag="router-link"
          to="/campaigns/create"
        >
          Create Campaign
        </UiButton>
      </div>
    </template>

    <!-- Search & Filters -->
    <div class="mb-8">
      <!-- Search Bar -->
      <div class="mb-6">
        <div class="relative max-w-md">
          <UiInput
            v-model="searchQuery"
            placeholder="Search campaigns..."
            prefix-icon="search"
            size="lg"
            @input="handleSearch"
          />
        </div>
      </div>

      <!-- Filter Panel -->
      <Transition name="slide-down">
        <div v-if="showFilters" class="mb-6">
          <UiCard padding="lg">
            <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
              <!-- Category Filter -->
              <div>
                <label class="block text-sm font-medium text-surface-700 mb-2">Category</label>
                <select
                  v-model="filters.category"
                  class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                  @change="applyFilters"
                >
                  <option value="">All Categories</option>
                  <option value="Environment">Environment</option>
                  <option value="Education">Education</option>
                  <option value="Community">Community</option>
                  <option value="Health">Health</option>
                  <option value="Emergency">Emergency</option>
                </select>
              </div>

              <!-- Status Filter -->
              <div>
                <label class="block text-sm font-medium text-surface-700 mb-2">Status</label>
                <select
                  v-model="filters.status"
                  class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                  @change="applyFilters"
                >
                  <option value="">All Campaigns</option>
                  <option value="active">Active</option>
                  <option value="completed">Completed</option>
                  <option value="upcoming">Upcoming</option>
                </select>
              </div>

              <!-- Sort By -->
              <div>
                <label class="block text-sm font-medium text-surface-700 mb-2">Sort By</label>
                <select
                  v-model="filters.sortBy"
                  class="w-full px-3 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                  @change="applyFilters"
                >
                  <option value="created_at">Newest</option>
                  <option value="end_date">Ending Soon</option>
                  <option value="goal">Goal Amount</option>
                  <option value="progress">Most Progress</option>
                  <option value="supporters">Most Supporters</option>
                </select>
              </div>

              <!-- Actions -->
              <div class="flex items-end space-x-2">
                <UiButton
                  variant="secondary"
                  size="sm"
                  @click="clearFilters"
                >
                  Clear
                </UiButton>
                <UiButton
                  variant="primary"
                  size="sm"
                  @click="applyFilters"
                >
                  Apply
                </UiButton>
              </div>
            </div>
          </UiCard>
        </div>
      </Transition>

      <!-- Active Filters Display -->
      <div v-if="hasActiveFilters" class="flex items-center space-x-2 mb-4">
        <span class="text-sm text-surface-600">Active filters:</span>
        <div class="flex items-center space-x-2">
          <span
            v-if="filters.category"
            class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-brand-100 text-brand-700"
          >
            {{ filters.category }}
            <button @click="filters.category = ''; applyFilters()" class="ml-1">
              <UiIcon name="x" :size="12" />
            </button>
          </span>
          <span
            v-if="filters.status"
            class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-success-100 text-success-700"
          >
            {{ filters.status }}
            <button @click="filters.status = ''; applyFilters()" class="ml-1">
              <UiIcon name="x" :size="12" />
            </button>
          </span>
        </div>
      </div>
    </div>

    <!-- Campaign Stats -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
      <StatsCard
        :value="campaignStats.total"
        label="Total Campaigns"
        icon="target"
        color="brand"
      />
      <StatsCard
        :value="`$${campaignStats.totalRaised.toLocaleString()}`"
        label="Total Raised"
        icon="dollar_sign"
        color="success"
      />
      <StatsCard
        :value="campaignStats.active"
        label="Active Campaigns"
        icon="trending_up"
        color="warning"
      />
      <StatsCard
        :value="campaignStats.supporters"
        label="Total Supporters"
        icon="users"
        color="error"
      />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-brand-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredCampaigns.length === 0" class="text-center py-12">
      <UiIcon name="search" :size="48" class="text-surface-400 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-surface-900 mb-2">No campaigns found</h3>
      <p class="text-surface-600 mb-6">
        {{ searchQuery ? 'Try adjusting your search or filters' : 'Be the first to create a campaign!' }}
      </p>
      <UiButton
        v-if="authStore.isAuthenticated && !searchQuery"
        variant="primary"
        icon="plus"
        tag="router-link"
        to="/campaigns/create"
      >
        Create First Campaign
      </UiButton>
    </div>

    <!-- Campaigns Grid -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
      <CampaignCard
        v-for="(campaign, index) in filteredCampaigns"
        :key="campaign.id"
        :campaign="campaign"
        class="animate-slide-up"
        :style="`animation-delay: ${index * 0.1}s`"
        @click="viewCampaign"
        @donate="handleDonate"
        @favorite="handleFavorite"
      />
    </div>

    <!-- Load More -->
    <div v-if="hasMoreCampaigns" class="text-center">
      <UiButton
        variant="secondary"
        :loading="loadingMore"
        @click="loadMoreCampaigns"
      >
        Load More Campaigns
      </UiButton>
    </div>

    <!-- Donation Modal -->
    <DonationModal
      v-if="selectedCampaign"
      :campaign="selectedCampaign"
      :show="showDonationModal"
      @close="closeDonationModal"
      @success="handleDonationSuccess"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import { useCampaigns } from '@/composables/useCampaigns'
import AppLayout from '@/components/layout/AppLayout.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiInput from '@/components/ui/UiInput.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'
import StatsCard from '@/components/common/StatsCard.vue'
import CampaignCard from '@/components/campaigns/CampaignCard.vue'
import DonationModal from '@/components/campaigns/DonationModal.vue'

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()
const { campaigns: apiCampaigns, loading: apiLoading, loadCampaigns } = useCampaigns()

// State
const isLoading = ref(true)
const loadingMore = ref(false)
const searchQuery = ref('')
const showFilters = ref(false)
const selectedCampaign = ref(null)
const showDonationModal = ref(false)
const hasMoreCampaigns = ref(false)

const filters = ref({
  category: '',
  status: '',
  sortBy: 'created_at'
})

const campaignStats = ref({
  total: 0,
  totalRaised: 0,
  active: 0,
  supporters: 0
})

// Mock campaign data
const mockCampaigns = ref([
  {
    id: 1,
    title: 'Clean Water Initiative',
    description: 'Providing clean water access to underserved communities in Southeast Asia through sustainable infrastructure projects.',
    goal: 50000,
    raised: 34750,
    supporters: 42,
    category: 'Environment',
    status: 'active',
    endDate: '2024-03-15',
    image: '/api/placeholder/400/300',
    creator: 'John Smith',
    department: 'Engineering'
  },
  {
    id: 2,
    title: 'Education for All',
    description: 'Supporting educational programs and scholarships for underprivileged children in rural communities.',
    goal: 25000,
    raised: 18250,
    supporters: 28,
    category: 'Education',
    status: 'active',
    endDate: '2024-02-28',
    image: '/api/placeholder/400/300',
    creator: 'Sarah Johnson',
    department: 'HR'
  },
  {
    id: 3,
    title: 'Local Food Bank Support',
    description: 'Fighting hunger in our local community by supporting the regional food bank with essential supplies.',
    goal: 15000,
    raised: 12100,
    supporters: 67,
    category: 'Community',
    status: 'active',
    endDate: '2024-04-01',
    image: '/api/placeholder/400/300',
    creator: 'Mike Chen',
    department: 'Sales'
  },
  {
    id: 4,
    title: 'Emergency Relief Fund',
    description: 'Rapid response fund for natural disasters and humanitarian crises worldwide.',
    goal: 75000,
    raised: 68500,
    supporters: 89,
    category: 'Emergency',
    status: 'active',
    endDate: '2024-06-30',
    image: '/api/placeholder/400/300',
    creator: 'Emily Davis',
    department: 'Operations'
  },
  {
    id: 5,
    title: 'Mental Health Awareness',
    description: 'Promoting mental health resources and support systems in our workplace and community.',
    goal: 20000,
    raised: 15750,
    supporters: 34,
    category: 'Health',
    status: 'active',
    endDate: '2024-05-15',
    image: '/api/placeholder/400/300',
    creator: 'Alex Rodriguez',
    department: 'Marketing'
  },
  {
    id: 6,
    title: 'Green Energy Project',
    description: 'Installing solar panels in underserved communities to provide sustainable energy access.',
    goal: 100000,
    raised: 100000,
    supporters: 125,
    category: 'Environment',
    status: 'completed',
    endDate: '2024-01-31',
    image: '/api/placeholder/400/300',
    creator: 'Lisa Wang',
    department: 'Engineering'
  }
])

// Computed
const filteredCampaigns = computed(() => {
  // First, normalize the API campaign data to match the expected format
  let normalized = (apiCampaigns.value || []).map((campaign: any) => ({
    ...campaign,
    goal: campaign.goal_amount || campaign.goal || 0,
    raised: campaign.raised || 0,
    supporters: campaign.supporters || 0,
    endDate: campaign.end_date || campaign.endDate || new Date().toISOString()
  }))
  
  let filtered = [...normalized]

  // Search filter
  if (searchQuery.value) {
    filtered = filtered.filter((campaign: any) =>
      campaign.title?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      campaign.description?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      campaign.category?.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }

  // Category filter
  if (filters.value.category) {
    filtered = filtered.filter((campaign: any) => campaign.category === filters.value.category)
  }

  // Status filter
  if (filters.value.status) {
    filtered = filtered.filter((campaign: any) => campaign.status === filters.value.status)
  }

  // Sort
  filtered.sort((a: any, b: any) => {
    switch (filters.value.sortBy) {
      case 'end_date':
        return new Date(a.endDate).getTime() - new Date(b.endDate).getTime()
      case 'goal':
        return b.goal - a.goal
      case 'progress':
        const aProgress = a.raised / (a.goal || 1)
        const bProgress = b.raised / (b.goal || 1)
        return bProgress - aProgress
      case 'supporters':
        return b.supporters - a.supporters
      default:
        return new Date(b.created_at || b.createdAt || 0).getTime() - new Date(a.created_at || a.createdAt || 0).getTime()
    }
  })

  return filtered
})

const hasActiveFilters = computed(() => {
  return filters.value.category || filters.value.status || searchQuery.value
})

// Methods
const handleSearch = () => {
  // Debounce search in real implementation
  console.log('Searching for:', searchQuery.value)
}

const applyFilters = () => {
  console.log('Applying filters:', filters.value)
  // In real implementation, this would make an API call
}

const clearFilters = () => {
  filters.value = {
    category: '',
    status: '',
    sortBy: 'created_at'
  }
  searchQuery.value = ''
  applyFilters()
}

const viewCampaign = (campaign) => {
  router.push(`/campaigns/${campaign.id}`)
}

const handleDonate = (campaign) => {
  if (!authStore.isAuthenticated) {
    notificationStore.info('Authentication Required', 'Please sign in to make a donation.')
    router.push(`/auth/login?redirect=/campaigns`)
    return
  }
  
  selectedCampaign.value = campaign
  showDonationModal.value = true
}

const handleFavorite = (campaign, favorited) => {
  if (!authStore.isAuthenticated) {
    notificationStore.info('Authentication Required', 'Please sign in to save campaigns.')
    return
  }
  
  const action = favorited ? 'added to' : 'removed from'
  notificationStore.success('Saved!', `Campaign ${action} your favorites.`)
}

const closeDonationModal = () => {
  showDonationModal.value = false
  selectedCampaign.value = null
}

const handleDonationSuccess = (donation) => {
  notificationStore.success('Thank you!', `Your donation of $${donation.amount} has been processed.`)
  closeDonationModal()
  
  // Update campaign raised amount
  const campaign = mockCampaigns.value.find(c => c.id === donation.campaignId)
  if (campaign) {
    campaign.raised += donation.amount
    campaign.supporters += 1
  }
}

const loadMoreCampaigns = () => {
  loadingMore.value = true
  // Simulate API call
  setTimeout(() => {
    loadingMore.value = false
    hasMoreCampaigns.value = false
    notificationStore.info('No more campaigns', 'You have viewed all available campaigns.')
  }, 1000)
}

onMounted(async () => {
  try {
    isLoading.value = true
    const data = await loadCampaigns()
    
    // Update stats if available
    if (data) {
      campaignStats.value = {
        total: data.total || apiCampaigns.value.length,
        totalRaised: apiCampaigns.value.reduce((sum: number, c: any) => sum + (c.raised || 0), 0),
        active: apiCampaigns.value.filter((c: any) => c.status === 'active').length,
        supporters: apiCampaigns.value.reduce((sum: number, c: any) => sum + (c.supporters || 0), 0)
      }
    }
  } catch (error) {
    console.error('Failed to load campaigns:', error)
  } finally {
    isLoading.value = false
  }
})
</script>

<style scoped>
.slide-down-enter-active,
.slide-down-leave-active {
  transition: all 0.3s ease;
}

.slide-down-enter-from,
.slide-down-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>