<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
    <template v-if="route.name === 'school-admin-dashboard'">
      <section class="school-dashboard__hero" aria-labelledby="school-welcome-title">
        <Card variant="elevated" padding="lg" class="school-dashboard__welcome-card">
          <div class="school-dashboard__welcome-content">
            <Badge variant="brand" size="sm" class="school-dashboard__badge">ADMIN TRƯỜNG</Badge>
            <h1 id="school-welcome-title" class="school-dashboard__welcome-title">Trường THPT Chuyên</h1>
            <p class="school-dashboard__welcome-description">
              Mã trường THPT-001 • Quản lý hồ sơ, chỉ tiêu và nhập học trong năm 2026-2027.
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
                <tr v-for="row in paginatedRows" :key="row[0]">
                  <td v-for="(value, index) in row" :key="index">
                    <Badge v-if="index === row.length - 1" :variant="statusVariant(String(value))" size="sm" :dot="true">{{ value }}</Badge>
                    <span v-else>{{ value }}</span>
                  </td>
                  <td><div class="school-page__actions"><Button variant="ghost" size="sm" @click="handleRowAction(row[0])">Xem</Button><Button variant="outline" size="sm" @click="handleRowAction(row[0])">Sửa</Button></div></td>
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
import { computed, ref, watch } from 'vue'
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

const route = useRoute()
const router = useRouter()
const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan trường'))
const pageDescription = computed(() => String(route.meta.description ?? 'Quản lý tuyển sinh của trường.'))
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const quickStats = [
  { label: 'Hồ sơ đăng ký', value: 342, icon: DocumentListIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Chờ duyệt', value: 89, icon: ClockIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' },
  { label: 'Đã duyệt', value: 198, icon: UserCircleIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Chỉ tiêu còn lại', value: 20, icon: AcademicCapIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' }
]

const recentApplications = [
  { id: 'HS-2026-001', student: 'Nguyễn Văn A', wish: 1, date: '25/05/2026', status: 'Chờ duyệt', variant: 'warning' as const },
  { id: 'HS-2026-002', student: 'Trần Thị B', wish: 1, date: '25/05/2026', status: 'Đã duyệt', variant: 'success' as const },
  { id: 'HS-2026-003', student: 'Lê Văn C', wish: 2, date: '24/05/2026', status: 'Cần bổ sung', variant: 'info' as const }
]

