<template>
  <PageLayout title="Danh sách trường" subtitle="Quản lý tất cả trường học tham gia tuyển sinh trong tỉnh">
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
              <tr v-for="school in paginatedSchools" :key="school.id">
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

      <SchoolFormModal
        v-if="schoolModalOpen"
        :school-id="editingSchoolId"
        @close="schoolModalOpen = false"
        @saved="onSchoolSaved"
      />
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import { provinceAdminApi, type AdminSchool, type SchoolDetail } from '@/services/api'
import { useToast } from '@/composables/useToast'
import SchoolFormModal from './SchoolFormModal.vue'

interface School {
  id: string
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

const toast = useToast()
const schools = ref<School[]>([])
const districts = computed(() => [...new Set(schools.value.map(school => school.district).filter(Boolean))])

const mapSchoolType = (type: string): School['level'] => {
  if (type === 'upper_secondary') return 'CAP_3'
  if (type === 'primary') return 'CAP_1'
  if (type === 'other' || type === 'preschool') return 'MAM_NON'
  return 'CAP_2'
}

const mapSchool = (school: AdminSchool): School => {
  const level = mapSchoolType(school.type)
  const levelLabel = school.type === 'preschool'
    ? 'Mầm non'
    : ({ CAP_3: 'Cấp 3 (THPT)', CAP_2: 'Cấp 2 (THCS)', CAP_1: 'Cấp 1 (Tiểu học)', MAM_NON: 'Khác' } as const)[level]
  const fillPercent = school.allocated_seats > 0
    ? Math.min(100, Math.round(school.application_count / school.allocated_seats * 100))
    : 0
  return {
    id: school.id, code: school.code, name: school.name, level, levelLabel,
    district: school.district_name, quota: school.allocated_seats,
    registered: school.application_count, fillPercent,
    fillColor: fillPercent >= 90 ? '#ef4444' : fillPercent >= 70 ? '#f59e0b' : '#3b82f6',
    status: school.is_active ? 'active' : 'inactive',
    statusLabel: school.is_active ? 'Hoạt động' : 'Ngừng hoạt động',
  }
}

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

const totalPages = computed(() => Math.max(1, Math.ceil(filteredSchools.value.length / pageSize)))

const paginatedSchools = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredSchools.value.slice(start, start + pageSize)
})

watch([searchQuery, levelFilter, districtFilter, statusFilter], () => {
  currentPage.value = 1
})

const summaryStats = computed(() => [
  { label: 'Tổng trường', value: schools.value.length, color: '#3b82f6' },
  { label: 'Cấp 3 (THPT)', value: schools.value.filter(s => s.level === 'CAP_3').length, color: '#8b5cf6' },
  { label: 'Cấp 2 (THCS)', value: schools.value.filter(s => s.level === 'CAP_2').length, color: '#10b981' },
  { label: 'Cấp 1 & MN', value: schools.value.filter(s => s.level === 'CAP_1' || s.level === 'MAM_NON').length, color: '#f59e0b' },
  { label: 'Đầy chỉ tiêu', value: schools.value.filter(s => s.fillPercent >= 100).length, color: '#ef4444' },
])

const loadSchools = async () => {
  try {
    schools.value = (await provinceAdminApi.listSchools()).map(mapSchool)
  } catch {
    toast.error('Không thể tải danh sách trường', 'Vui lòng thử lại sau.')
  }
}

onMounted(loadSchools)

const schoolModalOpen = ref(false)
const editingSchoolId = ref<string | null>(null)
const openCreateModal = () => {
  editingSchoolId.value = null
  schoolModalOpen.value = true
}
const editSchool = (school: School) => {
  editingSchoolId.value = school.id
  schoolModalOpen.value = true
}
const onSchoolSaved = async (saved: SchoolDetail) => {
  schoolModalOpen.value = false
  toast.success(editingSchoolId.value ? 'Đã cập nhật trường' : 'Đã thêm trường', saved.name)
  await loadSchools()
}
const viewDetail = (school: School) => toast.info(school.name, `${school.district || 'Chưa có đơn vị'} · ${school.registered} hồ sơ · ${school.quota} chỉ tiêu`)
const manageQuota = (school: School) => toast.info('Chưa hỗ trợ chỉnh sửa chỉ tiêu', school.name)
</script>

<style scoped>
@import './ProvinceSchools.css';
</style>