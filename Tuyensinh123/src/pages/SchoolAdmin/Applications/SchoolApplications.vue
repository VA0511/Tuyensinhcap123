<template>
  <PageLayout title="Hồ sơ đăng ký" subtitle="Quản lý và duyệt hồ sơ tuyển sinh của trường">
    <div class="school-applications">
      <div class="header-actions">
        <button class="btn-primary" @click="exportData">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>
          Xuất Excel
        </button>
      </div>

      <section class="filter-bar">
        <div class="search-box">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input type="text" v-model="searchQuery" placeholder="Tìm kiếm học sinh, mã hồ sơ..." />
        </div>
        <div class="filter-group">
          <select v-model="statusFilter" class="filter-select">
            <option value="">Tất cả trạng thái</option>
            <option value="pending">Chờ duyệt</option>
            <option value="approved">Đã duyệt</option>
            <option value="supplement">Cần bổ sung</option>
            <option value="rejected">Từ chối</option>
          </select>
          <select v-model="wishFilter" class="filter-select">
            <option value="">Tất cả nguyện vọng</option>
            <option value="1">Nguyện vọng 1</option>
            <option value="2">Nguyện vọng 2</option>
            <option value="3">Nguyện vọng 3</option>
          </select>
          <select v-model="classFilter" class="filter-select">
            <option value="">Tất cả lớp</option>
            <option value="10A1">10A1</option>
            <option value="10A2">10A2</option>
            <option value="10A3">10A3</option>
            <option value="10A4">10A4</option>
          </select>
        </div>
      </section>

      <section class="stats-summary">
        <div class="stat-mini" v-for="stat in summaryStats" :key="stat.label">
          <span class="stat-mini-value" :style="{ color: stat.color }">{{ stat.value }}</span>
          <span class="stat-mini-label">{{ stat.label }}</span>
        </div>
      </section>

      <section class="table-section">
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th><input type="checkbox" v-model="selectAll" @change="toggleSelectAll" /></th>
                <th>Mã hồ sơ</th>
                <th>Học sinh</th>
                <th>Ngày sinh</th>
                <th>Nguyện vọng</th>
                <th>Lớp đăng ký</th>
                <th>Ngày nộp</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="app in paginatedApps" :key="app.id" :class="{ selected: selectedApps.includes(app.id) }">
                <td><input type="checkbox" v-model="selectedApps" :value="app.id" /></td>
                <td><code>{{ app.id }}</code></td>
                <td>{{ app.student }}</td>
                <td>{{ app.dob }}</td>
                <td><span class="wish-badge">{{ app.wish }}</span></td>
                <td>{{ app.class }}</td>
                <td>{{ app.submitted }}</td>
                <td><span class="status-badge" :class="app.statusClass">{{ app.status }}</span></td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="viewDetail(app)" title="Xem chi tiết">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
                    </button>
                    <button v-if="app.status === 'Chờ duyệt'" class="btn-icon success" @click="approve(app)" title="Duyệt">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"></polyline></svg>
                    </button>
                    <button v-if="app.status === 'Chờ duyệt'" class="btn-icon warning" @click="requestSupplement(app)" title="Yêu cầu bổ sung">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><line x1="12" y1="8" x2="12" y2="12"></line><line x1="12" y1="16" x2="12.01" y2="16"></line></svg>
                    </button>
                    <button v-if="app.status === 'Chờ duyệt'" class="btn-icon danger" @click="reject(app)" title="Từ chối">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="bulk-actions" v-if="selectedApps.length > 0">
          <span>{{ selectedApps.length }} hồ sơ được chọn</span>
          <div class="bulk-buttons">
            <button class="btn-secondary" @click="bulkApprove">Duyệt tất cả</button>
            <button class="btn-secondary" @click="bulkReject">Từ chối tất cả</button>
            <button class="btn-secondary" @click="clearSelection">Bỏ chọn</button>
          </div>
        </div>

        <div class="pagination">
          <button class="page-btn" :disabled="currentPage === 1" @click="currentPage--">Trước</button>
          <span class="page-info">Trang {{ currentPage }} / {{ totalPages }}</span>
          <button class="page-btn" :disabled="currentPage === totalPages" @click="currentPage++">Sau</button>
        </div>
      </section>
    </div>
  </PageLayout>

  <Teleport to="body">
    <div v-if="selectedApplication" class="application-modal__overlay" role="presentation" @click.self="closeDetail">
      <section class="application-modal" role="dialog" aria-modal="true" aria-labelledby="application-detail-title">
        <div class="application-modal__header">
          <div>
            <p class="application-modal__eyebrow">Chi tiết hồ sơ</p>
            <h2 id="application-detail-title">{{ selectedApplication.id }}</h2>
          </div>
          <button type="button" class="application-modal__close" aria-label="Đóng" @click="closeDetail">×</button>
        </div>
        <dl class="application-modal__grid">
          <div><dt>Học sinh</dt><dd>{{ selectedApplication.student }}</dd></div>
          <div><dt>Ngày sinh</dt><dd>{{ selectedApplication.dob }}</dd></div>
          <div><dt>Nguyện vọng</dt><dd>{{ selectedApplication.wish }}</dd></div>
          <div><dt>Lớp đăng ký</dt><dd>{{ selectedApplication.class }}</dd></div>
          <div><dt>Ngày nộp</dt><dd>{{ selectedApplication.submitted }}</dd></div>
          <div><dt>Trạng thái</dt><dd>{{ selectedApplication.status }}</dd></div>
        </dl>
        <div class="application-modal__actions">
          <button type="button" class="btn-secondary" @click="closeDetail">Đóng</button>
          <button v-if="selectedApplication.status === 'Chờ duyệt'" type="button" class="btn-primary" @click="approveAndClose">Duyệt hồ sơ</button>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'

