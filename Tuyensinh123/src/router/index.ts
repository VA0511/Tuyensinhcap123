import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login/Login.vue'
import Register from '@/pages/Register/Register.vue'

// Student pages
import Dashboard from '@/pages/Student/Dashboard/Dashboard.vue'
import AdmissionForm from '@/pages/Student/AdmissionForm/AdmissionForm.vue'
import StudentInfo from '@/pages/Student/StudentInfo/StudentInfo.vue'
import Result from '@/pages/Student/Result/Result.vue'
import AccountInfo from '@/pages/Student/AccountInfo/AccountInfo.vue'

// DistrictAdmin pages
import DistrictAdminDashboard from '@/pages/DistrictAdmin/Dashboard/DistrictAdminDashboard.vue'

// ProvinceAdmin pages
import ProvinceAdminDashboard from '@/pages/ProvinceAdmin/Dashboard/ProvinceAdminDashboard.vue'
import ProvinceDistricts from '@/pages/ProvinceAdmin/Districts/ProvinceDistricts.vue'
import ProvinceSchools from '@/pages/ProvinceAdmin/Schools/ProvinceSchools.vue'
import ProvinceQuotas from '@/pages/ProvinceAdmin/Quotas/ProvinceQuotas.vue'

// SchoolAdmin pages
import SchoolDashboard from '@/pages/SchoolAdmin/Dashboard/Dashboard.vue'
import SchoolApplications from '@/pages/SchoolAdmin/Applications/SchoolApplications.vue'
import SchoolQuotas from '@/pages/SchoolAdmin/Quotas/Quotas.vue'
import SchoolClasses from '@/pages/SchoolAdmin/Classes/Classes.vue'
import SchoolEntranceExams from '@/pages/SchoolAdmin/EntranceExams/EntranceExams.vue'
import SchoolAnnouncements from '@/pages/SchoolAdmin/Announcements/Announcements.vue'
import SchoolReports from '@/pages/SchoolAdmin/Reports/Reports.vue'
import SchoolSettings from '@/pages/SchoolAdmin/Settings/Settings.vue'

// DepartmentAdmin pages
import DepartmentAdminDashboard from '@/pages/DepartmentAdmin/Dashboard/DepartmentAdminDashboard.vue'
import DepartmentApplications from '@/pages/DepartmentAdmin/Applications/DepartmentApplications.vue'

// SystemAdmin pages
import SystemAdminDashboard from '@/pages/SystemAdmin/Dashboard/SystemAdminDashboard.vue'
import SystemProvinces from '@/pages/SystemAdmin/Provinces/SystemProvinces.vue'
import SystemNodes from '@/pages/SystemAdmin/Nodes/SystemNodes.vue'
import SystemRoutes from '@/pages/SystemAdmin/Routes/SystemRoutes.vue'
import SystemAcademicYears from '@/pages/SystemAdmin/AcademicYears/SystemAcademicYears.vue'

