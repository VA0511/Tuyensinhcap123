<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  /** Taste card variants */
  variant?: 'elevated' | 'outlined' | 'filled' | 'glass'
  /** Additional CSS classes */
  class?: string
  /** Padding size */
  padding?: 'none' | 'sm' | 'md' | 'lg'
  /** Whether card is interactive (hover lift) */
  interactive?: boolean
  /** Click handler for interactive cards */
  onClick?: (event: MouseEvent) => void
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'elevated',
  class: '',
  padding: 'md',
  interactive: false,
  onClick: undefined
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const variantStyles = {
  elevated: {
    background: 'var(--cx-card)',
    borderColor: 'var(--cx-line)',
    boxShadow: 'var(--cx-shadow)',
    hoverShadow: `
      0 0 0 1px var(--cx-line),
      0 2px 4px rgb(0 0 0 / .1),
      0 12px 32px -12px rgb(0 0 0 / .28),
      0 32px 64px -32px rgb(0 0 0 / .38)
    `,
    hoverTransform: 'translateY(-2px)'
  },
  outlined: {
    background: 'var(--surface)',
    borderColor: 'var(--cx-line-2)',
    boxShadow: 'inset 0 1px 0 var(--cx-hi)',
    hoverShadow: 'inset 0 1px 0 var(--cx-hi), 0 4px 12px -4px rgb(0 0 0 / .15)',
    hoverTransform: 'translateY(-1px)'
  },
  filled: {
    background: 'var(--cx-panel)',
    borderColor: 'var(--cx-line)',
    boxShadow: 'inset 0 1px 0 var(--cx-hi)',
    hoverShadow: 'inset 0 1px 0 var(--cx-hi), 0 4px 12px -4px rgb(0 0 0 / .1)',
    hoverTransform: 'translateY(-1px)'
  },
  glass: {
    background: 'color-mix(in oklab, var(--surface) 72%, transparent)',
    borderColor: 'var(--cx-line)',
    boxShadow: 'var(--cx-shadow)',
    backdropFilter: 'blur(12px)',
    hoverShadow: `
      0 0 0 1px var(--cx-line),
      0 2px 4px rgb(0 0 0 / .1),
      0 12px 32px -12px rgb(0 0 0 / .28),
      0 32px 64px -32px rgb(0 0 0 / .38)
    `,
    hoverTransform: 'translateY(-2px)'
  }
}

const paddingStyles = {
  none: { padding: '0' },
  sm: { padding: 'var(--s-3) var(--s-4)' },
  md: { padding: 'var(--s-4) var(--s-5)' },
  lg: { padding: 'var(--s-5) var(--s-6)' }
}

const currentVariant = computed(() => variantStyles[props.variant])
const currentPadding = computed(() => paddingStyles[props.padding])

const cardStyle = computed(() => ({
  borderRadius: 'var(--r-lg)',
  borderWidth: '1px',
  borderStyle: 'solid',
  transition: 'box-shadow var(--duration-base) var(--ease-out), transform var(--duration-base) var(--ease-out), border-color var(--duration-fast) var(--ease-out)',
  ...currentVariant.value,
  ...currentPadding.value
}))

const handleClick = (event: MouseEvent | KeyboardEvent) => {
  if (props.interactive && props.onClick) {
    props.onClick(event as MouseEvent)
  }
  emit('click', event as MouseEvent)
}
</script>

<template>
  <div
    :style="cardStyle"
    :class="[
      'taste-card',
      `taste-card--${props.variant}`,
      props.interactive && 'taste-card--interactive',
      props.class
    ]"
    @click="handleClick"
    :tabindex="props.interactive ? 0 : undefined"
    @keydown.enter="handleClick"
    @keydown.space.prevent="handleClick"
    role="article"
  >
    <!-- Taste signature: hairline top highlight -->
    <div
      v-if="props.variant !== 'filled'"
      class="taste-card__highlight"
      aria-hidden="true"
    />
    <slot />
  </div>
</template>

<style scoped>
/* Taste card base - matches cx-card pattern */
.taste-card {
  position: relative;
  border: 1px solid;
  font-family: var(--font-text);
  isolation: isolate; /* For highlight pseudo-element */
}

/* Hairline top highlight - signature Taste card feature */
.taste-card__highlight {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  box-shadow: inset 0 1px 0 var(--cx-hi);
}

/* Interactive cards lift on hover (Taste motion rule) */
.taste-card--interactive {
  cursor: pointer;
}

.taste-card--interactive:hover,
.taste-card--interactive:focus-visible {
  transform: var(--hover-transform, translateY(-2px));
  box-shadow: var(--hover-shadow);
}

.taste-card--interactive:focus-visible {
  outline: none;
  box-shadow: var(--hover-shadow), var(--ring);
}

/* Variant-specific adjustments */
.taste-card--filled .taste-card__highlight {
  display: none; /* Filled variant uses different highlight approach */
}

.taste-card--glass {
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}

/* Padding variants handled via inline styles from computed */

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .taste-card {
    transition: none !important;
  }
  .taste-card--interactive:hover,
  .taste-card--interactive:focus-visible {
    transform: none !important;
  }
}

/* Forced colors mode */
@media (forced-colors: active) {
  .taste-card {
    border-color: ButtonText;
    background: Canvas;
  }
  .taste-card__highlight {
    box-shadow: inset 0 1px 0 Highlight;
  }
}

/* Ensure slot content respects card padding */
.taste-card :deep(*) {
  /* Content inherits padding from card */
}
</style>