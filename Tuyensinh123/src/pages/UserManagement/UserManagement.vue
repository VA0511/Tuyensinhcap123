<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
    <header class="page-header">
      <div>
        <p class="eyebrow">{{ eyebrow }}</p>
        <h1>{{ pageTitle }}</h1>
        <p class="page-description">{{ pageDescription }}</p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" :disabled="!options || !options.roles.length" @click="openCreate">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          {{ isSystem ? 'Tạo Admin tỉnh' : 'Tạo tài khoản' }}
        </button>
      </div>
    </header>

    <section class="filter-bar">
      <div class="search-box">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
        <input v-model="searchQuery" type="text" placeholder="Tìm theo tên đăng nhập, họ tên, email, đơn vị..." />
      </div>
      <div class="filter-group">
        <select v-if="isSystem" v-model="provinceFilter" class="filter-select">
          <option value="">Tất cả tỉnh/thành</option>
          <option v-for="province in options?.provinces || []" :key="province.code" :value="province.code">{{ province.name }}</option>
        </select>
        <select v-if="(options?.roles.length || 0) > 1" v-model="roleFilter" class="filter-select">
          <option value="">Tất cả vai trò</option>
          <option v-for="role in options?.roles || []" :key="role.role_code" :value="role.role_code">{{ ROLE_LABELS[role.role_code] }}</option>
        </select>
        <select v-model="statusFilter" class="filter-select">
          <option value="">Tất cả trạng thái</option>
          <option value="active">Hoạt động</option>
          <option value="locked">Đã khóa</option>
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
              <th>Tài khoản</th>
              <th>Vai trò</th>
              <th>{{ isSystem ? 'Tỉnh/thành' : 'Đơn vị' }}</th>
              <th>Liên hệ</th>
              <th>Trạng thái</th>
              <th>Đăng nhập gần nhất</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="user in filteredUsers" :key="user.id + user.role_code">
              <td>
                <span class="cell-main">{{ user.display_name }}</span>
                <span class="cell-sub"><code>{{ user.username }}</code></span>
              </td>
              <td>{{ ROLE_LABELS[user.role_code] || user.role_code }}</td>
              <td>
                <span v-if="user.unit_name">{{ user.unit_name }}</span>
                <span v-else class="status-badge warning">Chưa gán đơn vị</span>
                <span v-if="user.unit_type && !isSystem" class="cell-sub">{{ UNIT_LABELS[user.unit_type] }}</span>
              </td>
              <td>
                {{ user.email || '—' }}
                <span v-if="user.phone" class="cell-sub">{{ user.phone }}</span>
              </td>
              <td>
                <span class="status-badge" :class="user.status === 'active' ? 'active' : user.status === 'locked' ? 'error' : 'inactive'">
                  {{ STATUS_LABELS[user.status] || user.status }}
                </span>
              </td>
              <td>{{ user.last_login_at ? formatDate(user.last_login_at) : 'Chưa đăng nhập' }}</td>
              <td>
                <div class="action-buttons">
                  <button
                    v-if="user.status === 'active'"
                    class="btn-icon danger"
                    title="Khóa tài khoản"
                    :disabled="updating[user.id]"
                    @click="changeStatus(user, 'locked')"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect><path d="M7 11V7a5 5 0 0 1 10 0v4"></path></svg>
                  </button>
                  <button
                    v-else
                    class="btn-icon"
                    title="Mở khóa tài khoản"
                    :disabled="updating[user.id]"
                    @click="changeStatus(user, 'active')"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect><path d="M7 11V7a5 5 0 0 1 9.9-1"></path></svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!filteredUsers.length" class="empty-row">
              <td colspan="7">{{ loading ? 'Đang tải dữ liệu...' : 'Chưa có tài khoản phù hợp.' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="modalOpen && options" class="modal-overlay" @click.self="closeModal">
      <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
        <div class="modal-header">
          <h3>{{ isSystem ? 'Tạo Admin tỉnh' : 'Tạo tài khoản' }}</h3>
          <button type="button" class="btn-icon" title="Đóng" @click="closeModal">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
          </button>
        </div>
        <div class="modal-body">
          <div v-if="formError" class="form-error">{{ formError }}</div>

          <div class="form-row">
            <div class="form-field">
              <label for="user-role">Vai trò</label>
              <select id="user-role" v-model="form.role_code" :disabled="options.roles.length === 1" required>
                <option v-for="role in options.roles" :key="role.role_code" :value="role.role_code">{{ ROLE_LABELS[role.role_code] }}</option>
              </select>
            </div>

            <div v-if="selectedUnitType === 'province'" class="form-field">
              <label for="user-province">Tỉnh/thành</label>
              <select id="user-province" v-model="form.province_code" required>
                <option value="" disabled>Chọn tỉnh/thành</option>
                <option v-for="province in options.provinces" :key="province.code" :value="province.code" :disabled="province.has_admin">
                  {{ province.name }}{{ province.has_admin ? ' (đã có Admin)' : '' }}
                </option>
              </select>
            </div>
            <div v-else class="form-field">
              <label for="user-unit">{{ UNIT_LABELS[selectedUnitType] || 'Đơn vị' }}</label>
              <select id="user-unit" v-model="form.unit_id" required>
                <option value="" disabled>Chọn {{ (UNIT_LABELS[selectedUnitType] || 'đơn vị').toLowerCase() }}</option>
                <option v-for="unit in unitOptions" :key="unit.id" :value="unit.id">{{ unit.name }}</option>
              </select>
            </div>
          </div>
          <span v-if="selectedUnitType === 'province'" class="form-hint">Mỗi tỉnh/thành chỉ có một tài khoản Admin tỉnh.</span>
          <span v-else-if="!unitOptions.length" class="form-hint">Không có {{ (UNIT_LABELS[selectedUnitType] || 'đơn vị').toLowerCase() }} đang hoạt động trong phạm vi quản lý.</span>

          <div class="form-row">
            <div class="form-field">
              <label for="user-username">Tên đăng nhập</label>
              <input id="user-username" v-model="form.username" maxlength="60" autocomplete="off" placeholder="VD: TranVanBinh" required />
            </div>
            <div class="form-field">
              <label for="user-name">Họ và tên</label>
              <input id="user-name" v-model="form.display_name" maxlength="200" placeholder="VD: Trần Văn Bình" required />
            </div>
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="user-email">Email</label>
              <input id="user-email" v-model="form.email" type="email" maxlength="320" placeholder="Không bắt buộc" />
            </div>
            <div class="form-field">
              <label for="user-phone">Số điện thoại</label>
              <input id="user-phone" v-model="form.phone" maxlength="20" placeholder="Không bắt buộc" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="user-password">Mật khẩu</label>
              <input id="user-password" v-model="form.password" type="password" minlength="8" maxlength="72" autocomplete="new-password" required />
            </div>
            <div class="form-field">
              <label for="user-password-confirm">Nhập lại mật khẩu</label>
              <input id="user-password-confirm" v-model="passwordConfirm" type="password" minlength="8" maxlength="72" autocomplete="new-password" required />
            </div>
          </div>
          <span class="form-hint">Tên đăng nhập gồm 3–60 ký tự chữ, số, ".", "_" hoặc "-". Mật khẩu tối thiểu 8 ký tự.</span>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn-secondary" @click="closeModal">Hủy</button>
          <button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Đang tạo...' : 'Tạo tài khoản' }}</button>
        </div>
      </form>
    </div>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import {
  userManagementApi,
  type ManagedRoleCode,
  type ManagedUser,
  type ManagedUnitType,
  type UserManagementOptions,
} from '@/services/api'
import { useToast } from '@/composables/useToast'
import { formatDate } from '../SystemAdmin/systemAdminErrors'

const ROLE_LABELS: Record<string, string> = {
  province_admin: 'Admin tỉnh',
  department_admin: 'Admin phòng',
  district_admin: 'Admin huyện',
  school_admin: 'Admin trường',
  teacher: 'Giáo viên',
}

const UNIT_LABELS: Record<string, string> = {
  province: 'Tỉnh/thành',
  department: 'Phòng ban',
  district: 'Huyện/quận',
  school: 'Trường',
}

const STATUS_LABELS: Record<string, string> = {
  active: 'Hoạt động',
  locked: 'Đã khóa',
  disabled: 'Vô hiệu',
  pending: 'Chờ kích hoạt',
}

const ERROR_MESSAGES: Record<string, string> = {
  scope_missing: 'Tài khoản của bạn chưa được gán đơn vị quản lý.',
  role_not_allowed: 'Bạn không được tạo tài khoản với vai trò này.',
  unit_not_allowed: 'Đơn vị đã chọn nằm ngoài phạm vi quản lý hoặc đã ngừng hoạt động.',
  username_taken: 'Tên đăng nhập đã được sử dụng.',
  email_taken: 'Email đã được sử dụng.',
  province_admin_exists: 'Tỉnh/thành này đã có Admin tỉnh.',
  province_unavailable: 'Tỉnh/thành chưa hoạt động hoặc chưa có node dữ liệu cho năm học hiện tại.',
  user_not_found: 'Không tìm thấy tài khoản.',
  user_out_of_scope: 'Tài khoản này nằm ngoài phạm vi quản lý của bạn.',
  cannot_update_self: 'Bạn không thể đổi trạng thái tài khoản của chính mình.',
  forbidden: 'Bạn không có quyền quản lý người dùng.',
}

const VALIDATION_MESSAGES: Record<string, string> = {
  "Username must be 3-60 letters, digits, '.', '_' or '-'": 'Tên đăng nhập gồm 3–60 ký tự chữ, số, ".", "_" hoặc "-".',
  'Password must be 8-72 characters': 'Mật khẩu phải có 8–72 ký tự.',
  'Display name is required (at most 200 characters)': 'Vui lòng nhập họ và tên (tối đa 200 ký tự).',
  'Email is invalid': 'Email không hợp lệ.',
  'Phone number is invalid': 'Số điện thoại không hợp lệ.',
  'Province is required': 'Vui lòng chọn tỉnh/thành.',
  'Unit is required': 'Vui lòng chọn đơn vị.',
  'Status must be active or locked': 'Trạng thái không hợp lệ.',
}

const errorMessage = (err: unknown, fallback: string): string => {
  const data = (err as { response?: { data?: { error?: string; message?: string } } })?.response?.data
  if (!data) return fallback
  if (data.error === 'validation_error' && data.message) return VALIDATION_MESSAGES[data.message] || data.message
  return (data.error && ERROR_MESSAGES[data.error]) || fallback
}

const toast = useToast()
const options = ref<UserManagementOptions | null>(null)
const users = ref<ManagedUser[]>([])
const loading = ref(true)
const updating = reactive<Record<string, boolean>>({})

const searchQuery = ref('')
const roleFilter = ref('')
const statusFilter = ref('')
const provinceFilter = ref('')

const isSystem = computed(() => options.value?.actor_role === 'system_admin')

const eyebrow = computed(() => ({
  system_admin: 'Khu vực quản trị hệ thống',
  province_admin: 'Khu vực quản trị Sở GD&ĐT',
  department_admin: 'Khu vực quản trị phòng',
  district_admin: 'Khu vực quản trị huyện',
} as Record<string, string>)[options.value?.actor_role || ''] || 'Quản lý người dùng')

const pageTitle = computed(() => isSystem.value ? 'Admin tỉnh' : 'Quản lý người dùng')
const pageDescription = computed(() => {
  if (isSystem.value) return 'Tạo và quản lý tài khoản Admin tỉnh. Mỗi tỉnh/thành có một Admin tỉnh.'
  if (options.value?.actor_role === 'province_admin') {
    return 'Tạo tài khoản Admin phòng, Admin huyện, Admin trường và Giáo viên trong tỉnh.'
  }
  return 'Tạo tài khoản Admin trường và Giáo viên cho các trường trong phạm vi quản lý.'
})

const filteredUsers = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return users.value.filter(user => {
    const matchesSearch = !query || [user.username, user.display_name, user.email || '', user.unit_name]
      .some(value => value.toLowerCase().includes(query))
    const matchesRole = !roleFilter.value || user.role_code === roleFilter.value
    const matchesStatus = !statusFilter.value || user.status === statusFilter.value
    const matchesProvince = !provinceFilter.value || user.province_code === provinceFilter.value
    return matchesSearch && matchesRole && matchesStatus && matchesProvince
  })
})

