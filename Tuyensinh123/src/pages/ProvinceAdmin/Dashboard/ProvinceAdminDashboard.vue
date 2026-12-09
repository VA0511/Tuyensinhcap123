<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Sở GD&ĐT</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin Sở</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">Sở</span>
        <div>
          <h2>Chào mừng đến cổng quản trị Sở GD&ĐT</h2>
          <p>Quản lý toàn bộ dữ liệu tuyển sinh cấp tỉnh, điều phối các phòng, huyện và trường học.</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'province-admin-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ provinceStats.applications.toLocaleString() }}</p>
            <p class="stat-label">Tổng học sinh đăng ký</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ provinceStats.schools.toLocaleString() }}</p>
            <p class="stat-label">Trường tham gia tuyển sinh</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ provinceStats.total_quota.toLocaleString() }}</p>
            <p class="stat-label">Chỉ tiêu tuyển sinh tổng</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ provinceStats.active_exams }}</p>
            <p class="stat-label">Kỳ thi sắp tới</p>
          </div>
        </div>
      </section>

      <section class="charts-section" v-if="route.name === 'province-admin-dashboard'">
        <div class="chart-card">
          <div class="chart-header">
            <h3>Xu hướng đăng ký theo thời gian</h3>
            <select class="chart-period" v-model="selectedPeriod">
              <option value="week">7 ngày qua</option>
              <option value="month" selected>30 ngày qua</option>
              <option value="quarter">Quý này</option>
            </select>
          </div>
          <div class="chart-placeholder">
            <div v-if="chartData.length" class="chart-bars">
              <div class="bar" v-for="item in chartData" :key="item.label" :style="{ height: item.height + '%' }" :title="item.label + ': ' + item.value">
                <span class="bar-value">{{ item.value }}</span>
              </div>
            </div>
            <div v-if="chartData.length" class="chart-labels">
              <span v-for="item in chartData" :key="item.label">{{ item.label }}</span>
            </div>
            <p v-else class="chart-empty">Chưa có dữ liệu lịch sử để hiển thị xu hướng.</p>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-header">
            <h3>Phân bố theo cấp học</h3>
          </div>
          <div class="chart-placeholder donut-chart">
            <div class="donut-svg-wrapper">
              <svg viewBox="0 0 120 120" class="donut-svg">
                <circle class="donut-bg" cx="60" cy="60" r="50"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="schoolTypeSegments[0]" stroke="#3b82f6"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="schoolTypeSegments[1]" stroke="#10b981" stroke-dashoffset="314"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="schoolTypeSegments[2]" stroke="#f59e0b" stroke-dashoffset="440"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="schoolTypeSegments[3]" stroke="#ef4444" stroke-dashoffset="502"></circle>
              </svg>
              <div class="donut-center">
                <span class="donut-total">{{ provinceStats.schools }}</span>
                <span class="donut-unit">trường</span>
              </div>
            </div>
            <ul class="donut-legend">
              <li><span class="legend-dot" style="background: #3b82f6;"></span> THPT: {{ schoolTypeCounts.upper_secondary }}</li>
              <li><span class="legend-dot" style="background: #10b981;"></span> THCS: {{ schoolTypeCounts.lower_secondary }}</li>
              <li><span class="legend-dot" style="background: #f59e0b;"></span> Tiểu học: {{ schoolTypeCounts.primary }}</li>
              <li><span class="legend-dot" style="background: #ef4444;"></span> Khác: {{ schoolTypeCounts.other }}</li>
            </ul>
          </div>
        </div>
      </section>

      <section class="quick-actions" v-if="route.name === 'province-admin-dashboard'">
        <h3>Thao tác nhanh</h3>
        <div class="action-grid">
          <router-link to="/province-admin/exams" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
            </div>
            <div class="action-content">
              <h4>Tạo kỳ thi mới</h4>
              <p>Thiết lập kỳ thi tuyển sinh cấp tỉnh</p>
            </div>
          </router-link>
          <router-link to="/province-admin/quotas" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
            </div>
            <div class="action-content">
              <h4>Phân bổ chỉ tiêu</h4>
              <p>Cấu hình chỉ tiêu cho các trường</p>
            </div>
          </router-link>
          <router-link to="/province-admin/districts" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h3"></path><path d="M3 18h18"></path><path d="M10 22v-8"></path><path d="M14 22v-8"></path><path d="M18 22v-8"></path></svg>
            </div>
            <div class="action-content">
              <h4>Quản lý Huyện/Phòng</h4>
              <p>Cấp quyền và theo dõi cấp dưới</p>
            </div>
          </router-link>
          <router-link to="/province-admin/reports" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="20" x2="18" y2="10"></line><line x1="12" y1="20" x2="12" y2="4"></line><line x1="6" y1="20" x2="6" y2="14"></line><line x1="3" y1="20" x2="21" y2="20"></line></svg>
            </div>
            <div class="action-content">
              <h4>Xuất báo cáo tổng hợp</h4>
              <p>Báo cáo tuyển sinh toàn tỉnh</p>
            </div>
          </router-link>
        </div>
      </section>

      <section v-else class="province-work-page">
        <div v-if="route.name === 'province-admin-exams'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="examSearch" type="search" placeholder="Tìm tên hoặc mã kỳ thi" aria-label="Tìm kỳ thi" /></div>
            <div class="province-filter">
              <select v-model="examStatus" aria-label="Lọc trạng thái kỳ thi"><option value="">Tất cả trạng thái</option><option value="Đang mở">Đang mở</option><option value="Sắp mở">Sắp mở</option><option value="Đã đóng">Đã đóng</option></select>
              <button type="button" class="province-primary" @click="exportExams">Xuất danh sách</button>
              <button type="button" class="province-primary" @click="createExam">Tạo kỳ thi</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Kỳ thi</span><strong>{{ exams.length }}</strong></div><div><span>Tổng chỉ tiêu</span><strong>{{ exams.reduce((sum, exam) => sum + exam.quota, 0).toLocaleString() }}</strong></div><div><span>Hồ sơ đã nộp</span><strong>{{ exams.reduce((sum, exam) => sum + exam.registered, 0).toLocaleString() }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã kỳ thi</th><th>Tên kỳ thi</th><th>Ngày thi</th><th>Chỉ tiêu</th><th>Đăng ký</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="exam in filteredExams" :key="exam.id"><td><code>{{ exam.id }}</code></td><td>{{ exam.name }}</td><td>{{ exam.date }}</td><td>{{ exam.quota }}</td><td>{{ exam.registered }}</td><td><span :class="['province-badge', exam.statusClass]">{{ exam.status }}</span></td><td><div class="province-actions"><button type="button" @click="toggleExam(exam)">{{ exam.status === 'Đang mở' ? 'Đóng kỳ thi' : 'Mở kỳ thi' }}</button><button type="button" @click="editExam(exam)">Sửa</button><button type="button" :disabled="publishingExam === exam.uuid" @click="publishExamResults(exam)">Công bố kết quả</button></div></td></tr>
          </tbody></table></div>
          <ExamFormModal v-if="examModalOpen" :exam-id="editingExamId" @close="examModalOpen = false" @saved="onExamSaved" />
        </div>

        <div v-else-if="route.name === 'province-admin-applications'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="applicationSearch" type="search" placeholder="Tìm mã hồ sơ, học sinh hoặc trường" aria-label="Tìm hồ sơ" /></div>
            <div class="province-filter">
              <select v-model="applicationStatus" aria-label="Lọc trạng thái hồ sơ"><option value="">Tất cả trạng thái</option><option value="Chờ duyệt">Chờ duyệt</option><option value="Đã duyệt">Đã duyệt</option><option value="Từ chối">Từ chối</option></select>
              <button type="button" class="province-primary" @click="exportApplications">Xuất danh sách</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tổng hồ sơ</span><strong>{{ applications.length }}</strong></div><div><span>Chờ duyệt</span><strong>{{ applications.filter(application => ['Chờ duyệt', 'Đang xử lý'].includes(application.status)).length }}</strong></div><div><span>Đã duyệt</span><strong>{{ applications.filter(application => application.status === 'Đã duyệt').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã hồ sơ</th><th>Học sinh</th><th>Trường</th><th>Huyện/Phòng</th><th>Ngày nộp</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="application in filteredApplications" :key="application.key"><td><code>{{ application.id }}</code></td><td>{{ application.student }}</td><td>{{ application.school }}</td><td>{{ application.department }}</td><td>{{ application.date }}</td><td><span :class="['province-badge', application.statusClass]">{{ application.status }}</span></td><td><div class="province-actions"><button type="button" @click="viewProvinceApplication(application)">Xem</button><template v-if="canReview && application.pending"><button type="button" :disabled="reviewingApplication === application.uuid" @click="reviewProvinceApplication(application, 'approved')">Duyệt</button><button type="button" :disabled="reviewingApplication === application.uuid" @click="reviewProvinceApplication(application, 'rejected')">Từ chối</button></template></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-accounts'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="accountSearch" type="search" placeholder="Tìm tên, email hoặc vai trò" aria-label="Tìm tài khoản" /></div>
            <div class="province-filter">
              <select v-model="accountRole" aria-label="Lọc vai trò"><option value="">Tất cả vai trò</option><option value="Admin sở">Admin sở</option><option value="Admin phòng">Admin phòng</option><option value="Admin huyện">Admin huyện</option><option value="Admin trường">Admin trường</option></select>
              <button type="button" class="province-primary" @click="exportAccounts">Xuất danh sách</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tài khoản</span><strong>{{ accounts.length }}</strong></div><div><span>Đang hoạt động</span><strong>{{ accounts.filter(a => a.status === 'Hoạt động').length }}</strong></div><div><span>Đã khóa</span><strong>{{ accounts.filter(a => a.status === 'Đã khóa').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã tài khoản</th><th>Họ và tên</th><th>Email</th><th>Vai trò</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="account in filteredAccounts" :key="account.id + '-' + account.role"><td><code>{{ account.id }}</code></td><td>{{ account.name }}</td><td>{{ account.email }}</td><td>{{ account.role }}</td><td><span :class="['province-badge', account.statusClass]">{{ account.status }}</span></td><td><div class="province-actions"><button type="button" @click="viewAccount(account)">Xem</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-reports'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="provinceReportSearch" type="search" placeholder="Tìm tên báo cáo" aria-label="Tìm báo cáo" /></div>
            <div class="province-filter">
              <select v-model="provinceReportPeriod" aria-label="Chọn kỳ báo cáo"><option value="">Tất cả kỳ</option><option v-for="period in reportPeriods" :key="period" :value="period">{{ period }}</option></select>
              <button type="button" class="province-primary" @click="exportProvinceReports">Xuất danh sách</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tổng báo cáo</span><strong>{{ provinceReports.length }}</strong></div>            <div><span>Đã xuất</span><strong>{{ provinceReports.filter(r => r.status === 'Đã xuất').length }}</strong></div><div><span>Đang xử lý</span><strong>{{ provinceReports.filter(r => r.status === 'Đang xử lý').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã báo cáo</th><th>Tên báo cáo</th><th>Kỳ dữ liệu</th><th>Ngày tạo</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="report in filteredProvinceReports" :key="report.id"><td><code>{{ report.id }}</code></td><td>{{ report.title }}</td><td>{{ report.period }}</td><td>{{ report.created }}</td><td><span :class="['province-badge', report.statusClass]">{{ report.status }}</span></td><td><div class="province-actions"><button type="button" @click="previewProvinceReport(report)">Xem</button><button type="button" @click="exportProvinceReport(report)">Xuất CSV</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-settings'" class="province-settings-card">
          <div class="province-settings-header"><h2>Cấu hình hệ thống tuyển sinh</h2><p>Thiết lập thông tin liên hệ và quy tắc tuyển sinh của tỉnh. Học sinh thấy các thông tin này khi đăng ký tuyển sinh.</p></div>
          <div class="province-settings-grid">
            <label>Tên tỉnh/thành<input :value="provinceSettings.name" type="text" readonly /></label>
            <label>Mã đơn vị<input :value="provinceSettings.code" type="text" readonly /></label>
            <label>Email hỗ trợ<input v-model="provinceSettings.email" type="email" :disabled="!settingsEditable" placeholder="tuyensinh@example.gov.vn" /></label>
            <label>Hotline<input v-model="provinceSettings.hotline" type="tel" :disabled="!settingsEditable" placeholder="1900 1234" /></label>
            <label>Năm học<input :value="provinceSettings.schoolYear" type="text" readonly /></label>
            <label>Số nguyện vọng tối đa<select v-model.number="provinceSettings.maxChoices" class="province-settings-select" :disabled="!settingsEditable"><option v-for="count in 5" :key="count" :value="count">{{ count }} nguyện vọng</option></select></label>
          </div>
          <fieldset class="province-options"><legend>Thông báo cho thí sinh</legend><textarea v-model="provinceSettings.notice" class="province-settings-notice" rows="4" maxlength="1000" :disabled="!settingsEditable" placeholder="Hiển thị trên trang đăng ký tuyển sinh của học sinh" /></fieldset>
          <div class="province-settings-actions"><button type="button" class="province-secondary" :disabled="!settingsEditable || savingSettings" @click="resetProvinceSettings">Khôi phục</button><button type="button" class="province-primary" :disabled="!settingsEditable || savingSettings" @click="saveProvinceSettings">Lưu cài đặt</button></div>
        </div>
      </section>
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import { provinceAdminApi, provinceManagementApi, type AdmissionSettingsResponse, type AdminApplication, type AdminExam, type AdminSchool, type AdminReport, type DistrictAccount, type ExamDetail, type ProvinceAdminStats } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'
import ExamFormModal from '../Exams/ExamFormModal.vue'
import { provinceErrorMessage } from '../provinceManagement'

const route = useRoute()
const toast = useToast()
const authStore = useAuthStore()
const canReview = computed(() => authStore.hasPermission('application.review'))
const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi tình hình tuyển sinh toàn tỉnh.'))
const provinceStats = ref<ProvinceAdminStats>({ districts: 0, departments: 0, schools: 0, applications: 0, pending: 0, total_quota: 0, active_exams: 0 })
const provinceSchools = ref<AdminSchool[]>([])
const chartData = ref<Array<{ label: string; value: number; height: number }>>([])
const selectedPeriod = ref('month')
const schoolTypeCounts = computed(() => ({
  upper_secondary: provinceSchools.value.filter(school => school.type === 'upper_secondary').length,
  lower_secondary: provinceSchools.value.filter(school => ['secondary', 'lower_secondary'].includes(school.type)).length,
  primary: provinceSchools.value.filter(school => school.type === 'primary').length,
  other: provinceSchools.value.filter(school => !['upper_secondary', 'secondary', 'lower_secondary', 'primary'].includes(school.type)).length,
}))
const schoolTypeSegments = computed(() => {
  const counts = Object.values(schoolTypeCounts.value)
  const total = counts.reduce((sum, count) => sum + count, 0)
  return counts.map(count => `${total ? count / total * 314 : 0} 314`)
})

const statusLabels: Record<string, string> = {
  draft: 'Bản nháp', published: 'Sắp mở', open: 'Đang mở', closed: 'Đã đóng',
  completed: 'Đã hoàn thành', cancelled: 'Đã hủy', submitted: 'Chờ duyệt',
  under_review: 'Đang xử lý', needs_correction: 'Đang xử lý', approved: 'Đã duyệt',
  rejected: 'Từ chối',
}
const statusClass = (status: string) => status === 'approved' || status === 'completed' || status === 'open'
  ? 'open'
  : status === 'rejected' || status === 'cancelled' || status === 'closed'
    ? 'full'
    : 'submitted'
const label = (status: string) => statusLabels[status] ?? status
const formatDate = (date?: string | null) => date ? new Date(date).toLocaleDateString('vi-VN') : '—'
const exams = ref<Array<{ id: string; uuid: string; rawStatus: string; name: string; date: string; quota: number; registered: number; status: string; statusClass: string }>>([])
const mapExam = (exam: AdminExam) => ({
  id: exam.code, uuid: exam.id, rawStatus: exam.status, name: exam.name, date: formatDate(exam.exam_date),
  quota: exam.allocated_seats, registered: exam.application_count, status: label(exam.status), statusClass: statusClass(exam.status),
})
const applications = ref<Array<{ key: string; uuid: string; id: string; student: string; school: string; department: string; date: string; status: string; statusClass: string; pending: boolean }>>([])
const accounts = ref<Array<{ id: string; name: string; email: string; role: string; status: string; statusClass: string }>>([])
const provinceReports = ref<Array<{ id: string; title: string; period: string; created: string; status: string; statusClass: string }>>([])

const examSearch = ref('')
const examStatus = ref('')
const filteredExams = computed(() => exams.value.filter(exam =>
  (!examStatus.value || exam.status === examStatus.value) &&
  (!examSearch.value || `${exam.id} ${exam.name}`.toLowerCase().includes(examSearch.value.toLowerCase()))
))
const applicationSearch = ref('')
const applicationStatus = ref('')
const filteredApplications = computed(() => applications.value.filter(application =>
  (!applicationStatus.value || application.status === applicationStatus.value) &&
  (!applicationSearch.value || `${application.id} ${application.student} ${application.school} ${application.department}`.toLowerCase().includes(applicationSearch.value.toLowerCase()))
))
const accountSearch = ref('')
const accountRole = ref('')
const filteredAccounts = computed(() => accounts.value.filter(account =>
  (!accountRole.value || account.role === accountRole.value) &&
  (!accountSearch.value || `${account.id} ${account.name} ${account.email} ${account.role}`.toLowerCase().includes(accountSearch.value.toLowerCase()))
))
const provinceReportSearch = ref('')
const provinceReportPeriod = ref('')
const reportPeriods = computed(() => [...new Set(provinceReports.value.map(report => report.period).filter(period => period !== '—'))])
const filteredProvinceReports = computed(() => provinceReports.value.filter(report =>
  (!provinceReportPeriod.value || report.period === provinceReportPeriod.value) &&
  (!provinceReportSearch.value || `${report.id} ${report.title}`.toLowerCase().includes(provinceReportSearch.value.toLowerCase()))
))
const provinceSettings = ref({ name: '', code: '', email: '', hotline: '', schoolYear: '', maxChoices: 3, notice: '' })
const savedProvinceSettings = ref({ ...provinceSettings.value })
const settingsEditable = ref(false)
const savingSettings = ref(false)
const applySettings = (response: AdmissionSettingsResponse) => {
  provinceSettings.value = {
    name: response.province_name, code: response.province_code, schoolYear: response.academic_year,
    email: response.settings.support_email, hotline: response.settings.hotline,
    maxChoices: response.settings.max_application_choices, notice: response.settings.notice,
  }
  savedProvinceSettings.value = { ...provinceSettings.value }
  settingsEditable.value = response.editable
}

const roleLabels: Record<string, string> = {
  province_admin: 'Admin sở', department_admin: 'Admin phòng',
  district_admin: 'Admin huyện', school_admin: 'Admin trường',
}

const mapApplication = (application: AdminApplication) => ({
  key: `${application.id}-${application.choice_number}`, uuid: application.id,
  id: application.application_no, student: application.student_name, school: application.school_name,
  department: application.district_name, date: formatDate(application.submitted_at),
  status: label(application.status), statusClass: statusClass(application.status),
  pending: ['submitted', 'under_review', 'needs_correction'].includes(application.status),
})

// The section pages share this component, which is kept when moving between
// them: load the settings when their section is opened.
watch(() => route.name, (name) => {
  if (name !== 'province-admin-settings') return
  provinceAdminApi.getSettings()
    .then(applySettings)
    .catch(() => toast.error('Không thể tải cài đặt', 'Vui lòng thử lại sau.'))
}, { immediate: true })

onMounted(async () => {
  const [statsResult, schoolsResult, examsResult, applicationsResult, accountsResult, reportsResult] = await Promise.allSettled([
    provinceAdminApi.getDashboard(), provinceAdminApi.listSchools(), provinceAdminApi.listExams(),
    provinceAdminApi.listApplications(), provinceAdminApi.listAccounts(), provinceAdminApi.listReports(),
  ])
  if (statsResult.status === 'fulfilled') provinceStats.value = statsResult.value
  else toast.error('Không thể tải thống kê tỉnh', 'Vui lòng thử lại sau.')
  if (schoolsResult.status === 'fulfilled') provinceSchools.value = schoolsResult.value
  else toast.error('Không thể tải trường học', 'Vui lòng thử lại sau.')
  if (examsResult.status === 'fulfilled') exams.value = examsResult.value.map(mapExam)
  else toast.error('Không thể tải kỳ thi', 'Vui lòng thử lại sau.')
  if (applicationsResult.status === 'fulfilled') applications.value = applicationsResult.value.map(mapApplication)
  else toast.error('Không thể tải hồ sơ', 'Vui lòng thử lại sau.')
  if (accountsResult.status === 'fulfilled') accounts.value = accountsResult.value.map((account: DistrictAccount) => ({
    id: account.id, name: account.display_name, email: account.email ?? account.username,
    role: roleLabels[account.role_code] ?? account.role_code, status: account.is_active ? 'Hoạt động' : 'Đã khóa',
    statusClass: account.is_active ? 'open' : 'full',
  }))
  else toast.error('Không thể tải tài khoản', 'Vui lòng thử lại sau.')
  if (reportsResult.status === 'fulfilled') provinceReports.value = reportsResult.value.map((report: AdminReport) => ({
    id: report.id, title: report.report_name, period: report.period || '—',
    created: formatDate(report.created_at),
    status: report.status === 'completed' ? 'Đã xuất' : ['queued', 'processing'].includes(report.status) ? 'Đang xử lý' : label(report.status),
    statusClass: statusClass(report.status),
  }))
  else toast.error('Không thể tải báo cáo', 'Vui lòng thử lại sau.')
})

const reloadExams = async () => {
  try {
    exams.value = (await provinceAdminApi.listExams()).map(mapExam)
  } catch {
    toast.error('Không thể tải kỳ thi', 'Vui lòng thử lại sau.')
  }
}
const toggleExam = async (exam: (typeof exams.value)[number]) => {
  const next = exam.rawStatus === 'open' ? 'closed' : 'open'
  try {
    await provinceManagementApi.setExamStatus(exam.uuid, next)
    toast.success(next === 'open' ? 'Đã mở kỳ thi' : 'Đã đóng kỳ thi', exam.name)
    await reloadExams()
  } catch (err) {
    toast.error('Không thể cập nhật kỳ thi', provinceErrorMessage(err, exam.name))
  }
}
const examModalOpen = ref(false)
const editingExamId = ref<string | null>(null)
const createExam = () => {
  editingExamId.value = null
  examModalOpen.value = true
}
const editExam = (exam: (typeof exams.value)[number]) => {
  editingExamId.value = exam.uuid
  examModalOpen.value = true
}
const onExamSaved = async (saved: ExamDetail) => {
  examModalOpen.value = false
  toast.success(editingExamId.value ? 'Đã cập nhật kỳ thi' : 'Đã tạo kỳ thi', saved.name)
  await reloadExams()
}
const publishingExam = ref('')
const publishExamResults = async (exam: (typeof exams.value)[number]) => {
  if (!window.confirm(`Công bố kết quả kỳ thi "${exam.name}"?\n\nHồ sơ đã duyệt được xét trúng tuyển theo chỉ tiêu, hồ sơ bị từ chối là không trúng tuyển. Hồ sơ chưa duyệt sẽ chưa được công bố.`)) return
  publishingExam.value = exam.uuid
  try {
    const result = await provinceManagementApi.publishResults(exam.uuid)
    toast.success('Đã công bố kết quả', `${result.admitted} trúng tuyển · ${result.waitlisted} chờ xét · ${result.not_admitted} không trúng tuyển · ${result.pending} hồ sơ chưa duyệt`)
    await reloadExams()
  } catch (err) {
    toast.error('Không thể công bố kết quả', provinceErrorMessage(err, exam.name))
  } finally {
    publishingExam.value = ''
  }
}
const exportCsv = (filename: string, headers: string[], rows: (string | number)[][]) => {
  const csv = [headers, ...rows].map(row => row.map(value => `"${String(value).replaceAll('"', '""')}"`).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
const exportApplications = () => exportCsv('ho-so-toan-tinh.csv',
  ['Mã hồ sơ', 'Học sinh', 'Trường', 'Huyện', 'Ngày nộp', 'Trạng thái'],
  applications.value.map(application => [application.id, application.student, application.school, application.department, application.date, application.status]))
const viewProvinceApplication = (application: (typeof applications.value)[number]) => toast.info(application.student, `${application.id} · ${application.school} · ${application.status}`)
const approveProvinceApplication = (application: (typeof applications.value)[number]) => toast.info('Admin Sở chỉ xem hồ sơ', `Không thể đổi trạng thái ${application.id} từ màn hình này.`)
const exportExams = () => exportCsv('ky-thi-toan-tinh.csv', ['Mã kỳ thi', 'Tên kỳ thi', 'Ngày thi', 'Chỉ tiêu', 'Hồ sơ', 'Trạng thái'],
  exams.value.map(exam => [exam.id, exam.name, exam.date, exam.quota, exam.registered, exam.status]))
const exportAccounts = () => exportCsv('tai-khoan-quan-tri.csv', ['Mã', 'Tên', 'Email', 'Vai trò', 'Trạng thái'],
  accounts.value.map(account => [account.id, account.name, account.email, account.role, account.status]))
const viewAccount = (account: (typeof accounts.value)[number]) => toast.info(account.name, `${account.email} · ${account.role} · ${account.status}`)
const exportProvinceReports = () => exportCsv('bao-cao-toan-tinh.csv', ['Mã báo cáo', 'Tên báo cáo', 'Kỳ', 'Ngày tạo', 'Trạng thái'],
  provinceReports.value.map(report => [report.id, report.title, report.period, report.created, report.status]))
const previewProvinceReport = (report: (typeof provinceReports.value)[number]) => toast.info(report.title, `${report.period} · ${report.status}`)
const exportProvinceReport = (report: (typeof provinceReports.value)[number]) => exportCsv(`${report.id}.csv`,
  ['Mã báo cáo', 'Tên báo cáo', 'Kỳ', 'Ngày tạo', 'Trạng thái'],
  [[report.id, report.title, report.period, report.created, report.status]])
const saveProvinceSettings = async () => {
  savingSettings.value = true
  try {
    applySettings(await provinceAdminApi.updateSettings({
      support_email: provinceSettings.value.email, hotline: provinceSettings.value.hotline,
      notice: provinceSettings.value.notice, max_application_choices: provinceSettings.value.maxChoices,
    }))
    toast.success('Đã lưu cài đặt', 'Học sinh sẽ thấy thông tin mới khi đăng ký tuyển sinh.')
  } catch (error) {
    toast.error('Không thể lưu cài đặt', provinceErrorMessage(error, 'Vui lòng thử lại sau.'))
  } finally {
    savingSettings.value = false
  }
}
const resetProvinceSettings = () => { provinceSettings.value = { ...savedProvinceSettings.value } }

// Approves or rejects an application of the province, then reloads the list.
const reviewingApplication = ref('')
const reviewProvinceApplication = async (application: (typeof applications.value)[number], status: 'approved' | 'rejected') => {
  if (status === 'rejected' && !confirm(`Từ chối hồ sơ ${application.id} của ${application.student}?`)) return
  reviewingApplication.value = application.uuid
  try {
    await provinceAdminApi.reviewApplications({ application_ids: [application.uuid], status })
    applications.value = (await provinceAdminApi.listApplications()).map(mapApplication)
    toast.success(status === 'approved' ? 'Đã duyệt hồ sơ' : 'Đã từ chối hồ sơ', `${application.id} · ${application.student}`)
  } catch (error) {
    toast.error('Không thể cập nhật hồ sơ', provinceErrorMessage(error, 'Vui lòng thử lại sau.'))
  } finally {
    reviewingApplication.value = ''
  }
}
</script>

<style scoped>
.province-work-page { width: 100%; }
.province-card,
.province-settings-card {
  overflow: hidden;
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
  text-align: left;
}
.province-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  min-height: 76px;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-primary);
}
.province-search { width: min(420px, 100%); }
.province-search input {
  width: 100%;
  height: 44px;
  min-height: 44px;
  padding: 10px 12px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-filter,
.province-actions,
.province-settings-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}
.province-filter select {
  width: 180px;
  height: 44px;
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-primary,
.province-secondary,
.province-actions button {
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--radius-lg);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  cursor: pointer;
}
.province-primary {
  border: 1px solid var(--color-brand-600);
  background: var(--color-brand-600);
  color: white;
}
.province-secondary {
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}
.province-actions button {
  min-height: 36px;
  padding: 7px 10px;
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-brand-700);
}
.province-actions button:disabled { opacity: 0.45; cursor: not-allowed; }
.province-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-4);
  padding: var(--space-5);
  background: var(--color-bg-primary);
  border-bottom: 1px solid var(--color-border-primary);
}
.province-stats div {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 72px;
  padding: var(--space-3) var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  background: var(--color-bg-secondary);
  text-align: left;
}
.province-stats span { font-size: 12px; line-height: 18px; color: var(--color-text-secondary); }
.province-stats strong { font-size: 20px; line-height: 28px; color: var(--color-text-primary); }
.province-table-wrap { width: 100%; overflow-x: auto; }
.province-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-table th,
.province-table td {
  height: 52px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--color-border-primary);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
}
.province-table th {
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.province-table tbody tr:hover { background: var(--color-bg-tertiary); }
.province-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 18px;
  white-space: nowrap;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
}
.province-badge.open { background: var(--color-success-100); color: var(--color-success-700); }
.province-badge.full { background: var(--color-error-100); color: var(--color-error-700); }
.province-badge.submitted { background: var(--color-warning-100); color: var(--color-warning-700); }
.province-badge.supplement { background: var(--color-info-100); color: var(--color-info-700); }
.province-settings-card { padding: var(--space-6); }
.province-settings-header h2 { margin: 0; font-size: 20px; line-height: 28px; text-align: left; }
.province-settings-header p { margin: 6px 0 var(--space-5); font-size: 14px; color: var(--color-text-secondary); text-align: left; }
.province-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}
.province-settings-grid label {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  text-align: left;
}
.province-settings-grid input,
.province-settings-select { width: 100%; height: 44px; min-height: 44px; text-align: left; }
.province-settings-grid input[readonly] { background: var(--color-bg-tertiary); color: var(--color-text-secondary); }
.province-settings-notice { width: 100%; min-height: 96px; resize: vertical; font: inherit; text-align: left; }
.province-options {
  display: grid;
  gap: var(--space-3);
  margin: var(--space-5) 0;
  padding: var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
}
.province-options legend { padding: 0 6px; font-size: 14px; font-weight: var(--weight-semibold); }
.province-options label { display: flex; align-items: center; gap: var(--space-2); margin: 0; font-size: 14px; line-height: 20px; text-align: left; }
.province-options input[type='checkbox'] { width: 16px; min-height: 16px; height: 16px; margin: 0; padding: 0; }
.province-settings-actions { justify-content: flex-end; }
@media (max-width: 768px) {
  .province-toolbar { align-items: stretch; flex-direction: column; }
  .province-search { width: 100%; }
  .province-filter { display: grid; width: 100%; }
  .province-filter select { width: 100%; }
  .province-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .province-settings-grid { grid-template-columns: 1fr; }
  .province-settings-actions { align-items: stretch; flex-direction: column-reverse; }
  .province-settings-actions button { width: 100%; }
}
@media (max-width: 480px) {
  .province-stats { grid-template-columns: 1fr; }
}
.province-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.province-admin-main {
  flex: 1;
  min-width: 0;
  padding: 44px clamp(24px, 5vw, 72px);
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 34px;
}

.eyebrow {
  margin: 0 0 8px;
  color: #3b82f6;
  font-size: 0.76rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

h1,
h2,
h3,
.page-description {
  margin: 0;
}

h1 {
  font-size: 28px;
  line-height: 1.25;
  letter-spacing: -0.02em;
}

.page-description {
  margin-top: 10px;
  color: #64748b;
}

.admin-status {
  padding: 9px 14px;
  border: 1px solid #bfdbfe;
  border-radius: 999px;
  background: #eff6ff;
  color: #1d4ed8;
  font-size: 0.8rem;
  font-weight: 700;
  white-space: nowrap;
}

.welcome-panel {
  display: flex;
  align-items: center;
  gap: 18px;
  max-width: 760px;
  padding: 28px;
  border: 1px solid #dbeafe;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(30, 64, 175, 0.08);
  margin-bottom: 32px;
}

.panel-mark {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 52px;
  height: 52px;
  border-radius: 14px;
  background: #1d4ed8;
  color: #fff;
  font-weight: 800;
}

h2 {
  font-size: 1.15rem;
}

.welcome-panel p {
  margin: 7px 0 0;
  color: #64748b;
  line-height: 1.6;
}

/* Stats Grid */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 32px;
}

.stat-card {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}

.stat-card:hover {
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  transform: translateY(-2px);
}

.stat-icon {
  display: grid;
  place-items: center;
  flex: 0 0 56px;
  width: 56px;
  height: 56px;
  border-radius: 14px;
  color: #fff;
}

.stat-content {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: 1.75rem;
  font-weight: 800;
  color: #0f172a;
  line-height: 1.2;
  margin: 0 0 4px;
}

.stat-label {
  font-size: 0.85rem;
  color: #64748b;
  margin: 0;
}

.stat-trend {
  font-size: 0.75rem;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 999px;
  white-space: normal;
  word-break: keep-all;
  overflow-wrap: anywhere;
}

.stat-trend.positive {
  background: #dcfce7;
  color: #166534;
}

.stat-trend.neutral {
  background: #fef3c7;
  color: #92400e;
}

/* Charts Section */
.charts-section {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
  margin-bottom: 32px;
}

.chart-card {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
}

.chart-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.chart-header h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
}

.chart-period {
  padding: 6px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 0.8rem;
  background: #fff;
  color: #374151;
}

.chart-placeholder {
  height: 200px;
  display: flex;
  flex-direction: column;
}

.chart-bars {
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  gap: 8px;
  padding-bottom: 24px;
}

.bar {
  flex: 1;
  max-width: 48px;
  background: linear-gradient(180deg, #3b82f6, #2563eb);
  border-radius: 6px 6px 0 0;
  position: relative;
  transition: height 0.5s ease;
}

.bar-value {
  position: absolute;
  bottom: -22px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 0.7rem;
  font-weight: 700;
  color: #64748b;
  white-space: nowrap;
}

.chart-labels {
  display: flex;
  justify-content: space-around;
  font-size: 0.7rem;
  color: #94a3b8;
  padding: 0 12px;
}

.donut-chart {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 24px;
  height: 200px;
}

.donut-svg-wrapper {
  position: relative;
  width: 160px;
  height: 160px;
}

.donut-svg {
  transform: rotate(-90deg);
  width: 100%;
  height: 100%;
}

.donut-bg {
  fill: none;
  stroke: #e2e8f0;
  stroke-width: 10;
}

.donut-segment {
  fill: none;
  stroke-width: 10;
  stroke-linecap: round;
  transition: stroke-dashoffset 0.8s ease;
}

.donut-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
}

.donut-total {
  display: block;
  font-size: 1.5rem;
  font-weight: 800;
  color: #0f172a;
  line-height: 1.2;
}

.donut-unit {
  font-size: 0.75rem;
  color: #64748b;
}

.donut-legend {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.donut-legend li {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.85rem;
  color: #374151;
}

.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

/* Quick Actions */
.quick-actions {
  margin-bottom: 24px;
}

.quick-actions h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 16px;
}

.action-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.action-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 24px;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  background: #fff;
  text-decoration: none;
  color: inherit;
  transition: box-shadow 0.2s ease, transform 0.2s ease, border-color 0.2s ease;
}

.action-card:hover {
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  transform: translateY(-2px);
  border-color: #bfdbfe;
}

.action-icon {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border-radius: 14px;
  color: #fff;
  margin-bottom: 14px;
}

.action-content h4 {
  margin: 0 0 6px;
  font-size: 0.95rem;
  font-weight: 700;
  color: #0f172a;
}

.action-content p {
  margin: 0;
  font-size: 0.8rem;
  color: #64748b;
  line-height: 1.5;
}

@media (max-width: 1200px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .action-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .charts-section {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .province-admin-layout {
    display: block;
  }

  .province-admin-main {
    padding: 28px 18px;
  }

  .page-header {
    display: block;
  }

  .admin-status {
    display: inline-block;
    margin-top: 18px;
  }

  .welcome-panel {
    flex-direction: column;
    text-align: center;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .action-grid {
    grid-template-columns: 1fr;
  }

  .donut-chart {
    flex-direction: column;
    height: auto;
    gap: 16px;
  }
}
</style>