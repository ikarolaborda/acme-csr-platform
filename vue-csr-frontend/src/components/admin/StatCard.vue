<template>
  <div class="bg-white overflow-hidden shadow rounded-lg">
    <div class="p-5">
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <div
            :class="[
              'flex items-center justify-center h-10 w-10 rounded-md text-white text-lg',
              colorClasses[color]
            ]"
          >
            {{ icon }}
          </div>
        </div>
        <div class="ml-5 w-0 flex-1">
          <dl>
            <dt class="text-sm font-medium text-gray-500 truncate">{{ title }}</dt>
            <dd class="flex items-baseline">
              <div class="text-2xl font-semibold text-gray-900">{{ displayValue }}</div>
              <div
                v-if="trend"
                :class="[
                  'ml-2 flex items-baseline text-sm font-semibold',
                  trend.direction === 'up' ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <svg
                  :class="[
                    'self-center flex-shrink-0 h-5 w-5',
                    trend.direction === 'up' ? 'text-green-500' : 'text-red-500'
                  ]"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    v-if="trend.direction === 'up'"
                    fill-rule="evenodd"
                    d="M5.293 9.707a1 1 0 010-1.414l4-4a1 1 0 011.414 0l4 4a1 1 0 01-1.414 1.414L11 7.414V15a1 1 0 11-2 0V7.414L6.707 9.707a1 1 0 01-1.414 0z"
                    clip-rule="evenodd"
                  />
                  <path
                    v-else
                    fill-rule="evenodd"
                    d="M14.707 10.293a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 111.414-1.414L9 12.586V5a1 1 0 012 0v7.586l2.293-2.293a1 1 0 011.414 0z"
                    clip-rule="evenodd"
                  />
                </svg>
                <span class="sr-only">
                  {{ trend.direction === 'up' ? 'Increased' : 'Decreased' }} by
                </span>
                {{ trend.value }}%
              </div>
            </dd>
            <dd v-if="subtitle" class="text-sm text-gray-500 mt-1">{{ subtitle }}</dd>
          </dl>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  title: string
  value: number | string
  subtitle?: string
  icon: string
  color: 'blue' | 'green' | 'purple' | 'red' | 'yellow'
  trend?: {
    value: number
    direction: 'up' | 'down'
  }
}

const props = defineProps<Props>()

const colorClasses = {
  blue: 'bg-blue-500',
  green: 'bg-green-500',
  purple: 'bg-purple-500',
  red: 'bg-red-500',
  yellow: 'bg-yellow-500'
}

const displayValue = computed(() => {
  if (typeof props.value === 'number') {
    // Format large numbers
    if (props.value >= 1000000) {
      return (props.value / 1000000).toFixed(1) + 'M'
    }
    if (props.value >= 1000) {
      return (props.value / 1000).toFixed(1) + 'K'
    }
    return props.value.toLocaleString()
  }
  return props.value
})
</script>