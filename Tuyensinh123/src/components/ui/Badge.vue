<script setup lang="ts">
import { computed } from 'vue'
import { XIcon } from '@/components/ui/icons'

interface Props {
  variant?: 'brand' | 'success' | 'warning' | 'error' | 'info' | 'neutral' | 'default'
  size?: 'xs' | 'sm' | 'md' | 'lg'
  dot?: boolean
  removable?: boolean
  pulse?: boolean
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
  size: 'md',
  dot: false,
  removable: false,
  pulse: false,
  class: ''
})

const emit = defineEmits<{
  remove: []
}>()

const variantClasses = computed(() => {
  const variants = {
    brand: 'bg-brand-100 text-brand-700 border-brand-200',
    success: 'bg-success-100 text-success-700 border-success-200',
    warning: 'bg-warning-100 text-warning-700 border-warning-200',
    error: 'bg-error-100 text-error-700 border-error-200',
    info: 'bg-info-100 text-info-700 border-info-200',
    neutral: 'bg-neutral-100 text-neutral-700 border-neutral-200',
    default: 'bg-neutral-100 text-neutral-700 border-neutral-200'
  }
  return variants[props.variant]
})

const sizeClasses = computed(() => {
  const sizes = {
    xs: 'px-1.5 py-0.5 text-[10px] gap-1',
    sm: 'px-2 py-0.5 text-xs gap-1',
    md: 'px-2.5 py-0.5 text-sm gap-1.5',
    lg: 'px-3 py-1 text-base gap-2'
  }
  return sizes[props.size]
})

const dotClasses = computed(() => {
  if (!props.dot) return ''
  const variants = {
    brand: 'bg-brand-500',
    success: 'bg-success-500',
    warning: 'bg-warning-500',
    error: 'bg-error-500',
    info: 'bg-info-500',
    neutral: 'bg-neutral-500',
    default: 'bg-neutral-500'
  }
  const sizes = {
    xs: 'w-1.5 h-1.5',
    sm: 'w-2 h-2',
    md: 'w-2 h-2',
    lg: 'w-2.5 h-2.5'
  }
  let cls = 'rounded-full ' + variants[props.variant] + ' ' + sizes[props.size]
  if (props.pulse) cls += ' animate-pulse'
  return cls
})

const removeClasses = computed(() => {
  const sizes = {
    xs: 'w-4 h-4 text-[10px]',
    sm: 'w-5 h-5 text-xs',
    md: 'w-5 h-5 text-sm',
    lg: 'w-6 h-6 text-base'
  }
  return 'ml-1 rounded-full hover:bg-black/10 transition-colors ' + sizes[props.size]
})

const badgeClasses = computed(() => {
  return 'inline-flex items-center font-semibold rounded-full border ' + variantClasses.value + ' ' + sizeClasses.value + ' ' + (props.class || '')
})

const handleRemove = (event: MouseEvent) => {
  event.stopPropagation()
  emit('remove')
}
</script>

<template>
  <span :class="badgeClasses">
    <span v-if="props.dot" :class="dotClasses" aria-hidden="true" />
    <slot />
    <button
      v-if="props.removable"
      type="button"
      :class="removeClasses"
      @click="handleRemove"
      aria-label="Remove"
    >
      <XIcon class="icon" aria-hidden="true" />
    </button>
  </span>
</template>

<style scoped>
/* Styles handled via computed classes */
</style>