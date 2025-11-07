<template>
  <Teleport to="body">
    <div class="fixed top-4 right-4 z-50 space-y-3 max-w-sm">
      <TransitionGroup name="notification" tag="div">
        <div
          v-for="notification in notifications"
          :key="notification.id"
          :class="notificationClasses(notification)"
          class="notification-item"
        >
          <div class="flex">
            <div class="flex-shrink-0">
              <UiIcon :name="getIcon(notification.type)" :size="20" />
            </div>
            <div class="ml-3 flex-1">
              <p class="text-sm font-medium">{{ notification.title }}</p>
              <p v-if="notification.message" class="mt-1 text-sm opacity-90">
                {{ notification.message }}
              </p>
            </div>
            <div class="ml-4 flex-shrink-0">
              <button
                class="inline-flex text-current hover:opacity-75 transition-opacity"
                @click="removeNotification(notification.id)"
              >
                <UiIcon name="x" :size="16" />
              </button>
            </div>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useNotificationStore } from '@/stores/notification'
import UiIcon from './UiIcon.vue'

const notificationStore = useNotificationStore()

const notifications = computed(() => notificationStore.notifications)

const notificationClasses = (notification: any) => {
  const baseClasses = 'pointer-events-auto w-full max-w-sm rounded-lg shadow-lg ring-1 ring-black ring-opacity-5 p-4 animate-slide-down'
  
  switch (notification.type) {
    case 'success':
      return `${baseClasses} bg-success-50 text-success-800 ring-success-200`
    case 'error':
      return `${baseClasses} bg-error-50 text-error-800 ring-error-200`
    case 'warning':
      return `${baseClasses} bg-warning-50 text-warning-800 ring-warning-200`
    case 'info':
    default:
      return `${baseClasses} bg-brand-50 text-brand-800 ring-brand-200`
  }
}

const getIcon = (type: string) => {
  switch (type) {
    case 'success':
      return 'check'
    case 'error':
      return 'alert_circle'
    case 'warning':
      return 'alert_circle'
    case 'info':
    default:
      return 'info'
  }
}

const removeNotification = (id: string) => {
  notificationStore.remove(id)
}
</script>

<style scoped>
.notification-enter-active,
.notification-leave-active {
  transition: all 0.3s ease;
}

.notification-enter-from {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}

.notification-leave-to {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}

.notification-move {
  transition: transform 0.3s ease;
}
</style>