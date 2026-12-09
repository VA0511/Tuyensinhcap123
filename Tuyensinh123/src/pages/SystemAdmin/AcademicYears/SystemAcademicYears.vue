<template>
  <PageLayout title="Năm học" subtitle="Quản lý năm học và năm học hiện tại">
    <header class="page-header">
      <div>
        <p class="eyebrow">Khu vực quản trị hệ thống</p>
        <h1>Năm học</h1>
        <p class="page-description">
          Năm học hiện tại quyết định node mà người dùng được định tuyến tới khi đăng nhập.
          Hãy tạo mapping cho năm mới trước khi chuyển năm học hiện tại.
        </p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" @click="openCreate">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          Thêm năm học
        </button>
      </div>
    </header>

    <section class="table-section">
      <div class="table-wrapper">
        <table class="data-table">
          <thead>
            <tr>
              <th>Mã năm học</th>
              <th>Tên hiển thị</th>
              <th>Bắt đầu</th>
              <th>Kết thúc</th>
              <th>Số mapping</th>
              <th>Trạng thái</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="year in years" :key="year.code">
              <td><code>{{ year.code }}</code></td>
              <td><span class="cell-main">{{ year.display_name }}</span></td>
              <td>{{ formatDate(year.starts_on) }}</td>
              <td>{{ formatDate(year.ends_on) }}</td>
              <td>
                {{ year.route_count }}
                <span v-if="year.route_count < activeProvinceCount" class="cell-sub" style="color: #92400e;">
                  Còn {{ activeProvinceCount - year.route_count }} tỉnh chưa có node
                </span>
              </td>
              <td>
                <span v-if="year.is_current" class="status-badge current">Năm hiện tại</span>
                <span v-else class="status-badge inactive">—</span>
              </td>
              <td>
                <div class="action-buttons">
                  <button
                    class="btn-icon"
                    :title="year.is_current ? 'Đang là năm học hiện tại' : 'Đặt làm năm học hiện tại'"
                    :disabled="year.is_current || switching"
                    @click="makeCurrent(year)"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"></polyline></svg>
                  </button>
                  <router-link class="btn-icon" title="Xem mapping của năm học" :to="{ path: '/admin/routes' }">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path></svg>
                  </router-link>
                </div>
              </td>
            </tr>
            <tr v-if="!years.length" class="empty-row">
              <td colspan="7">{{ loading ? 'Đang tải dữ liệu...' : 'Chưa có năm học nào.' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="modalOpen" class="modal-overlay" @click.self="closeModal">
      <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
        <div class="modal-header">
          <h3>Thêm năm học</h3>
          <button type="button" class="btn-icon" title="Đóng" @click="closeModal">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
          </button>
        </div>
        <div class="modal-body">
          <div v-if="formError" class="form-error">{{ formError }}</div>
          <div class="form-row">
            <div class="form-field">
              <label for="year-code">Mã năm học</label>
              <input id="year-code" v-model="form.code" maxlength="9" placeholder="VD: 2027-2028" required @input="syncFromCode" />
            </div>
            <div class="form-field">
              <label for="year-name">Tên hiển thị</label>
              <input id="year-name" v-model="form.display_name" maxlength="100" placeholder="Năm học 2027-2028" required />
            </div>
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="year-start">Ngày bắt đầu</label>
              <input id="year-start" v-model="form.starts_on" type="date" required />
            </div>
            <div class="form-field">
              <label for="year-end">Ngày kết thúc</label>
              <input id="year-end" v-model="form.ends_on" type="date" required />
            </div>
          </div>
          <span class="form-hint">Năm học mới được tạo ở trạng thái chưa hiện tại.</span>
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
import { onMounted, reactive, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import { systemAdminApi, type ManagedAcademicYear } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { formatDate, systemAdminErrorMessage } from '../systemAdminErrors'

const toast = useToast()
const years = ref<ManagedAcademicYear[]>([])
const activeProvinceCount = ref(0)
const loading = ref(true)
const switching = ref(false)

const modalOpen = ref(false)
const saving = ref(false)
const formError = ref('')
const form = reactive({ code: '', display_name: '', starts_on: '', ends_on: '' })

const load = async () => {
  loading.value = true
  try {
    const [yearList, provinceList] = await Promise.all([
      systemAdminApi.listAcademicYears(),
      systemAdminApi.listProvinces(),
    ])
    years.value = yearList
    activeProvinceCount.value = provinceList.filter(province => province.is_active).length
  } catch (err) {
    toast.error('Không thể tải danh sách năm học', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    loading.value = false
  }
}

// Prefill the name and the usual 1 Sep – 31 Aug range from a "YYYY-YYYY" code.
const syncFromCode = () => {
  const match = /^(\d{4})-(\d{4})$/.exec(form.code.trim())
  if (!match) return
  form.display_name = `Năm học ${match[1]}-${match[2]}`
  form.starts_on = `${match[1]}-09-01`
  form.ends_on = `${match[2]}-08-31`
}

const openCreate = () => {
  Object.assign(form, { code: '', display_name: '', starts_on: '', ends_on: '' })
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
    await systemAdminApi.createAcademicYear({ ...form, code: form.code.trim() })
    toast.success('Đã thêm năm học', 'Hãy tạo mapping node cho các tỉnh trong năm học này.')
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = systemAdminErrorMessage(err, 'Không thể lưu năm học. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}

const makeCurrent = async (year: ManagedAcademicYear) => {
  const missing = activeProvinceCount.value - year.route_count
  const warning = missing > 0
    ? `\n\nCó ${missing} tỉnh chưa có mapping cho năm này: người dùng các tỉnh đó sẽ không đăng nhập được.`
    : ''
  if (!window.confirm(`Đặt ${year.display_name} làm năm học hiện tại?${warning}`)) return
  switching.value = true
  try {
    await systemAdminApi.setCurrentAcademicYear(year.code)
    toast.success('Đã đổi năm học hiện tại', year.display_name)
    await load()
  } catch (err) {
    toast.error('Không thể đổi năm học hiện tại', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    switching.value = false
  }
}

onMounted(load)
</script>

<style scoped>
@import '../SystemAdmin.css';
</style>
