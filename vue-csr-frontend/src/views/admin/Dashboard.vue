<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Admin Header -->
    <header class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center py-6">
          <div class="flex items-center">
            <h1 class="text-2xl font-bold text-gray-900">Admin Dashboard</h1>
            <span class="ml-4 px-3 py-1 bg-blue-100 text-blue-800 text-sm font-medium rounded-full">
              Super Admin
            </span>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Period Selector -->
            <select v-model="selectedPeriod" @change="fetchDashboardData" class="border border-gray-300 rounded-md px-3 py-2">
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="90d">Last 90 days</option>
              <option value="1y">Last year</option>
            </select>
            <!-- Auto-refresh toggle -->
            <button
              @click="toggleAutoRefresh"
              :class="[
                'px-3 py-2 rounded-md text-sm font-medium',
                autoRefresh ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'
              ]"
            >
              {{ autoRefresh ? 'Auto-refresh ON' : 'Auto-refresh OFF' }}
            </button>
            <!-- Last updated -->
            <span class="text-sm text-gray-500">
              Updated: {{ lastUpdated }}
            </span>
          </div>
        </div>
      </div>
    </header>

    <!-- Main Dashboard Content -->
    <main class="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <span class="ml-2">Loading dashboard data...</span>
      </div>

      <!-- Dashboard Content -->
      <div v-else class="space-y-6">
        <!-- Key Metrics Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <StatCard
            title="Total Users"
            :value="dashboardData.statistics?.total_users || 0"
            :subtitle="`${dashboardData.statistics?.active_users || 0} active`"
            icon="👥"
            color="blue"
            :trend="{ value: 12, direction: 'up' }"
          />
          <StatCard
            title="Active Campaigns"
            :value="dashboardData.statistics?.active_campaigns || 0"
            :subtitle="`${dashboardData.statistics?.pending_campaigns || 0} pending approval`"
            icon="🎯"
            color="green"
            :trend="{ value: 8, direction: 'up' }"
          />
          <StatCard
            title="Total Raised"
            :value="formatCurrency(dashboardData.statistics?.total_raised || 0)"
            :subtitle="`Avg: ${formatCurrency(dashboardData.statistics?.average_donation || 0)}`"
            icon="💰"
            color="purple"
            :trend="{ value: 15.2, direction: 'up' }"
          />
          <StatCard
            title="Total Donations"
            :value="dashboardData.statistics?.total_donations || 0"
            subtitle="This period"
            icon="❤️"
            color="red"
            :trend="{ value: 5, direction: 'up' }"
          />
        </div>

        <!-- Charts Section -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Donations Over Time Chart -->
          <div class="bg-white p-6 rounded-lg shadow">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Donations Over Time</h3>
            <canvas ref="donationsChart" class="w-full h-64"></canvas>
          </div>

          <!-- Campaign Categories Chart -->
          <div class="bg-white p-6 rounded-lg shadow">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Campaigns by Category</h3>
            <canvas ref="categoriesChart" class="w-full h-64"></canvas>
          </div>
        </div>

        <!-- Tables Section -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Recent Activity -->
          <div class="bg-white rounded-lg shadow">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">Recent Activity</h3>
            </div>
            <div class="p-6">
              <div class="space-y-4">
                <div
                  v-for="activity in dashboardData.recent_activity"
                  :key="activity.id"
                  class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg"
                >
                  <div class="flex-shrink-0">
                    <span class="text-xl">
                      {{ getActivityIcon(activity.type) }}
                    </span>
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-gray-900">
                      {{ activity.description }}
                    </p>
                    <p class="text-sm text-gray-500">
                      by {{ activity.user_name }} • {{ formatTimeAgo(activity.created_at) }}
                    </p>
                  </div>
                  <div v-if="activity.amount" class="text-sm font-medium text-green-600">
                    {{ formatCurrency(activity.amount) }}
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Top Campaigns -->
          <div class="bg-white rounded-lg shadow">
            <div class="px-6 py-4 border-b border-gray-200 flex justify-between items-center">
              <h3 class="text-lg font-medium text-gray-900">Top Campaigns</h3>
              <router-link to="/admin/campaigns" class="text-blue-600 hover:text-blue-500 text-sm">
                View all
              </router-link>
            </div>
            <div class="p-6">
              <div class="space-y-4">
                <div
                  v-for="campaign in dashboardData.top_campaigns"
                  :key="campaign.id"
                  class="border border-gray-200 rounded-lg p-4"
                >
                  <div class="flex justify-between items-start mb-2">
                    <h4 class="font-medium text-gray-900">{{ campaign.title }}</h4>
                    <span class="text-sm text-gray-500">{{ campaign.days_left }} days left</span>
                  </div>
                  <div class="flex justify-between text-sm text-gray-600 mb-2">
                    <span>{{ formatCurrency(campaign.current_amount) }} raised</span>
                    <span>{{ campaign.donors_count }} donors</span>
                  </div>
                  <div class="w-full bg-gray-200 rounded-full h-2">
                    <div
                      class="bg-blue-600 h-2 rounded-full"
                      :style="{ width: campaign.progress + '%' }"
                    ></div>
                  </div>
                  <div class="text-xs text-gray-500 mt-1">
                    {{ campaign.progress.toFixed(1) }}% of {{ formatCurrency(campaign.goal_amount) }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Top Donors -->
        <div class="bg-white rounded-lg shadow">
          <div class="px-6 py-4 border-b border-gray-200 flex justify-between items-center">
            <h3 class="text-lg font-medium text-gray-900">Top Donors</h3>
            <router-link to="/admin/users" class="text-blue-600 hover:text-blue-500 text-sm">
              View all users
            </router-link>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Donor</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Department</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Total Donated</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Donations</th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="donor in dashboardData.top_donors" :key="donor.id">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ donor.name }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-500">{{ donor.department || 'N/A' }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-green-600">
                      {{ formatCurrency(donor.total_donated) }}
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-500">{{ donor.donation_count }}</div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Chart, registerables } from 'chart.js'
import StatCard from '@/components/admin/StatCard.vue'
import { adminService } from '@/services/admin'

