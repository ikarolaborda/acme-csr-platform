<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Navigation -->
    <nav class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <h1 class="text-xl font-semibold">ACME CSR Dashboard</h1>
          </div>
          <div class="flex items-center space-x-4">
            <span class="text-gray-700">{{ authStore.user?.name }}</span>
            <button @click="handleLogout" class="text-gray-500 hover:text-gray-700">
              Logout
            </button>
          </div>
        </div>
      </div>
    </nav>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <!-- Welcome Section -->
      <div class="px-4 py-6 sm:px-0">
        <div class="bg-white overflow-hidden shadow rounded-lg">
          <div class="px-4 py-5 sm:p-6">
            <h2 class="text-lg font-medium text-gray-900 mb-4">
              Welcome back, {{ authStore.user?.name }}!
            </h2>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
              <!-- Stats Cards -->
              <div class="bg-blue-50 p-4 rounded-lg">
                <div class="text-2xl font-bold text-blue-600">
                  ${{ (authStore.user?.total_donated || 0).toLocaleString() }}
                </div>
                <div class="text-sm text-gray-600">Total Donated</div>
              </div>
              <div class="bg-green-50 p-4 rounded-lg">
                <div class="text-2xl font-bold text-green-600">
                  {{ authStore.user?.campaigns_count || 0 }}
                </div>
                <div class="text-sm text-gray-600">Campaigns Supported</div>
              </div>
              <div class="bg-purple-50 p-4 rounded-lg">
                <div class="text-2xl font-bold text-purple-600">
                  {{ authStore.user?.role === 'admin' ? 'Admin' : 'Employee' }}
                </div>
                <div class="text-sm text-gray-600">Account Type</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="px-4 py-6 sm:px-0">
        <div class="bg-white shadow rounded-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Quick Actions</h3>
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              <router-link
                to="/campaigns"
                class="block p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
              >
                <div class="font-medium text-gray-900">View Campaigns</div>
                <div class="text-sm text-gray-500">Browse active campaigns</div>
              </router-link>
              <router-link
                to="/campaigns/create"
                class="block p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
              >
                <div class="font-medium text-gray-900">Create Campaign</div>
                <div class="text-sm text-gray-500">Start a new CSR initiative</div>
              </router-link>
              <router-link
                to="/profile"
                class="block p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
              >
                <div class="font-medium text-gray-900">My Profile</div>
                <div class="text-sm text-gray-500">Update your information</div>
              </router-link>
              <div class="block p-4 border border-gray-200 rounded-lg bg-gray-50">
                <div class="font-medium text-gray-500">Reports</div>
                <div class="text-sm text-gray-400">Coming soon...</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent Activity -->
      <div class="px-4 py-6 sm:px-0">
        <div class="bg-white shadow rounded-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg font-medium text-gray-900 mb-4">Recent Activity</h3>
            <div class="space-y-3">
              <div class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg">
                <div class="flex-shrink-0 w-8 h-8 bg-blue-500 rounded-full flex items-center justify-center">
                  <span class="text-white text-sm">💰</span>
                </div>
                <div>
                  <div class="text-sm font-medium">Donation to Environmental Fund</div>
                  <div class="text-xs text-gray-500">2 days ago</div>
                </div>
              </div>
              <div class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg">
                <div class="flex-shrink-0 w-8 h-8 bg-green-500 rounded-full flex items-center justify-center">
                  <span class="text-white text-sm">🎯</span>
                </div>
                <div>
                  <div class="text-sm font-medium">Created Education Campaign</div>
                  <div class="text-xs text-gray-500">1 week ago</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const handleLogout = () => {
  authStore.logout()
  router.push('/')
}
</script>