<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
    <template v-if="route.name === 'school-admin-dashboard'">
      <section class="school-dashboard__hero" aria-labelledby="school-welcome-title">
        <Card variant="elevated" padding="lg" class="school-dashboard__welcome-card">
          <div class="school-dashboard__welcome-content">
            <Badge variant="brand" size="sm" class="school-dashboard__badge">ADMIN TRƯỜNG</Badge>
            <h1 id="school-welcome-title" class="school-dashboard__welcome-title">{{ schoolSettings.name || 'Thông tin trường' }}</h1>
            <p class="school-dashboard__welcome-description">
              Mã trường {{ schoolSettings.code || '—' }} • Quản lý hồ sơ, chỉ tiêu và nhập học.
            </p>
            <div class="school-dashboard__actions">
              <Button variant="primary" size="lg" icon="DocumentListIcon" @click="router.push('/school-admin/applications')">
                Duyệt hồ sơ
              </Button>
              <Button variant="outline" size="lg" icon="ChartBarIcon" @click="router.push('/school-admin/reports')">
                Xem báo cáo
              </Button>
            </div>
          </div>
          <div class="school-dashboard__stats" role="list" aria-label="Thống kê tuyển sinh">
            <div v-for="stat in quickStats" :key="stat.label" class="school-dashboard__stat" role="listitem">
              <div class="school-dashboard__stat-icon" :style="{ background: stat.bg, color: stat.color }">
                <component :is="stat.icon" class="icon" aria-hidden="true" />
              </div>
              <div>
                <p class="school-dashboard__stat-value">{{ stat.value }}</p>
                <p class="school-dashboard__stat-label">{{ stat.label }}</p>
              </div>
            </div>
          </div>
        </Card>
      </section>

      <div class="school-dashboard__grid">
        <section class="school-dashboard__section" aria-labelledby="recent-title">
          <div class="school-dashboard__section-header">
            <h2 id="recent-title" class="school-dashboard__section-title">Hồ sơ đăng ký gần đây</h2>
            <Button variant="ghost" size="sm" @click="router.push('/school-admin/applications')">Xem tất cả</Button>
          </div>
          <Card variant="elevated" padding="none">
            <div class="school-dashboard__applications">
              <div v-for="app in recentApplications" :key="app.id" class="school-dashboard__application">
                <div class="school-dashboard__application-main">
                  <Badge :variant="app.variant" size="sm" :dot="true">{{ app.status }}</Badge>
                  <h3>{{ app.student }}</h3>
                  <p>{{ app.id }} • Nguyện vọng {{ app.wish }} • {{ app.date }}</p>
                </div>
                <Button variant="ghost" size="sm" @click="openApplications">Chi tiết</Button>
              </div>
            </div>
          </Card>
        </section>

        <section class="school-dashboard__section" aria-labelledby="status-title">
          <div class="school-dashboard__section-header">
            <h2 id="status-title" class="school-dashboard__section-title">Trạng thái hồ sơ</h2>
          </div>
          <Card variant="elevated" padding="lg">
            <div class="school-dashboard__status-list">
              <div v-for="item in statusData" :key="item.label" class="school-dashboard__status">
                <div><span>{{ item.label }}</span><strong>{{ item.count }}</strong></div>
                <div class="school-dashboard__status-track">
                  <span :style="{ width: item.percent + '%' }" :class="`school-dashboard__status-fill--${item.type}`" />
                </div>
              </div>
            </div>
          </Card>
        </section>
      </div>
    </template>

    <template v-else>
      <section class="school-page">
        <Card variant="elevated" padding="none" class="school-page__card">
          <div v-if="route.name === 'school-admin-settings'" class="school-page__toolbar">
            <div>
              <h2 class="school-page__toolbar-title">Cài đặt thông tin trường</h2>
              <p class="school-page__toolbar-description">Cập nhật thông tin hiển thị trong tuyển sinh.</p>
            </div>
            <Button variant="primary" icon="DocumentPlusIcon" @click="handlePrimaryAction">{{ pageConfig.action }}</Button>
          </div>
          <div v-else class="filter-bar school-list-filter">
            <div class="search-box school-list-search">
              <MagnifyingGlassIcon class="icon" aria-hidden="true" />
              <input v-model="searchQuery" type="search" :placeholder="pageConfig.searchPlaceholder" :aria-label="pageConfig.searchPlaceholder" />
            </div>
            <div class="filter-group">
              <select v-model="statusFilter" class="filter-select" aria-label="Lọc trạng thái">
                <option value="">Tất cả trạng thái</option>
                <option v-for="option in pageConfig.statusOptions" :key="option" :value="option">{{ option }}</option>
              </select>
            </div>
            <Button variant="primary" icon="DocumentPlusIcon" @click="handlePrimaryAction">{{ pageConfig.action }}</Button>
          </div>

          <div class="school-page__stats">
            <div v-for="stat in pageConfig.stats" :key="stat.label" class="school-page__stat">
              <span>{{ stat.label }}</span>
              <strong>{{ stat.value }}</strong>
            </div>
          </div>

          <div v-if="route.name === 'school-admin-settings'" class="school-settings">
            <div class="school-settings__section">
              <h2>Thông tin trường</h2>
              <div class="school-settings__grid">
                <label>Tên trường<input v-model="schoolSettings.name" type="text" /></label>
                <label>Mã trường<input v-model="schoolSettings.code" type="text" /></label>
                <label>Địa chỉ<input v-model="schoolSettings.address" type="text" /></label>
                <label>Email liên hệ<input v-model="schoolSettings.email" type="email" /></label>
              </div>
              <Button variant="primary" @click="saveSettings">Lưu thay đổi</Button>
            </div>
          </div>

          <div v-else class="school-page__table-wrap">
            <table class="school-page__table">
              <thead><tr><th v-for="column in pageConfig.columns" :key="column">{{ column }}</th><th>Thao tác</th></tr></thead>
              <tbody>
                <tr v-for="row in paginatedRows" :key="row[0] ?? ''">
                  <td v-for="(value, index) in row" :key="index">
                    <Badge v-if="index === row.length - 1" :variant="statusVariant(String(value))" size="sm" :dot="true">{{ value }}</Badge>
                    <span v-else>{{ value }}</span>
                  </td>
                  <td><div class="school-page__actions"><Button variant="ghost" size="sm" @click="handleRowAction(row[0] ?? '', 'view')">Xem</Button><Button variant="outline" size="sm" @click="handleRowAction(row[0] ?? '', 'edit')">Sửa</Button></div></td>
                </tr>
              </tbody>
            </table>
            <div v-if="pageConfig.rows.length > 0" class="pagination school-list-pagination">
              <button class="page-btn" :disabled="currentPage === 1" @click="currentPage--">Trước</button>
              <span class="page-info">Trang {{ currentPage }} / {{ totalPages }}</span>
              <button class="page-btn" :disabled="currentPage === totalPages" @click="currentPage++">Sau</button>
            </div>
          </div>
        </Card>
      </section>
    </template>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import {
  DocumentListIcon,
  DocumentPlusIcon,
  MagnifyingGlassIcon,
  ChartBarIcon,
  AcademicCapIcon,
  ClockIcon,
  UserCircleIcon,
  ClipboardDocumentListIcon,
  BellIcon
} from '@/components/ui/icons'
import {
  schoolAdminApi,
  type SchoolAnnouncement,
  type SchoolApplication,
  type SchoolClass,
  type SchoolQuota,
  type SchoolReport,
} from '@/services/api'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan trường'))
const pageDescription = computed(() => String(route.meta.description ?? 'Quản lý tuyển sinh của trường.'))
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10
const toast = useToast()

