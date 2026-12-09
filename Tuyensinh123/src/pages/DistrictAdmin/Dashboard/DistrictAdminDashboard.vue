<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
    <section v-if="route.name === 'district-admin-dashboard'" class="district-dashboard__hero" aria-labelledby="district-welcome-title">
      <Card variant="elevated" padding="lg" class="district-dashboard__welcome-card">
        <div class="district-dashboard__welcome-content">
          <Badge variant="brand" size="sm" class="district-dashboard__badge">
            QUẢN TRỊ HUYỆN
          </Badge>
          <h1 id="district-welcome-title" class="district-dashboard__welcome-title">
            Cổng quản trị tuyển sinh
          </h1>
          <p class="district-dashboard__welcome-description">
            Theo dõi trường học, kỳ thi, hồ sơ và kết quả tuyển sinh tại {{ districtName || 'huyện được phân công' }}.
          </p>
          <div class="district-dashboard__actions">
            <Button variant="primary" size="lg" icon="BuildingOfficeIcon" @click="router.push('/district-admin/schools')">
              Quản lý trường học
            </Button>
            <Button variant="outline" size="lg" icon="DocumentListIcon" @click="router.push('/district-admin/applications')">
              Xem hồ sơ học sinh
            </Button>
          </div>
        </div>

        <div class="district-dashboard__stats" role="list" aria-label="Thống kê tuyển sinh">
          <div v-for="stat in quickStats" :key="stat.label" class="district-dashboard__stat" role="listitem">
            <div class="district-dashboard__stat-icon" :style="{ background: stat.bg, color: stat.color }">
              <component :is="stat.icon" class="icon" aria-hidden="true" />
            </div>
            <div>
              <p class="district-dashboard__stat-value">{{ stat.value }}</p>
              <p class="district-dashboard__stat-label">{{ stat.label }}</p>
            </div>
          </div>
        </div>
      </Card>
    </section>

    <div v-if="route.name === 'district-admin-dashboard'" class="district-dashboard__grid">
      <section class="district-dashboard__section" aria-labelledby="functions-title">
        <div class="district-dashboard__section-header">
          <h2 id="functions-title" class="district-dashboard__section-title">Quản lý tuyển sinh</h2>
        </div>
        <div class="district-dashboard__function-grid">
          <button
            v-for="item in functionItems"
            :key="item.to"
            type="button"
            class="district-dashboard__function-card"
            @click="router.push(item.to)"
          >
            <div class="district-dashboard__function-icon">
              <component :is="item.icon" class="icon" aria-hidden="true" />
            </div>
            <div>
              <h3>{{ item.label }}</h3>
              <p>{{ item.description }}</p>
            </div>
          </button>
        </div>
      </section>

      <section class="district-dashboard__section" aria-labelledby="activity-title">
        <div class="district-dashboard__section-header">
          <h2 id="activity-title" class="district-dashboard__section-title">Hoạt động gần đây</h2>
        </div>
        <Card variant="elevated" padding="none">
          <div class="district-dashboard__activity">
            <div v-for="activity in activities" :key="activity.title" class="district-dashboard__activity-item">
              <div class="district-dashboard__activity-dot" :class="`district-dashboard__activity-dot--${activity.type}`" />
              <div>
                <h3>{{ activity.title }}</h3>
                <p>{{ activity.detail }}</p>
              </div>
              <time>{{ activity.time }}</time>
            </div>
          </div>
        </Card>
      </section>
    </div>

    <section v-else class="district-page">
      <Card variant="elevated" padding="none" class="district-page__card">
        <div class="district-page__toolbar">
          <div class="district-page__search">
            <MagnifyingGlassIcon class="icon" aria-hidden="true" />
            <input v-model="searchQuery" type="search" :placeholder="searchPlaceholder" :aria-label="searchPlaceholder" />
          </div>
          <Button variant="primary" size="md" icon="DocumentPlusIcon" @click="handlePrimaryAction">
            {{ primaryActionLabel }}
          </Button>
        </div>

        <div class="district-page__stats">
          <div v-for="stat in pageStats" :key="stat.label" class="district-page__stat">
            <span>{{ stat.label }}</span>
            <strong>{{ stat.value }}</strong>
          </div>
        </div>

        <div class="district-page__table-wrap">
          <table class="district-page__table">
            <thead>
              <tr>
                <th v-for="column in tableColumns" :key="column">{{ column }}</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, rowIndex) in filteredRows" :key="`${row[0] ?? ''}-${rowIndex}`">
                <td v-for="(value, index) in row" :key="index">
                  <Badge v-if="index === row.length - 1" :variant="statusVariant(String(value))" size="sm" :dot="true">
                    {{ value }}
                  </Badge>
                  <span v-else>{{ value }}</span>
                </td>
                <td>
                  <div class="district-page__actions">
                    <Button variant="ghost" size="sm" aria-label="Xem chi tiết" @click="handleRowAction(row[0] ?? '')">Xem</Button>
                    <template v-if="isReviewable(row[0] ?? '')">
                      <Button variant="ghost" size="sm" :disabled="reviewing === row[0]" @click="reviewApplication(row[0] ?? '', 'approved')">Duyệt</Button>
                      <Button variant="ghost" size="sm" :disabled="reviewing === row[0]" @click="reviewApplication(row[0] ?? '', 'rejected')">Từ chối</Button>
                    </template>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </Card>
    </section>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import {
  BuildingOfficeIcon,
  ClipboardDocumentListIcon,
  DocumentListIcon,
  ChartBarIcon,
  UserCircleIcon,
  MagnifyingGlassIcon,
  DocumentPlusIcon
} from '@/components/ui/icons'
import {
  districtAdminApi,
  type DistrictAccount,
  type DistrictApplication,
  type DistrictExam,
  type DistrictReport,
  type DistrictSchool,
} from '@/services/api'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'

