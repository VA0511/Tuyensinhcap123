<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Avatar from '@/components/ui/Avatar.vue'

interface Props {
  title?: string
  subtitle?: string
  showBreadcrumb?: boolean
  actions?: Array<{ label: string; icon?: string; onClick: () => void; variant?: 'primary' | 'secondary' | 'ghost' }>
}

const props = defineProps<Props>()
const router = useRouter()
const route = useRoute()
const userMenuOpen = ref(false)

const roleContext = computed(() => {
  if (route.path.startsWith('/district-admin')) {
    return { name: 'Nguyễn Văn A', email: 'district@example.com', role: 'Admin huyện', home: '/district-admin/dashboard', profile: '/district-admin/accounts' }
  }
  if (route.path.startsWith('/province-admin')) {
    return { name: 'Nguyễn Văn A', email: 'province@example.com', role: 'Admin sở', home: '/province-admin/dashboard', profile: '/province-admin/settings' }
  }
  if (route.path.startsWith('/school-admin')) {
    return { name: 'Ban tuyển sinh trường', email: 'school@example.com', role: 'Admin trường', home: '/school-admin/dashboard', profile: '/school-admin/settings' }
  }
  if (route.path.startsWith('/teacher')) {
    return { name: 'Giáo viên', email: 'teacher@example.com', role: 'Giáo viên', home: '/teacher/dashboard', profile: '/teacher/dashboard' }
  }
  if (route.path.startsWith('/department-admin')) {
    return { name: 'Ban tuyển sinh phòng', email: 'department@example.com', role: 'Admin phòng', home: '/department-admin/dashboard', profile: '/department-admin/settings' }
  }
  return { name: 'Nguyễn Văn A', email: 'student@example.com', role: 'Học sinh', home: '/student/dashboard', profile: '/student/profile' }
})

const user = computed(() => ({
  name: roleContext.value.name,
  email: roleContext.value.email,
  avatar: null,
  role: roleContext.value.role
}))

const handleLogout = () => { router.push('/') }
</script>

<template>
  <header class="header" role="banner">
    <div class="header__left">
      <button
        type="button"
        class="header__menu-btn"
        @click="$emit('toggle-sidebar')"
        aria-label="Mở menu điều hướng"
        aria-expanded="false"
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <line x1="3" y1="12" x2="21" y2="12"></line>
          <line x1="3" y1="6" x2="21" y2="6"></line>
          <line x1="3" y1="18" x2="21" y2="18"></line>
        </svg>
      </button>

      <div v-if="title" class="header__title-group">
        <h1 class="header__title">{{ title }}</h1>
        <p v-if="subtitle" class="header__subtitle">{{ subtitle }}</p>
      </div>
    </div>

    <div class="header__center">
      <nav v-if="showBreadcrumb" class="header__breadcrumb" aria-label="Đường dẫn">
        <ol class="header__breadcrumb-list">
          <li><router-link :to="roleContext.home" class="header__breadcrumb-item">Trang chủ</router-link></li>
          <li class="header__breadcrumb-separator" aria-hidden="true">/</li>
          <li><span class="header__breadcrumb-item header__breadcrumb-item--current" aria-current="page">{{ title }}</span></li>
        </ol>
      </nav>
    </div>

    <div class="header__right">
      <div v-for="action in actions" :key="action.label" class="header__action">
        <Button :variant="action.variant || 'ghost'" :icon="action.icon" size="sm" @click="action.onClick">
          {{ action.label }}
        </Button>
      </div>

      <div class="header__user-menu">
        <button
          type="button"
          class="header__user-trigger"
          @click="userMenuOpen = !userMenuOpen"
          :aria-expanded="userMenuOpen"
          :aria-haspopup="true"
          aria-label="Menu người dùng"
        >
          <Avatar :src="user.avatar || undefined" :name="user.name" :size="'sm'" shape="circle" status="online" />
          <span class="header__user-name">{{ user.name }}</span>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <polyline points="6 9 12 15 18 9"></polyline>
          </svg>
        </button>

        <transition name="user-menu">
          <div v-if="userMenuOpen" class="header__user-dropdown" role="menu">
            <div class="header__user-dropdown-header">
              <Avatar :src="user.avatar || undefined" :name="user.name" :size="'md'" shape="circle" />
              <div>
                <p class="header__user-dropdown-name">{{ user.name }}</p>
                <p class="header__user-dropdown-email">{{ user.email }}</p>
                <span class="header__user-dropdown-role">{{ user.role }}</span>
              </div>
            </div>

            <div class="header__user-dropdown-divider" role="separator" />

            <button type="button" class="header__user-dropdown-item" role="menuitem" @click="router.push(roleContext.profile); userMenuOpen = false">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
                <circle cx="12" cy="7" r="4"></circle>
              </svg>
              Hồ sơ cá nhân
            </button>

            <button type="button" class="header__user-dropdown-item" role="menuitem" @click="router.push(roleContext.profile); userMenuOpen = false">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <circle cx="12" cy="12" r="3"></circle>
                <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
              </svg>
              Cài đặt
            </button>

            <div class="header__user-dropdown-divider" role="separator" />

            <button type="button" class="header__user-dropdown-item header__user-dropdown-item--danger" role="menuitem" @click="handleLogout">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
                <polyline points="16 17 21 12 16 7"></polyline>
                <line x1="21" y1="12" x2="9" y2="12"></line>
              </svg>
              Đăng xuất
            </button>
          </div>
        </transition>
      </div>
    </div>
  </header>