const quickStats = ref([
  { label: 'Hồ sơ đăng ký', value: 0, icon: DocumentListIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Chờ duyệt', value: 0, icon: ClockIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' },
  { label: 'Đã duyệt', value: 0, icon: UserCircleIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Chỉ tiêu còn lại', value: 0, icon: AcademicCapIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' }
])
const recentApplications = ref<Array<{
  id: string; student: string; wish: number; date: string; status: string;
  variant: 'warning' | 'success' | 'info' | 'error'
}>>([])
const statusData = ref<Array<{ label: string; count: number; percent: number; type: string }>>([])
const quotaRecords = ref<SchoolQuota[]>([])
const classRecords = ref<SchoolClass[]>([])
const announcementRecords = ref<SchoolAnnouncement[]>([])
const reportRecords = ref<SchoolReport[]>([])
const applicationRecords = ref<SchoolApplication[]>([])

interface PageConfig {
  searchPlaceholder: string
  action: string
  columns: string[]
  stats: { label: string; value: string }[]
  rows: string[][]
  statusOptions: string[]
}

const pageConfigs: Record<string, PageConfig> = {
  'school-admin-quotas': {
    searchPlaceholder: 'Tìm theo tên khối hoặc lớp',
    action: 'Cập nhật chỉ tiêu',
    columns: ['Mã lớp', 'Lớp dự kiến', 'Chỉ tiêu', 'Đã đăng ký', 'Trạng thái'],
    stats: [{ label: 'Tổng chỉ tiêu', value: '0' }, { label: 'Đã đăng ký', value: '0' }, { label: 'Còn lại', value: '0' }],
    statusOptions: ['Còn', 'Chưa phân bổ', 'Đã đầy'],
    rows: []
  },
  'school-admin-classes': {
    searchPlaceholder: 'Tìm học sinh hoặc mã hồ sơ',
    action: 'Tạo danh sách lớp',
    columns: ['Mã lớp', 'Tên lớp', 'Khối', 'Sĩ số', 'Trạng thái'],
    stats: [{ label: 'Số lớp', value: '0' }, { label: 'Đã phân lớp', value: '0' }, { label: 'Học sinh', value: '0' }],
    statusOptions: ['Đã phân lớp', 'Chờ phân lớp'],
    rows: []
  },
  'school-admin-entrance-exams': {
    searchPlaceholder: 'Tìm kỳ thi',
    action: 'Tạo kỳ thi',
    columns: ['Mã kỳ thi', 'Tên kỳ thi', 'Ngày thi', 'Số thí sinh', 'Trạng thái'],
    stats: [{ label: 'Kỳ thi', value: '0' }, { label: 'Thí sinh', value: '0' }, { label: 'Đã chấm', value: '0' }],
    statusOptions: ['Đang mở', 'Sắp mở', 'Đã đóng'],
    rows: []
  },
  'school-admin-announcements': {
    searchPlaceholder: 'Tìm thông báo',
    action: 'Tạo thông báo',
    columns: ['Mã thông báo', 'Tiêu đề', 'Đối tượng', 'Ngày đăng', 'Trạng thái'],
    stats: [{ label: 'Thông báo', value: '0' }, { label: 'Đang hiển thị', value: '0' }, { label: 'Đã lưu nháp', value: '0' }],
    statusOptions: ['Đang hiển thị', 'Đã lưu nháp'],
    rows: []
  },
  'school-admin-reports': {
    searchPlaceholder: 'Tìm báo cáo',
    action: 'Xuất báo cáo',
    columns: ['Mã báo cáo', 'Tên báo cáo', 'Kỳ dữ liệu', 'Người tạo', 'Trạng thái'],
    stats: [{ label: 'Báo cáo', value: '0' }, { label: 'Đã xuất', value: '0' }, { label: 'Đang xử lý', value: '0' }],
    statusOptions: ['Đã xuất', 'Đang xử lý'],
    rows: []
  },
  'school-admin-settings': {
    searchPlaceholder: '',
    action: 'Khôi phục mặc định',
    columns: [],
    stats: [{ label: 'Tên trường', value: '—' }, { label: 'Mã trường', value: '—' }, { label: 'Cập nhật gần nhất', value: '—' }],
    statusOptions: [],
    rows: []
  }
}

