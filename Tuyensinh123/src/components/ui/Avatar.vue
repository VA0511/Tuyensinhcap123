<script setup lang="ts">
import { computed, ref } from 'vue'

interface Props {
  src?: string
  name?: string
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl'
  shape?: 'circle' | 'square'
  status?: 'online' | 'offline' | 'busy' | 'away'
  alt?: string
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  src: undefined,
  name: undefined,
  size: 'md',
  shape: 'circle',
  status: undefined,
  alt: '',
  class: ''
})

const sizeClasses = computed(() => {
  const sizes = {
    xs: 'w-6 h-6 text-[10px]',
    sm: 'w-8 h-8 text-xs',
    md: 'w-10 h-10 text-sm',
    lg: 'w-12 h-12 text-base',
    xl: 'w-16 h-16 text-xl',
    '2xl': 'w-24 h-24 text-3xl'
  }
  return sizes[props.size]
})

const statusSizeClasses = computed(() => {
  const sizes = {
    xs: 'w-2 h-2',
    sm: 'w-2 h-2',
    md: 'w-2.5 h-2.5',
    lg: 'w-3 h-3',
    xl: 'w-3.5 h-3.5',
    '2xl': 'w-4 h-4'
  }
  return sizes[props.size]
})

const statusClasses = computed(() => {
  if (!props.status) return ''
  const variants = {
    online: 'bg-success-500',
    offline: 'bg-neutral-400',
    busy: 'bg-error-500',
    away: 'bg-warning-500'
  }
  return 'absolute bottom-0 right-0 rounded-full border-2 border-white ' + variants[props.status] + ' ' + statusSizeClasses.value
})

const initials = computed(() => {
  const parts = (props.name || '').trim().split(/\s+/).filter(Boolean)
  const first = parts[0]
  if (!first) return '?'
  const last = parts[parts.length - 1]
  if (parts.length === 1 || !last) {
    return first.slice(0, 2).toUpperCase()
  }
  return (first.charAt(0) + last.charAt(0)).toUpperCase()
})

const bgColor = computed(() => {
  if (!props.name) return 'bg-neutral-400'
  let hash = 0
  for (let i = 0; i < props.name.length; i++) {
    hash = props.name.charCodeAt(i) + ((hash << 5) - hash)
  }
  const hue = Math.abs(hash) % 360
  return 'hsl(' + hue + ', 65%, 45%)'
})

const hasImage = ref(false)
const imgError = ref(false)

const avatarClasses = computed(() => {
  let cls = 'avatar relative inline-flex shrink-0 ' + sizeClasses.value
  if (props.shape === 'circle') cls += ' avatar--circle'
  else cls += ' avatar--square'
  if (props.class) cls += ' ' + props.class
  return cls
})

const imageClasses = computed(() => {
  return 'avatar__image ' + (props.shape === 'circle' ? 'avatar__image--circle' : 'avatar__image--square')
})

const fallbackClasses = computed(() => {
  return 'avatar__fallback flex items-center justify-center font-semibold text-white select-none ' + (props.shape === 'circle' ? 'avatar__fallback--circle' : 'avatar__fallback--square')
})

const fallbackStyle = computed(() => {
  return 'background-color: ' + bgColor.value + ';'
})

const statusAriaLabel = computed(() => {
  if (!props.status) return ''
  return 'Status: ' + props.status
})

const handleImgLoad = () => {
  hasImage.value = true
  imgError.value = false
}

const handleImgError = () => {
  hasImage.value = false
  imgError.value = true
}
</script>

<template>
  <div :class="avatarClasses">
    <img
      v-if="props.src && hasImage && !imgError"
      :src="props.src"
      :alt="props.alt || props.name || 'Avatar'"
      :class="imageClasses"
      @load="handleImgLoad"
      @error="handleImgError"
    />

    <div
      v-else
      :class="fallbackClasses"
      :style="fallbackStyle"
    >
      {{ initials }}
    </div>

    <span
      v-if="props.status"
      class="avatar__status"
      :class="statusClasses"
      :aria-label="statusAriaLabel"
      aria-hidden="true"
    />
  </div>
</template>

<style scoped>
.avatar {
  overflow: hidden;
  background: var(--color-neutral-300);
}

.avatar__image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar__image--circle { border-radius: 50%; }
.avatar__image--square { border-radius: var(--radius-lg); }

.avatar__fallback {
  width: 100%;
  height: 100%;
  border-radius: inherit;
}

.avatar__fallback--circle { border-radius: 50%; }
.avatar__fallback--square { border-radius: var(--radius-lg); }

.avatar__status {
  border: 2px solid var(--color-bg-secondary);
}
</style>