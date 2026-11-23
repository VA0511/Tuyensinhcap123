<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useToast as useToastComposable } from '@/composables/useToast'
import Button from '@/components/ui/Button.vue'
import { XIcon, CheckCircleIcon, XCircleIcon, AlertTriangleIcon, InfoIcon } from '@/components/ui/icons'

interface Toast {
  id: string
  type: 'success' | 'error' | 'warning' | 'info'
  title: string
  description?: string
  duration?: number
  action?: { label: string; onClick: () => void }
  closable?: boolean
}

// Use global state from composable
const { state } = useToastComposable()
const toasts = ref<Toast[]>([])

// Sync with global state
watch(() => state.toasts, (newToasts) => {
  toasts.value = newToasts.map(t => ({
    ...t,
    action: t.action ? {
      label: t.action.label,
      onClick: t.action.onClick
    } : undefined
  }))
}, { immediate: true, deep: true })

const typeConfig = {
  success: { icon: 'CheckCircleIcon', color: 'success', bg: 'bg-success-50', border: 'border-success-200', text: 'text-success-800' },
  error: { icon: 'XCircleIcon', color: 'error', bg: 'bg-error-50', border: 'border-error-200', text: 'text-error-800' },
  warning: { icon: 'AlertTriangleIcon', color: 'warning', bg: 'bg-warning-50', border: 'border-warning-200', text: 'text-warning-800' },
  info: { icon: 'InfoIcon', color: 'brand', bg: 'bg-brand-50', border: 'border-brand-200', text: 'text-brand-800' }
}

const position = 'top-right'

const removeToast = (id: string) => {
  state.remove(id)
}

const getToastClasses = (toast: Toast) => {
  const config = typeConfig[toast.type]
  return 'toast ' + config.bg + ' ' + config.border + ' ' + config.text + ' border-l-4'
}

const getIcon = (toast: Toast) => {
  return typeConfig[toast.type].icon
}

const handleActionClick = (toast: Toast) => {
  if (toast.action) {
    toast.action.onClick()
    if (toast.closable !== false) {
      removeToast(toast.id)
    }
  }
}

const handleClose = (id: string) => {
  removeToast(id)
}

const containerClasses = computed(() => {
  let cls = 'toast-container'
  if (position === 'top-right') cls += ' toast-container--top-right'
  else if (position === 'top-left') cls += ' toast-container--top-left'
  else if (position === 'bottom-right') cls += ' toast-container--bottom-right'
  else if (position === 'bottom-left') cls += ' toast-container--bottom-left'
  else if (position === 'top-center') cls += ' toast-container--top-center'
  else if (position === 'bottom-center') cls += ' toast-container--bottom-center'
  return cls
})

const messageClasses = (toast: Toast) => {
  let cls = 'toast__message'
  if (toast.action) cls += ' toast__message--with-action'
  return cls
}

const handleMouseEnter = (id: string) => {
  const toast = toasts.value.find(t => t.id === id)
  if (toast && toast.duration !== 0 && toast.duration !== Infinity) {
    toast.duration = Infinity
  }
}

