<script setup lang="ts">
import { computed, ref } from 'vue'
import Button from '@/components/ui/Button.vue'
import { XIcon, CheckCircleIcon, XCircleIcon, AlertTriangleIcon, InfoIcon } from '@/components/ui/icons'

interface Props {
  type: 'success' | 'error' | 'warning' | 'info'
  variant?: 'filled' | 'outlined' | 'soft'
  title?: string
  description?: string
  closable?: boolean
  action?: { label: string; variant?: 'primary' | 'ghost' }
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'info',
  variant: 'soft',
  title: undefined,
  description: undefined,
  closable: false,
  action: undefined,
  class: ''
})

const emit = defineEmits<{
  close: []
  action: []
}>()

const isVisible = ref(true)

const variantClasses = computed(() => {
  const variants = {
    filled: {
      success: 'bg-success-600 text-white border-success-600',
      error: 'bg-error-600 text-white border-error-600',
      warning: 'bg-warning-600 text-white border-warning-600',
      info: 'bg-brand-600 text-white border-brand-600'
    },
    outlined: {
      success: 'bg-white text-success-700 border-success-300',
      error: 'bg-white text-error-700 border-error-300',
      warning: 'bg-white text-warning-700 border-warning-300',
      info: 'bg-white text-brand-700 border-brand-300'
    },
    soft: {
      success: 'bg-success-50 text-success-800 border-success-200',
      error: 'bg-error-50 text-error-800 border-error-200',
      warning: 'bg-warning-50 text-warning-800 border-warning-200',
      info: 'bg-brand-50 text-brand-800 border-brand-200'
    }
  }
  return variants[props.variant][props.type]
})

const iconComponent = computed(() => {
  const map = {
    success: CheckCircleIcon,
    error: XCircleIcon,
    warning: AlertTriangleIcon,
    info: InfoIcon
  }
  return map[props.type]
})

const alertClasses = computed(() => {
  return 'alert flex items-start gap-3 p-4 rounded-xl border transition-all duration-base ' + variantClasses.value + ' ' + (props.class || '')
})

const ariaLive = computed(() => props.type === 'error' ? 'assertive' : 'polite')

const handleClose = () => {
  isVisible.value = false
  emit('close')
}

const handleAction = () => {
  emit('action')
}
</script>

<template>
  <div
    v-if="isVisible"
    :class="alertClasses"
    role="alert"
    :aria-live="ariaLive"
  >
    <component
      :is="iconComponent"
      class="alert__icon flex-shrink-0 mt-0.5"
      style="width: 20px; height: 20px;"
      aria-hidden="true"
    />

    <div class="alert__content flex-1 min-w-0">
      <div v-if="props.title" class="alert__title font-semibold text-base">
        {{ props.title }}
      </div>
      <div v-if="props.description" class="alert__description text-sm mt-1 leading-relaxed">
        {{ props.description }}
      </div>
      <slot v-else />
    </div>

    <div v-if="props.action" class="alert__action flex-shrink-0 mt-1">
      <Button :variant="props.action.variant || 'ghost'" size="sm" @click="handleAction">
        {{ props.action.label }}
      </Button>
    </div>

    <button
      v-if="props.closable"
      type="button"
      class="alert__close flex-shrink-0 p-1 rounded-lg hover:bg-black/5 transition-colors"
      @click="handleClose"
      aria-label="Dismiss"
    >
      <XIcon class="icon" style="width: 16px; height: 16px;" aria-hidden="true" />
    </button>
  </div>
</template>

<style scoped>
/* All styles handled via computed classes */
</style>