<template>
  <header class="sticky top-0 z-50 bg-white/80 backdrop-blur-md border-b border-surface-200">
    <div class="container">
      <div class="flex items-center justify-between h-16">
        <!-- Logo & Brand -->
        <div class="flex items-center space-x-8">
          <router-link to="/" class="flex items-center space-x-3 group">
            <div class="w-8 h-8 bg-gradient-to-br from-brand-500 to-brand-600 rounded-lg flex items-center justify-center group-hover:shadow-glow transition-all duration-300">
              <UiIcon name="heart" :size="20" class="text-white" />
            </div>
            <span class="font-display text-xl font-bold text-surface-900">
              ACME CSR
            </span>
          </router-link>
          
          <!-- Desktop Navigation -->
          <nav class="hidden md:flex items-center space-x-1">
            <router-link
              v-for="item in navigation"
              :key="item.name"
              :to="item.to"
              class="px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
              :class="isActiveRoute(item.to) 
                ? 'bg-brand-50 text-brand-700' 
                : 'text-surface-600 hover:text-surface-900 hover:bg-surface-100'"
            >
              {{ item.name }}
            </router-link>
          </nav>
        </div>
        
        <!-- Right Side Actions -->
        <div class="flex items-center space-x-3">
          <!-- Search -->
          <div class="relative search-dropdown">
            <button
              class="p-2 rounded-lg text-surface-500 hover:text-surface-700 hover:bg-surface-100 transition-all duration-200"
              @click="toggleSearch"
            >
              <UiIcon name="search" :size="20" />
            </button>
            
            <!-- Search Dropdown -->
            <Transition name="dropdown">
              <div
                v-if="showSearch"
                class="absolute top-full right-0 mt-2 w-80 bg-white rounded-lg shadow-xl border border-surface-200 overflow-hidden"
              >
                <div class="p-3">
                  <form @submit.prevent="handleSearch">
                    <input
                      id="header-search"
                      v-model="searchQuery"
                      type="text"
                      placeholder="Search campaigns..."
                      class="w-full px-4 py-2 border border-surface-300 rounded-lg focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 text-sm"
                      @keydown.esc="showSearch = false"
                    />
                  </form>
                </div>
              </div>
            </Transition>
          </div>
          
          <!-- Notifications -->
          <div v-if="authStore.isAuthenticated" class="relative notifications-dropdown">
            <button
              class="relative p-2 rounded-lg text-surface-500 hover:text-surface-700 hover:bg-surface-100 transition-all duration-200"
              @click="toggleNotifications"
            >
              <UiIcon name="bell" :size="20" />
              <span
                v-if="notificationCount > 0"
                class="absolute -top-1 -right-1 w-5 h-5 bg-error-500 text-white text-xs rounded-full flex items-center justify-center font-medium"
              >
                {{ notificationCount > 9 ? '9+' : notificationCount }}
              </span>
            </button>
            
            <!-- Notifications Dropdown -->
            <Transition name="dropdown">
              <div
                v-if="showNotifications"
                class="absolute top-full right-0 mt-2 w-96 bg-white rounded-lg shadow-xl border border-surface-200 overflow-hidden"
              >
                <div class="p-4 border-b border-surface-200 flex items-center justify-between">
                  <h3 class="font-semibold text-surface-900">Notifications</h3>
                  <button
                    v-if="notificationCount > 0"
                    @click="handleMarkAllAsRead"
                    class="text-xs text-brand-600 hover:text-brand-700 font-medium"
                  >
                    Mark all as read
                  </button>
                </div>
                
                <div class="max-h-96 overflow-y-auto">
                  <div
                    v-if="notificationsStore.unreadNotifications.length === 0"
                    class="p-8 text-center text-surface-500"
                  >
                    <UiIcon name="bell" :size="48" class="mx-auto mb-2 opacity-50" />
                    <p class="text-sm">No new notifications</p>
                  </div>
                  
                  <button
                    v-for="notification in notificationsStore.unreadNotifications"
                    :key="notification.id"
                    @click="handleNotificationClick(notification)"
                    class="w-full p-4 hover:bg-surface-50 transition-colors text-left border-b border-surface-100 last:border-0"
                  >
                    <div class="flex items-start space-x-3">
                      <div
                        :class="[
                          'w-2 h-2 rounded-full mt-2 flex-shrink-0',
                          notification.type === 'success' ? 'bg-success-500' :
                          notification.type === 'error' ? 'bg-error-500' :
                          notification.type === 'warning' ? 'bg-warning-500' :
                          'bg-info-500'
                        ]"
                      ></div>
                      <div class="flex-1 min-w-0">
                        <p class="text-sm font-medium text-surface-900">
                          {{ notification.title }}
                        </p>
                        <p class="text-sm text-surface-600 mt-1">
                          {{ notification.message }}
                        </p>
                        <p class="text-xs text-surface-500 mt-1">
                          {{ formatNotificationTime(notification.timestamp) }}
                        </p>
                      </div>
                    </div>
                  </button>
                </div>
                
                <div
                  v-if="notificationsStore.unreadNotifications.length > 0"
                  class="p-3 border-t border-surface-200 text-center"
                >
                  <router-link
                    to="/notifications"
                    class="text-sm text-brand-600 hover:text-brand-700 font-medium"
                    @click="showNotifications = false"
                  >
                    View all notifications
                  </router-link>
                </div>
              </div>
            </Transition>
          </div>
          
          <!-- User Menu -->
          <UiDropdown
            v-if="authStore.isAuthenticated"
            placement="bottom-end"
            ref="userDropdownRef"
          >
            <template #trigger="{ isOpen }">
              <button
                class="flex items-center space-x-2 p-2 rounded-lg hover:bg-surface-100 transition-all duration-200"
              >
                <UiAvatar
                  :name="authStore.user?.name"
                  :src="authStore.user?.avatar"
                  size="sm"
                />
                <UiIcon
                  name="chevron_down"
                  :size="16"
                  class="text-surface-500 transition-transform"
                  :class="{ 'rotate-180': isOpen }"
                />
              </button>
            </template>
            
            <div class="px-4 py-3 border-b border-surface-200">
              <p class="text-sm font-medium text-surface-900">{{ authStore.user?.name }}</p>
              <p class="text-xs text-surface-500">{{ authStore.user?.email }}</p>
            </div>
            
            <UiDropdownItem
              v-for="item in userMenuItems"
              :key="item.name"
              :icon="item.icon"
              tag="router-link"
              :to="item.to"
            >
              {{ item.name }}
            </UiDropdownItem>
            
            <UiDropdownItem
              icon="log_out"
              variant="danger"
              @click="handleLogout"
            >
              Sign out
            </UiDropdownItem>
          </UiDropdown>
          
          <!-- Auth Buttons -->
          <div v-else class="flex items-center space-x-2">
            <UiButton
              variant="ghost"
              size="sm"
              tag="router-link"
              to="/auth/login"
            >
              Sign in
            </UiButton>
            <UiButton
              variant="primary"
              size="sm"
              tag="router-link"
              to="/auth/register"
            >
              Get started
            </UiButton>
          </div>
          
          <!-- Mobile Menu Toggle -->
          <button
            class="md:hidden p-2 rounded-lg text-surface-500 hover:text-surface-700 hover:bg-surface-100 transition-all duration-200"
            @click="toggleMobileMenu"
          >
            <UiIcon :name="showMobileMenu ? 'x' : 'menu'" :size="20" />
          </button>
        </div>
      </div>
      
      <!-- Mobile Navigation -->
      <Transition name="mobile-menu">
        <div v-if="showMobileMenu" class="md:hidden border-t border-surface-200 py-4">
          <nav class="space-y-1">
            <router-link
              v-for="item in navigation"
              :key="item.name"
              :to="item.to"
              class="block px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
              :class="isActiveRoute(item.to) 
                ? 'bg-brand-50 text-brand-700' 
                : 'text-surface-600 hover:text-surface-900 hover:bg-surface-100'"
              @click="showMobileMenu = false"
            >
              {{ item.name }}
            </router-link>
          </nav>
        </div>
      </Transition>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationsStore } from '@/stores/notifications'
