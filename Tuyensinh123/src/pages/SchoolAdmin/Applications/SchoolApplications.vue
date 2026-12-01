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
            <option v-for="className in availableClasses" :key="className" :value="className">{{ className }}</option>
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
                <td><code>{{ app.applicationNo }}</code></td>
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
            <h2 id="application-detail-title">{{ selectedApplication.applicationNo }}</h2>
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
import { ref, computed, watch, onMounted } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import { schoolAdminApi, type SchoolApplication } from '@/services/api'
import { useToast } from '@/composables/useToast'

interface Application {
  id: string
  applicationNo: string
  student: string
  dob: string
  wish: string
  class: string
  submitted: string
  status: string
  statusClass: string
}

const applications = ref<Application[]>([])

const searchQuery = ref('')
const statusFilter = ref('')
const wishFilter = ref('')
const classFilter = ref('')
const availableClasses = ref<string[]>([])
const selectedApps = ref<string[]>([])
const selectAll = ref(false)
const selectedApplication = ref<Application | null>(null)
const currentPage = ref(1)
const pageSize = 10
const toast = useToast()

const formatDate = (value?: string | null) => value
  ? new Date(value).toLocaleDateString('vi-VN')
  : '—'

const toViewApplication = (application: SchoolApplication): Application => {
  const statusByCode: Record<string, { label: string; className: string }> = {
    submitted: { label: 'Chờ duyệt', className: 'pending' },
    under_review: { label: 'Chờ duyệt', className: 'pending' },
    approved: { label: 'Đã duyệt', className: 'approved' },
    needs_correction: { label: 'Cần bổ sung', className: 'supplement' },
    rejected: { label: 'Từ chối', className: 'rejected' },
  }
  const status = statusByCode[application.status] ?? { label: application.status, className: 'pending' }
  return {
    id: application.id,
    applicationNo: application.application_no,
    student: application.student_name,
    dob: formatDate(application.date_of_birth),
    wish: String(application.wish),
    class: application.current_class_name ?? '',
    submitted: formatDate(application.submitted_at),
    status: status.label,
    statusClass: status.className,
  }
}

const errorMessage = (error: unknown) => {
  const response = error as { response?: { data?: { message?: string; error?: string } } }
  return response.response?.data?.message ?? response.response?.data?.error ?? 'Vui lòng thử lại sau.'
}

const loadApplications = async () => {
  try {
    applications.value = (await schoolAdminApi.listApplications()).map(toViewApplication)
  } catch (error) {
    toast.error('Không thể tải hồ sơ', errorMessage(error))
  }
}

onMounted(async () => {
  await loadApplications()
  try {
    const classes = await schoolAdminApi.listClasses()
    availableClasses.value = classes.map(item => item.class_name)
  } catch (error) {
    toast.error('Không thể tải danh sách lớp', errorMessage(error))
  }
})

const filteredApps = computed(() => {
  return applications.value.filter(app => {
    const matchesSearch = app.student.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         app.applicationNo.toLowerCase().includes(searchQuery.value.toLowerCase())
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
  schoolAdminApi.getApplication(app.id)
    .then(application => { selectedApplication.value = toViewApplication(application) })
    .catch(error => toast.error('Không thể tải chi tiết hồ sơ', errorMessage(error)))
}

const closeDetail = () => {
  selectedApplication.value = null
}

const approveAndClose = async () => {
  if (selectedApplication.value && await updateStatus(selectedApplication.value, 'approved')) closeDetail()
}

const updateStatus = async (app: Application, status: 'approved' | 'supplement' | 'rejected') => {
  try {
    const updated = await schoolAdminApi.updateApplicationStatus(app.id, { status })
    const view = toViewApplication(updated)
    Object.assign(app, view)
    if (selectedApplication.value?.id === app.id) selectedApplication.value = view
    return true
  } catch (error) {
    toast.error('Không thể cập nhật hồ sơ', errorMessage(error))
    return false
  }
}

const approve = (app: Application) => updateStatus(app, 'approved')

const requestSupplement = (app: Application) => updateStatus(app, 'supplement')

const reject = (app: Application) => {
  if (confirm(`Từ chối hồ sơ ${app.student}?`)) updateStatus(app, 'rejected')
}

const bulkUpdate = async (status: 'approved' | 'rejected') => {
  const ids = selectedApps.value.filter(id =>
    applications.value.some(app => app.id === id && app.statusClass === 'pending')
  )
  if (ids.length === 0) {
    toast.info('Không có hồ sơ chờ duyệt được chọn')
    return
  }
  try {
    const result = await schoolAdminApi.bulkUpdateApplicationStatus({ application_ids: ids, status })
    await loadApplications()
    selectedApps.value = []
    selectAll.value = false
    toast.success('Đã cập nhật hồ sơ', `${result.updated} hồ sơ đã được cập nhật.`)
  } catch (error) {
    toast.error('Không thể cập nhật hồ sơ', errorMessage(error))
  }
}

const bulkApprove = () => bulkUpdate('approved')

const bulkReject = () => {
  if (confirm(`Từ chối ${selectedApps.value.length} hồ sơ?`)) bulkUpdate('rejected')
}

const clearSelection = () => {
  selectedApps.value = []
  selectAll.value = false
}

const exportData = () => {
  const header = ['Mã hồ sơ', 'Học sinh', 'Ngày sinh', 'Nguyện vọng', 'Lớp', 'Ngày nộp', 'Trạng thái']
  const rows = filteredApps.value.map(app => [app.applicationNo, app.student, app.dob, app.wish, app.class, app.submitted, app.status])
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