<script setup lang="ts">
import { computed } from 'vue'
import type { Component } from 'vue'
import * as Icons from '@/components/ui/icons'

interface Props {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'success'
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  loading?: boolean
  disabled?: boolean
  fullWidth?: boolean
  icon?: string | Component
  type?: 'button' | 'submit' | 'reset'
  nativeType?: 'button' | 'submit' | 'reset'
  // Taste-specific: show arrow on primary/secondary
  showArrow?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
  fullWidth: false,
  icon: undefined,
  type: 'button',
  showArrow: true
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const sizeStyles = {
  xs: { padding: 'var(--s-1) var(--s-2)', fontSize: 'var(--t-label)', gap: 'var(--s-1)' },
  sm: { padding: 'var(--s-1-5) var(--s-3)', fontSize: 'var(--t-small)', gap: 'var(--s-1-5)' },
  md: { padding: 'var(--s-2) var(--s-4)', fontSize: 'var(--t-base)', gap: 'var(--s-2)' },
  lg: { padding: 'var(--s-2-5) var(--s-5)', fontSize: 'var(--t-card)', gap: 'var(--s-2)' },
  xl: { padding: 'var(--s-3) var(--s-6)', fontSize: 'var(--t-h3)', gap: 'var(--s-2-5)' }
}

const variantStyles = {
  primary: {
    background: 'var(--action)',
    color: 'var(--action-ink)',
    borderColor: 'var(--action)',
    hoverBackground: 'color-mix(in oklab, var(--action) 85%, black)',
    hoverBorderColor: 'color-mix(in oklab, var(--action) 85%, black)',
    activeBackground: 'color-mix(in oklab, var(--action) 75%, black)',
    shadow: 'var(--shadow-md)',
    hoverShadow: 'var(--shadow-lg)'
  },
  secondary: {
    background: 'var(--cx-panel)',
    color: 'var(--ink)',
    borderColor: 'var(--cx-line-2)',
    hoverBackground: 'var(--cx-raise)',
    hoverBorderColor: 'var(--cx-line-2)',
    activeBackground: 'color-mix(in oklab, var(--cx-raise) 90%, black)',
    shadow: 'none',
    hoverShadow: 'none'
  },
  outline: {
    background: 'transparent',
    color: 'var(--accent)',
    borderColor: 'var(--accent)',
    hoverBackground: 'color-mix(in oklab, var(--accent) 8%, var(--bg))',
    hoverBorderColor: 'var(--accent)',
    activeBackground: 'color-mix(in oklab, var(--accent) 15%, var(--bg))',
    shadow: 'none',
    hoverShadow: 'none'
  },
  ghost: {
    background: 'transparent',
    color: 'var(--muted)',
    borderColor: 'transparent',
    hoverBackground: 'var(--cx-panel)',
    hoverBorderColor: 'transparent',
    activeBackground: 'var(--cx-raise)',
    shadow: 'none',
    hoverShadow: 'none'
  },
  danger: {
    background: 'var(--color-error-600)',
    color: 'white',
    borderColor: 'var(--color-error-600)',
    hoverBackground: 'var(--color-error-700)',
    hoverBorderColor: 'var(--color-error-700)',
    activeBackground: 'var(--color-error-800)',
    shadow: 'var(--shadow-md)',
    hoverShadow: 'var(--shadow-lg)'
  },
  success: {
    background: 'var(--color-success-600)',
    color: 'white',
    borderColor: 'var(--color-success-600)',
    hoverBackground: 'var(--color-success-700)',
    hoverBorderColor: 'var(--color-success-700)',
    activeBackground: 'var(--color-success-800)',
    shadow: 'var(--shadow-md)',
    hoverShadow: 'var(--shadow-lg)'
  }
}

const buttonType = computed(() => props.nativeType || props.type)

const isDisabled = computed(() => props.loading || props.disabled)
const resolvedIcon = computed(() => {
  if (typeof props.icon === 'string') {
    return Icons[props.icon as keyof typeof Icons] || null
  }
  return props.icon || null
})

const currentSize = computed(() => sizeStyles[props.size])
const currentVariant = computed(() => variantStyles[props.variant])

const buttonStyle = computed(() => {
  const base = {
    display: 'inline-flex',
    alignItems: 'center',
    justifyContent: 'center',
    fontWeight: '600',
    borderRadius: 'var(--r-lg)',
    borderWidth: '1px',
    borderStyle: 'solid',
    transition: 'all var(--duration-fast) var(--ease-out)',
    cursor: isDisabled.value ? 'not-allowed' : 'pointer',
    opacity: isDisabled.value ? 0.5 : 1,
    width: props.fullWidth ? '100%' : 'auto',
    ...currentSize.value,
    ...currentVariant.value
  }
  return base
})

const handleClick = (event: MouseEvent) => {
  if (!isDisabled.value) {
    emit('click', event)
  }
}

// Arrow SVG for primary/secondary buttons (Taste signature)
const ARROW_SVG = `<svg class="taste-btn__arrow" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M3 8h9.5M8.5 3.5 13 8l-4.5 4.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`
</script>

<template>
  <button
    :type="buttonType"
    :style="buttonStyle"
    :disabled="isDisabled"
    :aria-busy="props.loading"
    :aria-disabled="isDisabled"
    @click="handleClick"
    class="taste-btn"
    :class="{
      'taste-btn--primary': props.variant === 'primary',
      'taste-btn--secondary': props.variant === 'secondary',
      'taste-btn--loading': props.loading
    }"
  >
    <span v-if="props.loading" class="taste-btn__spinner" aria-hidden="true">
      <svg class="animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <circle cx="12" cy="12" r="10" stroke-opacity="0.25" />
        <path d="M12 2a10 10 0 0 1 10 10" stroke-linecap="round" />
      </svg>
    </span>
    <span v-if="!props.loading && resolvedIcon" class="taste-btn__icon" aria-hidden="true">
      <component :is="resolvedIcon" :style="{ width: '1em', height: '1em' }" />
    </span>
    <span class="taste-btn__content">
      <slot />
    </span>

    <!-- Taste signature: arrow on primary/secondary that steps on hover -->
    <span
      v-if="!props.loading && props.showArrow && (props.variant === 'primary' || props.variant === 'secondary')"
      class="taste-btn__arrow"
      v-html="ARROW_SVG"
      aria-hidden="true"
    />
  </button>
