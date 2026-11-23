<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  variant?: 'text' | 'circular' | 'rectangular' | 'card'
  width?: string | number
  height?: string | number
  lines?: number
  size?: 'sm' | 'md' | 'lg' | 'xl'
  animation?: 'pulse' | 'wave' | 'none'
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'text',
  width: undefined,
  height: undefined,
  lines: 1,
  size: 'md',
  animation: 'pulse',
  class: ''
})

const sizeStyles = computed(() => {
  const sizes = {
    sm: { height: '8px', borderRadius: '4px' },
    md: { height: '12px', borderRadius: '6px' },
    lg: { height: '16px', borderRadius: '8px' },
    xl: { height: '24px', borderRadius: '12px' }
  }
  return sizes[props.size]
})

const variantStyles = computed(() => {
  const base = {
    background: 'linear-gradient(90deg, var(--color-neutral-200) 25%, var(--color-neutral-100) 50%, var(--color-neutral-200) 75%)',
    backgroundSize: '200% 100%',
    borderRadius: 'var(--radius-md)'
  }

  const variants = {
    text: {
      ...base,
      height: sizeStyles.value.height,
      borderRadius: sizeStyles.value.borderRadius,
      width: props.width || '100%'
    },
    circular: {
      ...base,
      width: props.width || sizeStyles.value.height.replace('px', '') + 'px',
      height: props.height || sizeStyles.value.height,
      borderRadius: '50%'
    },
    rectangular: {
      ...base,
      width: props.width || '100%',
      height: props.height || '120px',
      borderRadius: 'var(--radius-xl)'
    },
    card: {
      ...base,
      width: props.width || '100%',
      height: props.height || '200px',
      borderRadius: 'var(--radius-2xl)',
      boxShadow: 'var(--shadow-sm)',
      border: '1px solid var(--color-border-primary)'
    }
  }

  return variants[props.variant]
})

const animationClass = computed(() => {
  if (props.animation === 'none') return ''
  return ' skeleton--' + props.animation
})

const multiLineClasses = computed(() => {
  let cls = 'skeleton skeleton--text-multi'
  if (props.animation !== 'none') cls += ' skeleton--' + props.animation
  if (props.class) cls += ' ' + props.class
  return cls
})

const singleLineClasses = computed(() => {
  let cls = 'skeleton'
  if (props.animation !== 'none') cls += ' skeleton--' + props.animation
  if (props.class) cls += ' ' + props.class
  return cls
})

const lineStyles = computed(() => {
  if (props.variant !== 'text' || props.lines <= 1) return []

  const widths = ['100%', '85%', '70%', '60%', '90%']
  return Array.from({ length: props.lines }, (_, i) => ({
    width: widths[i % widths.length],
    marginBottom: i === props.lines - 1 ? 0 : 'var(--space-2)'
  }))
})

const isMultiLineText = computed(() => {
  return props.variant === 'text' && props.lines > 1
})
</script>

<template>
  <div
    v-if="isMultiLineText"
    :class="multiLineClasses"
    :style="variantStyles"
    aria-hidden="true"
    role="status"
    aria-label="Loading content"
  >
    <div
      v-for="(style, index) in lineStyles"
      :key="index"
      class="skeleton__line"
      :style="style"
    />
  </div>

  <div
    v-else
    :class="singleLineClasses"
    :style="variantStyles"
    aria-hidden="true"
    role="status"
    aria-label="Loading content"
  >
    <slot />
  </div>
</template>

<style scoped>
.skeleton {
  display: inline-block;
  vertical-align: middle;
}

.skeleton--text-multi {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.skeleton__line {
  height: var(--text-sm);
  border-radius: var(--radius-sm);
  background: linear-gradient(90deg, var(--color-neutral-200) 25%, var(--color-neutral-100) 50%, var(--color-neutral-200) 75%);
  background-size: 200% 100%;
}

.skeleton--pulse {
  animation: skeleton-pulse 1.5s ease-in-out infinite;
}

.skeleton--wave {
  animation: skeleton-wave 1.5s ease-in-out infinite;
}

@keyframes skeleton-pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

@keyframes skeleton-wave {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .skeleton--pulse,
  .skeleton--wave {
    animation: none;
    opacity: 0.6;
  }
}
</style>