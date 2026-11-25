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
            Theo dõi trường học, kỳ thi, hồ sơ và kết quả tuyển sinh trong khu vực.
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
              <tr v-for="row in filteredRows" :key="row[0]">
                <td v-for="(value, index) in row" :key="index">
                  <Badge v-if="index === row.length - 1" :variant="statusVariant(String(value))" size="sm" :dot="true">
                    {{ value }}
                  </Badge>
                  <span v-else>{{ value }}</span>
                </td>
                <td>
                  <div class="district-page__actions">
                    <Button variant="ghost" size="sm" aria-label="Xem chi tiết">Xem</Button>
                    <Button variant="outline" size="sm" aria-label="Chỉnh sửa">Sửa</Button>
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
import { computed, ref } from 'vue'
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

const route = useRoute()
const router = useRouter()
const searchQuery = ref('')

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi tình hình tuyển sinh trong tỉnh.'))

const quickStats = [
  { label: 'Trường học', value: 24, icon: BuildingOfficeIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Hồ sơ mới', value: 128, icon: DocumentListIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' },
  { label: 'Chỉ tiêu', value: 1_850, icon: ClipboardDocumentListIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Tài khoản', value: 42, icon: UserCircleIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' }
]

const functionItems = [
  { label: 'Danh sách trường', description: 'Quản lý trường và thông tin liên hệ.', to: '/district-admin/schools', icon: BuildingOfficeIcon },
  { label: 'Kỳ thi và chỉ tiêu', description: 'Cập nhật kỳ thi và phân bổ chỉ tiêu.', to: '/district-admin/exams', icon: ClipboardDocumentListIcon },
  { label: 'Hồ sơ học sinh', description: 'Theo dõi và xử lý hồ sơ đăng ký.', to: '/district-admin/applications', icon: DocumentListIcon },
  { label: 'Báo cáo thống kê', description: 'Xem tổng hợp dữ liệu tuyển sinh.', to: '/district-admin/reports', icon: ChartBarIcon }
]

const activities = [
  { title: 'Nhận hồ sơ đăng ký mới', detail: '12 hồ sơ đã được chuyển đến Phòng tuyển sinh.', time: '10 phút trước', type: 'brand' },
  { title: 'Cập nhật chỉ tiêu tuyển sinh', detail: 'Chỉ tiêu lớp 10 đã được điều chỉnh.', time: '1 giờ trước', type: 'success' },
  { title: 'Bổ sung tài liệu trường', detail: 'Trường THPT Hữu Nghị đã gửi thông tin mới.', time: 'Hôm qua', type: 'info' }
]

