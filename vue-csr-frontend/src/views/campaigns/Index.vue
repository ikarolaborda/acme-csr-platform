<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="flex justify-between items-center">
          <h1 class="text-2xl font-bold text-gray-900">Active Campaigns</h1>
          <router-link
            to="/campaigns/create"
            class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700"
          >
            Create Campaign
          </router-link>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <!-- Filter Bar -->
      <div class="bg-white p-4 rounded-lg shadow mb-6">
        <div class="flex flex-wrap gap-4 items-center">
          <select v-model="filters.category" class="border border-gray-300 rounded-md px-3 py-2">
            <option value="">All Categories</option>
            <option value="environment">Environment</option>
            <option value="education">Education</option>
            <option value="health">Health</option>
            <option value="community">Community</option>
          </select>
          <input
            v-model="filters.search"
            type="text"
            placeholder="Search campaigns..."
            class="border border-gray-300 rounded-md px-3 py-2 flex-1 min-w-0"
          >
        </div>
      </div>

      <!-- Campaigns Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <!-- Sample Campaign Cards -->
        <div
          v-for="campaign in sampleCampaigns"
          :key="campaign.id"
          class="bg-white rounded-lg shadow overflow-hidden hover:shadow-lg transition-shadow"
        >
          <div class="h-48 bg-gradient-to-r from-blue-500 to-green-500"></div>
          <div class="p-6">
            <div class="flex items-center justify-between mb-2">
              <span class="px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800">
                {{ campaign.category }}
              </span>
              <span class="text-sm text-gray-500">{{ campaign.daysLeft }} days left</span>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ campaign.title }}</h3>
            <p class="text-gray-600 text-sm mb-4">{{ campaign.description }}</p>
            
            <!-- Progress Bar -->
            <div class="mb-4">
              <div class="flex justify-between text-sm mb-1">
                <span>${{ campaign.raised.toLocaleString() }} raised</span>
                <span>${{ campaign.goal.toLocaleString() }} goal</span>
              </div>
              <div class="w-full bg-gray-200 rounded-full h-2">
                <div
                  class="bg-blue-600 h-2 rounded-full"
                  :style="{ width: (campaign.raised / campaign.goal * 100) + '%' }"
                ></div>
              </div>
              <div class="text-xs text-gray-500 mt-1">
                {{ Math.round(campaign.raised / campaign.goal * 100) }}% funded
              </div>
            </div>

            <div class="flex justify-between items-center">
              <span class="text-sm text-gray-500">{{ campaign.donors }} donors</span>
              <button class="bg-green-600 text-white px-4 py-2 rounded-md text-sm hover:bg-green-700">
                Donate Now
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="sampleCampaigns.length === 0" class="text-center py-12">
        <div class="text-gray-500 text-lg">No campaigns found</div>
        <router-link
          to="/campaigns/create"
          class="mt-4 inline-block bg-blue-600 text-white px-6 py-3 rounded-md hover:bg-blue-700"
        >
          Create the first campaign
        </router-link>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const filters = ref({
  category: '',
  search: ''
})

const sampleCampaigns = ref([
  {
    id: 1,
    title: 'Clean Water Initiative',
    description: 'Providing clean water access to rural communities in developing regions.',
    category: 'environment',
    goal: 50000,
    raised: 32000,
    donors: 156,
    daysLeft: 23
  },
  {
    id: 2,
    title: 'Educational Scholarships',
    description: 'Supporting underprivileged students with educational opportunities.',
    category: 'education',
    goal: 25000,
    raised: 18500,
    donors: 89,
    daysLeft: 45
  },
  {
    id: 3,
    title: 'Community Health Center',
    description: 'Building a health center to serve local community members.',
    category: 'health',
    goal: 75000,
    raised: 41000,
    donors: 203,
    daysLeft: 12
  }
])
</script>