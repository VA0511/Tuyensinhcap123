<template>
  <div class="province-admin-layout">
    <SidebarProvinceAd />
    <main class="province-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Sở GD&ĐT</p>
          <h1>Danh sách trường</h1>
          <p class="page-description">Quản lý tất cả trường học tham gia tuyển sinh trong tỉnh</p>
        </div>
        <div class="header-actions">
          <button class="btn-primary" @click="openCreateModal">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
            Thêm trường
          </button>
        </div>
      </header>

      <section class="filter-bar">
        <div class="search-box">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input type="text" v-model="searchQuery" placeholder="Tìm kiếm tên trường, mã trường..." />
        </div>
        <div class="filter-group">
          <select v-model="levelFilter" class="filter-select">
            <option value="">Tất cả cấp học</option>
            <option value="CAP_3">Cấp 3 (THPT)</option>
            <option value="CAP_2">Cấp 2 (THCS)</option>
            <option value="CAP_1">Cấp 1 (Tiểu học)</option>
            <option value="MAM_NON">Mầm non</option>
          </select>
          <select v-model="districtFilter" class="filter-select">
            <option value="">Tất cả huyện/phòng</option>
            <option v-for="d in districts" :key="d" :value="d">{{ d }}</option>
          </select>
          <select v-model="statusFilter" class="filter-select">
            <option value="">Tất cả trạng thái</option>
            <option value="active">Hoạt động</option>
            <option value="inactive">Ngừng hoạt động</option>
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
                <th>Mã trường</th>
                <th>Tên trường</th>
                <th>Cấp học</th>
                <th>Huyện/Phòng quản lý</th>
                <th>Chỉ tiêu năm nay</th>
                <th>Đã đăng ký</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="school in filteredSchools" :key="school.id">
                <td><code>{{ school.code }}</code></td>
                <td>
                  <div class="school-name-cell">
                    <span class="school-name">{{ school.name }}</span>
                    <span class="school-type-badge" :class="school.level">{{ school.levelLabel }}</span>
                  </div>
                </td>
                <td>{{ school.levelLabel }}</td>
                <td>{{ school.district }}</td>
                <td>{{ school.quota }}</td>
                <td>
                  <div class="quota-bar">
                    <div class="quota-fill" :style="{ width: school.fillPercent + '%', background: school.fillColor }"></div>
                  </div>
                  <span class="quota-text">{{ school.registered }}/{{ school.quota }} ({{ school.fillPercent }}%)</span>
                </td>
                <td><span class="status-badge" :class="school.status">{{ school.statusLabel }}</span></td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="editSchool(school)" title="Chỉnh sửa">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                    </button>
                    <button class="btn-icon" @click="viewDetail(school)" title="Xem chi tiết">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
                    </button>
                    <button class="btn-icon" @click="manageQuota(school)" title="Quản lý chỉ tiêu">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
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

interface School {
  id: number
  code: string
  name: string
  level: 'CAP_3' | 'CAP_2' | 'CAP_1' | 'MAM_NON'
  levelLabel: string
  district: string
  quota: number
  registered: number
  fillPercent: number
  fillColor: string
  status: 'active' | 'inactive'
  statusLabel: string
}

const districts = ref([
  'Phòng GD&ĐT Quận 1',
  'Phòng GD&ĐT Quận 2',
  'Huyện Gia Lâm',
  'Huyện Đông Anh',
  'Phòng GD&ĐT Quận 3',
])

