<script setup lang="ts">
interface Props {
  label: string
}

const props = defineProps<Props>()
</script>

<template>
  <button class="btn">{{ props.label }}</button>
</template>

<style scoped>
.btn {
  background: blue;
  color: white;
  padding: 8px 16px;
  border-radius: 4px;
}
</style>