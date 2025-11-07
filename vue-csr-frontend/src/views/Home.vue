<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <header class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center py-6">
          <div class="flex items-center">
            <h1 class="text-2xl font-bold text-gray-900">ACME CSR Platform</h1>
          </div>
          <nav class="flex space-x-4">
            <router-link to="/campaigns" class="text-gray-700 hover:text-blue-600">
              Campaigns
            </router-link>
            <router-link v-if="!authStore.isAuthenticated" to="/login" class="text-gray-700 hover:text-blue-600">
              Login
            </router-link>
            <router-link v-if="!authStore.isAuthenticated" to="/register" class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700">
              Register
            </router-link>
            <router-link v-if="authStore.isAuthenticated" to="/dashboard" class="text-gray-700 hover:text-blue-600">
              Dashboard
            </router-link>
            <button v-if="authStore.isAuthenticated" @click="handleLogout" class="text-gray-700 hover:text-blue-600">
              Logout
            </button>
          </nav>
        </div>
      </div>
    </header>

    <!-- Hero Section -->
    <main class="max-w-7xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
      <div class="text-center">
        <h2 class="text-4xl font-extrabold text-gray-900 sm:text-5xl">
          Corporate Social Responsibility Platform
        </h2>
        <p class="mt-4 text-xl text-gray-600">
          Join your colleagues in making a difference through company-sponsored charitable campaigns
        </p>
        <div class="mt-8 flex justify-center space-x-4">
          <router-link to="/campaigns" class="bg-blue-600 text-white px-6 py-3 rounded-md text-lg font-medium hover:bg-blue-700">
            View Campaigns
          </router-link>
          <router-link v-if="authStore.isAuthenticated" to="/campaigns/create" class="bg-green-600 text-white px-6 py-3 rounded-md text-lg font-medium hover:bg-green-700">
            Create Campaign
          </router-link>
        </div>
      </div>

      <!-- Stats Section -->
      <div class="mt-16 grid grid-cols-1 gap-8 sm:grid-cols-3">
        <div class="text-center">
          <div class="text-3xl font-bold text-blue-600">{{ stats.totalCampaigns }}</div>
          <div class="text-gray-600">Active Campaigns</div>
        </div>
        <div class="text-center">
          <div class="text-3xl font-bold text-green-600">${{ stats.totalRaised.toLocaleString() }}</div>
          <div class="text-gray-600">Total Raised</div>
        </div>
        <div class="text-center">
          <div class="text-3xl font-bold text-purple-600">{{ stats.totalDonors }}</div>
          <div class="text-gray-600">Total Donors</div>
        </div>
      </div>

      <!-- Welcome Message for Authenticated Users -->
      <div v-if="authStore.isAuthenticated" class="mt-16 bg-blue-50 rounded-lg p-6">
        <h3 class="text-lg font-medium text-blue-900">
          Welcome back, {{ authStore.user?.name }}!
        </h3>
        <p class="mt-2 text-blue-700">
          You've donated ${{ (authStore.user?.total_donated || 0).toLocaleString() }} across {{ authStore.user?.campaigns_count || 0 }} campaigns.
        </p>
        <router-link to="/dashboard" class="mt-4 inline-block bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700">
          Go to Dashboard
        </router-link>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import { useStats } from '@/composables/useStats'

const authStore = useAuthStore()
const router = useRouter()
const { stats: platformStats, loadStats } = useStats()

const stats = ref({
  totalCampaigns: 0,
  totalRaised: 0,
  totalDonors: 0
})

const handleLogout = async () => {
  authStore.logout()
  router.push('/')
}

onMounted(async () => {
  // Load actual stats from API
  await loadStats()
  
  // Update local stats ref with loaded data
  stats.value = {
    totalCampaigns: platformStats.value.totalCampaigns,
    totalRaised: platformStats.value.totalRaised,
    totalDonors: platformStats.value.totalDonors
  }
})
</script>