const handleMouseLeave = (toast: Toast) => {
  if (toast.duration === Infinity) {
    toast.duration = 5000
    setTimeout(() => removeToast(toast.id), 5000)
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      :class="containerClasses"
      role="region"
      aria-label="Notifications"
      aria-live="polite"
    >
      <TransitionGroup name="toast" tag="div" class="toast__list">
        <div
          v-for="toast in toasts"
          :key="toast.id"
          class="toast__item"
          :class="getToastClasses(toast)"
          @mouseenter="handleMouseEnter(toast.id)"
          @mouseleave="handleMouseLeave(toast)"
        >
          <div class="toast__content">
            <component
              :is="getIcon(toast)"
              class="toast__icon"
              style="width: 20px; height: 20px;"
              aria-hidden="true"
            />

            <div :class="messageClasses(toast)">
              <div v-if="toast.title" class="toast__title">{{ toast.title }}</div>
              <div v-if="toast.description" class="toast__description">{{ toast.description }}</div>
            </div>
          </div>

          <div v-if="toast.action" class="toast__action">
            <Button size="sm" variant="ghost" @click="handleActionClick(toast)">
              {{ toast.action.label }}
            </Button>
          </div>

          <button
            v-if="toast.closable !== false"
            type="button"
            class="toast__close"
            @click="handleClose(toast.id)"
            aria-label="Dismiss notification"
          >
            <XIcon class="icon" style="width: 16px; height: 16px;" aria-hidden="true" />
          </button>

          <div
            v-if="toast.duration !== 0 && toast.duration !== Infinity"
            class="toast__progress"
            :style="{ '--duration': toast.duration + 'ms' }"
            aria-hidden="true"
          >
            <div class="toast__progress-bar" />
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toast-container {
  position: fixed;
  z-index: var(--z-toast);
  display: flex;
  pointer-events: none;
  padding: var(--space-4);
  max-width: 420px;
  width: 100%;
}

.toast-container--top-right {
  top: 0;
  right: 0;
  flex-direction: column;
  align-items: flex-end;
}

.toast-container--top-left {
  top: 0;
  left: 0;
  flex-direction: column;
  align-items: flex-start;
}

.toast-container--bottom-right {
  bottom: 0;
  right: 0;
  flex-direction: column-reverse;
  align-items: flex-end;
}

.toast-container--bottom-left {
  bottom: 0;
  left: 0;
  flex-direction: column-reverse;
  align-items: flex-start;
}

.toast-container--top-center {
  top: 0;
  left: 50%;
  transform: translateX(-50%);
  flex-direction: column;
  align-items: center;
}

.toast-container--bottom-center {
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  flex-direction: column-reverse;
  align-items: center;
}

.toast__list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  width: 100%;
  pointer-events: auto;
}

.toast__item {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  padding: var(--space-4);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-lg);
  animation: toast-enter 300ms ease-out;
  position: relative;
  overflow: hidden;
}

@keyframes toast-enter {
  from {
    opacity: 0;
    transform: translateX(100%) scale(0.95);
  }
  to {
    opacity: 1;
    transform: translateX(0) scale(1);
  }
}

.toast-leave-active {
  position: absolute;
  width: 100%;
}

.toast-leave-to {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
  transition: all 200ms ease-in;
}

.toast__content {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  flex: 1;
  min-width: 0;
}

.toast__icon {
  flex-shrink: 0;
  margin-top: 2px;
}

.toast__icon--success { color: var(--color-success-500); }
.toast__icon--error { color: var(--color-error-500); }
.toast__icon--warning { color: var(--color-warning-500); }
.toast__icon--info { color: var(--color-brand-500); }

.toast__message {
  flex: 1;
  min-width: 0;
}

.toast__title {
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  line-height: var(--leading-tight);
  margin-bottom: var(--space-0-5);
}

.toast__description {
  font-size: var(--text-sm);
  line-height: var(--leading-normal);
  opacity: 0.8;
}

.toast__action {
  flex-shrink: 0;
  margin-top: -4px;
}

.toast__close {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-md);
  color: inherit;
  opacity: 0.5;
  background: transparent;
  border: none;
  cursor: pointer;
  transition: all var(--duration-fast);
  margin-top: -4px;
  margin-right: -4px;
}

.toast__close:hover {
  opacity: 1;
  background: currentColor;
  background-opacity: 0.1;
}

.toast__progress {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: currentColor;
  opacity: 0.2;
  border-radius: 0 0 var(--radius-xl) var(--radius-xl);
}

.toast__progress-bar {
  height: 100%;
  background: currentColor;
  opacity: 0.6;
  border-radius: 0 0 var(--radius-xl) var(--radius-xl);
  animation: toast-progress linear forwards;
  animation-duration: var(--duration);
  transform-origin: left center;
}

@keyframes toast-progress {
  from { transform: scaleX(1); }
  to { transform: scaleX(0); }
}

@media (prefers-reduced-motion: reduce) {
  .toast__item { animation: none; }
  .toast__progress-bar { animation: none; }
  .toast-leave-to { transition: none; }
}

@media (max-width: 480px) {
  .toast-container {
    left: var(--space-4);
    right: var(--space-4);
    max-width: none;
    padding: var(--space-3);
  }

  .toast-container--top-right,
  .toast-container--top-left,
  .toast-container--bottom-right,
  .toast-container--bottom-left {
    align-items: stretch;
  }

  .toast__item {
    padding: var(--space-3);
  }
}
</style>