const route = useRoute()
const router = useRouter()
const searchQuery = ref('')
const toast = useToast()
const authStore = useAuthStore()
const districtName = ref('')

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi tình hình tuyển sinh trong tỉnh.'))

const quickStats = ref([
  { label: 'Trường học', value: 0, icon: BuildingOfficeIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Hồ sơ mới', value: 0, icon: DocumentListIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' },
  { label: 'Chỉ tiêu', value: 0, icon: ClipboardDocumentListIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Tài khoản', value: 0, icon: UserCircleIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' }
])

const functionItems = [
  { label: 'Danh sách trường', description: 'Quản lý trường và thông tin liên hệ.', to: '/district-admin/schools', icon: BuildingOfficeIcon },
  { label: 'Kỳ thi và chỉ tiêu', description: 'Cập nhật kỳ thi và phân bổ chỉ tiêu.', to: '/district-admin/exams', icon: ClipboardDocumentListIcon },
  { label: 'Hồ sơ học sinh', description: 'Theo dõi và xử lý hồ sơ đăng ký.', to: '/district-admin/applications', icon: DocumentListIcon },
  { label: 'Báo cáo thống kê', description: 'Xem tổng hợp dữ liệu tuyển sinh.', to: '/district-admin/reports', icon: ChartBarIcon }
]

const activities = ref<Array<{ title: string; detail: string; time: string; type: string }>>([])
const schools = ref<DistrictSchool[]>([])
const exams = ref<DistrictExam[]>([])
const applications = ref<DistrictApplication[]>([])
const accounts = ref<DistrictAccount[]>([])
const reports = ref<DistrictReport[]>([])
const loadedRows = ref<Record<string, string[][]>>({})
const loadedStats = ref<Record<string, { label: string; value: string }[]>>({})

