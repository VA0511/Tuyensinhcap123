<template>
  <div class="school-admin-layout">
    <SidebarSchoolAd />
    <main class="school-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Trường</p>
          <h1>Hồ sơ đăng ký</h1>
          <p class="page-description">Quản lý và duyệt hồ sơ tuyển sinh của trường</p>
        </div>
        <div class="header-actions">
          <button class="btn-primary" @click="exportData">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>
            Xuất Excel
          </button>
        </div>
      </header>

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
              <tr v-for="app in filteredApps" :key="app.id" :class="{ selected: selectedApps.includes(app.id) }">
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
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import SidebarSchoolAd from '@/components/Sidebar/SidebarSchoolAd.vue'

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
const currentPage = ref(1)
const pageSize = 10

const filteredApps = computed(() => {
  return applications.value.filter(app => {
    const matchesSearch = app.student.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         app.id.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesStatus = !statusFilter.value || app.status === statusFilter.value
    const matchesWish = !wishFilter.value || app.wish === wishFilter.value
    const matchesClass = !classFilter.value || app.class === classFilter.value
    return matchesSearch && matchesStatus && matchesWish && matchesClass
  })
})

const totalPages = computed(() => Math.ceil(filteredApps.value.length / pageSize))

const paginatedApps = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredApps.value.slice(start, start + pageSize)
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
  alert(`Xem chi tiết: ${app.id} - ${app.student}`)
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
  alert('Xuất dữ liệu ra Excel')
}
</script>

<style scoped>
@import './SchoolApplications.css';
</style>