<template>
  <PageLayout title="Phân bổ chỉ tiêu" subtitle="Cấu hình và phân bổ chỉ tiêu cho các trường học trong tỉnh">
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
            <option v-for="exam in examOptions" :key="exam.id" :value="exam.id">{{ exam.name }}</option>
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
                <th>Đã sử dụng</th>
                <th>Còn lại</th>
                <th>Tỷ lệ điền</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="quota in paginatedQuotas" :key="quota.id">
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
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import { provinceAdminApi, type ProvinceAdminQuota } from '@/services/api'
import { useToast } from '@/composables/useToast'

interface Quota {
  id: string
  examId: string
  schoolId: string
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

const toast = useToast()
const schools = ref<Array<{ id: string; name: string }>>([])
const quotas = ref<Quota[]>([])
const examOptions = computed(() => [...new Map(quotas.value.map(quota => [quota.examId, { id: quota.examId, name: quota.exam }])).values()])

const mapQuota = (quota: ProvinceAdminQuota): Quota => {
  const fillRate = quota.allocated_seats > 0
    ? Math.min(100, Math.round(quota.used_seats / quota.allocated_seats * 100))
    : 0
  const status = fillRate >= 100 ? 'full' : 'open'
  return {
    id: quota.id, examId: quota.exam_id, schoolId: quota.school_id,
    schoolCode: quota.school_code, schoolName: quota.school_name, exam: quota.exam_name,
    level: quota.school_type, allocated: quota.allocated_seats, registered: quota.used_seats,
    remaining: Math.max(0, quota.allocated_seats - quota.used_seats), fillRate,
    fillColor: fillRate >= 90 ? '#ef4444' : fillRate >= 70 ? '#f59e0b' : '#3b82f6',
    status, statusLabel: status === 'full' ? 'Đã đủ chỉ tiêu' : 'Còn chỉ tiêu',
  }
}

const searchQuery = ref('')
const examFilter = ref('')
const schoolFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const filteredQuotas = computed(() => {
  return quotas.value.filter(q => {
    const matchesSearch = q.schoolName.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         q.schoolCode.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesExam = !examFilter.value || q.examId === examFilter.value
    const matchesSchool = !schoolFilter.value || q.schoolId === schoolFilter.value
    return matchesSearch && matchesExam && matchesSchool
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredQuotas.value.length / pageSize)))
const paginatedQuotas = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredQuotas.value.slice(start, start + pageSize)
})

const totalQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.allocated, 0))
const allocatedQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.registered, 0))
const remainingQuota = computed(() => quotas.value.reduce((sum, q) => sum + q.remaining, 0))
const schoolsWithQuota = computed(() => new Set(quotas.value.map(q => q.schoolCode)).size)

watch([searchQuery, examFilter, schoolFilter], () => {
  currentPage.value = 1
})

onMounted(async () => {
  try {
    quotas.value = (await provinceAdminApi.listQuotas()).map(mapQuota)
    schools.value = [...new Map(quotas.value.map(quota => [quota.schoolId, { id: quota.schoolId, name: quota.schoolName }])).values()]
  } catch {
    toast.error('Không thể tải chỉ tiêu tuyển sinh', 'Vui lòng thử lại sau.')
  }
})

const openImportModal = () => toast.info('Chưa hỗ trợ nhập Excel', 'API nhập chỉ tiêu chưa được cung cấp.')
const openCreateModal = () => toast.info('Chưa hỗ trợ tạo chỉ tiêu', 'API cập nhật chỉ tiêu chưa được cung cấp.')
const editQuota = (quota: Quota) => toast.info('Chưa hỗ trợ chỉnh sửa chỉ tiêu', `${quota.schoolName} · ${quota.exam}`)
const viewHistory = (quota: Quota) => toast.info('Chưa có lịch sử chỉ tiêu', quota.schoolName)
</script>

<style scoped>
@import './ProvinceQuotas.css';
</style>