// Register Chart.js components
Chart.register(...registerables)

// Reactive data
const loading = ref(true)
const dashboardData = ref<any>({})
const selectedPeriod = ref('30d')
const autoRefresh = ref(false)
const lastUpdated = ref('')
const refreshInterval = ref<number | null>(null)

// Chart references
const donationsChart = ref<HTMLCanvasElement>()
const categoriesChart = ref<HTMLCanvasElement>()
let donationsChartInstance: Chart | null = null
let categoriesChartInstance: Chart | null = null

// Methods
const fetchDashboardData = async () => {
  try {
    loading.value = true
    const data = await adminService.getDashboardData(selectedPeriod.value)
    dashboardData.value = data
    lastUpdated.value = new Date().toLocaleTimeString()
    
    // Update charts
    nextTick(() => {
      updateCharts()
    })
  } catch (error) {
    console.error('Failed to fetch dashboard data:', error)
  } finally {
    loading.value = false
  }
}

const toggleAutoRefresh = () => {
  autoRefresh.value = !autoRefresh.value
  
  if (autoRefresh.value) {
    refreshInterval.value = setInterval(fetchDashboardData, 30000) // 30 seconds
  } else {
    if (refreshInterval.value) {
      clearInterval(refreshInterval.value)
      refreshInterval.value = null
    }
  }
}

const updateCharts = () => {
  if (donationsChart.value && dashboardData.value.chart_data?.donations_over_time) {
    updateDonationsChart()
  }
  
  if (categoriesChart.value && dashboardData.value.chart_data?.campaigns_by_category) {
    updateCategoriesChart()
  }
}

const updateDonationsChart = () => {
  const ctx = donationsChart.value?.getContext('2d')
  if (!ctx) return

  const data = dashboardData.value.chart_data.donations_over_time

  if (donationsChartInstance) {
    donationsChartInstance.destroy()
  }

  donationsChartInstance = new Chart(ctx, {
    type: 'line',
    data: {
      labels: data.map((point: any) => point.date),
      datasets: [
        {
          label: 'Donation Amount',
          data: data.map((point: any) => point.value),
          borderColor: 'rgb(59, 130, 246)',
          backgroundColor: 'rgba(59, 130, 246, 0.1)',
          tension: 0.1
        },
        {
          label: 'Number of Donations',
          data: data.map((point: any) => point.count),
          borderColor: 'rgb(16, 185, 129)',
          backgroundColor: 'rgba(16, 185, 129, 0.1)',
          yAxisID: 'y1'
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      scales: {
        y: {
          type: 'linear',
          display: true,
          position: 'left',
        },
        y1: {
          type: 'linear',
          display: true,
          position: 'right',
          grid: {
            drawOnChartArea: false,
          },
        }
      }
    }
  })
}

const updateCategoriesChart = () => {
  const ctx = categoriesChart.value?.getContext('2d')
  if (!ctx) return

  const data = dashboardData.value.chart_data.campaigns_by_category

  if (categoriesChartInstance) {
    categoriesChartInstance.destroy()
  }

  categoriesChartInstance = new Chart(ctx, {
    type: 'doughnut',
    data: {
      labels: data.map((cat: any) => cat.category),
      datasets: [{
        data: data.map((cat: any) => cat.amount),
        backgroundColor: [
          '#3B82F6', '#10B981', '#F59E0B', '#EF4444', '#8B5CF6', '#06B6D4'
        ]
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      plugins: {
        legend: {
          position: 'bottom'
        }
      }
    }
  })
}

// Utility functions
const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD'
  }).format(amount)
}

const formatTimeAgo = (date: string) => {
  const now = new Date()
  const past = new Date(date)
  const diffInHours = Math.floor((now.getTime() - past.getTime()) / (1000 * 60 * 60))
  
  if (diffInHours < 1) return 'Just now'
  if (diffInHours < 24) return `${diffInHours}h ago`
  const diffInDays = Math.floor(diffInHours / 24)
  return `${diffInDays}d ago`
}

const getActivityIcon = (type: string) => {
  switch (type) {
    case 'donation': return '💰'
    case 'campaign_created': return '🎯'
    case 'campaign_approved': return '✅'
    default: return '📋'
  }
}

// Lifecycle hooks
onMounted(() => {
  fetchDashboardData()
})

onUnmounted(() => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value)
  }
  if (donationsChartInstance) {
    donationsChartInstance.destroy()
  }
  if (categoriesChartInstance) {
    categoriesChartInstance.destroy()
  }
})
</script>