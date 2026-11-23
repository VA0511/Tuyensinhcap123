<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  variant?: string
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
  class: ''
})

const cardClasses = computed(() => 'card ' + (props.class || ''))
</script>

<template>
  <div
    :class="cardClasses"
  >
    <slot />
  </div>
</template>

<style scoped>
.card {
  background: white;
  border-radius: 12px;
  padding: 16px;
  border: 1px solid #e0e0e0;
}
</style>