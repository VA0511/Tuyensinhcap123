<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from './Sidebar.vue'
import Header from './Header.vue'
import Toast from '@/components/ui/Toast.vue'
import type { NavItem } from '@/types/navigation'

// Navigation config per role
const navigationConfig: Record<string, NavItem[]> = {
  student: [
    { id: 'dashboard', label: 'Tổng quan', to: '/student/dashboard', icon: 'HomeIcon' },
    { id: 'admission', label: 'Đăng ký tuyển sinh', to: '/student/admission', icon: 'DocumentPlusIcon' },
    { id: 'profile', label: 'Hồ sơ học sinh', to: '/student/profile', icon: 'UserCircleIcon' },
    { id: 'result', label: 'Tra cứu kết quả', to: '/student/result', icon: 'MagnifyingGlassIcon' }
  ],
  parent: [
    { id: 'dashboard', label: 'Tổng quan', to: '/parent/dashboard', icon: 'HomeIcon' },
    { id: 'admission', label: 'Đăng ký cho con', to: '/parent/admission', icon: 'DocumentPlusIcon' },
    { id: 'applications', label: 'Hồ sơ đã nộp', to: '/parent/applications', icon: 'DocumentListIcon' },
    { id: 'result', label: 'Tra cứu kết quả', to: '/parent/result', icon: 'MagnifyingGlassIcon' },
    { id: 'profile', label: 'Hồ sơ con', to: '/parent/profile', icon: 'UserCircleIcon' }
  ],
  schooladmin: [
    { id: 'dashboard', label: 'Tổng quan', to: '/school-admin/dashboard', icon: 'HomeIcon' },
    { id: 'applications', label: 'Hồ sơ đăng ký', to: '/school-admin/applications', icon: 'DocumentListIcon' },
    { id: 'quotas', label: 'Chỉ tiêu tuyển sinh', to: '/school-admin/quotas', icon: 'ChartBarIcon' },
    { id: 'classes', label: 'Phân lớp', to: '/school-admin/classes', icon: 'AcademicCapIcon' }
  ],
  departmentadmin: [
    { id: 'dashboard', label: 'Tổng quan', to: '/department-admin/dashboard', icon: 'HomeIcon' },
    { id: 'schools', label: 'Trường trong quản lý', to: '/department-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'applications', label: 'Hồ sơ học sinh', to: '/department-admin/applications', icon: 'DocumentListIcon' },
    { id: 'quotas', label: 'Chỉ tiêu phân bổ', to: '/department-admin/quotas', icon: 'ChartBarIcon' }
  ],
  districtadmin: [
    { id: 'dashboard', label: 'Tổng quan', to: '/district-admin/dashboard', icon: 'HomeIcon' },
    { id: 'schools', label: 'Danh sách trường', to: '/district-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'exams', label: 'Kỳ thi & chỉ tiêu', to: '/district-admin/exams', icon: 'ClipboardDocumentListIcon' },
    { id: 'applications', label: 'Hồ sơ học sinh', to: '/district-admin/applications', icon: 'DocumentListIcon' }
  ],
  provinceadmin: [
    { id: 'dashboard', label: 'Tổng quan toàn tỉnh', to: '/province-admin/dashboard', icon: 'HomeIcon' },
    { id: 'districts', label: 'Quản lý Huyện/Phòng', to: '/province-admin/districts', icon: 'MapIcon' },
    { id: 'schools', label: 'Danh sách trường', to: '/province-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'quotas', label: 'Phân bổ chỉ tiêu', to: '/province-admin/quotas', icon: 'ChartBarIcon' }
  ]
}

const route = useRoute()
const sidebarOpen = ref(false)

// Determine role from route
const role = computed(() => {
  const path = route.path
  if (path.startsWith('/student')) return 'student'
  if (path.startsWith('/parent')) return 'parent'
  if (path.startsWith('/school-admin')) return 'schooladmin'
  if (path.startsWith('/department-admin')) return 'departmentadmin'
  if (path.startsWith('/district-admin')) return 'districtadmin'
  if (path.startsWith('/province-admin')) return 'provinceadmin'
  return 'student'
})

const navigation = computed(() => navigationConfig[role.value] || navigationConfig.student)

// User info (in real app, get from auth store)
const roleLabels: Record<string, string> = {
  student: 'Học sinh',
  parent: 'Phụ huynh',
  schooladmin: 'Admin trường',
  departmentadmin: 'Admin phòng',
  districtadmin: 'Admin huyện',
  provinceadmin: 'Admin sở'
}

const user = computed(() => ({
  name: 'Nguyễn Văn A',
  email: 'student@example.com',
  avatar: null,
  role: roleLabels[role.value] || 'Học sinh'
}))

const handleToggleSidebar = () => { sidebarOpen.value = !sidebarOpen.value }
const closeSidebar = () => { sidebarOpen.value = false }

const mainClasses = computed(() => {
  let cls = 'page-layout__main'
  if (sidebarOpen.value) cls += ' page-layout__main--sidebar-open'
  return cls
})
</script>

<template>
  <div class="page-layout">
    <!-- Toast Container -->
    <Toast ref="toastInstance" />

    <!-- Sidebar -->
    <Sidebar
      v-model="sidebarOpen"
      :navigation="navigation"
      :user="user"
    />

    <!-- Main Content -->
    <div class="page-layout__main" :class="mainClasses">
      <Header
        :title="$attrs.title"
        :subtitle="$attrs.subtitle"
        :show-breadcrumb="$attrs.showBreadcrumb !== false"
        @toggle-sidebar="handleToggleSidebar"
      />

      <main class="page-layout__content" role="main">
        <div class="container">
          <slot />
        </div>
      </main>
    </div>

    <!-- Mobile sidebar backdrop -->
    <div
      v-if="sidebarOpen"
      class="page-layout__backdrop"
      @click="closeSidebar"
      aria-hidden="true"
    />
  </div>
</template>

<style scoped>
.page-layout {
  display: flex;
  min-height: 100vh;
  background: var(--color-bg-primary);
}

.page-layout__main {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  margin-left: 0;
  transition: margin-left var(--duration-base) var(--ease-out);
}

@media (min-width: 1024px) {
  .page-layout__main { margin-left: var(--sidebar-width); }
  .page-layout__main--sidebar-open { margin-left: var(--sidebar-collapsed-width); }
}

.page-layout__content {
  flex: 1;
  padding: var(--space-6);
  width: 100%;
}

@media (max-width: 1024px) {
  .page-layout__content { padding: var(--space-4); }
}

.page-layout__backdrop {
  display: none;
  position: fixed;
  inset: 0;
  background: var(--color-bg-overlay);
  z-index: calc(var(--z-sidebar) - 1);
}

@media (max-width: 1023px) {
  .page-layout__backdrop { display: block; }
}
</style>