const loadedRows = ref<Record<string, string[][]>>({})
const loadedStats = ref<Record<string, { label: string; value: string }[]>>({})
const pageConfig = computed(() => {
  const config = pageConfigs[route.name as string] ?? pageConfigs['school-admin-reports']!
  return {
    ...config,
    rows: loadedRows.value[route.name as string] ?? [],
    stats: loadedStats.value[route.name as string] ?? config.stats,
  }
})
const filteredRows = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return pageConfig.value.rows.filter(row => {
    const matchesSearch = !query || row.some(value => value.toLowerCase().includes(query))
    const status = row[row.length - 1]?.toLowerCase() ?? ''
    const matchesStatus = !statusFilter.value || status.includes(statusFilter.value.toLowerCase())
    return matchesSearch && matchesStatus
  })
})
const totalPages = computed(() => Math.max(1, Math.ceil(filteredRows.value.length / pageSize)))
const paginatedRows = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredRows.value.slice(start, start + pageSize)
})

watch([searchQuery, statusFilter, () => route.name], () => {
  currentPage.value = 1
})

const schoolSettings = ref({
  name: '',
  code: '',
  address: '',
  email: '',
  phone: ''
})

const getApiError = (error: unknown) => {
  const response = error as { response?: { data?: { message?: string; error?: string } } }
  return response.response?.data?.message ?? response.response?.data?.error ?? 'Vui lòng thử lại sau.'
}
const formatDate = (value?: string | null) => value
  ? new Date(value).toLocaleDateString('vi-VN')
  : '—'
