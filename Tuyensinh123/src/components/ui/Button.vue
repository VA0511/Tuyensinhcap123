<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'success'
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  loading?: boolean
  disabled?: boolean
  fullWidth?: boolean
  icon?: string
  type?: 'button' | 'submit' | 'reset'
  nativeType?: 'button' | 'submit' | 'reset'
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
  fullWidth: false,
  icon: undefined,
  type: 'button'
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const sizeClasses = {
  xs: 'px-2 py-1 text-xs gap-1',
  sm: 'px-3 py-1.5 text-sm gap-1.5',
  md: 'px-4 py-2 text-base gap-2',
  lg: 'px-6 py-2.5 text-lg gap-2',
  xl: 'px-8 py-3 text-xl gap-2'
}

const variantClasses = {
  primary: 'bg-brand-600 text-white border-brand-600 hover:bg-brand-700 hover:border-brand-700 active:bg-brand-800 shadow-md hover:shadow-lg',
  secondary: 'bg-neutral-600 text-white border-neutral-600 hover:bg-neutral-700 hover:border-neutral-700 active:bg-neutral-800',
  outline: 'bg-transparent text-brand-600 border-brand-600 hover:bg-brand-50 hover:border-brand-600 active:bg-brand-100',
  ghost: 'bg-transparent text-neutral-600 border-transparent hover:bg-neutral-100 hover:text-neutral-900 active:bg-neutral-200',
  danger: 'bg-error-600 text-white border-error-600 hover:bg-error-700 hover:border-error-700 active:bg-error-800 shadow-md hover:shadow-lg',
  success: 'bg-success-600 text-white border-success-600 hover:bg-success-700 hover:border-success-700 active:bg-success-800 shadow-md hover:shadow-lg'
}

const baseClasses = 'inline-flex items-center justify-center font-semibold rounded-lg border transition-all duration-fast ease-out focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-brand-200 disabled:opacity-50 disabled:cursor-not-allowed'

const buttonType = computed(() => props.nativeType || props.type)

const fullWidthClass = computed(() => props.fullWidth ? 'w-full' : '')

const buttonClasses = computed(() => {
  return baseClasses + ' ' + sizeClasses[props.size] + ' ' + variantClasses[props.variant] + ' ' + fullWidthClass.value
})

const isDisabled = computed(() => props.loading || props.disabled)

const handleClick = (event: MouseEvent) => {
  if (!isDisabled.value) {
    emit('click', event)
  }
}
</script>

<template>
  <button
    :type="buttonType"
    :class="buttonClasses"
    :disabled="isDisabled"
    :aria-busy="props.loading"
    :aria-disabled="isDisabled"
    @click="handleClick"
  >
    <span v-if="props.loading" class="flex items-center justify-center" aria-hidden="true">
      <svg class="animate-spin h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <circle cx="12" cy="12" r="10" stroke-opacity="0.25" />
        <path d="M12 2a10 10 0 0 1 10 10" stroke-linecap="round" />
      </svg>
    </span>
    <span v-else-if="props.icon" class="icon" style="width: 1em; height: 1em;" aria-hidden="true">
      <component :is="props.icon" />
    </span>
    <slot v-else />
    <span v-if="!props.loading && !props.icon" class="flex items-center justify-center">
      <slot />
    </span>
  </button>
</template>

<style scoped>
/* Button styles are handled via Tailwind-like utility classes in class binding */
</style>