const schools = ref<School[]>([
  { id: 1, code: 'THPT-001', name: 'THPT Chuyên Phan Bội Châu', level: 'CAP_3', levelLabel: 'Cấp 3 (THPT)', district: 'Phòng GD&ĐT Quận 1', quota: 200, registered: 185, fillPercent: 93, fillColor: '#f59e0b', status: 'active', statusLabel: 'Hoạt động' },
  { id: 2, code: 'THPT-002', name: 'THPT Hà Nội - Amsterdam', level: 'CAP_3', levelLabel: 'Cấp 3 (THPT)', district: 'Phòng GD&ĐT Quận 1', quota: 180, registered: 172, fillPercent: 96, fillColor: '#ef4444', status: 'active', statusLabel: 'Hoạt động' },
  { id: 3, code: 'THPT-003', name: 'THPT Chuyên Hà Nội', level: 'CAP_3', levelLabel: 'Cấp 3 (THPT)', district: 'Phòng GD&ĐT Quận 2', quota: 220, registered: 156, fillPercent: 71, fillColor: '#3b82f6', status: 'active', statusLabel: 'Hoạt động' },
  { id: 4, code: 'THCS-001', name: 'THCS Lê Lợi', level: 'CAP_2', levelLabel: 'Cấp 2 (THCS)', district: 'Huyện Gia Lâm', quota: 300, registered: 245, fillPercent: 82, fillColor: '#10b981', status: 'active', statusLabel: 'Hoạt động' },
  { id: 5, code: 'THCS-002', name: 'THCS Trần Hưng Đạo', level: 'CAP_2', levelLabel: 'Cấp 2 (THCS)', district: 'Huyện Đông Anh', quota: 280, registered: 198, fillPercent: 71, fillColor: '#3b82f6', status: 'active', statusLabel: 'Hoạt động' },
  { id: 6, code: 'THPT-004', name: 'THPT Nguyễn Huệ', level: 'CAP_3', levelLabel: 'Cấp 3 (THPT)', district: 'Phòng GD&ĐT Quận 3', quota: 250, registered: 250, fillPercent: 100, fillColor: '#ef4444', status: 'active', statusLabel: 'Hoạt động' },
  { id: 7, code: 'THCS-003', name: 'THCS Nguyễn Du', level: 'CAP_2', levelLabel: 'Cấp 2 (THCS)', district: 'Huyện Gia Lâm', quota: 320, registered: 210, fillPercent: 66, fillColor: '#3b82f6', status: 'active', statusLabel: 'Hoạt động' },
  { id: 8, code: 'TH-001', name: 'Trường Tiểu học Chu Văn An', level: 'CAP_1', levelLabel: 'Cấp 1 (Tiểu học)', district: 'Phòng GD&ĐT Quận 1', quota: 400, registered: 380, fillPercent: 95, fillColor: '#f59e0b', status: 'active', statusLabel: 'Hoạt động' },
])

const searchQuery = ref('')
const levelFilter = ref('')
const districtFilter = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const filteredSchools = computed(() => {
  return schools.value.filter(school => {
    const matchesSearch = school.name.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         school.code.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesLevel = !levelFilter.value || school.level === levelFilter.value
    const matchesDistrict = !districtFilter.value || school.district === districtFilter.value
    const matchesStatus = !statusFilter.value || school.status === statusFilter.value
    return matchesSearch && matchesLevel && matchesDistrict && matchesStatus
  })
})

const totalPages = computed(() => Math.ceil(filteredSchools.value.length / pageSize))

const paginatedSchools = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredSchools.value.slice(start, start + pageSize)
})

const summaryStats = computed(() => [
  { label: 'Tổng trường', value: schools.value.length, color: '#3b82f6' },
  { label: 'Cấp 3 (THPT)', value: schools.value.filter(s => s.level === 'CAP_3').length, color: '#8b5cf6' },
  { label: 'Cấp 2 (THCS)', value: schools.value.filter(s => s.level === 'CAP_2').length, color: '#10b981' },
  { label: 'Cấp 1 & MN', value: schools.value.filter(s => s.level === 'CAP_1' || s.level === 'MAM_NON').length, color: '#f59e0b' },
  { label: 'Đầy chỉ tiêu', value: schools.value.filter(s => s.fillPercent >= 100).length, color: '#ef4444' },
])

const openCreateModal = () => alert('Mở modal thêm trường mới')
const editSchool = (school: School) => alert(`Chỉnh sửa: ${school.name}`)
const viewDetail = (school: School) => alert(`Xem chi tiết: ${school.name}`)
const manageQuota = (school: School) => alert(`Quản lý chỉ tiêu: ${school.name}`)
</script>

<style scoped>
@import './ProvinceSchools.css';
</style>