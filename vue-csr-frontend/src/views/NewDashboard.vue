<template>
  <AppLayout
    page-title="Dashboard"
    page-description="Welcome back! Here's what's happening with your CSR activities."
  >
    <template #actions>
      <UiButton
        variant="primary"
        icon="plus"
        tag="router-link"
        to="/campaigns/create"
      >
        Create Campaign
      </UiButton>
    </template>

    <!-- Welcome Section -->
    <div class="mb-8">
      <div class="bg-gradient-to-r from-brand-500 to-brand-600 rounded-2xl p-8 text-white">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-2xl font-bold mb-2">
              Welcome back, {{ authStore.user?.name }}! 👋
            </h2>
            <p class="text-brand-100 text-lg">
              You've made an incredible impact with your contributions.
            </p>
          </div>
          <div class="hidden lg:flex items-center space-x-8">
            <div class="text-center">
              <div class="text-3xl font-bold">${{ userStats.totalDonated.toLocaleString() }}</div>
              <div class="text-brand-200 text-sm">Total Donated</div>
            </div>
            <div class="text-center">
              <div class="text-3xl font-bold">{{ userStats.campaignsSupported }}</div>
              <div class="text-brand-200 text-sm">Campaigns Supported</div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <StatsCard
        :value="`$${userStats.totalDonated.toLocaleString()}`"
        label="Total Donated"
        icon="dollar_sign"
        color="success"
        :trend="{ direction: 'up', value: 12 }"
      />
      <StatsCard
        :value="userStats.campaignsSupported"
        label="Campaigns Supported"
        icon="target"
        color="brand"
      />
      <StatsCard
        :value="userStats.impactScore"
        label="Impact Score"
        icon="trending_up"
        color="warning"
        :trend="{ direction: 'up', value: 8 }"
      />
      <StatsCard
        :value="userStats.rank"
        label="Company Rank"
        icon="users"
        color="error"
        :trend="{ direction: 'up', value: 3 }"
      />
    </div>

    <!-- Main Content Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <!-- Recent Activity -->
      <div class="lg:col-span-2">
        <UiCard>
          <template #header>
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold">Recent Activity</h3>
              <UiButton variant="ghost" size="sm" icon="filter">
                Filter
              </UiButton>
            </div>
          </template>

          <div class="space-y-4">
            <ActivityItem
              v-for="activity in recentActivity"
              :key="activity.id"
              :activity="activity"
            />
          </div>

          <template #footer>
            <UiButton variant="ghost" size="sm" full-width>
              View All Activity
            </UiButton>
          </template>
        </UiCard>
      </div>

      <!-- Sidebar -->
      <div class="space-y-6">
        <!-- Quick Actions -->
        <UiCard>
          <template #header>
            <h3 class="text-lg font-semibold">Quick Actions</h3>
          </template>

          <div class="space-y-3">
            <QuickActionItem
              v-for="action in quickActions"
              :key="action.title"
              :action="action"
              @click="handleQuickAction(action)"
            />
          </div>
        </UiCard>

        <!-- Recommended Campaigns -->
        <UiCard>
          <template #header>
            <h3 class="text-lg font-semibold">Recommended for You</h3>
          </template>

          <div class="space-y-4">
            <RecommendedCampaign
              v-for="campaign in recommendedCampaigns"
              :key="campaign.id"
              :campaign="campaign"
              @donate="handleDonate"
            />
          </div>

          <template #footer>
            <UiButton
              variant="secondary"
              size="sm"
              full-width
              tag="router-link"
              to="/campaigns"
            >
              Browse All Campaigns
            </UiButton>
          </template>
        </UiCard>

        <!-- Impact Summary -->
        <UiCard>
          <template #header>
            <h3 class="text-lg font-semibold">Your Impact This Month</h3>
          </template>

          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <span class="text-surface-600">Donations Made</span>
              <span class="font-semibold">{{ monthlyStats.donationsCount }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-surface-600">Amount Contributed</span>
              <span class="font-semibold">${{ monthlyStats.totalAmount.toLocaleString() }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-surface-600">People Helped</span>
              <span class="font-semibold">{{ monthlyStats.peopleHelped.toLocaleString() }}</span>
            </div>
          </div>
        </UiCard>
      </div>
    </div>
    
    <!-- Donation Modal -->
    <DonationModal
      :is-open="showDonationModal"
      :campaign="selectedCampaign"
      @close="showDonationModal = false"
      @success="handleDonationSuccess"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import { api } from '@/api/client'
import AppLayout from '@/components/layout/AppLayout.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiButton from '@/components/ui/UiButton.vue'
import StatsCard from '@/components/common/StatsCard.vue'
import ActivityItem from '@/components/dashboard/ActivityItem.vue'
import QuickActionItem from '@/components/dashboard/QuickActionItem.vue'
import RecommendedCampaign from '@/components/dashboard/RecommendedCampaign.vue'
import DonationModal from '@/components/modals/DonationModal.vue'

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()

// Modal state
const showDonationModal = ref(false)
const selectedCampaign = ref<any>(null)

const userStats = ref({
  totalDonated: 0,
  campaignsSupported: 0,
  impactScore: 0,
  rank: '-'
})

const monthlyStats = ref({
  donationsCount: 3,
  totalAmount: 350,
  peopleHelped: 127
})

const recentActivity = ref([
  {
    id: 1,
    type: 'donation',
    title: 'Donated to Clean Water Initiative',
    amount: 100,
    date: '2 hours ago',
    icon: 'dollar_sign'
  },
  {
    id: 2,
    type: 'campaign_created',
    title: 'Created Education for All campaign',
    date: '1 day ago',
    icon: 'plus'
  },
  {
    id: 3,
    type: 'milestone',
    title: 'Local Food Bank reached 80% funding',
    date: '2 days ago',
    icon: 'target'
  },
  {
    id: 4,
    type: 'donation',
    title: 'Donated to Emergency Relief Fund',
    amount: 75,
    date: '3 days ago',
    icon: 'dollar_sign'
  }
])

const quickActions = ref([
  {
    title: 'Donate to Campaign',
    description: 'Support an active campaign',
    icon: 'heart',
    color: 'error',
    action: 'donate'
  },
  {
    title: 'Create Campaign',
    description: 'Start a new initiative',
    icon: 'plus',
    color: 'brand',
    action: 'create'
  },
  {
    title: 'View Reports',
    description: 'Track your impact',
    icon: 'trending_up',
    color: 'success',
    action: 'reports'
  },
  {
    title: 'Team Leaderboard',
    description: 'See team rankings',
    icon: 'users',
    color: 'warning',
    action: 'leaderboard'
  }
])

const recommendedCampaigns = ref([
  {
    id: 1,
    title: 'Emergency Relief Fund',
    description: 'Supporting disaster victims',
    goal: 25000,
    raised: 18750,
    category: 'Emergency'
  },
  {
    id: 2,
    title: 'Local School Supplies',
    description: 'Providing supplies to students',
    goal: 5000,
    raised: 3200,
    category: 'Education'
  }
])

const handleQuickAction = (action: any) => {
  switch (action.action) {
    case 'donate':
      router.push('/campaigns')
      break
    case 'create':
      router.push('/campaigns/create')
      break
    case 'reports':
      notificationStore.info('Reports', 'Reports feature coming soon!')
      break
    case 'leaderboard':
      notificationStore.info('Leaderboard', 'Team leaderboard coming soon!')
      break
  }
}

const handleDonate = (campaign: any) => {
  selectedCampaign.value = campaign
  showDonationModal.value = true
}

const handleDonationSuccess = (donation: any) => {
  // Refresh user stats after successful donation
  loadUserStats()
  
  // Update campaign raised amount if it's in the list
  const campaign = recommendedCampaigns.value.find(c => c.id === donation.campaignId)
  if (campaign) {
    campaign.raised += donation.amount
  }
}

const loadUserStats = async () => {
  try {
    // Attempt to load user stats from the donations API endpoint
    const response = await api.get('/donations/user/stats')
    userStats.value = {
      totalDonated: response.data.total_donated || 0,
      campaignsSupported: response.data.campaigns_count || 0,
      impactScore: response.data.impact_score || 0,
      rank: response.data.rank || '-'
    }
  } catch (apiError) {
    // Fallback to calculating stats from user's donations
    try {
      const donationsResponse = await api.get('/donations/user')
      const donations = donationsResponse.data.donations || []
      
      // Calculate stats from donations
      const totalDonated = donations.reduce((sum: number, d: any) => sum + (d.amount || 0), 0)
      const campaignIds = new Set(donations.map((d: any) => d.campaign_id).filter(Boolean))
      
      userStats.value = {
        totalDonated,
        campaignsSupported: campaignIds.size,
        impactScore: Math.min(100, Math.floor(totalDonated / 100)), // Simple calculation
        rank: '-'
      }
    } catch (fallbackError) {
      // Use mock data as final fallback
      console.warn('Failed to load user stats, using mock data:', fallbackError)
      userStats.value = {
        totalDonated: 2450,
        campaignsSupported: 8,
        impactScore: 94,
        rank: '#12'
      }
    }
  }
}

onMounted(async () => {
  // Load user stats and activities from API
  await loadUserStats()
})
</script>