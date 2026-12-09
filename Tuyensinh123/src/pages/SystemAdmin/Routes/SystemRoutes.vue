<template>
  <PageLayout title="Mapping tỉnh – năm học – node" subtitle="Xác định node phục vụ từng tỉnh theo năm học">
    <header class="page-header">
      <div>
        <p class="eyebrow">Khu vực quản trị hệ thống</p>
        <h1>Mapping tỉnh – năm học – node</h1>
        <p class="page-description">
          Khi người dùng đăng nhập, Gateway tra bảng này theo tỉnh + năm học để chọn node xử lý nghiệp vụ.
          Thay đổi có hiệu lực ngay cho các yêu cầu tiếp theo.
        </p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" :disabled="!canCreate" @click="openCreate()">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          Thêm mapping
        </button>
      </div>
    </header>

    <section class="filter-bar">
      <div class="search-box">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
        <input v-model="searchQuery" type="text" placeholder="Tìm theo tỉnh hoặc node..." />
      </div>
      <div class="filter-group">
        <select v-model="yearFilter" class="filter-select">
          <option value="">Tất cả năm học</option>
          <option v-for="year in years" :key="year.code" :value="year.code">
            {{ year.display_name }}{{ year.is_current ? ' (hiện tại)' : '' }}
          </option>
        </select>
        <select v-model="provinceFilter" class="filter-select">
          <option value="">Tất cả tỉnh/thành</option>
          <option v-for="province in provinces" :key="province.code" :value="province.code">{{ province.name }}</option>
        </select>
      </div>
    </section>

    <section class="table-section">
      <div class="table-wrapper">
        <table class="data-table">
          <thead>
            <tr>
              <th>Tỉnh/thành</th>
              <th>Năm học</th>
              <th>Node</th>
              <th>Trạng thái node</th>
              <th>Mapping</th>
              <th>Cập nhật</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="route in filteredRoutes" :key="route.province_code + route.year_code">
              <td>
                <span class="cell-main">{{ route.province_name }}</span>
                <span class="cell-sub">{{ route.province_code }}</span>
              </td>
              <td>
                {{ route.year_name }}
                <span v-if="route.is_current_year" class="status-badge current" style="margin-left: 6px;">Hiện tại</span>
              </td>
              <td>
                <code>{{ route.node_code }}</code>
                <span class="cell-sub">{{ route.node_name }}</span>
              </td>
              <td><span class="status-badge" :class="route.node_status">{{ NODE_STATUS_LABELS[route.node_status] || route.node_status }}</span></td>
              <td>
                <span class="status-badge" :class="route.is_active ? 'active' : 'inactive'">
                  {{ route.is_active ? 'Đang dùng' : 'Tạm ngưng' }}
                </span>
              </td>
              <td>{{ formatDate(route.updated_at) }}</td>
              <td>
                <div class="action-buttons">
                  <button class="btn-icon" title="Đổi node / trạng thái" @click="openEdit(route)">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                  </button>
                  <button class="btn-icon danger" title="Xóa mapping" @click="removeRoute(route)">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!filteredRoutes.length" class="empty-row">
              <td colspan="7">{{ loading ? 'Đang tải dữ liệu...' : 'Chưa có mapping phù hợp.' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="modalOpen" class="modal-overlay" @click.self="closeModal">
      <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
        <div class="modal-header">
          <h3>{{ editing ? 'Cập nhật mapping' : 'Thêm mapping' }}</h3>
          <button type="button" class="btn-icon" title="Đóng" @click="closeModal">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
          </button>
        </div>
        <div class="modal-body">
          <div v-if="formError" class="form-error">{{ formError }}</div>
          <div class="form-row">
            <div class="form-field">
              <label for="route-province">Tỉnh/thành</label>
              <select id="route-province" v-model="form.province_code" :disabled="editing" required>
                <option value="" disabled>Chọn tỉnh/thành</option>
                <option v-for="province in provinces" :key="province.code" :value="province.code">{{ province.name }}</option>
              </select>
            </div>
            <div class="form-field">
              <label for="route-year">Năm học</label>
              <select id="route-year" v-model="form.year_code" :disabled="editing" required>
                <option value="" disabled>Chọn năm học</option>
                <option v-for="year in years" :key="year.code" :value="year.code">{{ year.display_name }}</option>
              </select>
            </div>
          </div>
          <div class="form-field">
            <label for="route-node">Node xử lý</label>
            <select id="route-node" v-model="form.node_code" required>
              <option value="" disabled>Chọn node</option>
              <option v-for="node in nodes" :key="node.code" :value="node.code">
                {{ node.code }} – {{ node.name }}{{ node.status !== 'active' ? ` (${NODE_STATUS_LABELS[node.status]})` : '' }}
              </option>
            </select>
          </div>
          <label class="form-check">
            <input v-model="form.is_active" type="checkbox" />
            Sử dụng mapping này
          </label>
          <span v-if="existingRoute && !editing" class="form-hint">
            Tỉnh này đã có mapping cho năm học đã chọn ({{ existingRoute.node_code }}). Lưu sẽ thay node hiện tại.
          </span>
          <span v-if="editing" class="form-hint">
            Đổi node chỉ chuyển nơi xử lý truy vấn; dữ liệu cũ không tự di chuyển sang node mới.
          </span>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn-secondary" @click="closeModal">Hủy</button>
          <button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Đang lưu...' : 'Lưu' }}</button>
        </div>
      </form>
    </div>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import {
  systemAdminApi,
  type DatabaseNode,
  type ManagedAcademicYear,
  type ManagedProvince,
  type ProvinceYearRoute,
} from '@/services/api'
import { useToast } from '@/composables/useToast'
import { NODE_STATUS_LABELS, formatDate, systemAdminErrorMessage } from '../systemAdminErrors'

const toast = useToast()
const currentRoute = useRoute()

const routes = ref<ProvinceYearRoute[]>([])
const provinces = ref<ManagedProvince[]>([])
const years = ref<ManagedAcademicYear[]>([])
const nodes = ref<DatabaseNode[]>([])
const loading = ref(true)

const searchQuery = ref('')
const yearFilter = ref('')
const provinceFilter = ref(typeof currentRoute.query.province === 'string' ? currentRoute.query.province : '')

const modalOpen = ref(false)
const editing = ref(false)
const saving = ref(false)
const formError = ref('')
const form = reactive({ province_code: '', year_code: '', node_code: '', is_active: true })

const canCreate = computed(() => provinces.value.length > 0 && years.value.length > 0 && nodes.value.length > 0)

const filteredRoutes = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return routes.value.filter(route => {
    const matchesSearch = !query ||
      route.province_name.toLowerCase().includes(query) ||
      route.province_code.toLowerCase().includes(query) ||
      route.node_code.toLowerCase().includes(query) ||
      route.node_name.toLowerCase().includes(query)
    const matchesYear = !yearFilter.value || route.year_code === yearFilter.value
    const matchesProvince = !provinceFilter.value || route.province_code === provinceFilter.value
    return matchesSearch && matchesYear && matchesProvince
  })
})