interface Application {
  id: string
  student: string
  dob: string
  wish: string
  class: string
  submitted: string
  status: string
  statusClass: string
}

const applications = ref<Application[]>([
  { id: 'HS-2026-001', student: 'Nguyễn Văn A', dob: '12/05/2014', wish: '1', class: '10A1', submitted: '20/05/2026', status: 'Chờ duyệt', statusClass: 'pending' },
  { id: 'HS-2026-002', student: 'Trần Thị B', dob: '25/08/2014', wish: '1', class: '10A1', submitted: '18/05/2026', status: 'Đã duyệt', statusClass: 'approved' },
  { id: 'HS-2026-003', student: 'Lê Văn C', dob: '03/11/2014', wish: '2', class: '10A2', submitted: '19/05/2026', status: 'Cần bổ sung', statusClass: 'supplement' },
  { id: 'HS-2026-004', student: 'Phạm Thị D', dob: '17/02/2014', wish: '1', class: '10A3', submitted: '15/05/2026', status: 'Đã duyệt', statusClass: 'approved' },
  { id: 'HS-2026-005', student: 'Hoàng Văn E', dob: '09/07/2014', wish: '3', class: '10A4', submitted: '21/05/2026', status: 'Từ chối', statusClass: 'rejected' },
  { id: 'HS-2026-006', student: 'Vũ Thị F', dob: '30/01/2014', wish: '1', class: '10A1', submitted: '22/05/2026', status: 'Chờ duyệt', statusClass: 'pending' },
  { id: 'HS-2026-007', student: 'Đặng Văn G', dob: '14/04/2014', wish: '2', class: '10A2', submitted: '23/05/2026', status: 'Chờ duyệt', statusClass: 'pending' },
  { id: 'HS-2026-008', student: 'Bùi Thị H', dob: '22/09/2014', wish: '1', class: '10A3', submitted: '24/05/2026', status: 'Đã duyệt', statusClass: 'approved' },
])

const searchQuery = ref('')
const statusFilter = ref('')
const wishFilter = ref('')
const classFilter = ref('')
const selectedApps = ref<string[]>([])
const selectAll = ref(false)
const selectedApplication = ref<Application | null>(null)
const currentPage = ref(1)
const pageSize = 10

const filteredApps = computed(() => {
  return applications.value.filter(app => {
    const matchesSearch = app.student.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         app.id.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesStatus = !statusFilter.value || app.statusClass === statusFilter.value
    const matchesWish = !wishFilter.value || app.wish === wishFilter.value
    const matchesClass = !classFilter.value || app.class === classFilter.value
    return matchesSearch && matchesStatus && matchesWish && matchesClass
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredApps.value.length / pageSize)))

const paginatedApps = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredApps.value.slice(start, start + pageSize)
})

watch([searchQuery, statusFilter, wishFilter, classFilter], () => {
  currentPage.value = 1
})

const summaryStats = computed(() => [
  { label: 'Tổng hồ sơ', value: applications.value.length, color: '#3b82f6' },
  { label: 'Chờ duyệt', value: applications.value.filter(a => a.status === 'Chờ duyệt').length, color: '#f59e0b' },
  { label: 'Đã duyệt', value: applications.value.filter(a => a.status === 'Đã duyệt').length, color: '#10b981' },
  { label: 'Cần bổ sung', value: applications.value.filter(a => a.status === 'Cần bổ sung').length, color: '#f97316' },
  { label: 'Từ chối', value: applications.value.filter(a => a.status === 'Từ chối').length, color: '#ef4444' },
])