import UiIcon from '../ui/UiIcon.vue'
import UiButton from '../ui/UiButton.vue'
import UiDropdown from '../ui/UiDropdown.vue'
import UiDropdownItem from '../ui/UiDropdownItem.vue'
import UiAvatar from '../ui/UiAvatar.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const notificationsStore = useNotificationsStore()

const showMobileMenu = ref(false)
const showSearch = ref(false)
const showNotifications = ref(false)
const searchQuery = ref('')
const userDropdownRef = ref<InstanceType<typeof UiDropdown>>()
const notificationDropdownRef = ref<InstanceType<typeof UiDropdown>>()

// Get notification count from store
const notificationCount = computed(() => notificationsStore.unreadCount)

const navigation = [
  { name: 'Home', to: '/' },
  { name: 'Campaigns', to: '/campaigns' },
  { name: 'About', to: '/about' }
]

const userMenuItems = computed(() => {
  const items = [
    { name: 'Dashboard', to: '/dashboard', icon: 'home' },
    { name: 'Profile', to: '/profile', icon: 'user' },
    { name: 'Settings', to: '/settings', icon: 'settings' }
  ]
  
  if (authStore.isAdmin) {
    items.push({ name: 'Admin', to: '/admin', icon: 'settings' })
  }
  
  return items
})