const applicationStatus = (status: string) => ({
  submitted: 'Chờ duyệt',
  under_review: 'Chờ duyệt',
  approved: 'Đã duyệt',
  needs_correction: 'Cần bổ sung',
  rejected: 'Từ chối',
}[status] ?? status)

const loadDashboard = async () => {
  try {
    const stats = await schoolAdminApi.getDashboard()
    quickStats.value = [
      { ...quickStats.value[0]!, value: stats.total_applications },
      { ...quickStats.value[1]!, value: stats.pending_review },
      { ...quickStats.value[2]!, value: stats.approved },
      { ...quickStats.value[3]!, value: stats.remaining_quota },
    ]
    const max = Math.max(stats.total_applications, 1)
    statusData.value = [
      { label: 'Chờ duyệt', count: stats.pending_review, percent: stats.pending_review / max * 100, type: 'warning' },
      { label: 'Đã duyệt', count: stats.approved, percent: stats.approved / max * 100, type: 'success' },
      { label: 'Cần bổ sung', count: stats.need_supplement, percent: stats.need_supplement / max * 100, type: 'info' },
      { label: 'Từ chối', count: stats.rejected, percent: stats.rejected / max * 100, type: 'error' },
    ]
  } catch (error) {
    toast.error('Không thể tải thống kê trường', getApiError(error))
  }
  try {
    applicationRecords.value = await schoolAdminApi.listApplications()
    recentApplications.value = applicationRecords.value.slice(0, 3).map(application => ({
      id: application.application_no,
      student: application.student_name,
      wish: application.wish,
      date: formatDate(application.submitted_at),
      status: applicationStatus(application.status),
      variant: application.status === 'approved' ? 'success'
        : application.status === 'rejected' ? 'error'
          : application.status === 'needs_correction' ? 'info' : 'warning',
    }))
  } catch (error) {
    toast.error('Không thể tải hồ sơ gần đây', getApiError(error))
  }
  try {
    const settings = await schoolAdminApi.getSettings()
    schoolSettings.value = {
      name: settings.name, code: settings.code, address: settings.address,
      email: settings.email, phone: settings.phone,
    }
  } catch (error) {
    toast.error('Không thể tải thông tin trường', getApiError(error))
  }
}

