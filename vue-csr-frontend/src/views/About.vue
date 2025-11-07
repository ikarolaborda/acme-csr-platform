<template>
  <AppLayout>
    <!-- Hero Section -->
    <div class="relative bg-gradient-to-br from-brand-600 via-brand-700 to-accent-600 text-white py-20">
      <div class="absolute inset-0 opacity-10">
        <div class="absolute top-0 left-0 w-96 h-96 bg-brand-400 rounded-full mix-blend-multiply filter blur-3xl animate-float"></div>
        <div class="absolute top-0 right-0 w-96 h-96 bg-accent-400 rounded-full mix-blend-multiply filter blur-3xl animate-float" style="animation-delay: 2s;"></div>
      </div>
      
      <div class="container mx-auto px-4 relative z-10">
        <div class="max-w-3xl mx-auto text-center">
          <h1 class="text-4xl md:text-5xl font-bold mb-6">About ACME CSR Platform</h1>
          <p class="text-xl text-white/90">
            Empowering communities through corporate social responsibility. Together, we're making a difference, one campaign at a time.
          </p>
        </div>
      </div>
    </div>

    <!-- Mission Section -->
    <div class="py-16 bg-white">
      <div class="container mx-auto px-4">
        <div class="max-w-4xl mx-auto">
          <div class="text-center mb-12">
            <h2 class="text-3xl font-bold text-surface-900 mb-4">Our Mission</h2>
            <p class="text-lg text-surface-600">
              We believe that businesses have the power to create positive change in the world.
            </p>
          </div>

          <div class="grid md:grid-cols-3 gap-8">
            <UiCard variant="outlined" class="text-center hover:shadow-lg transition-shadow">
              <template #default>
                <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-brand-100 mb-4">
                  <UiIcon name="heart" class="w-8 h-8 text-brand-600" />
                </div>
                <h3 class="text-xl font-semibold mb-2">Impact</h3>
                <p class="text-surface-600">
                  Create meaningful change in communities through targeted CSR initiatives
                </p>
              </template>
            </UiCard>

            <UiCard variant="outlined" class="text-center hover:shadow-lg transition-shadow">
              <template #default>
                <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-accent-100 mb-4">
                  <UiIcon name="users" class="w-8 h-8 text-accent-600" />
                </div>
                <h3 class="text-xl font-semibold mb-2">Collaboration</h3>
                <p class="text-surface-600">
                  Bring together employees, organizations, and communities to work toward common goals
                </p>
              </template>
            </UiCard>

            <UiCard variant="outlined" class="text-center hover:shadow-lg transition-shadow">
              <template #default>
                <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-success-100 mb-4">
                  <UiIcon name="trending_up" class="w-8 h-8 text-success-600" />
                </div>
                <h3 class="text-xl font-semibold mb-2">Growth</h3>
                <p class="text-surface-600">
                  Foster a culture of giving and social responsibility that grows with your organization
                </p>
              </template>
            </UiCard>
          </div>
        </div>
      </div>
    </div>

    <!-- Story Section -->
    <div class="py-16 bg-surface-50">
      <div class="container mx-auto px-4">
        <div class="max-w-4xl mx-auto">
          <div class="grid md:grid-cols-2 gap-12 items-center">
            <div>
              <h2 class="text-3xl font-bold text-surface-900 mb-6">Our Story</h2>
              <div class="space-y-4 text-surface-600">
                <p>
                  ACME CSR Platform was born from a simple idea: what if we could make it easy for companies to give back to their communities?
                </p>
                <p>
                  Founded in 2020, we've grown from a small startup to a platform that has helped hundreds of organizations launch successful CSR campaigns, raising millions for causes that matter.
                </p>
                <p>
                  Today, we're proud to be a trusted partner for businesses of all sizes, helping them make a positive impact while engaging their employees and strengthening their communities.
                </p>
              </div>
            </div>
            <div class="relative">
              <UiCard variant="glass" class="p-8">
                <template #default>
                  <div class="space-y-6">
                    <div class="flex items-center gap-4">
                      <div class="w-12 h-12 rounded-full bg-brand-600 flex items-center justify-center text-white text-xl font-bold">
                        500+
                      </div>
                      <div>
                        <div class="font-semibold text-surface-900">Campaigns Launched</div>
                        <div class="text-sm text-surface-600">Across various causes</div>
                      </div>
                    </div>
                    <div class="flex items-center gap-4">
                      <div class="w-12 h-12 rounded-full bg-accent-600 flex items-center justify-center text-white text-xl font-bold">
                        $5M+
                      </div>
                      <div>
                        <div class="font-semibold text-surface-900">Raised</div>
                        <div class="text-sm text-surface-600">For communities in need</div>
                      </div>
                    </div>
                    <div class="flex items-center gap-4">
                      <div class="w-12 h-12 rounded-full bg-success-600 flex items-center justify-center text-white text-xl font-bold">
                        10k+
                      </div>
                      <div>
                        <div class="font-semibold text-surface-900">Contributors</div>
                        <div class="text-sm text-surface-600">Making a difference</div>
                      </div>
                    </div>
                  </div>
                </template>
              </UiCard>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Values Section -->
    <div class="py-16 bg-white">
      <div class="container mx-auto px-4">
        <div class="max-w-4xl mx-auto">
          <div class="text-center mb-12">
            <h2 class="text-3xl font-bold text-surface-900 mb-4">Our Values</h2>
            <p class="text-lg text-surface-600">
              These principles guide everything we do
            </p>
          </div>

          <div class="grid md:grid-cols-2 gap-8">
            <div class="flex gap-4">
              <div class="flex-shrink-0">
                <div class="w-10 h-10 rounded-lg bg-brand-100 flex items-center justify-center">
                  <UiIcon name="check" class="w-5 h-5 text-brand-600" />
                </div>
              </div>
              <div>
                <h3 class="text-lg font-semibold mb-2">Transparency</h3>
                <p class="text-surface-600">
                  We believe in open communication and clear reporting on how funds are used and the impact they create.
                </p>
              </div>
            </div>

            <div class="flex gap-4">
              <div class="flex-shrink-0">
                <div class="w-10 h-10 rounded-lg bg-accent-100 flex items-center justify-center">
                  <UiIcon name="check" class="w-5 h-5 text-accent-600" />
                </div>
              </div>
              <div>
                <h3 class="text-lg font-semibold mb-2">Integrity</h3>
                <p class="text-surface-600">
                  We uphold the highest ethical standards in all our operations and partnerships.
                </p>
              </div>
            </div>

            <div class="flex gap-4">
              <div class="flex-shrink-0">
                <div class="w-10 h-10 rounded-lg bg-success-100 flex items-center justify-center">
                  <UiIcon name="check" class="w-5 h-5 text-success-600" />
                </div>
              </div>
              <div>
                <h3 class="text-lg font-semibold mb-2">Innovation</h3>
                <p class="text-surface-600">
                  We constantly seek new ways to make giving back easier, more effective, and more engaging.
                </p>
              </div>
            </div>

            <div class="flex gap-4">
              <div class="flex-shrink-0">
                <div class="w-10 h-10 rounded-lg bg-warning-100 flex items-center justify-center">
                  <UiIcon name="check" class="w-5 h-5 text-warning-600" />
                </div>
              </div>
              <div>
                <h3 class="text-lg font-semibold mb-2">Inclusivity</h3>
                <p class="text-surface-600">
                  We welcome diverse perspectives and ensure everyone has a voice in creating positive change.
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- CTA Section -->
    <div class="py-16 bg-gradient-to-br from-brand-600 to-accent-600 text-white">
      <div class="container mx-auto px-4">
        <div class="max-w-3xl mx-auto text-center">
          <h2 class="text-3xl font-bold mb-4">Ready to Make a Difference?</h2>
          <p class="text-xl text-white/90 mb-8">
            Join us in creating positive change in communities around the world.
          </p>
          <div class="flex flex-col sm:flex-row gap-4 justify-center">
            <UiButton
              variant="accent"
              size="lg"
              @click="$router.push('/campaigns')"
              class="bg-white text-brand-700 hover:bg-white/90"
            >
              Browse Campaigns
            </UiButton>
            <UiButton
              variant="outline"
              size="lg"
              @click="$router.push('/campaigns/create')"
              class="border-white text-white hover:bg-white/10"
            >
              Start a Campaign
            </UiButton>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import UiCard from '@/components/ui/UiCard.vue'
import UiButton from '@/components/ui/UiButton.vue'
import UiIcon from '@/components/ui/UiIcon.vue'
</script>