const isActiveRoute = (to: string) => {
  return route.path === to || (to !== '/' && route.path.startsWith(to))
}

const toggleMobileMenu = () => {
  showMobileMenu.value = !showMobileMenu.value
  userDropdownRef.value?.close()
}

const toggleSearch = () => {
  showSearch.value = !showSearch.value
  if (showSearch.value) {
    showNotifications.value = false
    // Focus search input after render
    setTimeout(() => {
      document.getElementById('header-search')?.focus()
    }, 100)
  }
}

const toggleNotifications = () => {
  showNotifications.value = !showNotifications.value
  if (showNotifications.value) {
    showSearch.value = false
  }
}

const handleSearch = () => {
  if (searchQuery.value.trim()) {
    router.push({ path: '/campaigns', query: { search: searchQuery.value } })
    showSearch.value = false
    searchQuery.value = ''
  }
}

const handleNotificationClick = (notification: any) => {
  notificationsStore.markAsRead(notification.id)
  if (notification.actionUrl) {
    router.push(notification.actionUrl)
  }
  showNotifications.value = false
}

const handleMarkAllAsRead = () => {
  notificationsStore.markAllAsRead()
}

const formatNotificationTime = (timestamp: Date) => {
  const now = new Date()
  const diff = now.getTime() - timestamp.getTime()
  const minutes = Math.floor(diff / 60000)
  const hours = Math.floor(diff / 3600000)
  const days = Math.floor(diff / 86400000)

  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  if (hours < 24) return `${hours}h ago`
  if (days < 7) return `${days}d ago`
  return timestamp.toLocaleDateString()
}

const handleLogout = async () => {
  await authStore.logout()
  userDropdownRef.value?.close()
  router.push('/')
}

// Load notifications on mount
onMounted(() => {
  if (authStore.isAuthenticated) {
    notificationsStore.loadNotifications()
  }
})

// Close dropdowns when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (showNotifications.value && !target.closest('.notifications-dropdown')) {
    showNotifications.value = false
  }
  if (showSearch.value && !target.closest('.search-dropdown')) {
    showSearch.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.2s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-10px) scale(0.95);
}

.mobile-menu-enter-active,
.mobile-menu-leave-active {
  transition: all 0.3s ease;
}

.mobile-menu-enter-from,
.mobile-menu-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>