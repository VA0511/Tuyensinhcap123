<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  label: string
  variant?: string
}

const props = withDefaults(defineProps<Props>(), {
  label: 'Button',
  variant: 'primary'
})

const variantClass = computed(() => 'btn--' + props.variant)
</script>

<template>
  <button class="btn" :class="variantClass">{{ props.label }}</button>
</template>

<style scoped>
.btn {
  background: blue;
  color: white;
  padding: 8px 16px;
  border-radius: 4px;
}
.btn--primary { background: blue; }
.btn--secondary { background: gray; }
</style>