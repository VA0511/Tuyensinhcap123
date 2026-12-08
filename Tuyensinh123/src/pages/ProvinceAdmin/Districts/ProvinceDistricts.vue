<template>
  <PageLayout title="Quản lý Huyện/Phòng" subtitle="Quản lý các phòng GD&ĐT và huyện thuộc sở">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Sở GD&ĐT</p>
          <h1>Quản lý Huyện/Phòng</h1>
          <p class="page-description">Quản lý các phòng GD&ĐT và huyện thuộc sở</p>
        </div>
        <div class="header-actions">
          <button class="btn-primary" @click="openCreateModal">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
            Thêm mới
          </button>
        </div>
      </header>

      <section class="filter-bar">
        <div class="search-box">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input type="text" v-model="searchQuery" placeholder="Tìm kiếm phòng/huyện..." />
        </div>
        <div class="filter-group">
          <select v-model="typeFilter" class="filter-select">
            <option value="">Tất cả loại</option>
            <option value="department">Phòng GD&ĐT</option>
            <option value="district">Huyện</option>
          </select>
          <select v-model="statusFilter" class="filter-select">
            <option value="">Tất cả trạng thái</option>
            <option value="active">Hoạt động</option>
            <option value="inactive">Ngừng hoạt động</option>
          </select>
        </div>
      </section>

      <section class="table-section">
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã đơn vị</th>
                <th>Tên đơn vị</th>
                <th>Loại</th>
                <th>Số trường quản lý</th>
                <th>Số học sinh</th>
                <th>Trạng thái</th>
                <th>Ngày tạo</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="unit in paginatedUnits" :key="unit.id">
                <td><code>{{ unit.code }}</code></td>
                <td>{{ unit.name }}</td>
                <td><span class="type-badge" :class="unit.type">{{ unit.typeLabel }}</span></td>
                <td>{{ unit.schoolCount }}</td>
                <td>{{ unit.studentCount.toLocaleString() }}</td>
                <td><span class="status-badge" :class="unit.status">{{ unit.statusLabel }}</span></td>
                <td>{{ unit.createdAt }}</td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="editUnit(unit)" title="Chỉnh sửa">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                    </button>
                    <button class="btn-icon" @click="viewSchools(unit)" title="Xem trường">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
                    </button>
                    <button class="btn-icon danger" @click="deleteUnit(unit)" title="Xóa">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="pagination" v-if="filteredUnits.length > 0">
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
import { provinceAdminApi, type AdminUnit } from '@/services/api'
import { useToast } from '@/composables/useToast'

interface Unit {
  id: string
  code: string
  name: string
  type: 'department' | 'district'
  typeLabel: string
  schoolCount: number
  studentCount: number
  status: 'active' | 'inactive'
  statusLabel: string
  createdAt: string
}

const toast = useToast()
const units = ref<Unit[]>([])

const mapUnit = (unit: AdminUnit): Unit => ({
  id: unit.id,
  code: unit.code,
  name: unit.name,
  type: unit.type,
  typeLabel: unit.type === 'department' ? 'Phòng GD&ĐT' : 'Huyện',
  schoolCount: unit.school_count,
  studentCount: unit.student_count,
  status: unit.is_active ? 'active' : 'inactive',
  statusLabel: unit.is_active ? 'Hoạt động' : 'Ngừng hoạt động',
  createdAt: new Date(unit.created_at).toLocaleDateString('vi-VN'),
})

const searchQuery = ref('')
const typeFilter = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10

const filteredUnits = computed(() => {
  return units.value.filter(unit => {
    const matchesSearch = unit.name.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
                         unit.code.toLowerCase().includes(searchQuery.value.toLowerCase())
    const matchesType = !typeFilter.value || unit.type === typeFilter.value
    const matchesStatus = !statusFilter.value || unit.status === statusFilter.value
    return matchesSearch && matchesType && matchesStatus
  })
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredUnits.value.length / pageSize)))

const paginatedUnits = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredUnits.value.slice(start, start + pageSize)
})

watch([searchQuery, typeFilter, statusFilter], () => {
  currentPage.value = 1
})

onMounted(async () => {
  try {
    units.value = (await provinceAdminApi.listUnits()).map(mapUnit)
  } catch {
    toast.error('Không thể tải danh sách Huyện/Phòng', 'Vui lòng thử lại sau.')
  }
})

const editUnit = (unit: Unit) => {
  toast.info('Chưa hỗ trợ chỉnh sửa đơn vị', unit.name)
}

const viewSchools = (unit: Unit) => {
  toast.info(unit.name, `${unit.schoolCount} trường · ${unit.studentCount.toLocaleString()} học sinh`)
}

const deleteUnit = (unit: Unit) => {
  toast.info('Chưa hỗ trợ xóa đơn vị', unit.name)
}

const openCreateModal = () => toast.info('Chưa hỗ trợ thêm đơn vị', 'API quản lý Huyện/Phòng chưa được cung cấp.')
</script>

<style scoped>
@import './ProvinceDistricts.css';
</style>