const statusData = [
  { label: 'Chờ duyệt', count: 89, percent: 45, type: 'warning' },
  { label: 'Đã duyệt', count: 198, percent: 100, type: 'success' },
  { label: 'Cần bổ sung', count: 34, percent: 17, type: 'info' },
  { label: 'Từ chối', count: 21, percent: 10, type: 'error' }
]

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
    stats: [{ label: 'Tổng chỉ tiêu', value: '200' }, { label: 'Đã đăng ký', value: '180' }, { label: 'Còn lại', value: '20' }],
    statusOptions: ['Còn suất', 'Chưa phân bổ', 'Đã đầy'],
    rows: [
      ['L10A1', '10A1', '40', '38', 'Còn 2 suất'],
      ['L10A2', '10A2', '40', '36', 'Còn 4 suất'],
      ['L10A3', '10A3', '40', '35', 'Còn 5 suất'],
      ['L10A4', '10A4', '40', '37', 'Còn 3 suất']
    ]
  },
  'school-admin-classes': {
    searchPlaceholder: 'Tìm học sinh hoặc mã hồ sơ',
    action: 'Tạo danh sách lớp',
    columns: ['Mã hồ sơ', 'Học sinh', 'Điểm xét tuyển', 'Lớp phân', 'Trạng thái'],
    stats: [{ label: 'Học sinh trúng tuyển', value: '198' }, { label: 'Đã phân lớp', value: '172' }, { label: 'Chờ phân lớp', value: '26' }],
    statusOptions: ['Đã phân lớp', 'Chờ phân lớp'],
    rows: [
      ['HS-2026-002', 'Trần Thị B', '34.0', '10A1', 'Đã phân lớp'],
      ['HS-2026-004', 'Phạm Thị D', '32.8', '10A3', 'Đã phân lớp'],
      ['HS-2026-008', 'Bùi Thị H', '31.5', 'Chưa phân', 'Chờ phân lớp']
    ]
  },
  'school-admin-entrance-exams': {
    searchPlaceholder: 'Tìm kỳ thi',
    action: 'Tạo kỳ thi',
    columns: ['Mã kỳ thi', 'Tên kỳ thi', 'Ngày thi', 'Số thí sinh', 'Trạng thái'],
    stats: [{ label: 'Kỳ thi', value: '2' }, { label: 'Thí sinh', value: '198' }, { label: 'Đã chấm', value: '176' }],
    statusOptions: ['Đang mở', 'Sắp mở', 'Đã đóng'],
    rows: [
      ['KT-001', 'Thi tuyển sinh chính thức', '20/06/2026', '198', 'Đang mở'],
      ['KT-002', 'Thi chuyên môn', '22/06/2026', '64', 'Sắp mở']
    ]
  },
  'school-admin-announcements': {
    searchPlaceholder: 'Tìm thông báo',
    action: 'Tạo thông báo',
    columns: ['Mã thông báo', 'Tiêu đề', 'Đối tượng', 'Ngày đăng', 'Trạng thái'],
    stats: [{ label: 'Thông báo', value: '6' }, { label: 'Đang hiển thị', value: '4' }, { label: 'Đã lưu nháp', value: '2' }],
    statusOptions: ['Đang hiển thị', 'Đã lưu nháp'],
    rows: [
      ['TB-001', 'Thông báo nhập học', 'Học sinh trúng tuyển', '25/05/2026', 'Đang hiển thị'],
      ['TB-002', 'Hướng dẫn nộp hồ sơ nhập học', 'Phụ huynh', '24/05/2026', 'Đang hiển thị'],
      ['TB-003', 'Lịch thi chuyên môn', 'Thí sinh chuyên', '20/05/2026', 'Đã lưu nháp']
    ]
  },
  'school-admin-reports': {
    searchPlaceholder: 'Tìm báo cáo',
    action: 'Xuất báo cáo',
    columns: ['Mã báo cáo', 'Tên báo cáo', 'Kỳ dữ liệu', 'Người tạo', 'Trạng thái'],
    stats: [{ label: 'Báo cáo', value: '12' }, { label: 'Đã xuất', value: '9' }, { label: 'Đang xử lý', value: '3' }],
    statusOptions: ['Đã xuất', 'Đang xử lý'],
    rows: [
      ['BC-001', 'Tổng hợp hồ sơ đăng ký', 'Tháng 5/2026', 'Admin trường', 'Đã xuất'],
      ['BC-002', 'Thống kê kết quả xét tuyển', 'Năm 2026', 'Admin trường', 'Đang xử lý']
    ]
  },
  'school-admin-settings': {
    searchPlaceholder: '',
    action: 'Khôi phục mặc định',
    columns: [],
    stats: [{ label: 'Trạng thái', value: 'Hoạt động' }, { label: 'Kỳ tuyển sinh', value: '2026-2027' }, { label: 'Cập nhật gần nhất', value: 'Hôm nay' }],
    statusOptions: [],
    rows: []
  }
}

const pageConfig = computed(() => pageConfigs[route.name as string] ?? pageConfigs['school-admin-reports']!)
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
  name: 'THPT Chuyên',
  code: 'THPT-001',
  address: 'Phường Trung Tâm',
  email: 'tuyensinh@example.com'
})

const statusVariant = (status: string): 'success' | 'warning' | 'info' | 'error' => {
  if (status.includes('Đã') || status.includes('Hoạt động') || status.includes('đăng ký')) return 'success'
  if (status.includes('không') || status.includes('Từ chối')) return 'error'
  if (status.includes('bổ sung') || status.includes('Chờ') || status.includes('Sắp') || status.includes('nháp')) return 'warning'
  return 'info'
}

const openApplications = () => router.push('/school-admin/applications')
const handlePrimaryAction = () => { window.alert(pageConfig.value.action) }
const handleRowAction = (id: string) => { window.alert(`Đang mở mục ${id}`) }
const saveSettings = () => { window.alert('Đã lưu thay đổi thông tin trường.') }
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
