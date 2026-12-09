<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { Component } from 'vue'
import * as Icons from '@/components/ui/icons'
import { ChevronLeftIcon, ChevronRightIcon, UserCircleIcon, LogoutIcon } from '@/components/ui/icons'
import Avatar from '@/components/ui/Avatar.vue'
import type { NavItem } from '@/types/navigation'

interface Props {
  modelValue: boolean
  navigation: NavItem[]
  user: {
    name: string
    email: string
    avatar?: string | null
    role: string
  }
  collapsed?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: false,
  navigation: () => [],
  user: () => ({ name: '', email: '', avatar: null, role: '' }),
  collapsed: false
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const router = useRouter()
const route = useRoute()
const isMobile = ref(false)
const localCollapsed = ref(props.collapsed)

const sidebarClasses = computed(() => {
  let cls = 'sidebar'
  if (localCollapsed.value) cls += ' sidebar--collapsed'
  if (props.modelValue) cls += ' sidebar--open'
  return cls
})

const handleToggle = () => {
  localCollapsed.value = !localCollapsed.value
}

const handleItemClick = (item: NavItem) => {
  if (item.to) router.push(item.to)
  if (isMobile.value) {
    emit('update:modelValue', false)
  }
}

const handleLogout = () => {
  router.push('/')
  emit('update:modelValue', false)
}

// Navigation items name their icon ('HomeIcon'…): resolve it to the icon
// component, since icons are not registered as global components.
const iconComponents = Icons as unknown as Record<string, Component | undefined>
const getIconComponent = (icon: string | Component | undefined): Component | undefined =>
  typeof icon === 'string' ? iconComponents[icon] : icon

const getLinkClasses = (item: NavItem) => {
  let cls = 'sidebar__link'
  if (route.path === item.to || (item.to && item.to !== '/' && route.path.startsWith(item.to))) {
    cls += ' sidebar__link--active'
  } else if (item.exactActiveClass || item.active) {
    cls += ' sidebar__link--active'
  }
  return cls
}

const getItemTo = (item: NavItem) => {
  return item.to || '#'
}

const sidebarAriaHidden = computed(() => {
  return isMobile.value && !props.modelValue
})

// Check mobile on mount and resize
onMounted(() => {
  const checkMobile = () => {
    isMobile.value = window.innerWidth < 1024
    if (!isMobile.value) {
      localCollapsed.value = props.collapsed
    }
  }
  checkMobile()
  window.addEventListener('resize', checkMobile)
  return () => window.removeEventListener('resize', checkMobile)
})

watch(() => props.collapsed, (val) => {
  if (!isMobile.value) localCollapsed.value = val
})
</script>

<template>
  <aside :class="sidebarClasses" :aria-hidden="sidebarAriaHidden" role="navigation" aria-label="Main navigation">
    <!-- Brand Header -->
    <div class="sidebar__header">
      <div class="sidebar__brand">
        <div class="sidebar__logo" aria-hidden="true">
          <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
            <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"></path>
          </svg>
        </div>
        <div class="sidebar__brand-text" v-show="!localCollapsed">
          <h1 class="sidebar__brand-name">Tuyensinh123</h1>
          <p class="sidebar__brand-tagline">Hệ thống tuyển sinh</p>
        </div>
      </div>

      <!-- Collapse Toggle (Desktop only) -->
      <button
        v-if="!isMobile"
        type="button"
        class="sidebar__toggle"
        @click="handleToggle"
        :aria-expanded="!localCollapsed"
        :aria-label="localCollapsed ? 'Mở rộng sidebar' : 'Thu gọn sidebar'"
      >
        <ChevronLeftIcon v-if="!localCollapsed" class="icon" aria-hidden="true" />
        <ChevronRightIcon v-else class="icon" aria-hidden="true" />
      </button>
    </div>

    <!-- Navigation -->
    <nav class="sidebar__nav" aria-label="Menu chính">
      <ul class="sidebar__list" role="list">
        <li v-for="item in navigation" :key="item.id" class="sidebar__item">
          <router-link
            :to="getItemTo(item)"
            :class="getLinkClasses(item)"
            @click="handleItemClick(item)"
            :aria-current="item.exactActiveClass ? 'page' : undefined"
          >
            <span v-if="getIconComponent(item.icon)" class="sidebar__icon" aria-hidden="true">
              <component :is="getIconComponent(item.icon)" />
            </span>
            <span v-show="!localCollapsed" class="sidebar__label">{{ item.label }}</span>
          </router-link>
        </li>
      </ul>
    </nav>

    <!-- User Footer -->
    <div class="sidebar__footer">
      <div class="sidebar__user" v-show="!localCollapsed">
        <Avatar
          :src="user.avatar || undefined"
          :name="user.name"
          size="md"
          class="sidebar__avatar"
        />
        <div class="sidebar__user-info">
          <p class="sidebar__user-name">{{ user.name }}</p>
          <p class="sidebar__user-role">{{ user.role }}</p>
        </div>
      </div>