const pageConfigs: Record<string, {
  searchPlaceholder: string
  action: string
  columns: string[]
  stats: { label: string; value: string }[]
  rows: string[][]
}> = {
  'district-admin-schools': {
    searchPlaceholder: 'Tìm theo tên hoặc mã trường',
    action: 'Xuất danh sách',
    columns: ['Mã trường', 'Tên trường', 'Cấp học', 'Hồ sơ', 'Trạng thái'],
    stats: [{ label: 'Tổng trường', value: '0' }, { label: 'Đang hoạt động', value: '0' }, { label: 'Ngừng hoạt động', value: '0' }],
    rows: []
  },
  'district-admin-exams': {
    searchPlaceholder: 'Tìm theo tên kỳ thi',
    action: 'Xuất danh sách',
    columns: ['Mã kỳ thi', 'Tên kỳ thi', 'Ngày thi', 'Chỉ tiêu', 'Trạng thái'],
    stats: [{ label: 'Kỳ thi', value: '0' }, { label: 'Chỉ tiêu', value: '0' }, { label: 'Đang mở', value: '0' }],
    rows: []
  },
  'district-admin-applications': {
    searchPlaceholder: 'Tìm theo mã hoặc tên học sinh',
    action: 'Xuất danh sách',
    columns: ['Mã hồ sơ', 'Học sinh', 'Trường đăng ký', 'Nguyện vọng', 'Trạng thái'],
    stats: [{ label: 'Tổng hồ sơ', value: '0' }, { label: 'Chờ duyệt', value: '0' }, { label: 'Đã duyệt', value: '0' }],
    rows: []
  },
  'district-admin-accounts': {
    searchPlaceholder: 'Tìm theo tên hoặc email',
    action: 'Xuất danh sách',
    columns: ['Mã tài khoản', 'Họ và tên', 'Vai trò', 'Email', 'Trạng thái'],
    stats: [{ label: 'Tài khoản', value: '0' }, { label: 'Đang hoạt động', value: '0' }, { label: 'Đã khóa', value: '0' }],
    rows: []
  },
  'district-admin-reports': {
    searchPlaceholder: 'Tìm theo tên báo cáo',
    action: 'Xuất báo cáo',
    columns: ['Mã báo cáo', 'Tên báo cáo', 'Kỳ dữ liệu', 'Người tạo', 'Trạng thái'],
    stats: [{ label: 'Báo cáo', value: '0' }, { label: 'Đã xuất', value: '0' }, { label: 'Đang xử lý', value: '0' }],
    rows: []
  }
}

const currentPageConfig = computed(() => {
  const config = pageConfigs[String(route.name)] ?? pageConfigs['district-admin-schools']!
  return {
    ...config,
    rows: loadedRows.value[String(route.name)] ?? [],
    stats: loadedStats.value[String(route.name)] ?? config.stats,
  }
})
const searchPlaceholder = computed(() => currentPageConfig.value.searchPlaceholder)
const primaryActionLabel = computed(() => currentPageConfig.value.action)
const tableColumns = computed(() => currentPageConfig.value.columns)
const pageStats = computed(() => currentPageConfig.value.stats)
const filteredRows = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return currentPageConfig.value.rows
  return currentPageConfig.value.rows.filter(row => row.some(value => value.toLowerCase().includes(query)))
})

const getApiError = (error: unknown) => {
  const response = error as { response?: { data?: { message?: string; error?: string } } }
  return response.response?.data?.message ?? response.response?.data?.error ?? 'Vui lòng thử lại sau.'
}
const formatDate = (value?: string | null) => value
  ? new Date(value).toLocaleDateString('vi-VN')
  : '—'
const schoolTypeLabel = (type: string) => ({
  upper_secondary: 'THPT',
  lower_secondary: 'THCS',
  secondary: 'THCS',
  preschool: 'Mầm non',
  primary: 'Tiểu học',
  combined: 'Liên cấp',
}[type] ?? type)
const applicationStatusLabel = (status: string) => ({
  submitted: 'Chờ duyệt',
  under_review: 'Đang xử lý',
  approved: 'Đã duyệt',
  rejected: 'Từ chối',
}[status] ?? status)
const examStatusLabel = (status: string) => ({
  open: 'Đang mở',
  published: 'Sắp mở',
  draft: 'Bản nháp',
  closed: 'Đã đóng',
  completed: 'Đã hoàn thành',
  cancelled: 'Đã hủy',
}[status] ?? status)
const roleLabel = (role: string) => ({
  district_admin: 'Admin huyện',
  school_admin: 'Admin trường',
  teacher: 'Giáo viên',
  department_admin: 'Admin phòng',
  student: 'Học sinh',
}[role] ?? role)
const toStatus = (status: string) => status === 'completed' ? 'Đã xuất'
  : status === 'failed' ? 'Thất bại' : 'Đang xử lý'