// Shared user management page (system, province, department and district admins)
import UserManagement from '@/pages/UserManagement/UserManagement.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'login',
      component: Login
    },
    {
      // Public: a student creates a shared account and chooses its province.
      path: '/register',
      name: 'register',
      component: Register
    },
    // Student routes
    {
      path: '/student/dashboard',
      name: 'student-dashboard',
      component: Dashboard
    },
    {
      path: '/student/admission',
      name: 'student-admission',
      component: AdmissionForm
    },
    {
      path: '/student/profile',
      name: 'student-profile',
      component: StudentInfo
    },
    {
      // Personal details of the shared account (works before choosing a province).
      path: '/student/account',
      name: 'student-account',
      component: AccountInfo,
      meta: { title: 'Thông tin cá nhân', description: 'Cập nhật thông tin học sinh và phụ huynh' }
    },
    {
      path: '/student/result',
      name: 'student-result',
      component: Result
    },
    // DistrictAdmin routes
    {
      path: '/district-admin',
      redirect: { name: 'district-admin-dashboard' }
    },
    {
      path: '/district-admin/dashboard',
      name: 'district-admin-dashboard',
      component: DistrictAdminDashboard,
      meta: { title: 'Tổng quan', description: 'Theo dõi tình hình tuyển sinh trong huyện.' }
    },
    {
      path: '/district-admin/schools',
      name: 'district-admin-schools',
      component: DistrictAdminDashboard,
      meta: { title: 'Danh sách trường', description: 'Quản lý các trường tham gia tuyển sinh.' }
    },
    {
      path: '/district-admin/exams',
      name: 'district-admin-exams',
      component: DistrictAdminDashboard,
      meta: { title: 'Kỳ thi & chỉ tiêu', description: 'Thiết lập kỳ thi và phân bổ chỉ tiêu tuyển sinh.' }
    },
    {
      path: '/district-admin/applications',
      name: 'district-admin-applications',
      component: DistrictAdminDashboard,
      meta: { title: 'Hồ sơ học sinh', description: 'Kiểm tra và xử lý hồ sơ học sinh trong huyện.' }
    },
    {
      path: '/district-admin/accounts',
      name: 'district-admin-accounts',
      component: DistrictAdminDashboard,
      meta: { title: 'Tài khoản quản lý', description: 'Quản lý tài khoản Admin sở, phòng và trường.' }
    },
    {
      path: '/district-admin/reports',
      name: 'district-admin-reports',
      component: DistrictAdminDashboard,
      meta: { title: 'Báo cáo & thống kê', description: 'Tổng hợp dữ liệu và kết quả tuyển sinh.' }
    },
    // ProvinceAdmin routes
    {
      path: '/province-admin',
      redirect: { name: 'province-admin-dashboard' }
    },
    {
      path: '/province-admin/dashboard',
      name: 'province-admin-dashboard',
      component: ProvinceAdminDashboard,
      meta: { title: 'Tổng quan toàn tỉnh', description: 'Theo dõi tình hình tuyển sinh toàn tỉnh.' }
    },
    {
      path: '/province-admin/districts',
      name: 'province-admin-districts',
      component: ProvinceDistricts,
      meta: { title: 'Quản lý Huyện/Phòng', description: 'Quản lý các phòng GD&ĐT và huyện thuộc sở.' }
    },
    {
      path: '/province-admin/schools',
      name: 'province-admin-schools',
      component: ProvinceSchools,
      meta: { title: 'Danh sách trường', description: 'Quản lý tất cả trường học tham gia tuyển sinh.' }
    },
    {
      path: '/province-admin/exams',
      name: 'province-admin-exams',
      component: ProvinceAdminDashboard,
      meta: { title: 'Kỳ thi & chỉ tiêu tỉnh', description: 'Thiết lập kỳ thi và chỉ tiêu cấp tỉnh.' }
    },
    {
      path: '/province-admin/applications',
      name: 'province-admin-applications',
      component: ProvinceAdminDashboard,
      meta: { title: 'Hồ sơ học sinh toàn tỉnh', description: 'Xem và xử lý hồ sơ học sinh cấp tỉnh.' }
    },
    {
      path: '/province-admin/quotas',
      name: 'province-admin-quotas',
      component: ProvinceQuotas,
      meta: { title: 'Phân bổ chỉ tiêu', description: 'Cấu hình và phân bổ chỉ tiêu cho các trường.' }
    },
    {
      path: '/province-admin/accounts',
      name: 'province-admin-accounts',
      component: ProvinceAdminDashboard,
      meta: { title: 'Tài khoản quản trị', description: 'Quản lý tài khoản Admin các cấp.' }
    },
    {
      path: '/province-admin/reports',
      name: 'province-admin-reports',
      component: ProvinceAdminDashboard,
      meta: { title: 'Báo cáo & thống kê', description: 'Báo cáo tổng hợp tuyển sinh toàn tỉnh.' }
    },
    {
      path: '/province-admin/settings',
      name: 'province-admin-settings',
      component: ProvinceAdminDashboard,
      meta: { title: 'Cài đặt hệ thống', description: 'Cấu hình hệ thống tuyển sinh cấp tỉnh.' }
    },
    // SchoolAdmin routes
    {
      path: '/school-admin',
      redirect: { name: 'school-admin-dashboard' }
    },
    {
      path: '/school-admin/dashboard',
      name: 'school-admin-dashboard',
      component: SchoolDashboard,
      meta: { title: 'Tổng quan trường', description: 'Theo dõi tình hình tuyển sinh trường.' }
    },
    {
      path: '/school-admin/applications',
      name: 'school-admin-applications',
      component: SchoolApplications,
      meta: { title: 'Hồ sơ đăng ký', description: 'Quản lý và duyệt hồ sơ tuyển sinh của trường' }
    },
    {
      path: '/school-admin/quotas',
      name: 'school-admin-quotas',
      component: SchoolQuotas,
      meta: { title: 'Chỉ tiêu tuyển sinh', description: 'Quản lý chỉ tiêu tuyển sinh của trường.' }
    },
    {
      path: '/school-admin/classes',
      name: 'school-admin-classes',
      component: SchoolClasses,
      meta: { title: 'Phân lớp', description: 'Phân lớp cho học sinh trúng tuyển.' }
    },
    {
      path: '/school-admin/entrance-exams',
      name: 'school-admin-entrance-exams',
      component: SchoolEntranceExams,
      meta: { title: 'Kỳ thi nhập học', description: 'Quản lý kỳ thi nhập học của trường.' }
    },
    {
      path: '/school-admin/announcements',
      name: 'school-admin-announcements',
      component: SchoolAnnouncements,
      meta: { title: 'Thông báo nhập học', description: 'Quản lý thông báo nhập học.' }
    },
    {
      path: '/school-admin/reports',
      name: 'school-admin-reports',
      component: SchoolReports,
      meta: { title: 'Báo cáo trường', description: 'Báo cáo tuyển sinh của trường.' }
    },
    {
      path: '/school-admin/settings',
      name: 'school-admin-settings',
      component: SchoolSettings,
      meta: { title: 'Cài đặt trường', description: 'Cấu hình thông tin trường.' }
    },
    // Teacher routes: the school pages, for the school of the teacher's
    // assignment and limited to what a teacher may do.
    {
      path: '/teacher',
      redirect: { name: 'teacher-dashboard' }
    },
    {
      path: '/teacher/dashboard',
      name: 'teacher-dashboard',
      component: SchoolDashboard,
      meta: { title: 'Tổng quan', description: 'Theo dõi tình hình tuyển sinh của trường.' }
    },
    {
      path: '/teacher/applications',
      name: 'teacher-applications',
      component: SchoolApplications,
      meta: { title: 'Xử lý & duyệt hồ sơ', description: 'Xử lý, duyệt và tra cứu hồ sơ tuyển sinh của trường.', permission: 'application.review' }
    },
    {
      path: '/teacher/reports',
      name: 'teacher-reports',
      component: SchoolReports,
      meta: { title: 'Báo cáo & thống kê', description: 'Báo cáo tuyển sinh của trường.', permission: 'report.view' }
    },
    // DepartmentAdmin routes
    {
      path: '/department-admin',
      redirect: { name: 'department-admin-dashboard' }
    },
    {
      path: '/department-admin/dashboard',
      name: 'department-admin-dashboard',
      component: DepartmentAdminDashboard,
      meta: { title: 'Tổng quan phòng', description: 'Theo dõi tuyển sinh cấp phòng.' }
    },
    {
      path: '/department-admin/schools',
      name: 'department-admin-schools',
      component: DepartmentAdminDashboard,
      meta: { title: 'Trường trong quản lý', description: 'Danh sách trường thuộc phòng quản lý.' }
    },
    {
      path: '/department-admin/applications',
      name: 'department-admin-applications',
      component: DepartmentApplications,
      meta: { title: 'Hồ sơ học sinh', description: 'Kiểm tra và xử lý hồ sơ trong phạm vi quản lý.' }
    },
    {
      path: '/department-admin/quotas',
      name: 'department-admin-quotas',
      component: DepartmentAdminDashboard,
      meta: { title: 'Chỉ tiêu phân bổ', description: 'Theo dõi chỉ tiêu được phân bổ.' }
    },
    {
      path: '/department-admin/inspections',
      name: 'department-admin-inspections',
      component: DepartmentAdminDashboard,
      meta: { title: 'Kiểm tra hồ sơ', description: 'Rà soát hồ sơ cần kiểm tra.' }
    },
    {
      path: '/department-admin/reports',
      name: 'department-admin-reports',
      component: DepartmentAdminDashboard,
      meta: { title: 'Báo cáo phòng', description: 'Báo cáo tuyển sinh cấp phòng.' }
    },
    {
      // Exam configuration, read-only for department administrators.
      path: '/department-admin/exams',
      name: 'department-admin-exams',
      component: DepartmentAdminDashboard,
      meta: { title: 'Kỳ thi tuyển sinh', description: 'Xem cấu hình kỳ thi trong phạm vi phòng.' }
    },
    {
      path: '/department-admin/settings',
      name: 'department-admin-settings',
      component: DepartmentAdminDashboard,
      meta: { title: 'Cài đặt phòng', description: 'Cấu hình thông tin phòng GD&ĐT.' }
    },
    // SystemAdmin routes
    {
      path: '/admin',
      redirect: { name: 'system-admin-dashboard' }
    },
    {
      path: '/admin/dashboard',
      name: 'system-admin-dashboard',
      component: SystemAdminDashboard,
      meta: { title: 'Tổng quan hệ thống', description: 'Theo dõi cấu hình Gateway và các node dữ liệu.' }
    },
    {
      path: '/admin/provinces',
      name: 'system-admin-provinces',
      component: SystemProvinces,
      meta: { title: 'Quản lý tỉnh/thành', description: 'Thêm và cấu hình các tỉnh/thành phố tham gia hệ thống.', permission: 'system.manage' }
    },
    {
      path: '/admin/nodes',
      name: 'system-admin-nodes',
      component: SystemNodes,
      meta: { title: 'Quản lý Node (DB)', description: 'Quản lý các cơ sở dữ liệu nghiệp vụ theo tỉnh.', permission: 'system.manage' }
    },
    {
      path: '/admin/routes',
      name: 'system-admin-routes',
      component: SystemRoutes,
      meta: { title: 'Mapping tỉnh – năm học – node', description: 'Xác định node phục vụ từng tỉnh theo năm học.', permission: 'system.manage' }
    },
    {
      path: '/admin/academic-years',
      name: 'system-admin-academic-years',
      component: SystemAcademicYears,
      meta: { title: 'Năm học', description: 'Quản lý năm học và năm học hiện tại.', permission: 'system.manage' }
    },
    // User management routes
    {
      path: '/admin/province-admins',
      name: 'system-admin-users',
      component: UserManagement,
      meta: { title: 'Admin tỉnh', description: 'Tạo và quản lý tài khoản Admin tỉnh.', permission: 'account.manage' }
    },
    {
      path: '/province-admin/users',
      name: 'province-admin-users',
      component: UserManagement,
      meta: { title: 'Quản lý người dùng', description: 'Tạo tài khoản quản trị và giáo viên trong tỉnh.', permission: 'account.manage' }
    },
    {
      path: '/department-admin/users',
      name: 'department-admin-users',
      component: UserManagement,
      meta: { title: 'Quản lý người dùng', description: 'Tạo tài khoản Admin trường và giáo viên.', permission: 'account.manage' }
    },
    {
      path: '/district-admin/users',
      name: 'district-admin-users',
      component: UserManagement,
      meta: { title: 'Quản lý người dùng', description: 'Tạo tài khoản Admin trường và giáo viên.', permission: 'account.manage' }
    },
  ]
})

