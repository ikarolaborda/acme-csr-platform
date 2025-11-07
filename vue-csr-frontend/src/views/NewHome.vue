<template>
  <div class="min-h-screen bg-gradient-to-b from-surface-50 to-white">
    <!-- Hero Section -->
    <section class="relative overflow-hidden">
      <!-- Background Decorations -->
      <div class="absolute inset-0 overflow-hidden pointer-events-none">
        <div class="absolute -top-40 -right-40 w-80 h-80 bg-brand-200 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-float"></div>
        <div class="absolute -bottom-40 -left-40 w-80 h-80 bg-accent-200 rounded-full mix-blend-multiply filter blur-3xl opacity-30 animate-float" style="animation-delay: 1s;"></div>
        <div class="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-96 h-96 bg-brand-100 rounded-full mix-blend-multiply filter blur-3xl opacity-20 animate-pulse-glow"></div>
      </div>

      <div class="container mx-auto px-4 py-20 md:py-32 relative">
        <div class="max-w-4xl mx-auto text-center">
          <div class="inline-flex items-center gap-2 px-4 py-2 bg-brand-100 rounded-full text-brand-700 text-sm font-medium mb-6 animate-slide-down">
            <span class="w-2 h-2 bg-brand-600 rounded-full animate-pulse"></span>
            Making a difference together
          </div>
          
          <h1 class="text-5xl md:text-7xl font-bold text-surface-900 mb-6 animate-slide-up">
            Empower <span class="bg-gradient-to-r from-brand-600 to-accent-600 bg-clip-text text-transparent">Communities</span>
            <br />Through CSR
          </h1>
          
          <p class="text-xl text-surface-600 mb-10 max-w-2xl mx-auto animate-fade-in" style="animation-delay: 0.2s;">
            Join your colleagues in creating positive impact through company-sponsored charitable campaigns.
            Together, we can make the world a better place.
          </p>
          
          <div class="flex flex-col sm:flex-row items-center justify-center gap-4 animate-fade-in" style="animation-delay: 0.4s;">
            <UiButton
              tag="router-link"
              to="/campaigns"
              variant="primary"
              size="xl"
              :gradient="true"
              icon="arrow-right"
              iconPosition="right"
              rounded="full"
            >
              Explore Campaigns
            </UiButton>
            <UiButton
              tag="router-link"
              to="/auth/register"
              variant="outline"
              size="xl"
              icon="user-plus"
              rounded="full"
            >
              Get Started
            </UiButton>
          </div>

          <!-- Stats -->
          <div class="grid grid-cols-3 gap-8 mt-20 animate-slide-up" style="animation-delay: 0.6s;">
            <div v-for="stat in stats" :key="stat.label" class="text-center">
              <div class="text-4xl md:text-5xl font-bold bg-gradient-to-r from-brand-700 to-accent-600 bg-clip-text text-transparent mb-2">
                {{ stat.value }}
              </div>
              <div class="text-sm text-surface-600">{{ stat.label }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="py-20 md:py-32 bg-white">
      <div class="container mx-auto px-4">
        <div class="text-center mb-16">
          <h2 class="text-4xl md:text-5xl font-bold text-surface-900 mb-4">
            Why Choose Our Platform
          </h2>
          <p class="text-xl text-surface-600 max-w-2xl mx-auto">
            Everything you need to create, manage, and participate in meaningful CSR campaigns
          </p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
          <UiCard
            v-for="(feature, index) in features"
            :key="feature.title"
            variant="elevated"
            hoverable
            class="group animate-slide-up"
            :style="`animation-delay: ${index * 0.1}s;`"
          >
            <template #default>
              <div class="text-center">
                <div class="w-16 h-16 mx-auto mb-6 rounded-2xl bg-gradient-to-br from-brand-500 to-accent-600 flex items-center justify-center shadow-lg group-hover:shadow-xl group-hover:scale-110 transition-all duration-300">
                  <UiIcon :name="feature.icon" class="w-8 h-8 text-white" />
                </div>
                <h3 class="text-xl font-semibold text-surface-900 mb-3">
                  {{ feature.title }}
                </h3>
                <p class="text-surface-600">
                  {{ feature.description }}
                </p>
              </div>
            </template>
          </UiCard>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="py-20 md:py-32 relative overflow-hidden">
      <div class="absolute inset-0 bg-gradient-to-br from-brand-600 to-accent-600"></div>
      <div class="absolute inset-0 opacity-10">
        <div class="absolute top-0 left-0 w-full h-full" style="background-image: url('data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iNjAiIGhlaWdodD0iNjAiIHhtbG5zPSJodHRwOi8vd3d3LnczLm9yZy8yMDAwL3N2ZyI+PGRlZnM+PHBhdHRlcm4gaWQ9ImdyaWQiIHdpZHRoPSI2MCIgaGVpZ2h0PSI2MCIgcGF0dGVyblVuaXRzPSJ1c2VyU3BhY2VPblVzZSI+PHBhdGggZD0iTSAxMCAwIEwgMCAwIDAgMTAiIGZpbGw9Im5vbmUiIHN0cm9rZT0id2hpdGUiIHN0cm9rZS13aWR0aD0iMSIvPjwvcGF0dGVybj48L2RlZnM+PHJlY3Qgd2lkdGg9IjEwMCUiIGhlaWdodD0iMTAwJSIgZmlsbD0idXJsKCNncmlkKSIvPjwvc3ZnPg==');"></div>
      </div>
      
      <div class="container mx-auto px-4 relative">
        <div class="max-w-3xl mx-auto text-center text-white">
          <h2 class="text-4xl md:text-5xl font-bold mb-6 animate-slide-up">
            Ready to Make an Impact?
          </h2>
          <p class="text-xl mb-10 text-white/90 animate-fade-in" style="animation-delay: 0.2s;">
            Join thousands of employees making a difference through corporate social responsibility
          </p>
          <UiButton
            tag="router-link"
            to="/auth/register"
            variant="accent"
            size="xl"
            :gradient="false"
            icon="arrow-right"
            iconPosition="right"
            rounded="full"
            class="bg-white text-brand-700 hover:bg-surface-50 animate-scale-in"
            style="animation-delay: 0.4s;"
          >
            Start Your Journey
          </UiButton>
        </div>
      </div>
    </section>

    <!-- Recent Campaigns Preview -->
    <section class="py-20 md:py-32 bg-surface-50">
      <div class="container mx-auto px-4">
        <div class="flex justify-between items-center mb-12">
          <div>
            <h2 class="text-4xl font-bold text-surface-900 mb-2">
              Featured Campaigns
            </h2>
            <p class="text-lg text-surface-600">
              Discover campaigns making a real difference
            </p>
          </div>
          <UiButton
            tag="router-link"
            to="/campaigns"
            variant="ghost"
            icon="arrow-right"
            iconPosition="right"
          >
            View All
          </UiButton>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
          <UiCard
            v-for="(campaign, index) in featuredCampaigns"
            :key="campaign.id"
            variant="elevated"
            hoverable
            tag="router-link"
            to="/campaigns"
            padding="none"
            class="animate-slide-up"
            :style="`animation-delay: ${index * 0.1}s;`"
          >
            <template #image>
              <div class="h-48 bg-gradient-to-br" :class="campaign.gradient">
                <div class="h-full flex items-center justify-center">
                  <UiIcon :name="campaign.icon" class="w-16 h-16 text-white/80" />
                </div>
              </div>
            </template>
            <template #default>
              <div class="p-6">
                <UiBadge variant="primary" class="mb-3">
                  {{ campaign.category }}
                </UiBadge>
                <h3 class="text-lg font-semibold text-surface-900 mb-2">
                  {{ campaign.title }}
                </h3>
                <p class="text-sm text-surface-600 mb-4">
                  {{ campaign.description }}
                </p>
                <UiProgress
                  :value="campaign.raised"
                  :max="campaign.goal"
                  variant="accent"
                  showPercentage
                  :label="`$${campaign.raised.toLocaleString()} raised of $${campaign.goal.toLocaleString()}`"
                />
              </div>
            </template>
          </UiCard>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiBadge from '@/components/ui/UiBadge.vue'
import UiIcon from '@/components/ui/UiIcon.vue'
import UiProgress from '@/components/ui/UiProgress.vue'

const stats = [
  { value: '500+', label: 'Active Campaigns' },
  { value: '$2.5M+', label: 'Funds Raised' },
  { value: '10K+', label: 'Contributors' }
]

const features = [
  {
    icon: 'target',
    title: 'Easy Campaign Creation',
    description: 'Create and launch campaigns in minutes with our intuitive platform'
  },
  {
    icon: 'users',
    title: 'Community Driven',
    description: 'Connect with colleagues and make a collective impact'
  },
  {
    icon: 'trending-up',
    title: 'Track Impact',
    description: 'Real-time analytics and reporting on campaign progress'
  },
  {
    icon: 'shield',
    title: 'Secure & Transparent',
    description: 'Bank-grade security with complete transparency'
  },
  {
    icon: 'heart',
    title: 'Multiple Causes',
    description: 'Support diverse causes from education to environment'
  },
  {
    icon: 'award',
    title: 'Recognition',
    description: 'Get recognized for your contributions and impact'
  }
]

const featuredCampaigns = ref([
  {
    id: 1,
    title: 'Clean Water Initiative',
    description: 'Providing clean water access to rural communities',
    category: 'Environment',
    icon: 'droplet',
    gradient: 'from-blue-500 to-cyan-600',
    raised: 32000,
    goal: 50000
  },
  {
    id: 2,
    title: 'Educational Scholarships',
    description: 'Supporting underprivileged students with educational opportunities',
    category: 'Education',
    icon: 'book',
    gradient: 'from-purple-500 to-pink-600',
    raised: 18500,
    goal: 25000
  },
  {
    id: 3,
    title: 'Community Health Center',
    description: 'Building a health center to serve local community members',
    category: 'Health',
    icon: 'heart',
    gradient: 'from-red-500 to-orange-600',
    raised: 41000,
    goal: 75000
  }
])
</script>
