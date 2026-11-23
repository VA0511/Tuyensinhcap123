<template>
  <div class="province-admin-layout">
    <SidebarProvinceAd />
    <main class="province-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Sở GD&ĐT</p>
          <h1>Phân bổ chỉ tiêu tuyển sinh</h1>
          <p class="page-description">Cấu hình và phân bổ chỉ tiêu cho các trường học trong tỉnh</p>
        </div>
        <div class="header-actions">
          <button class="btn-primary" @click="openImportModal">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="17 8 12 3 7 8"></polyline><line x1="12" y1="3" x2="12" y2="15"></line></svg>
            Nhập từ Excel
          </button>
          <button class="btn-primary" @click="openCreateModal">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
            Thêm chỉ tiêu
          </button>
        </div>
      </header>

      <section class="filter-bar">
        <div class="search-box">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input type="text" v-model="searchQuery" placeholder="Tìm kiếm trường, mã trường..." />
        </div>
        <div class="filter-group">
          <select v-model="examFilter" class="filter-select">
            <option value="">Tất cả kỳ thi</option>
            <option value="main">Kỳ thi chính (10/06)</option>
            <option value="supplement">Kỳ thi bổ sung (15/07)</option>
            <option value="review">Xét tuyển thẳng</option>
          </select>
          <select v-model="schoolFilter" class="filter-select">
            <option value="">Tất cả trường</option>
            <option v-for="s in schools" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>
      </section>

      <section class="quota-summary">
        <div class="summary-card total">
          <div class="summary-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="summary-content">
            <p class="summary-value">{{ totalQuota.toLocaleString() }}</p>
            <p class="summary-label">Tổng chỉ tiêu tỉnh</p>
          </div>
        </div>
        <div class="summary-card allocated">
          <div class="summary-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path><polyline points="22 4 12 14.01 9 11.01"></polyline></svg>
          </div>
          <div class="summary-content">
            <p class="summary-value">{{ allocatedQuota.toLocaleString() }}</p>
            <p class="summary-label">Đã phân bổ</p>
          </div>
        </div>
        <div class="summary-card remaining">
          <div class="summary-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><line x1="12" y1="8" x2="12" y2="12"></line><line x1="12" y1="16" x2="12.01" y2="16"></line></svg>
          </div>
          <div class="summary-content">
            <p class="summary-value">{{ remainingQuota.toLocaleString() }}</p>
            <p class="summary-label">Chỉ tiêu còn lại</p>
          </div>
        </div>
        <div class="summary-card schools">
          <div class="summary-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
          </div>
          <div class="summary-content">
            <p class="summary-value">{{ schoolsWithQuota }}</p>
            <p class="summary-label">Trường có chỉ tiêu</p>
          </div>
        </div>
      </section>

      <section class="table-section">
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã trường</th>
                <th>Tên trường</th>
                <th>Kỳ thi</th>
                <th>Cấp học</th>
                <th>Chỉ tiêu phân bổ</th>
                <th>Đã đăng ký</th>
                <th>Còn lại</th>
                <th>Tỷ lệ điền</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="quota in filteredQuotas" :key="quota.id">
                <td><code>{{ quota.schoolCode }}</code></td>
                <td>{{ quota.schoolName }}</td>
                <td>{{ quota.exam }}</td>
                <td>{{ quota.level }}</td>
                <td>{{ quota.allocated }}</td>
                <td>{{ quota.registered }}</td>
                <td :class="{ 'text-danger': quota.remaining < 5 && quota.remaining >= 0, 'text-success': quota.remaining >= 5 }">{{ quota.remaining }}</td>
                <td>
                  <div class="fill-bar">
                    <div class="fill-progress" :style="{ width: quota.fillRate + '%', background: quota.fillColor }"></div>
                  </div>
                  <span class="fill-text">{{ quota.fillRate }}%</span>
                </td>
                <td><span class="status-badge" :class="quota.status">{{ quota.statusLabel }}</span></td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="editQuota(quota)" title="Chỉnh sửa chỉ tiêu">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                    </button>
                    <button class="btn-icon" @click="viewHistory(quota)" title="Lịch sử thay đổi">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><polyline points="12 6 12 12 16 14"></polyline></svg>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="pagination">
          <button class="page-btn" :disabled="currentPage === 1" @click="currentPage--">Trước</button>
          <span class="page-info">Trang {{ currentPage }} / {{ totalPages }}</span>
          <button class="page-btn" :disabled="currentPage === totalPages" @click="currentPage++">Sau</button>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import SidebarProvinceAd from '@/components/Sidebar/SidebarProvinceAd.vue'

interface Quota {
  id: number
  schoolCode: string
  schoolName: string
  exam: string
  level: string
  allocated: number
  registered: number
  remaining: number
  fillRate: number
  fillColor: string
  status: 'open' | 'full' | 'closed'
  statusLabel: string
}