const summaryStats = computed(() => {
  const stats = [
    { label: 'Tổng tài khoản', value: users.value.length, color: '#3b82f6' },
    { label: 'Hoạt động', value: users.value.filter(u => u.status === 'active').length, color: '#10b981' },
    { label: 'Đã khóa', value: users.value.filter(u => u.status === 'locked').length, color: '#ef4444' },
  ]
  if (isSystem.value) {
    stats.push({
      label: 'Tỉnh chưa có Admin',
      value: (options.value?.provinces || []).filter(p => !p.has_admin).length,
      color: '#f59e0b',
    })
  } else {
    for (const role of options.value?.roles || []) {
      stats.push({
        label: ROLE_LABELS[role.role_code] || role.role_code,
        value: users.value.filter(u => u.role_code === role.role_code).length,
        color: '#8b5cf6',
      })
    }
  }
  return stats
})

// Create form
const modalOpen = ref(false)
const saving = ref(false)
const formError = ref('')
const passwordConfirm = ref('')
const form = reactive({
  role_code: '' as ManagedRoleCode | '',
  province_code: '',
  unit_id: '',
  username: '',
  display_name: '',
  email: '',
  phone: '',
  password: '',
})

const selectedUnitType = computed<ManagedUnitType | ''>(() =>
  options.value?.roles.find(role => role.role_code === form.role_code)?.unit_type || '')

