<template>
  <PageLayout title="Tổng quan hệ thống" subtitle="Theo dõi cấu hình Gateway và các node dữ liệu">
    <header class="page-header">
      <div>
        <p class="eyebrow">Khu vực quản trị hệ thống</p>
        <h1>Tổng quan hệ thống</h1>
        <p class="page-description">Cấu hình Gateway DB, node dữ liệu và mapping tỉnh – năm học – node.</p>
      </div>
      <div class="admin-status">System Admin</div>
    </header>

    <section class="welcome-panel">
      <span class="panel-mark">SA</span>
      <div>
        <h2>Chào mừng đến cổng quản trị hệ thống</h2>
        <p>
          Năm học hiện tại:
          <strong>{{ overview.current_year_code || 'Chưa thiết lập' }}</strong>.
          Mỗi tỉnh được định tuyến tới một node dữ liệu theo từng năm học.
        </p>
      </div>
    </section>

    <section class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="1 6 1 22 8 18 16 22 23 18 23 2 16 6 8 2 1 6"></polygon><line x1="8" y1="2" x2="8" y2="18"></line><line x1="16" y1="6" x2="16" y2="22"></line></svg>
        </div>
        <div class="stat-content">
          <p class="stat-value">{{ overview.active_province_count }}/{{ overview.province_count }}</p>
          <p class="stat-label">Tỉnh/thành đang hoạt động</p>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><ellipse cx="12" cy="5" rx="9" ry="3"></ellipse><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path></svg>
        </div>
        <div class="stat-content">
          <p class="stat-value">{{ overview.active_node_count }}/{{ overview.node_count }}</p>
          <p class="stat-label">Node đang hoạt động</p>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path></svg>
        </div>
        <div class="stat-content">
          <p class="stat-value">{{ overview.route_count }}</p>
          <p class="stat-label">Mapping tỉnh – năm học</p>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
        </div>
        <div class="stat-content">
          <p class="stat-value">{{ overview.province_admin_count }}</p>
          <p class="stat-label">Admin tỉnh · {{ overview.account_count }} tài khoản</p>
        </div>
      </div>
    </section>

    <section v-if="overview.unrouted_provinces.length" class="panel-card warning-card">
      <h3>Tỉnh chưa có node cho năm học hiện tại</h3>
      <p>Người dùng của các tỉnh sau chưa thể đăng nhập cho tới khi có mapping tới một node đang hoạt động:</p>
      <ul class="warning-list">
        <li v-for="name in overview.unrouted_provinces" :key="name">{{ name }}</li>
      </ul>
    </section>
    <section v-else-if="loaded" class="panel-card">
      <h3>Định tuyến dữ liệu</h3>
      <p>Tất cả tỉnh đang hoạt động đều đã được định tuyến tới node cho năm học hiện tại.</p>
    </section>

    <section class="panel-card">
      <h3>Làm việc tại tỉnh/thành</h3>
      <p>
        Xử lý và duyệt hồ sơ, cấu hình kỳ thi, tra cứu kết quả và xem báo cáo của một tỉnh/thành
        bằng giao diện quản trị tỉnh.
        <template v-if="currentProvince"> Đang làm việc tại <strong>{{ currentProvinceName }}</strong>.</template>
      </p>
      <div class="province-work">
        <select v-model="workProvince" class="filter-select" aria-label="Chọn tỉnh/thành làm việc" :disabled="enteringProvince">
          <option value="" disabled>Chọn tỉnh/thành</option>
          <option v-for="province in provinces" :key="province.code" :value="province.code">{{ province.name }}</option>
        </select>
        <button type="button" class="btn-primary" :disabled="!workProvince || enteringProvince" @click="enterProvince">
          Vào quản trị tỉnh
        </button>
      </div>
    </section>

    <section class="quick-actions">
      <h3>Thao tác nhanh</h3>
      <div class="action-grid">
        <router-link to="/admin/provinces" class="action-card">
          <div class="action-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          </div>
          <div class="action-content">
            <h4>Thêm tỉnh/thành</h4>
            <p>Đăng ký tỉnh mới tham gia hệ thống</p>
          </div>
        </router-link>
        <router-link to="/admin/nodes" class="action-card">
          <div class="action-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><ellipse cx="12" cy="5" rx="9" ry="3"></ellipse><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path></svg>
          </div>
          <div class="action-content">
            <h4>Quản lý node</h4>
            <p>Thêm node và kiểm tra kết nối CSDL</p>
          </div>
        </router-link>
        <router-link to="/admin/routes" class="action-card">
          <div class="action-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path></svg>
          </div>
          <div class="action-content">
            <h4>Cấu hình mapping</h4>
            <p>Gán node cho từng tỉnh theo năm học</p>
          </div>
        </router-link>
        <router-link to="/admin/academic-years" class="action-card">
          <div class="action-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
          </div>
          <div class="action-content">
            <h4>Năm học</h4>
            <p>Tạo năm học mới và chọn năm hiện tại</p>
          </div>
        </router-link>
      </div>
    </section>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import { authApi, systemAdminApi, type ProvinceResponse, type SystemOverview } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'
import { systemAdminErrorMessage } from '../systemAdminErrors'

const toast = useToast()
const router = useRouter()
const authStore = useAuthStore()

// A system administrator works in a province through the province
// administration pages: the session moves to that province first.
const provinces = ref<ProvinceResponse[]>([])
const workProvince = ref(authStore.provinceCode)
const enteringProvince = ref(false)
const currentProvince = computed(() => authStore.provinceCode)
const currentProvinceName = computed(() =>
  provinces.value.find(province => province.code.toUpperCase() === currentProvince.value)?.name || currentProvince.value)

const enterProvince = async () => {
  if (!workProvince.value) return
  enteringProvince.value = true
  try {
    if (workProvince.value.toUpperCase() !== authStore.provinceCode) {
      await authStore.selectProvince(workProvince.value)
    }
    await router.push('/province-admin/dashboard')
  } catch (err) {
    toast.error('Không thể vào tỉnh/thành đã chọn', systemAdminErrorMessage(err, 'Tỉnh/thành chưa có node dữ liệu cho năm học hiện tại.'))
  } finally {
    enteringProvince.value = false
  }
}
const loaded = ref(false)
const overview = ref<SystemOverview>({
  province_count: 0,
  active_province_count: 0,
  node_count: 0,
  active_node_count: 0,
  route_count: 0,
  account_count: 0,
  province_admin_count: 0,
  current_year_code: '',
  unrouted_provinces: [],
})

onMounted(async () => {
  authApi.listProvinces()
    .then(list => { provinces.value = list })
    .catch(() => toast.error('Không thể tải danh sách tỉnh/thành', 'Vui lòng thử lại sau.'))
  try {
    overview.value = await systemAdminApi.getOverview()
    loaded.value = true
  } catch (err) {
    toast.error('Không thể tải tổng quan hệ thống', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  }
})
</script>

<style scoped>
@import '../SystemAdmin.css';

.province-work {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-top: var(--space-4);
}

.province-work .filter-select {
  min-width: 240px;
}
</style>
