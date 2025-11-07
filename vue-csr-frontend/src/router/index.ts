import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/NewHome.vue')
    },
    {
      path: '/auth/login',
      name: 'login',
      component: () => import('@/views/auth/NewLogin.vue')
    },
    {
      path: '/auth/register',
      name: 'register',
      component: () => import('@/views/auth/NewRegister.vue')
    },
    // Legacy redirects
    {
      path: '/login',
      redirect: '/auth/login'
    },
    {
      path: '/register',
      redirect: '/auth/register'
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('@/views/NewDashboard.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/campaigns',
      name: 'campaigns',
      component: () => import('@/views/campaigns/NewIndex.vue')
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('@/views/About.vue')
    },
    {
      path: '/campaigns/create',
      name: 'campaign-create',
      component: () => import('@/views/campaigns/NewCreate.vue'),
      meta: { requiresAuth: true }
    },
    {
      path: '/profile',
      name: 'profile',
      component: () => import('@/views/Profile.vue'),
      meta: { requiresAuth: true }
    }
  ]
})

// Navigation guard
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login')
  } else {
    next()
  }
})

export default router