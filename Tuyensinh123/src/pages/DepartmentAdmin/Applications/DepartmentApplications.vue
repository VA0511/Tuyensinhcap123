<template>
  <div class="department-admin-layout">
    <SidebarDepartmentAd />
    <main class="department-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Phòng GD&ĐT</p>
          <h1>Hồ sơ học sinh</h1>
          <p class="page-description">Kiểm tra và xử lý hồ sơ tuyển sinh trong phạm vi quản lý</p>
        </div>
      </header>

      <section class="filter-bar">
        <div class="search-box">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input type="text" v-model="searchQuery" placeholder="Tìm kiếm học sinh, mã hồ sơ, trường..." />
        </div>
        <div class="filter-group">
          <select v-model="schoolFilter" class="filter-select">
            <option value="">Tất cả trường</option>
            <option v-for="s in schools" :key="s" :value="s">{{ s }}</option>
          </select>
          <select v-model="statusFilter" class="filter-select">
            <option value="">Tất cả trạng thái</option>
            <option value="pending">Chờ duyệt</option>
            <option value="approved">Đã duyệt</option>
            <option value="review">Cần rà soát</option>
            <option value="rejected">Từ chối</option>
          </select>
        </div>
      </section>

      <section class="table-section">
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã hồ sơ</th>
                <th>Học sinh</th>
                <th>Trường</th>
                <th>Nguyện vọng</th>
                <th>Trạng thái trường</th>
                <th>Trạng thái phòng</th>
                <th>Ngày nộp</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="app in filteredApps" :key="app.id">
                <td><code>{{ app.id }}</code></td>
                <td>{{ app.student }}</td>
                <td>{{ app.school }}</td>
                <td><span class="wish-badge">{{ app.wish }}</span></td>
                <td><span class="status-badge" :class="app.schoolStatusClass">{{ app.schoolStatus }}</span></td>
                <td><span class="status-badge" :class="app.deptStatusClass">{{ app.deptStatus }}</span></td>
                <td>{{ app.submitted }}</td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="viewDetail(app)" title="Xem chi tiết">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
                    </button>
                    <button v-if="app.deptStatus === 'Chờ rà soát'" class="btn-icon success" @click="approve(app)" title="Duyệt">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"></polyline></svg>
                    </button>
                    <button v-if="app.deptStatus === 'Chờ rà soát'" class="btn-icon warning" @click="requestReview(app)" title="Yêu cầu rà soát lại">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"></path><path d="M3 3v5h5"></path><path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"></path><path d="M21 16v-5h-5"></path></svg>
                    </button>
                    <button v-if="app.deptStatus === 'Chờ rà soát'" class="btn-icon danger" @click="reject(app)" title="Từ chối">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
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
import SidebarDepartmentAd from '@/components/Sidebar/SidebarDepartmentAd.vue'

interface Application {
  id: string
  student: string
  school: string
  wish: string
  schoolStatus: string
  schoolStatusClass: string
  deptStatus: string
  deptStatusClass: string
  submitted: string
}

const schools = ref([
  'THPT Chuyên A',
  'THPT B',
  'THCS C',
  'THPT D',
  'THCS E',
  'THPT F',
  'THCS G',
  'THPT H',
])

const applications = ref<Application[]>([
  { id: 'HS-2026-045', student: 'Nguyễn Văn X', school: 'THPT Chuyên A', wish: '1', schoolStatus: 'Đã duyệt', schoolStatusClass: 'approved', deptStatus: 'Chờ rà soát', deptStatusClass: 'pending', submitted: '24/05/2026' },
  { id: 'HS-2026-052', student: 'Trần Thị Y', school: 'THPT B', wish: '1', schoolStatus: 'Đã duyệt', schoolStatusClass: 'approved', deptStatus: 'Chờ rà soát', deptStatusClass: 'pending', submitted: '24/05/2026' },
  { id: 'HS-2026-067', student: 'Lê Văn Z', school: 'THCS C', wish: '2', schoolStatus: 'Đã duyệt', schoolStatusClass: 'approved', deptStatus: 'Đã duyệt', deptStatusClass: 'approved', submitted: '23/05/2026' },
  { id: 'HS-2026-071', student: 'Phạm Thị T', school: 'THPT D', wish: '1', schoolStatus: 'Cần bổ sung', schoolStatusClass: 'supplement', deptStatus: 'Chờ rà soát', deptStatusClass: 'pending', submitted: '23/05/2026' },
  { id: 'HS-2026-089', student: 'Hoàng Văn U', school: 'THCS E', wish: '1', schoolStatus: 'Đã duyệt', schoolStatusClass: 'approved', deptStatus: 'Từ chối', deptStatusClass: 'rejected', submitted: '22/05/2026' },
  { id: 'HS-2026-095', student: 'Ngô Thị V', school: 'THPT F', wish: '3', schoolStatus: 'Đã duyệt', schoolStatusClass: 'approved', deptStatus: 'Chờ rà soát', deptStatusClass: 'pending', submitted: '25/05/2026' },
])

const searchQuery = ref('')
const schoolFilter = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const filteredApps = computed(() => {
  return applications.value.filter(app => {
    const matchesSearch = app.student.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         app.id.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         app.school.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesSchool = !schoolFilter.value || app.school === schoolFilter.value
    const matchesStatus = !statusFilter.value || app.deptStatus === statusFilter.value
    return matchesSearch && matchesSchool && matchesStatus
  })
})

const totalPages = computed(() => Math.ceil(filteredApps.value.length / pageSize))

const viewDetail = (app: Application) => {
  alert(`Xem chi tiết: ${app.id} - ${app.student}`)
}

const approve = (app: Application) => {
  app.deptStatus = 'Đã duyệt'
  app.deptStatusClass = 'approved'
}

const requestReview = (app: Application) => {
  app.deptStatus = 'Yêu cầu rà soát lại'
  app.deptStatusClass = 'supplement'
}

const reject = (app: Application) => {
  if (confirm(`Từ chối hồ sơ ${app.student}?`)) {
    app.deptStatus = 'Từ chối'
    app.deptStatusClass = 'rejected'
  }
}
</script>

<style scoped>
@import './DepartmentApplications.css';
</style>