</template>

<style scoped>
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--header-height);
  padding: 0 var(--space-6);
  background: var(--color-bg-secondary);
  border-bottom: 1px solid var(--color-border-primary);
  position: sticky;
  top: 0;
  z-index: var(--z-header);
  gap: var(--space-4);
}

.header__left {
  display: flex;
  align-items: center;
  gap: var(--space-4);
  flex: 0 0 auto;
}

.header__menu-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  color: var(--color-text-secondary);
  border-radius: var(--radius-md);
  transition: all var(--duration-fast);
}
.header__menu-btn:hover { background: var(--color-bg-tertiary); color: var(--color-text-primary); }

@media (min-width: 1024px) {
  .header__menu-btn { display: none; }
}

.header__title-group { display: flex; flex-direction: column; min-width: 0; }
.header__title {
  margin: 0;
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.header__subtitle {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-normal);
}

.header__center { flex: 1; display: flex; justify-content: center; min-width: 0; }

.header__breadcrumb { display: flex; align-items: center; }
.header__breadcrumb-list { display: flex; align-items: center; gap: var(--space-2); list-style: none; margin: 0; padding: 0; font-size: var(--text-sm); }
.header__breadcrumb-item { color: var(--color-text-tertiary); transition: color var(--duration-fast); }
.header__breadcrumb-item:hover { color: var(--color-brand-600); }
.header__breadcrumb-item--current { color: var(--color-text-primary); font-weight: var(--weight-medium); pointer-events: none; }
.header__breadcrumb-separator { color: var(--color-text-tertiary); }

.header__right { display: flex; align-items: center; gap: var(--space-3); flex: 0 0 auto; }

.header__user-menu { position: relative; }
.header__user-trigger {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-1) var(--space-3);
  border-radius: var(--radius-full);
  color: var(--color-text-secondary);
  transition: all var(--duration-fast);
}
.header__user-trigger:hover { background: var(--color-bg-tertiary); color: var(--color-text-primary); }
.header__user-name { font-size: var(--text-sm); font-weight: var(--weight-medium); white-space: nowrap; }

.header__user-dropdown {
  position: absolute;
  top: calc(100% + var(--space-2));
  right: 0;
  min-width: 240px;
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  padding: var(--space-2);
  animation: slideDown var(--duration-fast) var(--ease-out);
  z-index: var(--z-dropdown);
}

@keyframes slideDown {
  from { opacity: 0; transform: translateY(-8px); }
  to { opacity: 1; transform: translateY(0); }
}

.user-menu-enter-active,
.user-menu-leave-active { transition: all var(--duration-fast) var(--ease-out); }
.user-menu-enter-from,
.user-menu-leave-to { opacity: 0; transform: translateY(-8px); }

.header__user-dropdown-header {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3);
  border-radius: var(--radius-lg);
}
.header__user-dropdown-name { margin: 0; font-size: var(--text-sm); font-weight: var(--weight-semibold); color: var(--color-text-primary); }
.header__user-dropdown-email { margin: 0; font-size: var(--text-xs); color: var(--color-text-tertiary); }
.header__user-dropdown-role {
  display: inline-block;
  margin-top: var(--space-1);
  padding: var(--space-1) var(--space-2);
  font-size: var(--text-xs);
  font-weight: var(--weight-medium);
  color: var(--color-brand-700);
  background: var(--color-brand-100);
  border-radius: var(--radius-full);
  text-transform: capitalize;
}

.header__user-dropdown-divider { height: 1px; background: var(--color-border-primary); margin: var(--space-2) 0; }

.header__user-dropdown-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  width: 100%;
  padding: var(--space-3);
  color: var(--color-text-secondary);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  text-align: left;
  background: none;
  border: none;
  cursor: pointer;
  transition: all var(--duration-fast);
}
.header__user-dropdown-item:hover { background: var(--color-bg-tertiary); color: var(--color-text-primary); }
.header__user-dropdown-item--danger { color: var(--color-error-600); }
.header__user-dropdown-item--danger:hover { background: var(--color-bg-error); color: var(--color-error-700); }

@media (max-width: 640px) {
  .header { padding: 0 var(--space-4); }
  .header__user-name { display: none; }
  .header__center { display: none; }
}
</style>