const loadPageData = async () => {
  const name = String(route.name)
  try {
    if (name === 'school-admin-dashboard') {
      await loadDashboard()
    } else if (name === 'school-admin-settings') {
      const settings = await schoolAdminApi.getSettings()
      schoolSettings.value = {
        name: settings.name, code: settings.code, address: settings.address,
        email: settings.email, phone: settings.phone,
      }
      loadedStats.value[name] = [
        { label: 'Tên trường', value: settings.name },
        { label: 'Mã trường', value: settings.code },
        { label: 'Cập nhật gần nhất', value: formatDate(settings.updated_at) },
      ]
    } else if (name === 'school-admin-quotas') {
      quotaRecords.value = await schoolAdminApi.listQuotas()
      const total = quotaRecords.value.reduce((sum, quota) => sum + quota.allocated_seats, 0)
      const used = quotaRecords.value.reduce((sum, quota) => sum + quota.used_seats, 0)
      loadedRows.value[name] = quotaRecords.value.map(quota => [
        `${quota.exam_name} · ${quota.program_code}`, quota.program_name, String(quota.allocated_seats),
        String(quota.used_seats), quota.remaining_seats > 0 ? `Còn ${quota.remaining_seats} suất` : 'Đã đầy',
      ])
      loadedStats.value[name] = [
        { label: 'Tổng chỉ tiêu', value: String(total) },
        { label: 'Đã đăng ký', value: String(used) },
        { label: 'Còn lại', value: String(Math.max(total - used, 0)) },
      ]
    } else if (name === 'school-admin-classes') {
      classRecords.value = await schoolAdminApi.listClasses()
      const count = classRecords.value.reduce((sum, item) => sum + item.student_count, 0)
      loadedRows.value[name] = classRecords.value.map(item => [
        item.class_code, item.class_name, String(item.grade_level), String(item.student_count),
        item.student_count > 0 ? 'Đã phân lớp' : 'Chờ phân lớp',
      ])
      loadedStats.value[name] = [
        { label: 'Số lớp', value: String(classRecords.value.length) },
        { label: 'Đã phân lớp', value: String(classRecords.value.length) },
        { label: 'Học sinh', value: String(count) },
      ]
    } else if (name === 'school-admin-entrance-exams') {
      const exams = await schoolAdminApi.listEntranceExams()
      loadedRows.value[name] = exams.map(exam => [
        exam.exam_code, exam.exam_name, formatDate(exam.exam_date), String(exam.applicant_count),
        exam.status === 'open' ? 'Đang mở'
          : exam.status === 'closed' || exam.status === 'completed' ? 'Đã đóng' : 'Sắp mở',
      ])
      loadedStats.value[name] = [
        { label: 'Kỳ thi', value: String(exams.length) },
        { label: 'Thí sinh', value: String(exams.reduce((sum, exam) => sum + exam.applicant_count, 0)) },
        { label: 'Đã chấm', value: String(exams.filter(exam => exam.status === 'completed').length) },
      ]
    } else if (name === 'school-admin-announcements') {
      announcementRecords.value = await schoolAdminApi.listAnnouncements()
      const published = announcementRecords.value.filter(item => item.published_at).length
      loadedRows.value[name] = announcementRecords.value.map(item => [
        item.id, item.title, item.target_type === 'all' ? 'Toàn hệ thống' : 'Học sinh trường',
        formatDate(item.published_at ?? item.created_at), item.published_at ? 'Đang hiển thị' : 'Đã lưu nháp',
      ])
      loadedStats.value[name] = [
        { label: 'Thông báo', value: String(announcementRecords.value.length) },
        { label: 'Đang hiển thị', value: String(published) },
        { label: 'Đã lưu nháp', value: String(announcementRecords.value.length - published) },
      ]
    } else if (name === 'school-admin-reports') {
      reportRecords.value = await schoolAdminApi.listReports()
      loadedRows.value[name] = reportRecords.value.map(item => [
        item.id, item.report_name, item.period || '—', item.requested_by || 'Admin trường',
        item.status === 'completed' ? 'Đã xuất' : 'Đang xử lý',
      ])
      loadedStats.value[name] = [
        { label: 'Báo cáo', value: String(reportRecords.value.length) },
        { label: 'Đã xuất', value: String(reportRecords.value.filter(item => item.status === 'completed').length) },
        { label: 'Đang xử lý', value: String(reportRecords.value.filter(item => item.status !== 'completed').length) },
      ]
    }
  } catch (error) {
    toast.error('Không thể tải dữ liệu', getApiError(error))
  }
}

onMounted(loadPageData)
watch(() => route.name, loadPageData)

const statusVariant = (status: string): 'success' | 'warning' | 'info' | 'error' => {
  if (status.includes('Đã') || status.includes('Hoạt động') || status.includes('đăng ký')) return 'success'
  if (status.includes('không') || status.includes('Từ chối')) return 'error'
  if (status.includes('bổ sung') || status.includes('Chờ') || status.includes('Sắp') || status.includes('nháp')) return 'warning'
  return 'info'
}

