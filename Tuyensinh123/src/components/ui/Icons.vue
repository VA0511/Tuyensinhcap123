<script setup lang="ts">
// SVG Icon Components - Tree-shakeable exports
</script>

<template>
  <component :is="name" v-bind="$attrs" />
</template>

<style scoped>
.icon {
  display: inline-block;
  flex-shrink: 0;
  vertical-align: middle;
}
</style>