const loadDashboard = async () => {
  try {
    const stats = await districtAdminApi.getDashboard()
    districtName.value = stats.district_name
    quickStats.value = [
      { ...quickStats.value[0]!, value: stats.total_schools },
      { ...quickStats.value[1]!, value: stats.pending_applications },
      { ...quickStats.value[2]!, value: stats.total_quota },
      { ...quickStats.value[3]!, value: stats.total_accounts },
    ]
  } catch (error) {
    toast.error('Không thể tải thống kê huyện', getApiError(error))
  }
  try {
    applications.value = await districtAdminApi.listApplications()
    activities.value = applications.value.slice(0, 3).map(application => ({
      title: 'Hồ sơ tuyển sinh mới',
      detail: `${application.application_no} · ${application.student_name} · ${application.school_name}`,
      time: formatDate(application.submitted_at),
      type: application.status === 'approved' ? 'success' : 'brand',
    }))
  } catch (error) {
    toast.error('Không thể tải hoạt động gần đây', getApiError(error))
  }
}

const loadPageData = async () => {
  const page = String(route.name)
  try {
    if (page === 'district-admin-dashboard') {
      await loadDashboard()
    } else if (page === 'district-admin-schools') {
      schools.value = await districtAdminApi.listSchools()
      loadedRows.value[page] = schools.value.map(school => [
        school.code, school.name, schoolTypeLabel(school.type),
        `${school.application_count}/${school.allocated_seats}`,
        school.is_active ? 'Hoạt động' : 'Ngừng hoạt động',
      ])
      loadedStats.value[page] = [
        { label: 'Tổng trường', value: String(schools.value.length) },
        { label: 'Đang hoạt động', value: String(schools.value.filter(school => school.is_active).length) },
        { label: 'Ngừng hoạt động', value: String(schools.value.filter(school => !school.is_active).length) },
      ]
    } else if (page === 'district-admin-exams') {
      exams.value = await districtAdminApi.listExams()
      loadedRows.value[page] = exams.value.map(exam => [
        exam.code, exam.name, formatDate(exam.exam_date), String(exam.allocated_seats), examStatusLabel(exam.status),
      ])
      loadedStats.value[page] = [
        { label: 'Kỳ thi', value: String(exams.value.length) },
        { label: 'Chỉ tiêu', value: String(exams.value.reduce((sum, exam) => sum + exam.allocated_seats, 0)) },
        { label: 'Đang mở', value: String(exams.value.filter(exam => exam.status === 'open').length) },
      ]
    } else if (page === 'district-admin-applications') {
      applications.value = await districtAdminApi.listApplications()
      loadedRows.value[page] = applications.value.map(application => [
        application.application_no, application.student_name, application.school_name,
        String(application.wish), applicationStatusLabel(application.status),
      ])
      loadedStats.value[page] = [
        { label: 'Tổng hồ sơ', value: String(applications.value.length) },
        { label: 'Chờ duyệt', value: String(applications.value.filter(item => ['submitted', 'under_review'].includes(item.status)).length) },
        { label: 'Đã duyệt', value: String(applications.value.filter(item => item.status === 'approved').length) },
      ]
    } else if (page === 'district-admin-accounts') {
      accounts.value = await districtAdminApi.listAccounts()
      loadedRows.value[page] = accounts.value.map(account => [
        account.id, account.display_name, roleLabel(account.role_code),
        account.email ?? account.username, account.is_active ? 'Hoạt động' : 'Đã khóa',
      ])
      loadedStats.value[page] = [
        { label: 'Tài khoản', value: String(accounts.value.length) },
        { label: 'Đang hoạt động', value: String(accounts.value.filter(account => account.is_active).length) },
        { label: 'Đã khóa', value: String(accounts.value.filter(account => !account.is_active).length) },
      ]
    } else if (page === 'district-admin-reports') {
      reports.value = await districtAdminApi.listReports()
      loadedRows.value[page] = reports.value.map(report => [
        report.id, report.report_name, report.period || '—',
        report.requested_by || 'Admin huyện', toStatus(report.status),
      ])
      loadedStats.value[page] = [
        { label: 'Báo cáo', value: String(reports.value.length) },
        { label: 'Đã xuất', value: String(reports.value.filter(report => report.status === 'completed').length) },
        { label: 'Đang xử lý', value: String(reports.value.filter(report => !['completed', 'failed'].includes(report.status)).length) },
      ]
    }
  } catch (error) {
    toast.error('Không thể tải dữ liệu', getApiError(error))
  }
}