</template>

<style scoped>
/* Taste button base - matches cx-fxbtn pattern */
.taste-btn {
  position: relative;
  isolation: isolate;
  border: 1px solid;
  font-family: var(--font-text);
  outline: none;
}

.taste-btn:focus-visible {
  outline: none;
  box-shadow: var(--ring);
}

/* Content layout */
.taste-btn__content {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: inherit;
  position: relative;
  z-index: 1;
}

.taste-btn__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.taste-btn__spinner {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 1em;
  height: 1em;
}

.taste-btn__spinner svg {
  width: 1em;
  height: 1em;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Taste signature: arrow that steps on hover/focus */
.taste-btn__arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: transform var(--duration-fast) var(--ease-out);
  margin-left: var(--s-1);
}

.taste-btn:hover .taste-btn__arrow,
.taste-btn:focus-visible .taste-btn__arrow {
  transform: translateX(2px);
}

/* Primary button: keeps fill on hover (Taste rule) */
.taste-btn--primary:hover {
  background: var(--action);
}

/* Loading state */
.taste-btn--loading .taste-btn__content {
  opacity: 0;
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .taste-btn,
  .taste-btn__arrow,
  .taste-btn__spinner svg {
    transition: none !important;
    animation: none !important;
  }
  .taste-btn:hover .taste-btn__arrow {
    transform: none;
  }
}

/* Forced colors mode */
@media (forced-colors: active) {
  .taste-btn {
    border-color: ButtonText;
    color: ButtonText;
  }
  .taste-btn--primary {
    background: ButtonText;
    color: ButtonFace;
  }
}
</style>