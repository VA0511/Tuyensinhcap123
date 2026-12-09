<template>
  <PageLayout title="Quản lý tỉnh/thành" subtitle="Thêm và cấu hình các tỉnh/thành phố tham gia hệ thống">
    <header class="page-header">
      <div>
        <p class="eyebrow">Khu vực quản trị hệ thống</p>
        <h1>Quản lý tỉnh/thành</h1>
        <p class="page-description">Tỉnh/thành phố lưu tại Gateway DB. Mỗi tỉnh cần mapping tới một node để người dùng đăng nhập được.</p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" @click="openCreate">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          Thêm tỉnh/thành
        </button>
      </div>
    </header>

    <section class="filter-bar">
      <div class="search-box">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
        <input v-model="searchQuery" type="text" placeholder="Tìm theo mã hoặc tên tỉnh..." />
      </div>
      <div class="filter-group">
        <select v-model="statusFilter" class="filter-select">
          <option value="">Tất cả trạng thái</option>
          <option value="active">Hoạt động</option>
          <option value="inactive">Ngừng hoạt động</option>
        </select>
      </div>
    </section>

    <section class="stats-summary">
      <div v-for="stat in summaryStats" :key="stat.label" class="stat-mini">
        <span class="stat-mini-value" :style="{ color: stat.color }">{{ stat.value }}</span>
        <span class="stat-mini-label">{{ stat.label }}</span>
      </div>
    </section>

    <section class="table-section">
      <div class="table-wrapper">
        <table class="data-table">
          <thead>
            <tr>
              <th>Mã tỉnh</th>
              <th>Tên tỉnh/thành</th>
              <th>Node năm hiện tại</th>
              <th>Số mapping</th>
              <th>Admin tỉnh</th>
              <th>Tài khoản</th>
              <th>Trạng thái</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="province in filteredProvinces" :key="province.code">
              <td><code>{{ province.code }}</code></td>
              <td><span class="cell-main">{{ province.name }}</span></td>
              <td>
                <code v-if="province.current_node">{{ province.current_node }}</code>
                <span v-else class="status-badge warning">Chưa có node</span>
              </td>
              <td>{{ province.route_count }}</td>
              <td>{{ province.admin_count }}</td>
              <td>{{ province.account_count }}</td>
              <td>
                <span class="status-badge" :class="province.is_active ? 'active' : 'inactive'">
                  {{ province.is_active ? 'Hoạt động' : 'Ngừng hoạt động' }}
                </span>
              </td>
              <td>
                <div class="action-buttons">
                  <button class="btn-icon" title="Chỉnh sửa" @click="openEdit(province)">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                  </button>
                  <router-link class="btn-icon" title="Cấu hình mapping" :to="{ path: '/admin/routes', query: { province: province.code } }">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path></svg>
                  </router-link>
                </div>
              </td>
            </tr>
            <tr v-if="!filteredProvinces.length" class="empty-row">
              <td colspan="8">{{ loading ? 'Đang tải dữ liệu...' : 'Chưa có tỉnh/thành phù hợp.' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="modalOpen" class="modal-overlay" @click.self="closeModal">
      <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
        <div class="modal-header">
          <h3>{{ editingCode ? 'Cập nhật tỉnh/thành' : 'Thêm tỉnh/thành' }}</h3>
          <button type="button" class="btn-icon" title="Đóng" @click="closeModal">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
          </button>
        </div>
        <div class="modal-body">
          <div v-if="formError" class="form-error">{{ formError }}</div>
          <div class="form-field">
            <label for="province-code">Mã tỉnh</label>
            <input id="province-code" v-model="form.code" :disabled="!!editingCode" maxlength="20" placeholder="VD: HP" required />
            <span class="form-hint">2–20 ký tự chữ in hoa, số hoặc "_". Không thể đổi sau khi tạo.</span>
          </div>
          <div class="form-field">
            <label for="province-name">Tên tỉnh/thành phố</label>
            <input id="province-name" v-model="form.name" maxlength="200" placeholder="VD: Hải Phòng" required />
          </div>
          <label class="form-check">
            <input v-model="form.is_active" type="checkbox" />
            Cho phép hoạt động (hiển thị ở màn hình đăng nhập khi đã có node)
          </label>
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
import PageLayout from '@/components/layout/PageLayout.vue'
import { systemAdminApi, type ManagedProvince } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { systemAdminErrorMessage } from '../systemAdminErrors'

const toast = useToast()
const provinces = ref<ManagedProvince[]>([])
const loading = ref(true)
const searchQuery = ref('')
const statusFilter = ref('')

const modalOpen = ref(false)
const editingCode = ref('')
const saving = ref(false)
const formError = ref('')
const form = reactive({ code: '', name: '', is_active: true })

const filteredProvinces = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return provinces.value.filter(province => {
    const matchesSearch = !query ||
      province.code.toLowerCase().includes(query) ||
      province.name.toLowerCase().includes(query)
    const matchesStatus = !statusFilter.value ||
      (statusFilter.value === 'active') === province.is_active
    return matchesSearch && matchesStatus
  })
})

const summaryStats = computed(() => [
  { label: 'Tổng tỉnh/thành', value: provinces.value.length, color: '#3b82f6' },
  { label: 'Đang hoạt động', value: provinces.value.filter(p => p.is_active).length, color: '#10b981' },
  { label: 'Chưa có node', value: provinces.value.filter(p => p.is_active && !p.current_node).length, color: '#f59e0b' },
  { label: 'Chưa có Admin tỉnh', value: provinces.value.filter(p => p.admin_count === 0).length, color: '#ef4444' },
])

const load = async () => {
  loading.value = true
  try {
    provinces.value = await systemAdminApi.listProvinces()
  } catch (err) {
    toast.error('Không thể tải danh sách tỉnh/thành', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  editingCode.value = ''
  Object.assign(form, { code: '', name: '', is_active: true })
  formError.value = ''
  modalOpen.value = true
}

const openEdit = (province: ManagedProvince) => {
  editingCode.value = province.code
  Object.assign(form, { code: province.code, name: province.name, is_active: province.is_active })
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
    if (editingCode.value) {
      await systemAdminApi.updateProvince(editingCode.value, { name: form.name, is_active: form.is_active })
      toast.success('Đã cập nhật tỉnh/thành', form.name)
    } else {
      await systemAdminApi.createProvince({ code: form.code.trim().toUpperCase(), name: form.name, is_active: form.is_active })
      toast.success('Đã thêm tỉnh/thành', 'Hãy cấu hình mapping node cho tỉnh này.')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = systemAdminErrorMessage(err, 'Không thể lưu tỉnh/thành. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
@import '../SystemAdmin.css';
</style>