onMounted(loadPageData)
watch(() => route.name, loadPageData)

// Applications to the district's schools can be approved or rejected while pending.
const reviewing = ref('')
const pendingStatuses = ['submitted', 'under_review', 'needs_correction']
const isReviewable = (applicationNo: string) => route.name === 'district-admin-applications' &&
  authStore.hasPermission('application.review') &&
  applications.value.some(item => item.application_no === applicationNo && pendingStatuses.includes(item.status))
const REVIEW_ERRORS: Record<string, string> = {
  application_not_found: 'Hồ sơ không còn trong phạm vi xử lý hoặc đã bị rút. Vui lòng tải lại danh sách.',
  permission_denied: 'Tài khoản không có quyền duyệt hồ sơ.',
}
const reviewApplication = async (applicationNo: string, status: 'approved' | 'rejected') => {
  const application = applications.value.find(item => item.application_no === applicationNo)
  if (!application) return
  if (status === 'rejected' && !confirm(`Từ chối hồ sơ ${applicationNo} của ${application.student_name}?`)) return
  reviewing.value = applicationNo
  try {
    await districtAdminApi.reviewApplications({ application_ids: [application.id], status })
    await loadPageData()
    toast.success(status === 'approved' ? 'Đã duyệt hồ sơ' : 'Đã từ chối hồ sơ', `${applicationNo} · ${application.student_name}`)
  } catch (error: unknown) {
    const code = (error as { response?: { data?: { error?: string } } }).response?.data?.error
    toast.error('Không thể cập nhật hồ sơ', (code && REVIEW_ERRORS[code]) || getApiError(error))
  } finally {
    reviewing.value = ''
  }
}

const statusVariant = (status: string): 'success' | 'warning' | 'info' | 'error' | 'brand' => {
  if (status.includes('Hoạt động') || status.includes('Đã duyệt') || status.includes('Đã xuất')) return 'success'
  if (status.includes('bổ sung') || status.includes('cập nhật') || status.includes('mở') || status.includes('đang')) return 'warning'
  if (status.includes('Khóa') || status.includes('đóng') || status.includes('Từ chối')) return 'error'
  return 'info'
}