const openApplications = () => router.push('/school-admin/applications')
const downloadCsv = (filename: string, rows: string[][]) => {
  const csv = rows.map(row => row.map(value => `"${value.replaceAll('"', '""')}"`).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

const handlePrimaryAction = async () => {
  if (route.name === 'school-admin-announcements') {
    const title = window.prompt('Nhập tiêu đề thông báo')
    if (!title?.trim()) return
    const body = window.prompt('Nhập nội dung thông báo')
    if (!body?.trim()) return
    try {
      await schoolAdminApi.createAnnouncement({ title: title.trim(), body: body.trim(), published_at: new Date().toISOString() })
      toast.success('Đã tạo thông báo')
      await loadPageData()
    } catch (error) {
      toast.error('Không thể tạo thông báo', getApiError(error))
    }
  } else if (route.name === 'school-admin-reports') {
    downloadCsv('bao-cao-tuyen-sinh.csv', [pageConfig.value.columns, ...pageConfig.value.rows])
  } else if (route.name === 'school-admin-classes') {
    downloadCsv('danh-sach-lop.csv', [pageConfig.value.columns, ...pageConfig.value.rows])
  } else if (route.name === 'school-admin-quotas') {
    const programCode = window.prompt('Nhập mã chương trình cần cập nhật')
    const quota = quotaRecords.value.find(item =>
      `${item.exam_name} · ${item.program_code}` === programCode?.trim()
    )
    if (!quota) {
      toast.info('Không tìm thấy mã chương trình')
      return
    }
    const value = window.prompt('Nhập chỉ tiêu mới', String(quota.allocated_seats))
    const allocatedSeats = Number(value)
    if (value === null || !Number.isInteger(allocatedSeats) || allocatedSeats < 0) return
    try {
      await schoolAdminApi.updateQuota(quota.exam_id, quota.program_code, allocatedSeats)
      toast.success('Đã cập nhật chỉ tiêu')
      await loadPageData()
    } catch (error) {
      toast.error('Không thể cập nhật chỉ tiêu', getApiError(error))
    }
  } else if (route.name === 'school-admin-settings') {
    try {
      const settings = await schoolAdminApi.getSettings()
      schoolSettings.value = {
        name: settings.name, code: settings.code, address: settings.address,
        email: settings.email, phone: settings.phone,
      }
      toast.success('Đã khôi phục thông tin đã lưu')
    } catch (error) {
      toast.error('Không thể tải thông tin đã lưu', getApiError(error))
    }
  } else {
    toast.info('Chức năng này hiện chỉ cho phép xem dữ liệu.')
  }
}

const handleRowAction = async (id: string, action: 'view' | 'edit') => {
  if (route.name === 'school-admin-quotas') {
    const quota = quotaRecords.value.find(item => `${item.exam_name} · ${item.program_code}` === id)
    if (!quota) return
    if (action === 'view') {
      toast.info(quota.program_name, `${quota.used_seats}/${quota.allocated_seats} chỉ tiêu đã sử dụng.`)
      return
    }
    const value = window.prompt('Nhập chỉ tiêu mới', String(quota.allocated_seats))
    const allocatedSeats = Number(value)
    if (value === null || !Number.isInteger(allocatedSeats) || allocatedSeats < 0) return
    try {
      await schoolAdminApi.updateQuota(quota.exam_id, quota.program_code, allocatedSeats)
      toast.success('Đã cập nhật chỉ tiêu')
      await loadPageData()
    } catch (error) {
      toast.error('Không thể cập nhật chỉ tiêu', getApiError(error))
    }
  } else if (route.name === 'school-admin-announcements') {
    const announcement = announcementRecords.value.find(item => item.id === id)
    if (!announcement) return
    if (action === 'view') {
      toast.info(announcement.title, announcement.body)
      return
    }
    const title = window.prompt('Cập nhật tiêu đề', announcement.title)
    if (!title?.trim()) return
    const body = window.prompt('Cập nhật nội dung', announcement.body)
    if (!body?.trim()) return
    try {
      await schoolAdminApi.updateAnnouncement(id, { title: title.trim(), body: body.trim() })
      toast.success('Đã cập nhật thông báo')
      await loadPageData()
    } catch (error) {
      toast.error('Không thể cập nhật thông báo', getApiError(error))
    }
  } else if (route.name === 'school-admin-classes') {
    const schoolClass = classRecords.value.find(item => item.class_code === id)
    if (!schoolClass) return
    if (action === 'view') {
      toast.info(schoolClass.class_name, `${schoolClass.student_count} học sinh · ${schoolClass.academic_year_name}`)
      return
    }
    const studentId = window.prompt(`Nhập mã UUID học sinh cần xếp vào lớp ${schoolClass?.class_name ?? id}`)
    if (!studentId?.trim()) return
    try {
      await schoolAdminApi.assignStudentToClass(studentId.trim(), schoolClass.id)
      toast.success('Đã xếp lớp cho học sinh')
      await loadPageData()
    } catch (error) {
      toast.error('Không thể xếp lớp', getApiError(error))
    }
  } else {
    toast.info(action === 'view' ? `Mục ${id}` : 'Không có thao tác chỉnh sửa cho mục này.')
  }
}

const saveSettings = async () => {
  try {
    const updated = await schoolAdminApi.updateSettings(schoolSettings.value)
    schoolSettings.value = {
      name: updated.name, code: updated.code, address: updated.address,
      email: updated.email, phone: updated.phone,
    }
    toast.success('Đã lưu thay đổi thông tin trường')
  } catch (error) {
    toast.error('Không thể lưu thông tin trường', getApiError(error))
  }
}
</script>

<style scoped>
.school-dashboard__hero { margin-bottom: var(--space-6); }
.school-dashboard__welcome-card { position: relative; overflow: hidden; }
.school-dashboard__welcome-card::before { content: ''; position: absolute; top: -60%; right: -35%; width: 90%; height: 140%; background: radial-gradient(ellipse, rgba(245, 158, 11, 0.12) 0%, transparent 68%); pointer-events: none; }
.school-dashboard__welcome-content { position: relative; z-index: 1; max-width: 680px; }
.school-dashboard__badge { margin-bottom: var(--space-3); }
.school-dashboard__welcome-title { margin: 0 0 var(--space-2); font-size: 28px; line-height: 1.25; letter-spacing: -0.02em; }
.school-dashboard__welcome-description { margin: 0; color: var(--color-text-secondary); line-height: var(--leading-relaxed); }
.school-dashboard__actions { display: flex; flex-wrap: wrap; gap: var(--space-3); margin-top: var(--space-5); }
.school-dashboard__stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--space-4); margin-top: var(--space-6); padding-top: var(--space-6); border-top: 1px solid var(--color-border-primary); }
.school-dashboard__stat { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3); background: var(--color-bg-secondary); border: 1px solid var(--color-border-primary); border-radius: var(--radius-xl); }
.school-dashboard__stat-icon { display: grid; place-items: center; width: 44px; height: 44px; border-radius: var(--radius-lg); flex-shrink: 0; }
.school-dashboard__stat-icon .icon { width: 22px; height: 22px; }
.school-dashboard__stat-value { margin: 0; font-size: var(--text-xl); font-weight: var(--weight-bold); }
.school-dashboard__stat-label { margin: 2px 0 0; font-size: var(--text-xs); color: var(--color-text-secondary); }
.school-dashboard__grid { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(300px, 0.75fr); gap: var(--space-6); }
.school-dashboard__section { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }
.school-dashboard__section-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: var(--space-4); }
.school-dashboard__section-title { margin: 0; font-size: var(--text-lg); }
.school-dashboard__applications { padding: var(--space-2); }
.school-dashboard__application { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); border-radius: var(--radius-lg); }
.school-dashboard__application:hover { background: var(--color-bg-tertiary); }
.school-dashboard__application h3 { margin: var(--space-2) 0 var(--space-1); font-size: var(--text-sm); }
.school-dashboard__application p { margin: 0; font-size: var(--text-xs); color: var(--color-text-secondary); }
.school-dashboard__status-list { display: flex; flex-direction: column; gap: var(--space-5); }
.school-dashboard__status > div:first-child { display: flex; justify-content: space-between; margin-bottom: var(--space-2); font-size: var(--text-sm); }
.school-dashboard__status-track { height: 8px; border-radius: var(--radius-full); background: var(--color-neutral-100); overflow: hidden; }
.school-dashboard__status-fill--warning { display: block; height: 100%; background: var(--color-warning-500); }
.school-dashboard__status-fill--success { display: block; height: 100%; background: var(--color-success-500); }
.school-dashboard__status-fill--info { display: block; height: 100%; background: var(--color-info-500); }
.school-dashboard__status-fill--error { display: block; height: 100%; background: var(--color-error-500); }
.school-page { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }
.school-page__card { overflow: hidden; }
.school-list-filter {
  margin: 0;
  border-width: 0 0 1px;
  border-radius: 0;
  box-shadow: none;
  flex-wrap: nowrap;
}
.school-list-search {
  max-width: 420px;
}
.school-list-search input {
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
  padding-left: 40px;
  text-align: left;
}
.school-list-filter .filter-select {
  min-height: 44px;
  height: 44px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.school-page__toolbar-title {
  margin: 0;
  font-size: 18px;
  line-height: 26px;
  text-align: left;
}
.school-page__toolbar-description {
  margin: 4px 0 0;
  font-size: 14px;
  line-height: 20px;
  color: var(--color-text-secondary);
  text-align: left;
}
.school-list-pagination {
  border-top: 1px solid var(--color-border-primary);
}
.school-page__toolbar { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-5) var(--space-6); border-bottom: 1px solid var(--color-border-primary); }
.school-page__search { display: flex; align-items: center; gap: var(--space-2); width: min(480px, 100%); min-height: 44px; padding: 0 var(--space-3); border: 1px solid var(--color-border-primary); border-radius: var(--radius-lg); background: var(--color-bg-secondary); }
.school-page__search:focus-within { border-color: var(--color-brand-500); box-shadow: 0 0 0 3px var(--color-brand-100); }
.school-page__search .icon { width: 18px; height: 18px; }
.school-page__search input { width: 100%; border: 0; outline: 0; background: transparent; min-height: 42px; font-size: 14px; line-height: 20px; }
.school-page__stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--space-4); padding: var(--space-5) var(--space-6); background: var(--color-bg-secondary); border-bottom: 1px solid var(--color-border-primary); }
.school-page__stat { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-3) var(--space-4); border-left: 3px solid var(--color-brand-500); background: var(--color-bg-primary); border-radius: var(--radius-lg); }
.school-page__stat span { font-size: var(--text-xs); color: var(--color-text-secondary); }
.school-page__stat strong { font-size: var(--text-xl); }
.school-page__table-wrap { overflow-x: auto; }
.school-page__table { width: 100%; border-collapse: collapse; font-size: 14px; }
.school-page__table th, .school-page__table td { padding: 14px 16px; text-align: left; border-bottom: 1px solid var(--color-border-primary); white-space: nowrap; }
.school-page__table th { background: var(--color-bg-secondary); color: var(--color-text-secondary); font-size: 12px; font-weight: var(--weight-semibold); text-transform: uppercase; letter-spacing: 0.04em; }
.school-page__table tbody tr { transition: background var(--duration-fast); }
.school-page__table tbody tr:hover { background: var(--color-bg-tertiary); }
.school-page__actions { display: flex; justify-content: flex-end; gap: var(--space-2); }
.school-settings { padding: var(--space-6); }
.school-settings__section h2 { margin: 0 0 var(--space-5); font-size: var(--text-lg); }
.school-settings__grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); margin-bottom: var(--space-5); }
.school-settings__grid label { display: flex; flex-direction: column; gap: var(--space-2); font-size: 14px; font-weight: var(--weight-semibold); }
.school-settings__grid input { min-height: 44px; font-size: 14px; line-height: 20px; }
@keyframes fadeSlideUp { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
@media (max-width: 1024px) {
  .school-dashboard__stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .school-dashboard__grid { grid-template-columns: 1fr; }
}
@media (max-width: 640px) {
  .school-dashboard__stats, .school-page__stats, .school-settings__grid { grid-template-columns: 1fr; }
  .school-dashboard__actions, .school-page__toolbar { flex-direction: column; align-items: stretch; }
  .school-dashboard__actions :deep(.btn), .school-page__toolbar :deep(.btn) { width: 100%; }
  .school-page__search { width: 100%; }
  .school-page__toolbar { padding: var(--space-4); }
  .school-page__stats { padding: var(--space-4); }
}
</style>