const existingRoute = computed(() => routes.value.find(route =>
  route.province_code === form.province_code && route.year_code === form.year_code))

const load = async () => {
  loading.value = true
  try {
    const [routeList, provinceList, yearList, nodeList] = await Promise.all([
      systemAdminApi.listRoutes(),
      systemAdminApi.listProvinces(),
      systemAdminApi.listAcademicYears(),
      systemAdminApi.listNodes(),
    ])
    routes.value = routeList
    provinces.value = provinceList
    years.value = yearList
    nodes.value = nodeList
  } catch (err) {
    toast.error('Không thể tải mapping', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  editing.value = false
  const currentYear = years.value.find(year => year.is_current)
  Object.assign(form, {
    province_code: provinceFilter.value,
    year_code: yearFilter.value || currentYear?.code || '',
    node_code: '',
    is_active: true,
  })
  formError.value = ''
  modalOpen.value = true
}

const openEdit = (route: ProvinceYearRoute) => {
  editing.value = true
  Object.assign(form, {
    province_code: route.province_code,
    year_code: route.year_code,
    node_code: route.node_code,
    is_active: route.is_active,
  })
  formError.value = ''
  modalOpen.value = true
}

const closeModal = () => {
  if (!saving.value) modalOpen.value = false
}

const submit = async () => {
  formError.value = ''
  saving.value = true
  try {
    await systemAdminApi.saveRoute({ ...form })
    toast.success('Đã lưu mapping', `${form.province_code} · ${form.year_code} → ${form.node_code}`)
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = systemAdminErrorMessage(err, 'Không thể lưu mapping. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}

const removeRoute = async (route: ProvinceYearRoute) => {
  const warning = route.is_current_year
    ? ' Người dùng tỉnh này sẽ không đăng nhập được cho năm học hiện tại.'
    : ''
  if (!window.confirm(`Xóa mapping ${route.province_name} · ${route.year_name}?${warning}`)) return
  try {
    await systemAdminApi.deleteRoute(route.province_code, route.year_code)
    toast.success('Đã xóa mapping', `${route.province_name} · ${route.year_name}`)
    await load()
  } catch (err) {
    toast.error('Không thể xóa mapping', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  }
}

onMounted(load)
</script>

<style scoped>
@import '../SystemAdmin.css';
</style>