const schools = ref([
  { id: 1, name: 'THPT Chuyên Phan Bội Châu' },
  { id: 2, name: 'THPT Hà Nội - Amsterdam' },
  { id: 3, name: 'THPT Chuyên Hà Nội' },
  { id: 4, name: 'THCS Lê Lợi' },
  { id: 5, name: 'THCS Trần Hưng Đạo' },
  { id: 6, name: 'THPT Nguyễn Huệ' },
  { id: 7, name: 'THCS Nguyễn Du' },
  { id: 8, name: 'Trường Tiểu học Chu Văn An' },
])

const quotas = ref<Quota[]>([
  { id: 1, schoolCode: 'THPT-001', schoolName: 'THPT Chuyên Phan Bội Châu', exam: 'Kỳ thi chính', level: 'Cấp 3 (THPT)', allocated: 200, registered: 185, remaining: 15, fillRate: 93, fillColor: '#f59e0b', status: 'open', statusLabel: 'Đang mở' },
  { id: 2, schoolCode: 'THPT-002', schoolName: 'THPT Hà Nội - Amsterdam', exam: 'Kỳ thi chính', level: 'Cấp 3 (THPT)', allocated: 180, registered: 172, remaining: 8, fillRate: 96, fillColor: '#ef4444', status: 'open', statusLabel: 'Đang mở' },
  { id: 3, schoolCode: 'THPT-003', schoolName: 'THPT Chuyên Hà Nội', exam: 'Kỳ thi chính', level: 'Cấp 3 (THPT)', allocated: 220, registered: 156, remaining: 64, fillRate: 71, fillColor: '#3b82f6', status: 'open', statusLabel: 'Đang mở' },
  { id: 4, schoolCode: 'THCS-001', schoolName: 'THCS Lê Lợi', exam: 'Kỳ thi chính', level: 'Cấp 2 (THCS)', allocated: 300, registered: 245, remaining: 55, fillRate: 82, fillColor: '#10b981', status: 'open', statusLabel: 'Đang mở' },
  { id: 5, schoolCode: 'THCS-002', schoolName: 'THCS Trần Hưng Đạo', exam: 'Kỳ thi chính', level: 'Cấp 2 (THCS)', allocated: 280, registered: 198, remaining: 82, fillRate: 71, fillColor: '#3b82f6', status: 'open', statusLabel: 'Đang mở' },
  { id: 6, schoolCode: 'THPT-004', schoolName: 'THPT Nguyễn Huệ', exam: 'Kỳ thi chính', level: 'Cấp 3 (THPT)', allocated: 250, registered: 250, remaining: 0, fillRate: 100, fillColor: '#ef4444', status: 'full', statusLabel: 'Đã đầy' },
  { id: 7, schoolCode: 'THPT-001', schoolName: 'THPT Chuyên Phan Bội Châu', exam: 'Kỳ thi bổ sung', level: 'Cấp 3 (THPT)', allocated: 30, registered: 12, remaining: 18, fillRate: 40, fillColor: '#3b82f6', status: 'open', statusLabel: 'Đang mở' },
  { id: 8, schoolCode: 'THCS-001', schoolName: 'THCS Lê Lợi', exam: 'Kỳ thi bổ sung', level: 'Cấp 2 (THCS)', allocated: 50, registered: 8, remaining: 42, fillRate: 16, fillColor: '#3b82f6', status: 'open', statusLabel: 'Đang mở' },
])

const searchQuery = ref('')
const examFilter = ref('')
const schoolFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const filteredQuotas = computed(() => {
  return quotas.value.filter(q => {
    const matchesSearch = q.schoolName.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         q.schoolCode.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesExam = !examFilter.value || q.exam.includes(examFilter.value === 'main' ? 'chính' : examFilter.value === 'supplement' ? 'bổ sung' : 'Xét tuyển')
    const matchesSchool = !schoolFilter.value || q.schoolName === schools.value.find(s => s.id === Number(schoolFilter.value))?.name
    return matchesSearch && matchesExam && matchesSchool
  })
})

const totalPages = computed(() => Math.ceil(filteredQuotas.value.length / pageSize))

const totalQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.allocated, 0))
const allocatedQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.registered, 0))
const remainingQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.remaining, 0))
const schoolsWithQuota = computed(() => new Set(quotas.value.map(q => q.schoolCode)).size)

const openImportModal = () => alert('Mở modal nhập Excel')
const openCreateModal = () => alert('Mở modal thêm chỉ tiêu')
const editQuota = (quota: Quota) => alert(`Chỉnh sửa chỉ tiêu: ${quota.schoolName} - ${quota.exam}`)
const viewHistory = (quota: Quota) => alert(`Lịch sử thay đổi: ${quota.schoolName}`)
</script>

<style scoped>
@import './ProvinceQuotas.css';
</style>