<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-4xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h1 class="text-xl font-semibold text-gray-900">My Profile</h1>
        </div>
        
        <div class="p-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Name</label>
              <input
                v-model="profile.name"
                type="text"
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Email</label>
              <input
                v-model="profile.email"
                type="email"
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Employee ID</label>
              <input
                v-model="profile.employee_id"
                type="text"
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Department</label>
              <input
                v-model="profile.department"
                type="text"
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              >
            </div>
          </div>
          
          <div class="mt-6">
            <button class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700">
              Update Profile
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const profile = ref({
  name: authStore.user?.name || '',
  email: authStore.user?.email || '',
  employee_id: authStore.user?.employee_id || '',
  department: authStore.user?.department || ''
})
</script>