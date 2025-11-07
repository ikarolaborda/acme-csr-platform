<template>
  <div v-if="active" class="animate-fade-in">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface TabPanelProps {
  value: string
  activeTab: string
}

const props = defineProps<TabPanelProps>()

const active = computed(() => props.value === props.activeTab)
</script>

