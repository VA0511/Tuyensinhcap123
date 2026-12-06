import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login/Login.vue'

// Student pages
import Dashboard from '@/pages/Student/Dashboard/Dashboard.vue'
import AdmissionForm from '@/pages/Student/AdmissionForm/AdmissionForm.vue'
import StudentInfo from '@/pages/Student/StudentInfo/StudentInfo.vue'
import Result from '@/pages/Student/Result/Result.vue'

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

// Parent pages
import ParentDashboard from '@/pages/Parent/Dashboard/ParentDashboard.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'login',
      component: Login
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
      meta: { title: 'Hồ sơ đăng ký', description: 'Quản lý và duyệt hồ sơ tuyển sinh.' }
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
      path: '/department-admin/settings',
      name: 'department-admin-settings',
      component: DepartmentAdminDashboard,
      meta: { title: 'Cài đặt phòng', description: 'Cấu hình thông tin phòng GD&ĐT.' }
    },
    // Parent routes
    {
      path: '/parent',
      redirect: { name: 'parent-dashboard' }
    },
    {
      path: '/parent/dashboard',
      name: 'parent-dashboard',
      component: ParentDashboard,
      meta: { title: 'Tổng quan', description: 'Theo dõi hồ sơ tuyển sinh của con.' }
    },
    {
      path: '/parent/admission',
      name: 'parent-admission',
      component: AdmissionForm,
      meta: { title: 'Đăng ký tuyển sinh', description: 'Nộp hồ sơ đăng ký tuyển sinh cho con.' }
    },
    {
      path: '/parent/applications',
      name: 'parent-applications',
      component: ParentDashboard,
      meta: { title: 'Hồ sơ đã nộp', description: 'Xem danh sách hồ sơ đã nộp.' }
    },
    {
      path: '/parent/result',
      name: 'parent-result',
      component: ParentDashboard,
      meta: { title: 'Tra cứu kết quả', description: 'Xem kết quả tuyển sinh của con.' }
    },
    {
      path: '/parent/profile',
      name: 'parent-profile',
      component: ParentDashboard,
      meta: { title: 'Hồ sơ con', description: 'Thông tin cá nhân học sinh.' }
    },
    {
      path: '/parent/notifications',
      name: 'parent-notifications',
      component: ParentDashboard,
      meta: { title: 'Thông báo từ trường', description: 'Nhận thông báo từ trường/huyện/sở.' }
    },
    {
      path: '/parent/help',
      name: 'parent-help',
      component: ParentDashboard,
      meta: { title: 'Hướng dẫn & FAQ', description: 'Hướng dẫn sử dụng hệ thống.' }
    },
    {
      path: '/parent/contact',
      name: 'parent-contact',
      component: ParentDashboard,
      meta: { title: 'Liên hệ hỗ trợ', description: 'Gửi yêu cầu hỗ trợ đến trường/huyện.' }
    },
  ]
})

export default router