const pageConfigs: Record<string, {
  searchPlaceholder: string
  action: string
  columns: string[]
  stats: { label: string; value: string }[]
  rows: string[][]
}> = {
  'district-admin-schools': {
    searchPlaceholder: 'Tìm theo tên hoặc mã trường',
    action: 'Thêm trường',
    columns: ['Mã trường', 'Tên trường', 'Cấp học', 'Hồ sơ', 'Trạng thái'],
    stats: [{ label: 'Tổng trường', value: '24' }, { label: 'Đang hoạt động', value: '22' }, { label: 'Chờ cập nhật', value: '2' }],
    rows: [
      ['THPT-001', 'THPT Nguyễn Huệ', 'THPT', '185/200', 'Hoạt động'],
      ['THPT-002', 'THPT Lê Hồng Phong', 'THPT', '172/180', 'Hoạt động'],
      ['THCS-014', 'THCS Trần Phú', 'THCS', '245/300', 'Hoạt động'],
      ['THCS-021', 'THCS Nguyễn Du', 'THCS', '198/280', 'Chờ cập nhật']
    ]
  },
  'district-admin-exams': {
    searchPlaceholder: 'Tìm theo tên kỳ thi',
    action: 'Tạo kỳ thi',
    columns: ['Mã kỳ thi', 'Tên kỳ thi', 'Ngày thi', 'Chỉ tiêu', 'Trạng thái'],
    stats: [{ label: 'Kỳ thi', value: '3' }, { label: 'Chỉ tiêu', value: '1.850' }, { label: 'Đang mở', value: '1' }],
    rows: [
      ['KT-2026-01', 'Thi tuyển sinh lớp 10', '01/07/2026', '1.250', 'Đang mở'],
      ['KT-2026-02', 'Thi vào lớp chuyên', '05/07/2026', '320', 'Đã đóng'],
      ['KT-2026-03', 'Xét tuyển bổ sung', '15/07/2026', '280', 'Sắp mở']
    ]
  },
  'district-admin-applications': {
    searchPlaceholder: 'Tìm theo mã hoặc tên học sinh',
    action: 'Xuất danh sách',
    columns: ['Mã hồ sơ', 'Học sinh', 'Trường đăng ký', 'Nguyện vọng', 'Trạng thái'],
    stats: [{ label: 'Tổng hồ sơ', value: '128' }, { label: 'Chờ duyệt', value: '34' }, { label: 'Đã duyệt', value: '94' }],
    rows: [
      ['HS-001', 'Nguyễn Văn An', 'THPT Nguyễn Huệ', '1', 'Chờ duyệt'],
      ['HS-002', 'Trần Thị Bình', 'THPT Lê Hồng Phong', '2', 'Đã duyệt'],
      ['HS-003', 'Lê Minh Châu', 'THPT Nguyễn Huệ', '1', 'Cần bổ sung'],
      ['HS-004', 'Phạm Quốc Dũng', 'THPT Lê Hồng Phong', '3', 'Đã duyệt']
    ]
  },
  'district-admin-accounts': {
    searchPlaceholder: 'Tìm theo tên hoặc email',
    action: 'Thêm tài khoản',
    columns: ['Mã tài khoản', 'Họ và tên', 'Vai trò', 'Email', 'Trạng thái'],
    stats: [{ label: 'Tài khoản', value: '42' }, { label: 'Đang hoạt động', value: '39' }, { label: 'Đã khóa', value: '3' }],
    rows: [
      ['TK-001', 'Nguyễn Minh Hà', 'Admin huyện', 'ha@example.com', 'Hoạt động'],
      ['TK-002', 'Trần Quốc Anh', 'Admin phòng', 'anh@example.com', 'Hoạt động'],
      ['TK-003', 'Lê Thu Trang', 'Admin trường', 'trang@example.com', 'Hoạt động'],
      ['TK-004', 'Phạm Văn Nam', 'Admin trường', 'nam@example.com', 'Đã khóa']
    ]
  },
  'district-admin-reports': {
    searchPlaceholder: 'Tìm theo tên báo cáo',
    action: 'Tạo báo cáo',
    columns: ['Mã báo cáo', 'Tên báo cáo', 'Kỳ dữ liệu', 'Người tạo', 'Trạng thái'],
    stats: [{ label: 'Báo cáo', value: '18' }, { label: 'Đã xuất', value: '14' }, { label: 'Đang xử lý', value: '4' }],
    rows: [
      ['BC-001', 'Tổng hợp hồ sơ tuyển sinh', 'Tháng 6/2026', 'Admin huyện', 'Đã xuất'],
      ['BC-002', 'Thống kê tỷ lệ trúng tuyển', 'Tháng 6/2026', 'Admin huyện', 'Đã xuất'],
      ['BC-003', 'Báo cáo phân bổ chỉ tiêu', 'Năm 2026', 'Phòng GD&ĐT', 'Đang xử lý']
    ]
  }
}

const currentPageConfig = computed(() => pageConfigs[String(route.name)] ?? pageConfigs['district-admin-schools']!)
const searchPlaceholder = computed(() => currentPageConfig.value.searchPlaceholder)
const primaryActionLabel = computed(() => currentPageConfig.value.action)
const tableColumns = computed(() => currentPageConfig.value.columns)
const pageStats = computed(() => currentPageConfig.value.stats)
const filteredRows = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return currentPageConfig.value.rows
  return currentPageConfig.value.rows.filter(row => row.some(value => value.toLowerCase().includes(query)))
})

const statusVariant = (status: string): 'success' | 'warning' | 'info' | 'error' | 'brand' => {
  if (status.includes('Hoạt động') || status.includes('Đã duyệt') || status.includes('Đã xuất')) return 'success'
  if (status.includes('bổ sung') || status.includes('cập nhật') || status.includes('mở') || status.includes('đang')) return 'warning'
  if (status.includes('Khóa') || status.includes('đóng') || status.includes('Từ chối')) return 'error'
  return 'info'
}

const handlePrimaryAction = () => {
  // Kept as a visible UI action for each admin page until role-specific APIs are connected.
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