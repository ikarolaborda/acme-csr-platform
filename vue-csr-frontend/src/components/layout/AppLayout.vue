<template>
  <div class="min-h-screen bg-surface-50">
    <!-- Navigation Header -->
    <AppHeader />
    
    <!-- Main Content Area -->
    <main class="relative">
      <!-- Page Header -->
      <div v-if="showPageHeader" class="bg-white border-b border-surface-200">
        <div class="container py-6">
          <div class="flex items-center justify-between">
            <div>
              <h1 v-if="pageTitle" class="text-2xl font-bold text-surface-900">
                {{ pageTitle }}
              </h1>
              <p v-if="pageDescription" class="mt-1 text-surface-600">
                {{ pageDescription }}
              </p>
            </div>
            <div v-if="$slots.actions" class="flex items-center space-x-3">
              <slot name="actions" />
            </div>
          </div>
        </div>
      </div>
      
      <!-- Page Content -->
      <div class="container py-8">
        <div class="animate-fade-in">
          <slot />
        </div>
      </div>
    </main>
    
    <!-- Footer -->
    <AppFooter />
    
    <!-- Global Notifications -->
    <NotificationContainer />
  </div>
</template>

<script setup lang="ts">
import AppHeader from './AppHeader.vue'
import AppFooter from './AppFooter.vue'
import NotificationContainer from '../ui/NotificationContainer.vue'

export interface LayoutProps {
  pageTitle?: string
  pageDescription?: string
  showPageHeader?: boolean
}

withDefaults(defineProps<LayoutProps>(), {
  showPageHeader: true
})
</script>