const downloadCsv = (filename: string, rows: string[][]) => {
  const csv = rows.map(row => row.map(value => `"${value.replaceAll('"', '""')}"`).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

const handlePrimaryAction = () => {
  const page = String(route.name)
  const filename = {
    'district-admin-schools': 'danh-sach-truong.csv',
    'district-admin-exams': 'ky-thi-va-chi-tieu.csv',
    'district-admin-applications': 'ho-so-tuyen-sinh.csv',
    'district-admin-accounts': 'tai-khoan-quan-ly.csv',
    'district-admin-reports': 'bao-cao-tuyen-sinh.csv',
  }[page]
  if (filename) downloadCsv(filename, [currentPageConfig.value.columns, ...currentPageConfig.value.rows])
}

const handleRowAction = (id: string) => {
  if (route.name === 'district-admin-schools') {
    const school = schools.value.find(item => item.code === id)
    if (school) toast.info(school.name, `${school.district_name} · ${school.address || 'Chưa có địa chỉ'} · ${school.phone || 'Chưa có số điện thoại'}`)
  } else if (route.name === 'district-admin-applications') {
    const application = applications.value.find(item => item.application_no === id)
    if (application) toast.info(application.student_name, `${application.student_code} · ${application.school_name} · ${applicationStatusLabel(application.status)}`)
  } else if (route.name === 'district-admin-exams') {
    const exam = exams.value.find(item => item.code === id)
    if (exam) toast.info(exam.name, `${exam.application_count} hồ sơ · ${exam.used_seats}/${exam.allocated_seats} chỉ tiêu`)
  } else if (route.name === 'district-admin-accounts') {
    const account = accounts.value.find(item => item.id === id)
    if (account) toast.info(account.display_name, `${account.username} · ${account.email ?? 'Chưa có email'} · ${roleLabel(account.role_code)}`)
  } else {
    const report = reports.value.find(item => item.id === id)
    if (report) toast.info(report.report_name, `${report.period || 'Không có kỳ dữ liệu'} · ${toStatus(report.status)}`)
  }
}
</script>

<style scoped>
.district-dashboard__hero { margin-bottom: var(--space-6); }

.district-dashboard__welcome-card {
  position: relative;
  overflow: hidden;
}

.district-dashboard__welcome-card::before {
  content: '';
  position: absolute;
  top: -60%;
  right: -35%;
  width: 90%;
  height: 140%;
  background: radial-gradient(ellipse, rgba(245, 158, 11, 0.12) 0%, transparent 68%);
  pointer-events: none;
}

.district-dashboard__welcome-content {
  position: relative;
  z-index: 1;
  max-width: 680px;
}

.district-dashboard__badge { margin-bottom: var(--space-3); }

.district-dashboard__welcome-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-3xl);
  line-height: var(--leading-tight);
  letter-spacing: -0.02em;
  color: var(--color-text-primary);
}

.district-dashboard__welcome-description {
  margin: 0;
  color: var(--color-text-secondary);
  line-height: var(--leading-relaxed);
}

.district-dashboard__actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-top: var(--space-5);
}

.district-dashboard__stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-4);
  margin-top: var(--space-6);
  padding-top: var(--space-6);
  border-top: 1px solid var(--color-border-primary);
  position: relative;
  z-index: 1;
}

.district-dashboard__stat {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
}

.district-dashboard__stat-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
}

.district-dashboard__stat-icon .icon {
  width: 22px;
  height: 22px;
}

.district-dashboard__stat-value,
.district-dashboard__stat-label,
.district-dashboard__activity h3,
.district-dashboard__activity p,
.district-dashboard__function-card h3,
.district-dashboard__function-card p {
  margin: 0;
}

.district-dashboard__stat-value {
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.district-dashboard__stat-label {
  margin-top: 2px;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}

.district-dashboard__grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(320px, 0.65fr);
  gap: var(--space-6);
}

.district-dashboard__section { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }

.district-dashboard__section-header { margin-bottom: var(--space-4); }

.district-dashboard__section-title {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.district-dashboard__function-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}

.district-dashboard__function-card {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  min-height: 132px;
  padding: var(--space-5);
  text-align: left;
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-sm);
  cursor: pointer;
  transition: transform var(--duration-base) var(--ease-out), border-color var(--duration-fast), box-shadow var(--duration-base) var(--ease-out);
}

.district-dashboard__function-card:hover {
  transform: translateY(-2px);
  border-color: var(--color-brand-200);
  box-shadow: var(--shadow-md);
}

.district-dashboard__function-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: var(--radius-lg);
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  flex-shrink: 0;
}

.district-dashboard__function-icon .icon {
  width: 21px;
  height: 21px;
}

