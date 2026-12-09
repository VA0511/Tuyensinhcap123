<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from './Sidebar.vue'
import Header from './Header.vue'
import Toast from '@/components/ui/Toast.vue'
import type { NavItem } from '@/types/navigation'
import { useAuthStore } from '@/composables/useAuth'

const props = defineProps<{ userName?: string }>()
const authStore = useAuthStore()

// Navigation config per role
const navigationConfig: Record<string, NavItem[]> = {
  student: [
    { id: 'dashboard', label: 'Tổng quan', to: '/student/dashboard', icon: 'HomeIcon' },
    { id: 'admission', label: 'Đăng ký tuyển sinh', to: '/student/admission', icon: 'DocumentPlusIcon' },
    { id: 'profile', label: 'Hồ sơ học sinh', to: '/student/profile', icon: 'UserCircleIcon' },
    { id: 'account', label: 'Thông tin cá nhân', to: '/student/account', icon: 'UserIcon' },
    { id: 'result', label: 'Tra cứu kết quả', to: '/student/result', icon: 'MagnifyingGlassIcon' }
  ],
  schooladmin: [
    { id: 'dashboard', label: 'Tổng quan trường', to: '/school-admin/dashboard', icon: 'HomeIcon' },
    { id: 'applications', label: 'Hồ sơ đăng ký', to: '/school-admin/applications', icon: 'DocumentListIcon' },
    { id: 'quotas', label: 'Chỉ tiêu tuyển sinh', to: '/school-admin/quotas', icon: 'ChartBarIcon' },
    { id: 'classes', label: 'Phân lớp', to: '/school-admin/classes', icon: 'AcademicCapIcon' },
    { id: 'entrance-exams', label: 'Kỳ thi nhập học', to: '/school-admin/entrance-exams', icon: 'ClipboardDocumentListIcon' },
    { id: 'announcements', label: 'Thông báo nhập học', to: '/school-admin/announcements', icon: 'BellIcon' },
    { id: 'reports', label: 'Báo cáo trường', to: '/school-admin/reports', icon: 'ChartBarIcon' },
    { id: 'settings', label: 'Cài đặt trường', to: '/school-admin/settings', icon: 'CogIcon' }
  ],
  teacher: [
    { id: 'dashboard', label: 'Tổng quan', to: '/teacher/dashboard', icon: 'HomeIcon' },
    { id: 'applications', label: 'Xử lý & duyệt hồ sơ', to: '/teacher/applications', icon: 'DocumentListIcon', permission: 'application.review' },
    { id: 'reports', label: 'Báo cáo & thống kê', to: '/teacher/reports', icon: 'ChartBarIcon', permission: 'report.view' }
  ],
  departmentadmin: [
    { id: 'dashboard', label: 'Tổng quan phòng', to: '/department-admin/dashboard', icon: 'HomeIcon' },
    { id: 'schools', label: 'Trường trong quản lý', to: '/department-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'applications', label: 'Hồ sơ học sinh', to: '/department-admin/applications', icon: 'DocumentListIcon' },
    { id: 'quotas', label: 'Chỉ tiêu phân bổ', to: '/department-admin/quotas', icon: 'ChartBarIcon' },
    { id: 'exams', label: 'Kỳ thi tuyển sinh', to: '/department-admin/exams', icon: 'ClipboardDocumentListIcon' },
    { id: 'inspections', label: 'Kiểm tra hồ sơ', to: '/department-admin/inspections', icon: 'ShieldCheckIcon' },
    { id: 'reports', label: 'Báo cáo phòng', to: '/department-admin/reports', icon: 'ChartBarIcon' },
    { id: 'settings', label: 'Cài đặt phòng', to: '/department-admin/settings', icon: 'CogIcon' },
    { id: 'users', label: 'Quản lý người dùng', to: '/department-admin/users', icon: 'UsersIcon', permission: 'account.manage' }
  ],
  districtadmin: [
    { id: 'dashboard', label: 'Tổng quan', to: '/district-admin/dashboard', icon: 'HomeIcon' },
    { id: 'schools', label: 'Danh sách trường', to: '/district-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'exams', label: 'Kỳ thi & chỉ tiêu', to: '/district-admin/exams', icon: 'ClipboardDocumentListIcon' },
    { id: 'applications', label: 'Hồ sơ học sinh', to: '/district-admin/applications', icon: 'DocumentListIcon' },
    { id: 'accounts', label: 'Tài khoản quản lý', to: '/district-admin/accounts', icon: 'UserCircleIcon' },
    { id: 'reports', label: 'Báo cáo & thống kê', to: '/district-admin/reports', icon: 'ChartBarIcon' },
    { id: 'users', label: 'Quản lý người dùng', to: '/district-admin/users', icon: 'UsersIcon', permission: 'account.manage' }
  ],
  provinceadmin: [
    { id: 'dashboard', label: 'Tổng quan toàn tỉnh', to: '/province-admin/dashboard', icon: 'HomeIcon' },
    { id: 'districts', label: 'Quản lý Huyện/Phòng', to: '/province-admin/districts', icon: 'MapIcon' },
    { id: 'schools', label: 'Danh sách trường', to: '/province-admin/schools', icon: 'BuildingOfficeIcon' },
    { id: 'exams', label: 'Kỳ thi & chỉ tiêu tỉnh', to: '/province-admin/exams', icon: 'ClipboardDocumentListIcon' },
    { id: 'applications', label: 'Hồ sơ toàn tỉnh', to: '/province-admin/applications', icon: 'DocumentListIcon' },
    { id: 'quotas', label: 'Phân bổ chỉ tiêu', to: '/province-admin/quotas', icon: 'ChartBarIcon' },
    { id: 'accounts', label: 'Tài khoản quản trị', to: '/province-admin/accounts', icon: 'UserCircleIcon' },
    { id: 'reports', label: 'Báo cáo & thống kê', to: '/province-admin/reports', icon: 'ChartBarIcon' },
    { id: 'settings', label: 'Cài đặt hệ thống', to: '/province-admin/settings', icon: 'CogIcon' },
    { id: 'users', label: 'Quản lý người dùng', to: '/province-admin/users', icon: 'UsersIcon', permission: 'account.manage' },
    // Shown to a system administrator working in the province.
    { id: 'system', label: 'Quản trị hệ thống', to: '/admin/dashboard', icon: 'CogIcon', permission: 'system.manage' }
  ],
  systemadmin: [
    { id: 'dashboard', label: 'Tổng quan hệ thống', to: '/admin/dashboard', icon: 'HomeIcon' },
    { id: 'provinces', label: 'Quản lý tỉnh/thành', to: '/admin/provinces', icon: 'MapIcon', permission: 'system.manage' },
    { id: 'nodes', label: 'Quản lý Node (DB)', to: '/admin/nodes', icon: 'BuildingOfficeIcon', permission: 'system.manage' },
    { id: 'routes', label: 'Mapping tỉnh – năm – node', to: '/admin/routes', icon: 'ClipboardDocumentListIcon', permission: 'system.manage' },
    { id: 'academic-years', label: 'Năm học', to: '/admin/academic-years', icon: 'CalendarIcon', permission: 'system.manage' },
    { id: 'province-admins', label: 'Admin tỉnh', to: '/admin/province-admins', icon: 'UsersIcon', permission: 'account.manage' }
  ]
}

const route = useRoute()
const sidebarOpen = ref(false)

// Determine role from route
const role = computed(() => {
  const path = route.path
  if (path.startsWith('/student')) return 'student'
  if (path.startsWith('/school-admin')) return 'schooladmin'
  if (path.startsWith('/teacher')) return 'teacher'
  if (path.startsWith('/department-admin')) return 'departmentadmin'
  if (path.startsWith('/district-admin')) return 'districtadmin'
  if (path.startsWith('/province-admin')) return 'provinceadmin'
  if (path.startsWith('/admin')) return 'systemadmin'
  return 'student'
})

// Role whose menu each area shows.
const areaRoles: Record<string, string> = {
  student: 'student',
  schooladmin: 'school_admin',
  teacher: 'teacher',
  departmentadmin: 'department_admin',
  districtadmin: 'district_admin',
  provinceadmin: 'province_admin',
  systemadmin: 'system_admin',
}

// Menu by permission. The gateway returns the session's menu (its active roles'
// items, filtered by permission); the built-in menu below is used when it
// could not be loaded, keeping only items whose permission the token grants.
const navigation = computed<NavItem[]>(() => {
  const serverItems = (authStore.menu || []).filter(item => item.role_code === areaRoles[role.value])
  if (serverItems.length) {
    return serverItems.map(item => ({ id: item.key, label: item.label, to: item.path, icon: item.icon }))
  }
  return (navigationConfig[role.value] || navigationConfig.student || [])
    .filter(item => !item.permission || authStore.hasPermission(item.permission))
})

// User info (in real app, get from auth store)
const roleLabels: Record<string, string> = {
  student: 'Học sinh',
  schooladmin: 'Admin trường',
  teacher: 'Giáo viên',
  departmentadmin: 'Admin phòng',
  districtadmin: 'Admin huyện',
  provinceadmin: 'Admin sở',
  systemadmin: 'System Admin'
}

const user = computed(() => ({
  name: props.userName || (role.value === 'districtadmin' ? 'Nguyễn Minh Hà' : role.value === 'schooladmin' ? 'Ban tuyển sinh trường' : role.value === 'teacher' ? 'Giáo viên' :role.value === 'departmentadmin' ? 'Ban tuyển sinh phòng' : role.value === 'provinceadmin' ? 'Ban tuyển sinh Sở' : role.value === 'systemadmin' ? 'Quản trị hệ thống' : 'Nguyễn Văn A'),
  email: role.value === 'districtadmin' ? 'district@example.com' : role.value === 'schooladmin' ? 'school@example.com' : role.value === 'teacher' ? 'teacher@example.com' :role.value === 'departmentadmin' ? 'department@example.com' : role.value === 'provinceadmin' ? 'province@example.com' : role.value === 'systemadmin' ? 'admin@example.com' : 'student@example.com',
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
        :title="$attrs.title as string | undefined"
        :subtitle="$attrs.subtitle as string | undefined"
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