const unitOptions = computed(() =>
  (options.value?.units || []).filter(unit => unit.type === selectedUnitType.value))

watch(() => form.role_code, () => {
  form.unit_id = ''
})

const load = async () => {
  loading.value = true
  try {
    const [optionResult, userResult] = await Promise.all([
      userManagementApi.getOptions(),
      userManagementApi.listUsers(),
    ])
    options.value = optionResult
    users.value = userResult
  } catch (err) {
    toast.error('Không thể tải danh sách tài khoản', errorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  if (!options.value) return
  Object.assign(form, {
    role_code: options.value.roles[0]?.role_code || '',
    province_code: '',
    unit_id: '',
    username: '',
    display_name: '',
    email: '',
    phone: '',
    password: '',
  })
  passwordConfirm.value = ''
  formError.value = ''
  modalOpen.value = true
}

const closeModal = () => {
  if (!saving.value) modalOpen.value = false
}

const submit = async () => {
  formError.value = ''
  if (form.password !== passwordConfirm.value) {
    formError.value = 'Mật khẩu nhập lại không khớp.'
    return
  }
  if (!form.role_code) return
  saving.value = true
  try {
    const created = await userManagementApi.createUser({
      username: form.username.trim(),
      password: form.password,
      display_name: form.display_name,
      email: form.email,
      phone: form.phone,
      role_code: form.role_code,
      province_code: selectedUnitType.value === 'province' ? form.province_code : undefined,
      unit_id: selectedUnitType.value === 'province' ? undefined : form.unit_id,
    })
    toast.success('Đã tạo tài khoản', `${created.display_name} · ${ROLE_LABELS[created.role_code]}`)
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = errorMessage(err, 'Không thể tạo tài khoản. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}

const changeStatus = async (user: ManagedUser, status: 'active' | 'locked') => {
  const action = status === 'locked' ? 'Khóa' : 'Mở khóa'
  const note = status === 'locked' ? '\nNgười dùng sẽ không thể đăng nhập lại cho tới khi được mở khóa.' : ''
  if (!window.confirm(`${action} tài khoản ${user.username}?${note}`)) return
  updating[user.id] = true
  try {
    await userManagementApi.setStatus(user.id, status)
    toast.success(`Đã ${action.toLowerCase()} tài khoản`, user.display_name)
    await load()
  } catch (err) {
    toast.error(`Không thể ${action.toLowerCase()} tài khoản`, errorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    updating[user.id] = false
  }
}

onMounted(load)
</script>

<style scoped>
@import '../SystemAdmin/SystemAdmin.css';
</style>
