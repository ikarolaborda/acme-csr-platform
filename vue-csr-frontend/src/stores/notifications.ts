import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

export interface Notification {
  id: string
  title: string
  message: string
  type: 'info' | 'success' | 'warning' | 'error'
  read: boolean
  timestamp: Date
  actionUrl?: string
}

export const useNotificationsStore = defineStore('notifications', () => {
  // State
  const notifications = ref<Notification[]>([
    {
      id: '1',
      title: 'New Donation',
      message: 'John Doe donated $100 to Clean Water Initiative',
      type: 'success',
      read: false,
      timestamp: new Date(Date.now() - 1000 * 60 * 5), // 5 minutes ago
      actionUrl: '/campaigns/clean-water-initiative'
    },
    {
      id: '2',
      title: 'Campaign Milestone',
      message: 'Education for All reached 75% of its goal!',
      type: 'info',
      read: false,
      timestamp: new Date(Date.now() - 1000 * 60 * 30), // 30 minutes ago
      actionUrl: '/campaigns/education-for-all'
    },
    {
      id: '3',
      title: 'Campaign Approved',
      message: 'Your campaign "Green Earth" has been approved',
      type: 'success',
      read: false,
      timestamp: new Date(Date.now() - 1000 * 60 * 60 * 2), // 2 hours ago
      actionUrl: '/campaigns/green-earth'
    }
  ])

  // Getters
  const unreadCount = computed(() => 
    notifications.value.filter(n => !n.read).length
  )

  const unreadNotifications = computed(() => 
    notifications.value.filter(n => !n.read).sort((a, b) => 
      b.timestamp.getTime() - a.timestamp.getTime()
    )
  )

  const allNotifications = computed(() => 
    [...notifications.value].sort((a, b) => 
      b.timestamp.getTime() - a.timestamp.getTime()
    )
  )

  // Actions
  function markAsRead(id: string) {
    const notification = notifications.value.find(n => n.id === id)
    if (notification) {
      notification.read = true
    }
  }

  function markAllAsRead() {
    notifications.value.forEach(n => n.read = true)
  }

  function addNotification(notification: Omit<Notification, 'id' | 'timestamp'>) {
    notifications.value.push({
      ...notification,
      id: Date.now().toString(),
      timestamp: new Date()
    })
  }

  function removeNotification(id: string) {
    const index = notifications.value.findIndex(n => n.id === id)
    if (index !== -1) {
      notifications.value.splice(index, 1)
    }
  }

  function clearAll() {
    notifications.value = []
  }

  // Load notifications from API
  async function loadNotifications() {
    try {
      // Try to load notifications from API
      const response = await api.get('/user/notifications')
      
      if (response.data.notifications) {
        notifications.value = response.data.notifications.map((n: any) => ({
          id: n.id,
          title: n.title,
          message: n.message,
          type: n.type || 'info',
          read: n.read || n.is_read || false,
          timestamp: new Date(n.timestamp || n.created_at),
          actionUrl: n.action_url || n.actionUrl
        }))
      }
    } catch (error) {
      console.info('Notifications API not available, using mock data')
      
      // Use mock data as fallback (already initialized in state)
      // This allows the app to work even without the API
    }
  }

  return {
    // State
    notifications,
    
    // Getters
    unreadCount,
    unreadNotifications,
    allNotifications,
    
    // Actions
    markAsRead,
    markAllAsRead,
    addNotification,
    removeNotification,
    clearAll,
    loadNotifications
  }
})

