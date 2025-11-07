<template>
  <footer class="bg-surface-900 text-white">
    <div class="container mx-auto py-12">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-8">
        <!-- Brand Section -->
        <div class="col-span-1 md:col-span-2">
          <div class="flex items-center gap-3 mb-4">
            <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-brand-600 to-accent-600 flex items-center justify-center shadow-lg">
              <UiIcon name="heart" class="w-6 h-6 text-white" />
            </div>
            <span class="text-xl font-bold">ACME CSR Platform</span>
          </div>
          <p class="text-surface-400 text-sm mb-4 max-w-md">
            Empowering communities through corporate social responsibility. 
            Join us in making a difference, one campaign at a time.
          </p>
          <div class="flex gap-3">
            <a
              v-for="social in socialLinks"
              :key="social.name"
              :href="social.href"
              target="_blank"
              rel="noopener noreferrer"
              class="w-10 h-10 rounded-lg bg-surface-800 hover:bg-brand-600 flex items-center justify-center transition-colors"
              :aria-label="social.name"
            >
              <UiIcon :name="social.icon" class="w-5 h-5" />
            </a>
          </div>
        </div>

        <!-- Quick Links -->
        <div>
          <h4 class="font-semibold text-white mb-4">Quick Links</h4>
          <ul class="space-y-2">
            <li v-for="link in quickLinks" :key="link.name">
              <router-link
                :to="link.to"
                class="text-surface-400 hover:text-white text-sm transition-colors"
              >
                {{ link.name }}
              </router-link>
            </li>
          </ul>
        </div>

        <!-- Resources -->
        <div>
          <h4 class="font-semibold text-white mb-4">Resources</h4>
          <ul class="space-y-2">
            <li v-for="resource in resources" :key="resource.name">
              <router-link
                :to="resource.to"
                class="text-surface-400 hover:text-white text-sm transition-colors"
              >
                {{ resource.name }}
              </router-link>
            </li>
          </ul>
        </div>
      </div>

      <!-- Bottom Bar -->
      <div class="mt-12 pt-8 border-t border-surface-800">
        <div class="flex flex-col md:flex-row justify-between items-center gap-4">
          <p class="text-surface-400 text-sm">
            &copy; {{ currentYear }} ACME Corporation. All rights reserved.
          </p>
          <div class="flex gap-6">
            <router-link
              v-for="legal in legalLinks"
              :key="legal.name"
              :to="legal.to"
              class="text-surface-400 hover:text-white text-sm transition-colors"
            >
              {{ legal.name }}
            </router-link>
          </div>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UiIcon from '@/components/ui/UiIcon.vue'

const currentYear = computed(() => new Date().getFullYear())

const socialLinks = [
  { name: 'Twitter', icon: 'twitter', href: 'https://twitter.com' },
  { name: 'LinkedIn', icon: 'linkedin', href: 'https://linkedin.com' },
  { name: 'GitHub', icon: 'github', href: 'https://github.com' },
  { name: 'Instagram', icon: 'instagram', href: 'https://instagram.com' }
]

const quickLinks = [
  { name: 'Home', to: '/' },
  { name: 'Campaigns', to: '/campaigns' },
  { name: 'Dashboard', to: '/dashboard' },
  { name: 'Create Campaign', to: '/campaigns/create' }
]

const resources = [
  { name: 'About Us', to: '/about' },
  { name: 'Blog', to: '/blog' },
  { name: 'Help Center', to: '/help' },
  { name: 'Contact', to: '/contact' }
]

const legalLinks = [
  { name: 'Privacy Policy', to: '/privacy' },
  { name: 'Terms of Service', to: '/terms' },
  { name: 'Cookie Policy', to: '/cookies' }
]
</script>