// Route guard: every page except sign-in and registration needs a signed-in account that holds
// the role of the page's area and, when the route declares one, its permission.
// The API enforces the same rules; this keeps users out of pages they cannot use.
// A system administrator also uses the province pages, in the province chosen
// for the session.
const AREA_ROLES: Array<[prefix: string, roles: string[]]> = [
  ['/student', ['student']],
  ['/school-admin', ['school_admin']],
  ['/teacher', ['teacher']],
  ['/district-admin', ['district_admin']],
  ['/department-admin', ['department_admin']],
  ['/province-admin', ['province_admin', 'system_admin']],
  ['/admin', ['system_admin']],
]

const HOME_BY_ROLE: Record<string, string> = {
  system_admin: '/admin/dashboard',
  province_admin: '/province-admin/dashboard',
  department_admin: '/department-admin/dashboard',
  district_admin: '/district-admin/dashboard',
  school_admin: '/school-admin/dashboard',
  teacher: '/teacher/dashboard',
  student: '/student/dashboard',
}

router.beforeEach(async (to) => {
  if (to.path === '/' || to.path === '/register') return true

  // Loaded lazily: the auth store and API client import the router themselves.
  const { getAccessToken } = await import('@/services/api')
  if (!getAccessToken()) return { path: '/' }
  const { useAuthStore } = await import('@/composables/useAuth')
  const auth = useAuthStore()
  if (!auth.account) await auth.initializeAuth()
  if (!auth.account) return { path: '/' }

  const area = AREA_ROLES.find(([prefix]) => to.path === prefix || to.path.startsWith(`${prefix}/`))
  if (area && !auth.hasAnyRole(area[1])) {
    const home = auth.roles.map(role => HOME_BY_ROLE[role.role_code]).find(Boolean)
    return home && home !== to.path ? { path: home } : { path: '/' }
  }

  // A system administrator enters the province pages after choosing a province.
  if (area?.[0] === '/province-admin' && !auth.hasRole('province_admin') && !auth.provinceCode) {
    return { path: '/admin/dashboard' }
  }

  const permission = to.meta.permission as string | undefined
  if (permission && !auth.hasPermission(permission) && area) {
    const home = area[1].map(role => HOME_BY_ROLE[role]).find(Boolean)
    return home && home !== to.path ? { path: home } : { path: '/' }
  }
  return true
})

export default router