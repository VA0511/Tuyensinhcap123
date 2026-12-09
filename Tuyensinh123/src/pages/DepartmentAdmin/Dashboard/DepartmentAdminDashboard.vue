<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Phòng GD&ĐT</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin Phòng</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">PG</span>
        <div>
          <h2>Chào mừng đến cổng quản trị Phòng GD&ĐT</h2>
          <p>Quản lý các trường trong phạm vi quản lý, kiểm soát hồ sơ và phân bổ chỉ tiêu.</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'department-admin-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f97316, #ea580c);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ departmentStats.schools }}</p>
            <p class="stat-label">Trường quản lý</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ departmentStats.applications.toLocaleString() }}</p>
            <p class="stat-label">Hồ sơ trong quản lý</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ departmentStats.used_quota.toLocaleString() }} / {{ departmentStats.total_quota.toLocaleString() }}</p>
            <p class="stat-label">Chỉ tiêu đã phân bổ</p>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #ef4444, #dc2626);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"></path><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">{{ departmentStats.inspections }}</p>
            <p class="stat-label">Hồ sơ cần kiểm tra</p>
          </div>
        </div>
      </section>

      <section class="charts-section" v-if="route.name === 'department-admin-dashboard'">
        <div class="chart-card">
          <div class="chart-header">
            <h3>Tỷ lệ hoàn thành hồ sơ theo trường</h3>
          </div>
          <div class="chart-placeholder school-progress">
            <div class="school-progress-row" v-for="school in schoolProgress" :key="school.id">
              <div class="school-info">
                <span class="school-name">{{ school.name }}</span>
                <span class="school-rate">{{ school.complete }}% hoàn thành</span>
              </div>
              <div class="progress-bar">
                <div class="progress-fill" :style="{ width: school.complete + '%', background: school.color }"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-header">
            <h3>Hồ sơ cần kiểm tra theo ngày</h3>
          </div>
          <div class="chart-placeholder mini-area">
            <p class="chart-empty">Chưa có dữ liệu lịch sử để vẽ biểu đồ.</p>
          </div>
        </div>
      </section>

      <section class="inspection-list" v-if="route.name === 'department-admin-dashboard'">
        <div class="section-header">
          <h3>Hồ sơ cần kiểm tra gấp</h3>
          <router-link to="/department-admin/inspections" class="view-all">Xem tất cả</router-link>
        </div>
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã hồ sơ</th>
                <th>Trường</th>
                <th>Loại kiểm tra</th>
                <th>Ngày nộp</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in urgentInspections" :key="item.id">
                <td><code>{{ item.id }}</code></td>
                <td>{{ item.school }}</td>
                <td>{{ item.issue }}</td>
                <td>{{ item.date }}</td>
                <td><span class="priority-badge" :class="item.priorityClass">{{ item.priority }}</span></td>
                <td>
                  <button class="btn-icon" @click="inspect(item.id)" title="Kiểm tra">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"></path><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7"></path></svg>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <template v-if="route.name !== 'department-admin-dashboard'">
        <section class="department-work-page">
          <div v-if="route.name === 'department-admin-quotas'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="quotaSearch" type="search" placeholder="Tìm trường hoặc mã trường" aria-label="Tìm trường" />
              </div>
              <div class="department-filter">
                <select v-model="quotaStatus" aria-label="Lọc trạng thái chỉ tiêu">
                  <option value="">Tất cả trạng thái</option>
                  <option value="open">Đang mở</option>
                  <option value="full">Đã đầy</option>
                </select>
                <button type="button" class="department-primary" @click="openQuotaForm">Xuất chỉ tiêu</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Tổng chỉ tiêu được giao</span><strong>{{ quotaTotals.assigned.toLocaleString() }}</strong></div>
              <div><span>Đã sử dụng</span><strong>{{ quotaTotals.used.toLocaleString() }}</strong></div>
              <div><span>Còn lại</span><strong>{{ quotaTotals.remaining.toLocaleString() }}</strong></div>
              <div><span>Chương trình</span><strong>{{ quotas.length }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Kỳ thi</th><th>Chương trình</th><th>Mã</th><th>Chỉ tiêu được giao</th><th>Đã sử dụng</th><th>Còn lại</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="quota in filteredQuotas" :key="quota.id">
                    <td>{{ quota.exam }}</td><td>{{ quota.programName }}</td><td><code>{{ quota.code }}</code></td><td>{{ quota.assigned }}</td><td>{{ quota.used }}</td><td>{{ quota.remaining }}</td>
                    <td><span :class="['department-badge', quota.status]">{{ quota.statusLabel }}</span></td>
                    <td><div class="department-actions"><button type="button" @click="editQuota(quota)">Xem</button><button type="button" @click="submitQuota(quota)">Yêu cầu điều chỉnh</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-inspections'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="inspectionSearch" type="search" placeholder="Tìm mã hồ sơ, học sinh hoặc trường" aria-label="Tìm hồ sơ cần kiểm tra" />
              </div>
              <div class="department-filter">
                <select v-model="inspectionPriority" aria-label="Lọc mức độ">
                  <option value="">Tất cả mức độ</option>
                  <option value="planned">Đã lên kế hoạch</option>
                  <option value="in_progress">Đang thực hiện</option>
                  <option value="completed">Hoàn thành</option>
                  <option value="cancelled">Đã hủy</option>
                </select>
                <button type="button" class="department-primary" @click="approveAllInspections">Xuất danh sách</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Chờ kiểm tra</span><strong>{{ inspections.length }}</strong></div>
              <div><span>Đang thực hiện</span><strong>{{ inspections.filter(i => i.statusCode === 'in_progress').length }}</strong></div>
              <div><span>Đã duyệt</span><strong>{{ approvedInspectionCount }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã kiểm tra</th><th>Trường</th><th>Loại kiểm tra</th><th>Thời gian</th><th>Trạng thái</th><th>Kết luận</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="item in filteredInspections" :key="item.id">
                    <td><code>{{ item.id }}</code></td><td>{{ item.school }}</td><td>{{ item.issue }}</td><td>{{ item.date }}</td>
                    <td><span :class="['department-badge', item.priorityClass]">{{ item.status }}</span></td><td>{{ item.findings || '—' }}</td>
                    <td><div class="department-actions"><button type="button" @click="inspectItem(item)">Xem</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-reports'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="reportSearch" type="search" placeholder="Tìm tên báo cáo" aria-label="Tìm báo cáo" />
              </div>
              <div class="department-filter">
                <select v-model="reportPeriod" aria-label="Chọn kỳ báo cáo">
                  <option value="">Tất cả kỳ</option>
                  <option v-for="period in reportPeriods" :key="period" :value="period">{{ period }}</option>
                </select>
                <button type="button" class="department-primary" @click="createReport">Xuất danh sách</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Tổng báo cáo</span><strong>{{ reports.length }}</strong></div>
              <div><span>Đã xuất</span><strong>{{ reports.filter(r => r.status === 'Đã xuất').length }}</strong></div>
              <div><span>Đang xử lý</span><strong>{{ reports.filter(r => r.status === 'Đang xử lý').length }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã báo cáo</th><th>Tên báo cáo</th><th>Kỳ dữ liệu</th><th>Ngày tạo</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="report in filteredReports" :key="report.id">
                    <td><code>{{ report.id }}</code></td><td>{{ report.title }}</td><td>{{ report.period }}</td><td>{{ report.created }}</td>
                    <td><span :class="['department-badge', report.statusClass]">{{ report.status }}</span></td>
                    <td><div class="department-actions"><button type="button" @click="previewReport(report)">Xem</button><button type="button" @click="exportReport(report)">Xuất</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-exams'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="examSearch" type="search" placeholder="Tìm tên hoặc mã kỳ thi" aria-label="Tìm kỳ thi" />
              </div>
            </div>
            <div class="department-stats">
              <div><span>Kỳ thi</span><strong>{{ exams.length }}</strong></div>
              <div><span>Chỉ tiêu của phòng</span><strong>{{ exams.reduce((sum, exam) => sum + exam.quota, 0).toLocaleString() }}</strong></div>
              <div><span>Hồ sơ trong phạm vi</span><strong>{{ exams.reduce((sum, exam) => sum + exam.applications, 0).toLocaleString() }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã kỳ thi</th><th>Tên kỳ thi</th><th>Ngày thi</th><th>Chỉ tiêu</th><th>Đã sử dụng</th><th>Hồ sơ</th><th>Trạng thái</th></tr></thead>
                <tbody>
                  <tr v-for="exam in filteredExams" :key="exam.id">
                    <td><code>{{ exam.code }}</code></td><td>{{ exam.name }}</td><td>{{ exam.date }}</td><td>{{ exam.quota }}</td><td>{{ exam.used }}</td><td>{{ exam.applications }}</td>
                    <td><span :class="['department-badge', exam.statusClass]">{{ exam.status }}</span></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-settings'" class="department-settings-card">
            <div class="department-settings-header"><h2>Cấu hình Phòng GD&ĐT</h2><p>Thông tin đơn vị và quy tắc tuyển sinh do Admin Tỉnh cấu hình (chỉ xem).</p></div>
            <div class="department-settings-grid">
              <label>Tên phòng GD&ĐT<input :value="departmentSettings.name" type="text" readonly /></label>
              <label>Mã đơn vị<input :value="departmentSettings.code" type="text" readonly /></label>
              <label>Tỉnh/thành<input :value="departmentSettings.province" type="text" readonly /></label>
              <label>Năm học<input :value="departmentSettings.schoolYear" type="text" readonly /></label>
              <label>Email hỗ trợ tuyển sinh<input :value="departmentSettings.email || '—'" type="text" readonly /></label>
              <label>Hotline tuyển sinh<input :value="departmentSettings.hotline || '—'" type="text" readonly /></label>
            </div>
            <fieldset class="department-options">
              <legend>Quy tắc tuyển sinh của tỉnh</legend>
              <p class="department-settings-rule">Mỗi hồ sơ được đăng ký tối đa <strong>{{ departmentSettings.maxChoices }}</strong> nguyện vọng.</p>
              <p v-if="departmentSettings.notice" class="department-settings-rule">Thông báo cho thí sinh: {{ departmentSettings.notice }}</p>
            </fieldset>
          </div>

          <div v-else class="department-table-card">
            <div class="department-toolbar"><div class="department-search"><MagnifyingGlassIcon class="icon" aria-hidden="true" /><input v-model="schoolSearch" type="search" placeholder="Tìm trường quản lý" aria-label="Tìm trường" /></div></div>
            <div class="department-table-wrap"><table class="department-table"><thead><tr><th>Mã trường</th><th>Tên trường</th><th>Cấp học</th><th>Hồ sơ</th><th>Chỉ tiêu</th><th>Trạng thái</th></tr></thead><tbody><tr v-for="school in filteredManagedSchools" :key="school.code"><td><code>{{ school.code }}</code></td><td>{{ school.name }}</td><td>{{ school.level }}</td>            <td>{{ school.applications }}</td><td>{{ school.quota }}</td><td><span class="department-badge" :class="school.statusClass">{{ school.status }}</span></td></tr></tbody></table></div>
          </div>
        </section>
      </template>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { departmentAdminApi, type AdminExam, type AdminInspection, type AdminSchool, type DepartmentAdminQuota, type DepartmentAdminStats, type AdminReport } from '@/services/api'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const toast = useToast()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Quản lý tuyển sinh cấp phòng.'))

const departmentStats = ref<DepartmentAdminStats>({ name: '', schools: 0, applications: 0, pending: 0, total_quota: 0, used_quota: 0, inspections: 0 })
const schoolProgress = ref<Array<{ id: string; name: string; complete: number; color: string }>>([])
const urgentInspections = ref<Array<{ id: string; school: string; issue: string; date: string; priority: string; priorityClass: string }>>([])

const quotaSearch = ref('')
const quotaStatus = ref('')
interface QuotaRow {
  id: string
  exam: string
  programName: string
  code: string
  assigned: number
  used: number
  remaining: number
  status: 'open' | 'full'
  statusLabel: string
}
const quotas = ref<QuotaRow[]>([])
const quotaTotals = computed(() => ({
  assigned: quotas.value.reduce((sum, quota) => sum + quota.assigned, 0),
  used: quotas.value.reduce((sum, quota) => sum + quota.used, 0),
  remaining: quotas.value.reduce((sum, quota) => sum + quota.remaining, 0),
}))

const filteredQuotas = computed(() => quotas.value.filter(quota =>
  (!quotaStatus.value || quota.status === quotaStatus.value) &&
  (!quotaSearch.value || `${quota.code} ${quota.exam} ${quota.programName}`.toLowerCase().includes(quotaSearch.value.toLowerCase()))
))

const inspectionSearch = ref('')
const inspectionPriority = ref('')
interface InspectionRow {
  id: string
  school: string
  issue: string
  date: string
  priority: string
  priorityClass: string
  status: string
  statusCode: string
  findings?: string | null
}
const inspections = ref<InspectionRow[]>([])
const inspectionStatusLabels: Record<string, string> = {
  planned: 'Đã lên kế hoạch', in_progress: 'Đang thực hiện',
  completed: 'Hoàn thành', cancelled: 'Đã hủy',
}
const filteredInspections = computed(() => inspections.value.filter(item =>
  (!inspectionPriority.value || item.statusCode === inspectionPriority.value) &&
  (!inspectionSearch.value || `${item.id} ${item.school} ${item.issue} ${item.findings ?? ''}`.toLowerCase().includes(inspectionSearch.value.toLowerCase()))
))
const approvedInspectionCount = computed(() => inspections.value.filter(item => item.statusCode === 'completed').length)

const reportSearch = ref('')
const reportPeriod = ref('')
const reports = ref<Array<{ id: string; title: string; period: string; created: string; status: string; statusClass: string }>>([])
const reportPeriods = computed(() => [...new Set(reports.value.map(report => report.period).filter(period => period !== '—'))])
const filteredReports = computed(() => reports.value.filter(report =>
  (!reportPeriod.value || report.period === reportPeriod.value) &&
  (!reportSearch.value || `${report.id} ${report.title}`.toLowerCase().includes(reportSearch.value.toLowerCase()))
))

const schoolSearch = ref('')
const managedSchools = ref<Array<{ code: string; name: string; level: string; applications: number; quota: number; status: string; statusClass: string }>>([])
const filteredManagedSchools = computed(() => managedSchools.value.filter(school =>
  !schoolSearch.value || `${school.code} ${school.name}`.toLowerCase().includes(schoolSearch.value.toLowerCase())
))

const departmentSettings = ref({ name: '', code: '', province: '', schoolYear: '', email: '', hotline: '', maxChoices: 3, notice: '' })

// Exam configuration, read-only for the department.
const examLabels: Record<string, string> = {
  draft: 'Bản nháp', published: 'Sắp mở', open: 'Đang mở', closed: 'Đã đóng', completed: 'Đã hoàn thành', cancelled: 'Đã hủy',
}
const exams = ref<Array<{ id: string; code: string; name: string; date: string; quota: number; used: number; applications: number; status: string; statusClass: string }>>([])
const examSearch = ref('')
const filteredExams = computed(() => exams.value.filter(exam =>
  !examSearch.value || `${exam.code} ${exam.name}`.toLowerCase().includes(examSearch.value.toLowerCase())))

const formatDate = (date?: string | null) => date ? new Date(date).toLocaleDateString('vi-VN') : '—'
const statusClass = (status: string) => status === 'completed' ? 'low' : status === 'in_progress' ? 'high' : 'medium'
const reportLabel = (status: string) => status === 'completed' ? 'Đã xuất' : status === 'failed' ? 'Thất bại' : 'Đang xử lý'
const reportClass = (status: string) => status === 'completed' ? 'open' : status === 'failed' ? 'full' : 'submitted'

// The section pages share this component, which is kept when moving between
// them: load a section's data when the section is opened.
const loadSection = () => {
  if (route.name === 'department-admin-exams') {
    departmentAdminApi.listExams()
      .then(records => {
        exams.value = records.map((exam: AdminExam) => ({
          id: exam.id, code: exam.code, name: exam.name, date: formatDate(exam.exam_date),
          quota: exam.allocated_seats, used: exam.used_seats, applications: exam.application_count,
          status: examLabels[exam.status] ?? exam.status,
          statusClass: exam.status === 'open' ? 'open' : ['closed', 'cancelled'].includes(exam.status) ? 'full' : 'submitted',
        }))
      })
      .catch(() => toast.error('Không thể tải kỳ thi', 'Vui lòng thử lại sau.'))
  }
  if (route.name === 'department-admin-settings') {
    departmentAdminApi.getSettings()
      .then(response => {
        departmentSettings.value = {
          name: response.department_name || '', code: response.department_code || '',
          province: response.province_name || response.province_code, schoolYear: response.academic_year,
          email: response.settings.support_email, hotline: response.settings.hotline,
          maxChoices: response.settings.max_application_choices, notice: response.settings.notice,
        }
      })
      .catch(() => toast.error('Không thể tải cấu hình', 'Vui lòng thử lại sau.'))
  }
}
watch(() => route.name, loadSection, { immediate: true })

onMounted(async () => {
  const [dashboardResult, schoolsResult, quotasResult, inspectionsResult, reportsResult] = await Promise.allSettled([
    departmentAdminApi.getDashboard(),
    departmentAdminApi.listSchools(),
    departmentAdminApi.listQuotas(),
    departmentAdminApi.listInspections(),
    departmentAdminApi.listReports(),
  ])
  if (dashboardResult.status === 'fulfilled') departmentStats.value = dashboardResult.value
  else toast.error('Không thể tải thống kê Phòng', 'Vui lòng thử lại sau.')

  if (schoolsResult.status === 'fulfilled') {
    const mappedSchools = schoolsResult.value.map((school: AdminSchool) => {
      const complete = school.allocated_seats > 0
        ? Math.min(100, Math.round(school.used_seats / school.allocated_seats * 100))
        : 0
      return {
        code: school.code, name: school.name, level: school.type, applications: school.application_count,
        quota: school.allocated_seats, status: school.is_active ? 'Hoạt động' : 'Ngừng hoạt động',
        statusClass: school.is_active ? 'open' : 'full', complete,
        color: complete >= 80 ? '#10b981' : complete >= 50 ? '#3b82f6' : '#f59e0b',
      }
    })
    managedSchools.value = mappedSchools
    schoolProgress.value = mappedSchools.slice(0, 8).map(({ code, name, complete, color }) => ({ id: code, name, complete, color }))
  } else toast.error('Không thể tải danh sách trường', 'Vui lòng thử lại sau.')

  if (quotasResult.status === 'fulfilled') quotas.value = quotasResult.value.map((quota: DepartmentAdminQuota) => {
    const remaining = Math.max(0, quota.allocated_seats - quota.used_seats)
    const full = remaining === 0
    return {
      id: quota.id, exam: quota.exam_name, programName: quota.program_name, code: quota.program_code,
      assigned: quota.allocated_seats, used: quota.used_seats, remaining,
      status: full ? 'full' : 'open', statusLabel: full ? 'Đã đủ chỉ tiêu' : 'Còn chỉ tiêu',
    }
  })
  else toast.error('Không thể tải chỉ tiêu', 'Vui lòng thử lại sau.')

  if (inspectionsResult.status === 'fulfilled') {
    inspections.value = inspectionsResult.value.map((inspection: AdminInspection) => ({
      id: inspection.id, school: inspection.school_name,
      issue: inspection.inspection_type, date: formatDate(inspection.scheduled_at),
      statusCode: inspection.status, status: inspectionStatusLabels[inspection.status] ?? inspection.status,
      priority: inspectionStatusLabels[inspection.status] ?? inspection.status,
      priorityClass: statusClass(inspection.status), findings: inspection.findings,
    }))
    urgentInspections.value = inspections.value.filter(item => item.statusCode === 'planned' || item.statusCode === 'in_progress').slice(0, 5)
  } else toast.error('Không thể tải biên bản kiểm tra', 'Vui lòng thử lại sau.')

  if (reportsResult.status === 'fulfilled') reports.value = reportsResult.value.map((report: AdminReport) => ({
    id: report.id, title: report.report_name, period: report.period || '—',
    created: formatDate(report.created_at), status: reportLabel(report.status), statusClass: reportClass(report.status),
  }))
  else toast.error('Không thể tải báo cáo', 'Vui lòng thử lại sau.')
})

const downloadCsv = (filename: string, headers: string[], rows: (string | number)[][]) => {
  const csv = [headers, ...rows].map(row => row.map(value => `"${String(value).replaceAll('"', '""')}"`).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
const inspect = (id: string) => toast.info('Biên bản kiểm tra', id)
const inspectItem = (item: InspectionRow) => toast.info(item.school, `${item.issue} · ${item.status}${item.findings ? ` · ${item.findings}` : ''}`)
const openQuotaForm = () => downloadCsv('chi-tieu-phong.csv', ['Kỳ thi', 'Chương trình', 'Mã', 'Được giao', 'Đã sử dụng', 'Còn lại'],
  quotas.value.map(quota => [quota.exam, quota.programName, quota.code, quota.assigned, quota.used, quota.remaining]))
const editQuota = (quota: QuotaRow) => toast.info('Chưa hỗ trợ chỉnh sửa chỉ tiêu', `${quota.exam} · ${quota.programName}`)
const submitQuota = (quota: QuotaRow) => toast.info('Chưa hỗ trợ gửi duyệt chỉ tiêu', `${quota.exam} · ${quota.programName}`)
const approveAllInspections = () => downloadCsv('bien-ban-kiem-tra.csv', ['Mã', 'Trường', 'Loại', 'Thời gian', 'Trạng thái', 'Kết luận'],
  inspections.value.map(item => [item.id, item.school, item.issue, item.date, item.status, item.findings ?? '']))
const createReport = () => downloadCsv('bao-cao-phong.csv', ['Mã', 'Tên báo cáo', 'Kỳ', 'Ngày tạo', 'Trạng thái'],
  reports.value.map(report => [report.id, report.title, report.period, report.created, report.status]))
const previewReport = (report: (typeof reports.value)[number]) => toast.info(report.title, `${report.period} · ${report.status}`)
const exportReport = (report: (typeof reports.value)[number]) => downloadCsv(`${report.id}.csv`,
  ['Mã báo cáo', 'Tên báo cáo', 'Kỳ', 'Ngày tạo', 'Trạng thái'],
  [[report.id, report.title, report.period, report.created, report.status]])
</script>

<style scoped>
.department-work-page { width: 100%; }
.department-table-card,
.department-settings-card {
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
}
.department-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  min-height: 76px;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-primary);
}
.department-search {
  position: relative;
  display: flex;
  align-items: center;
  width: min(420px, 100%);
}
.department-search .icon {
  position: absolute;
  left: 12px;
  width: 18px;
  height: 18px;
  color: var(--color-text-tertiary);
  pointer-events: none;
}
.department-search input {
  width: 100%;
  height: 44px;
  min-height: 44px;
  padding: 10px 12px 10px 40px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-filter,
.department-actions,
.department-settings-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}
.department-filter select {
  width: 180px;
  height: 44px;
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-primary,
.department-secondary,
.department-actions button {
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--radius-lg);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  cursor: pointer;
}
.department-primary {
  border: 1px solid var(--color-brand-600);
  background: var(--color-brand-600);
  color: white;
}
.department-secondary {
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}
.department-actions button {
  min-height: 36px;
  padding: 7px 10px;
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-brand-700);
}
.department-actions button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.department-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-4);
  padding: var(--space-5);
  background: var(--color-bg-primary);
  border-bottom: 1px solid var(--color-border-primary);
}
.department-stats div {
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
.department-stats span {
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-secondary);
}
.department-stats strong {
  font-size: 20px;
  line-height: 28px;
  color: var(--color-text-primary);
}
.department-table-wrap { width: 100%; overflow-x: auto; }
.department-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-table th,
.department-table td {
  height: 52px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--color-border-primary);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
}
.department-table th {
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.department-table tbody tr:hover { background: var(--color-bg-tertiary); }
.department-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 18px;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  white-space: nowrap;
}
.department-badge.open { background: var(--color-success-100); color: var(--color-success-700); }
.department-badge.full { background: var(--color-error-100); color: var(--color-error-700); }
.department-badge.submitted { background: var(--color-warning-100); color: var(--color-warning-700); }
.department-badge.high { background: var(--color-error-100); color: var(--color-error-700); }
.department-badge.medium { background: var(--color-warning-100); color: var(--color-warning-700); }
.department-badge.low { background: var(--color-info-100); color: var(--color-info-700); }
.department-settings-card { padding: var(--space-6); }
.department-settings-header h2 {
  margin: 0;
  font-size: 20px;
  line-height: 28px;
  text-align: left;
}
.department-settings-header p {
  margin: 6px 0 var(--space-5);
  font-size: 14px;
  color: var(--color-text-secondary);
  text-align: left;
}
.department-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}
.department-settings-grid label {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  text-align: left;
}
.department-options {
  display: grid;
  gap: var(--space-3);
  margin: var(--space-5) 0;
  padding: var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
}
.department-options legend {
  padding: 0 6px;
  font-size: 14px;
  font-weight: var(--weight-semibold);
}
.department-options label {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-options input[type='checkbox'] {
  width: 16px;
  min-height: 16px;
  height: 16px;
  margin: 0;
  padding: 0;
}
.department-settings-actions { justify-content: flex-end; }
.department-settings-grid input[readonly] { background: var(--color-bg-tertiary); color: var(--color-text-secondary); }
.department-settings-rule { margin: 0; font-size: 14px; line-height: 20px; text-align: left; }
@media (max-width: 768px) {
  .department-toolbar { align-items: stretch; flex-direction: column; }
  .department-search { width: 100%; }
  .department-filter { display: grid; width: 100%; }
  .department-filter select { width: 100%; }
  .department-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .department-settings-grid { grid-template-columns: 1fr; }
  .department-settings-actions { align-items: stretch; flex-direction: column-reverse; }
  .department-settings-actions button { width: 100%; }
}
@media (max-width: 480px) {
  .department-stats { grid-template-columns: 1fr; }
}
.department-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.department-admin-main {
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
  color: #f97316;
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
  font-size: clamp(1.8rem, 3vw, 2.8rem);
  letter-spacing: -0.03em;
}

.page-description {
  margin-top: 10px;
  color: #64748b;
}

.admin-status {
  padding: 9px 14px;
  border: 1px solid #fdba74;
  border-radius: 999px;
  background: #fff7ed;
  color: #ea580c;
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
  border: 1px solid #fdba74;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(249, 115, 22, 0.08);
  margin-bottom: 32px;
}

.panel-mark {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 52px;
  height: 52px;
  border-radius: 14px;
  background: #ea580c;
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

.stat-trend.negative {
  background: #fee2e2;
  color: #991b1b;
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

.school-progress {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.school-progress-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.school-info {
  flex: 0 0 160px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.school-name {
  font-size: 0.85rem;
  font-weight: 600;
  color: #1e293b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.school-rate {
  font-size: 0.75rem;
  color: #64748b;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background: #e2e8f0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  border-radius: 4px;
  transition: width 0.5s ease;
}

.mini-area {
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.mini-area canvas {
  width: 100%;
  height: 100%;
}

/* Inspection List */
.inspection-list {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.section-header h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
}

.view-all {
  color: #f97316;
  text-decoration: none;
  font-size: 0.85rem;
  font-weight: 600;
}

.view-all:hover {
  text-decoration: underline;
}

.table-wrapper {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}

.data-table th,
.data-table td {
  padding: 12px 16px;
  text-align: left;
  border-bottom: 1px solid #f1f5f9;
}

.data-table th {
  font-weight: 600;
  color: #64748b;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  background: #f8fafc;
}

.data-table td {
  color: #1e293b;
}

.data-table code {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 0.8rem;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.priority-badge {
  display: inline-flex;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

.priority-badge.high {
  background: #fee2e2;
  color: #991b1b;
}

.priority-badge.medium {
  background: #fed7aa;
  color: #9a3412;
}

.priority-badge.low {
  background: #fef3c7;
  color: #92400e;
}

.btn-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: none;
  background: #f1f5f9;
  border-radius: 8px;
  color: #64748b;
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.btn-icon:hover {
  background: #f97316;
  color: #fff;
}

@media (max-width: 1200px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .charts-section {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .department-admin-layout {
    display: block;
  }

  .department-admin-main {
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

  .school-progress-row {
    flex-wrap: wrap;
  }

  .school-info {
    flex: 0 0 100%;
    margin-bottom: 8px;
  }

  .progress-bar {
    flex: 1;
    width: 100%;
  }
}
</style>