.district-dashboard__function-card h3 {
  font-size: var(--text-base);
  color: var(--color-text-primary);
}

.district-dashboard__function-card p {
  margin-top: var(--space-2);
  font-size: var(--text-sm);
  line-height: var(--leading-normal);
  color: var(--color-text-secondary);
}

.district-dashboard__activity { padding: var(--space-2); }

.district-dashboard__activity-item {
  display: grid;
  grid-template-columns: 10px minmax(0, 1fr) auto;
  align-items: start;
  gap: var(--space-3);
  padding: var(--space-4);
  border-radius: var(--radius-lg);
  transition: background var(--duration-fast);
}

.district-dashboard__activity-item:hover { background: var(--color-bg-tertiary); }

.district-dashboard__activity-dot {
  width: 8px;
  height: 8px;
  margin-top: 6px;
  border-radius: 50%;
  background: var(--color-brand-500);
}

.district-dashboard__activity-dot--success { background: var(--color-success-500); }
.district-dashboard__activity-dot--info { background: var(--color-info-500); }

.district-dashboard__activity h3 {
  font-size: var(--text-sm);
  color: var(--color-text-primary);
}

.district-dashboard__activity p {
  margin-top: var(--space-1);
  font-size: var(--text-xs);
  line-height: var(--leading-normal);
  color: var(--color-text-secondary);
}

.district-dashboard__activity time {
  white-space: nowrap;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

@keyframes fadeSlideUp {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

.district-page { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }

.district-page__card { overflow: hidden; }

.district-page__toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border-primary);
}

.district-page__search {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  width: min(420px, 100%);
  min-height: 44px;
  padding: 0 var(--space-3);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  background: var(--color-bg-secondary);
  color: var(--color-text-tertiary);
}

.district-page__search:focus-within {
  border-color: var(--color-brand-500);
  box-shadow: 0 0 0 3px var(--color-brand-100);
}

.district-page__search .icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.district-page__search input {
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--color-text-primary);
  font-size: var(--text-sm);
}

.district-page__stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-4);
  padding: var(--space-5) var(--space-6);
  background: var(--color-bg-secondary);
  border-bottom: 1px solid var(--color-border-primary);
}

.district-page__stat {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  padding: var(--space-3) var(--space-4);
  border-left: 3px solid var(--color-brand-500);
  background: var(--color-bg-primary);
  border-radius: var(--radius-lg);
}

.district-page__stat span {
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}

.district-page__stat strong {
  font-size: var(--text-xl);
  color: var(--color-text-primary);
}

.district-page__table-wrap { overflow-x: auto; }

.district-page__table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm);
}

.district-page__table th,
.district-page__table td {
  padding: var(--space-4) var(--space-5);
  text-align: left;
  border-bottom: 1px solid var(--color-border-primary);
  white-space: nowrap;
}

.district-page__table th {
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.district-page__table tbody tr {
  transition: background var(--duration-fast);
}

.district-page__table tbody tr:hover { background: var(--color-bg-tertiary); }

.district-page__actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-2);
}

@media (max-width: 1024px) {
  .district-dashboard__stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .district-dashboard__grid { grid-template-columns: 1fr; }
}

@media (max-width: 640px) {
  .district-dashboard__stats,
  .district-dashboard__function-grid { grid-template-columns: 1fr; }

  .district-dashboard__actions { flex-direction: column; }
  .district-dashboard__actions :deep(.btn) { width: 100%; }

  .district-page__toolbar {
    align-items: stretch;
    flex-direction: column;
    padding: var(--space-4);
  }

  .district-page__search { width: 100%; }
  .district-page__stats { grid-template-columns: 1fr; padding: var(--space-4); }

  .district-page__table th,
  .district-page__table td { padding: var(--space-3) var(--space-4); }

  .district-dashboard__activity-item {
    grid-template-columns: 10px minmax(0, 1fr);
  }

  .district-dashboard__activity time {
    grid-column: 2;
  }
}
</style>