      <div class="sidebar__actions">
        <button
          type="button"
          class="sidebar__action-btn"
          @click="handleLogout"
          :aria-label="`Đăng xuất ${user.name}`"
        >
          <LogoutIcon class="icon" aria-hidden="true" />
          <span v-show="!localCollapsed">Đăng xuất</span>
        </button>
      </div>
    </div>

    <!-- Mobile Overlay Trigger -->
    <div v-if="isMobile && modelValue" class="sidebar__overlay" @click="$emit('update:modelValue', false)" aria-hidden="true" />
  </aside>
</template>

<style scoped>
.sidebar {
  position: fixed;
  top: 0;
  left: 0;
  height: 100vh;
  background: var(--color-bg-primary);
  border-right: 1px solid var(--color-border-primary);
  display: flex;
  flex-direction: column;
  z-index: var(--z-sidebar);
  transition: transform var(--duration-base) var(--ease-out), width var(--duration-base) var(--ease-out);
  width: var(--sidebar-width);
  overflow: hidden;
}

.sidebar--collapsed {
  width: var(--sidebar-collapsed-width);
}

.sidebar--open {
  transform: translateX(0);
}

@media (max-width: 1023px) {
  .sidebar {
    transform: translateX(-100%);
    width: var(--sidebar-width);
  }

  .sidebar--open {
    transform: translateX(0);
  }

  .sidebar--collapsed {
    width: var(--sidebar-width);
  }
}

/* Header */
.sidebar__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-4) var(--space-3);
  min-height: 64px;
  border-bottom: 1px solid var(--color-border-primary);
  flex-shrink: 0;
}

.sidebar__brand {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
  flex: 1;
}

.sidebar__logo {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: var(--radius-xl);
  background: var(--color-brand-gradient);
  color: var(--color-text-inverse);
  flex-shrink: 0;
  box-shadow: var(--shadow-md);
}

.sidebar__brand-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  transition: opacity var(--duration-fast), width var(--duration-fast);
}

.sidebar--collapsed .sidebar__brand-text {
  opacity: 0;
  width: 0;
  pointer-events: none;
}

.sidebar__brand-name {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  line-height: var(--leading-tight);
}

.sidebar__brand-tagline {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-medium);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar__toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: all var(--duration-fast);
  flex-shrink: 0;
}

.sidebar__toggle:hover {
  background: var(--color-brand-100);
  color: var(--color-brand-700);
}

.sidebar__toggle .icon {
  width: 20px;
  height: 20px;
  transition: transform var(--duration-fast);
}

/* Navigation */
.sidebar__nav {
  flex: 1;
  overflow-y: auto;
  padding: var(--space-4) var(--space-2);
}

.sidebar__list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.sidebar__item { }

.sidebar__link {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-lg);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  transition: all var(--duration-fast);
  white-space: nowrap;
  overflow: hidden;
}

.sidebar__link:hover {
  background: var(--color-brand-50);
  color: var(--color-brand-700);
}

.sidebar__link--active,
.sidebar__link--active:hover {
  background: var(--color-brand-gradient);
  color: var(--color-text-inverse);
  box-shadow: var(--shadow-sm);
}

.sidebar__link--active .sidebar__icon {
  color: var(--color-text-inverse);
}

.sidebar__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  color: var(--color-text-tertiary);
  transition: color var(--duration-fast);
}

.sidebar__label {
  transition: opacity var(--duration-fast), width var(--duration-fast);
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar--collapsed .sidebar__label {
  opacity: 0;
  width: 0;
  pointer-events: none;
}

/* Footer */
.sidebar__footer {
  padding: var(--space-4) var(--space-3);
  border-top: 1px solid var(--color-border-primary);
  flex-shrink: 0;
}

.sidebar__user {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-2) 0;
  margin-bottom: var(--space-3);
}

.sidebar__avatar { flex-shrink: 0; }

.sidebar__user-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.sidebar__user-name {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar__user-role {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-medium);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar__actions { display: flex; flex-direction: column; gap: var(--space-2); }

.sidebar__action-btn {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  width: 100%;
  padding: var(--space-2-5) var(--space-3);
  border: none;
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  cursor: pointer;
  transition: all var(--duration-fast);
  text-align: left;
}

.sidebar__action-btn:hover {
  background: var(--color-error-50);
  color: var(--color-error-600);
}

.sidebar__action-btn .icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

/* Overlay */
.sidebar__overlay {
  display: none;
  position: fixed;
  inset: 0;
  background: var(--color-bg-overlay);
  z-index: calc(var(--z-sidebar) - 1);
}

@media (max-width: 1023px) {
  .sidebar__overlay {
    display: block;
  }
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .sidebar,
  .sidebar__brand-text,
  .sidebar__label,
  .sidebar__link,
  .sidebar__toggle,
  .sidebar__action-btn {
    transition: none;
  }
}
</style>