const toggleSelectAll = () => {
  if (selectAll.value) {
    selectedApps.value = paginatedApps.value.map(a => a.id)
  } else {
    selectedApps.value = []
  }
}

const viewDetail = (app: Application) => {
  selectedApplication.value = app
}

const closeDetail = () => {
  selectedApplication.value = null
}

const approveAndClose = () => {
  if (selectedApplication.value) approve(selectedApplication.value)
  closeDetail()
}

const approve = (app: Application) => {
  app.status = 'Đã duyệt'
  app.statusClass = 'approved'
}

const requestSupplement = (app: Application) => {
  app.status = 'Cần bổ sung'
  app.statusClass = 'supplement'
}

const reject = (app: Application) => {
  if (confirm(`Từ chối hồ sơ ${app.student}?`)) {
    app.status = 'Từ chối'
    app.statusClass = 'rejected'
  }
}

const bulkApprove = () => {
  selectedApps.value.forEach(id => {
    const app = applications.value.find(a => a.id === id)
    if (app && app.status === 'Chờ duyệt') {
      app.status = 'Đã duyệt'
      app.statusClass = 'approved'
    }
  })
  selectedApps.value = []
  selectAll.value = false
}

const bulkReject = () => {
  if (confirm(`Từ chối ${selectedApps.value.length} hồ sơ?`)) {
    selectedApps.value.forEach(id => {
      const app = applications.value.find(a => a.id === id)
      if (app && app.status === 'Chờ duyệt') {
        app.status = 'Từ chối'
        app.statusClass = 'rejected'
      }
    })
    selectedApps.value = []
    selectAll.value = false
  }
}

const clearSelection = () => {
  selectedApps.value = []
  selectAll.value = false
}

const exportData = () => {
  const header = ['Mã hồ sơ', 'Học sinh', 'Ngày sinh', 'Nguyện vọng', 'Lớp', 'Ngày nộp', 'Trạng thái']
  const rows = filteredApps.value.map(app => [app.id, app.student, app.dob, app.wish, app.class, app.submitted, app.status])
  const csv = [header, ...rows]
    .map(row => row.map(value => `"${String(value).replaceAll('"', '""')}"`).join(','))
    .join('\r\n')
  const blob = new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'ho-so-tuyen-sinh.csv'
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
@import './SchoolApplications.css';

.school-applications {
  animation: fadeSlideUp var(--duration-slow) var(--ease-out) both;
}

.filter-bar,
.stats-summary,
.table-section {
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
}

.search-box,
.filter-select,
.stats-summary,
.table-section {
  border-radius: var(--radius-lg);
}

.search-box input,
.filter-select {
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
}

.stat-mini-value {
  font-size: var(--text-xl);
  line-height: 1.25;
}

.stat-mini-label,
.status-badge,
.wish-badge,
.page-info {
  font-size: 12px;
  line-height: 18px;
}

.data-table {
  font-size: 14px;
  line-height: 20px;
}

.data-table th {
  font-size: 12px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.header-actions,
.btn-primary,
.btn-secondary,
.page-btn,
.btn-icon {
  min-height: 44px;
}

.application-modal__overlay {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: grid;
  place-items: center;
  padding: var(--space-5);
  background: var(--color-bg-overlay);
  backdrop-filter: blur(4px);
}

.application-modal {
  width: min(560px, 100%);
  overflow: hidden;
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-2xl);
}

.application-modal__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border-primary);
}

.application-modal__eyebrow {
  margin: 0 0 4px;
  font-size: 12px;
  color: var(--color-brand-700);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.application-modal__header h2 {
  margin: 0;
  font-size: 20px;
  line-height: 28px;
}

.application-modal__close {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-lg);
  color: var(--color-text-secondary);
  font-size: 24px;
  line-height: 1;
}

.application-modal__close:hover {
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
}

.application-modal__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
  margin: 0;
  padding: var(--space-6);
}

.application-modal__grid div {
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-lg);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
}

.application-modal__grid dt {
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-tertiary);
}

.application-modal__grid dd {
  margin: 4px 0 0;
  font-size: 14px;
  line-height: 20px;
  color: var(--color-text-primary);
  font-weight: 600;
}

.application-modal__actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
  padding: var(--space-4) var(--space-6);
  border-top: 1px solid var(--color-border-primary);
}

@media (max-width: 640px) {
  .application-modal__grid {
    grid-template-columns: 1fr;
  }
}

@keyframes fadeSlideUp {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>