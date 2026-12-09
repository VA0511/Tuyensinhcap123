<template>
  <PageLayout title="Quản lý Node (DB)" subtitle="Quản lý các cơ sở dữ liệu nghiệp vụ theo tỉnh">
    <header class="page-header">
      <div>
        <p class="eyebrow">Khu vực quản trị hệ thống</p>
        <h1>Quản lý Node (DB)</h1>
        <p class="page-description">
          Mỗi node là một CSDL nghiệp vụ (kỳ thi, hồ sơ, kết quả). Chuỗi kết nối không lưu trong Gateway DB:
          node chỉ khai báo tên biến môi trường của backend chứa chuỗi kết nối.
        </p>
      </div>
      <div class="header-actions">
        <button class="btn-primary" @click="openCreate">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
          Thêm node
        </button>
      </div>
    </header>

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
              <th>Mã node</th>
              <th>Tên node</th>
              <th>Biến kết nối</th>
              <th>Mapping</th>
              <th>Trạng thái</th>
              <th>Kết nối</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="node in nodes" :key="node.code">
              <td><code>{{ node.code }}</code></td>
              <td>
                <span class="cell-main">{{ node.name }}</span>
                <span v-if="node.description" class="cell-sub">{{ node.description }}</span>
              </td>
              <td>
                <code>{{ node.connection_env }}</code>
                <span v-if="!node.env_configured" class="cell-sub" style="color: #b91c1c;">Chưa khai báo trên backend</span>
              </td>
              <td>{{ node.route_count }}</td>
              <td><span class="status-badge" :class="node.status">{{ NODE_STATUS_LABELS[node.status] || node.status }}</span></td>
              <td>
                <span v-if="checking[node.code]" class="status-badge inactive">Đang kiểm tra...</span>
                <span v-else-if="health[node.code]" class="status-badge" :class="healthClass(health[node.code]!)">
                  {{ healthLabel(health[node.code]!) }}
                </span>
                <span v-else class="cell-sub">Chưa kiểm tra</span>
              </td>
              <td>
                <div class="action-buttons">
                  <button class="btn-icon" title="Kiểm tra kết nối" :disabled="checking[node.code]" @click="checkNode(node)">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline></svg>
                  </button>
                  <button class="btn-icon" title="Chỉnh sửa" @click="openEdit(node)">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path></svg>
                  </button>
                  <button
                    class="btn-icon danger"
                    :title="node.route_count ? 'Node đang được dùng trong mapping' : 'Xóa node'"
                    :disabled="node.route_count > 0"
                    @click="removeNode(node)"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!nodes.length" class="empty-row">
              <td colspan="7">{{ loading ? 'Đang tải dữ liệu...' : 'Chưa có node nào.' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div v-if="modalOpen" class="modal-overlay" @click.self="closeModal">
      <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
        <div class="modal-header">
          <h3>{{ editingCode ? 'Cập nhật node' : 'Thêm node' }}</h3>
          <button type="button" class="btn-icon" title="Đóng" @click="closeModal">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
          </button>
        </div>
        <div class="modal-body">
          <div v-if="formError" class="form-error">{{ formError }}</div>
          <div class="form-row">
            <div class="form-field">
              <label for="node-code">Mã node</label>
              <input id="node-code" v-model="form.code" :disabled="!!editingCode" maxlength="60" placeholder="VD: NODE_03" required />
            </div>
            <div class="form-field">
              <label for="node-status">Trạng thái</label>
              <select id="node-status" v-model="form.status">
                <option value="active">Hoạt động</option>
                <option value="maintenance">Bảo trì</option>
                <option value="disabled">Vô hiệu</option>
              </select>
            </div>
          </div>
          <div class="form-field">
            <label for="node-name">Tên node</label>
            <input id="node-name" v-model="form.name" maxlength="200" placeholder="VD: Node Hải Phòng" required />
          </div>
          <div class="form-field">
            <label for="node-env">Biến môi trường chứa chuỗi kết nối</label>
            <input id="node-env" v-model="form.connection_env" maxlength="120" placeholder="VD: NODE_DATABASE_URL_NODE_03" required />
            <span class="form-hint">
              Phải bắt đầu bằng <code>PROVINCE_DATABASE_URL_</code> hoặc <code>NODE_DATABASE_URL_</code>.
              Khai báo biến này trong <code>.env</code> / docker-compose của backend.
            </span>
          </div>
          <div class="form-field">
            <label for="node-description">Mô tả</label>
            <textarea id="node-description" v-model="form.description" rows="2" maxlength="1000" placeholder="VD: CSDL tuyển sinh Hải Phòng"></textarea>
          </div>
          <span v-if="form.status !== 'active'" class="form-hint">
            Node không ở trạng thái "Hoạt động" sẽ không nhận truy vấn: các tỉnh được định tuyến tới node này sẽ tạm thời không đăng nhập được.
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
import PageLayout from '@/components/layout/PageLayout.vue'
import { systemAdminApi, type DatabaseNode, type DatabaseNodeStatus, type NodeHealth } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { NODE_STATUS_LABELS, systemAdminErrorMessage } from '../systemAdminErrors'

const toast = useToast()
const nodes = ref<DatabaseNode[]>([])
const loading = ref(true)
const health = reactive<Record<string, NodeHealth | undefined>>({})
const checking = reactive<Record<string, boolean>>({})

const modalOpen = ref(false)
const editingCode = ref('')
const saving = ref(false)
const formError = ref('')
const form = reactive({
  code: '',
  name: '',
  connection_env: '',
  status: 'active' as DatabaseNodeStatus,
  description: '',
})

const summaryStats = computed(() => [
  { label: 'Tổng node', value: nodes.value.length, color: '#3b82f6' },
  { label: 'Hoạt động', value: nodes.value.filter(n => n.status === 'active').length, color: '#10b981' },
  { label: 'Bảo trì / vô hiệu', value: nodes.value.filter(n => n.status !== 'active').length, color: '#f59e0b' },
  { label: 'Thiếu biến kết nối', value: nodes.value.filter(n => !n.env_configured).length, color: '#ef4444' },
])

const healthClass = (result: NodeHealth) => {
  if (result.reachable) return 'ok'
  return result.env_configured ? 'error' : 'warning'
}

const healthLabel = (result: NodeHealth) => {
  if (result.reachable) return `Kết nối tốt · ${result.latency_ms} ms`
  return result.env_configured ? 'Không kết nối được' : 'Thiếu biến kết nối'
}

const load = async () => {
  loading.value = true
  try {
    nodes.value = await systemAdminApi.listNodes()
  } catch (err) {
    toast.error('Không thể tải danh sách node', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  } finally {
    loading.value = false
  }
}

const checkNode = async (node: DatabaseNode) => {
  checking[node.code] = true
  try {
    health[node.code] = await systemAdminApi.checkNode(node.code)
  } catch (err) {
    toast.error('Không thể kiểm tra kết nối', systemAdminErrorMessage(err, node.name))
  } finally {
    checking[node.code] = false
  }
}

const openCreate = () => {
  editingCode.value = ''
  Object.assign(form, { code: '', name: '', connection_env: 'NODE_DATABASE_URL_', status: 'active', description: '' })
  formError.value = ''
  modalOpen.value = true
}

const openEdit = (node: DatabaseNode) => {
  editingCode.value = node.code
  Object.assign(form, {
    code: node.code,
    name: node.name,
    connection_env: node.connection_env,
    status: node.status,
    description: node.description || '',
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
  const payload = {
    name: form.name,
    connection_env: form.connection_env.trim().toUpperCase(),
    status: form.status,
    description: form.description,
  }
  try {
    if (editingCode.value) {
      await systemAdminApi.updateNode(editingCode.value, payload)
      delete health[editingCode.value]
      toast.success('Đã cập nhật node', form.name)
    } else {
      await systemAdminApi.createNode({ code: form.code.trim().toUpperCase(), ...payload })
      toast.success('Đã thêm node', 'Hãy kiểm tra kết nối và gán node cho tỉnh.')
    }
    modalOpen.value = false
    await load()
  } catch (err) {
    formError.value = systemAdminErrorMessage(err, 'Không thể lưu node. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}

const removeNode = async (node: DatabaseNode) => {
  if (!window.confirm(`Xóa node ${node.code}? Thao tác này không thể hoàn tác.`)) return
  try {
    await systemAdminApi.deleteNode(node.code)
    toast.success('Đã xóa node', node.code)
    await load()
  } catch (err) {
    toast.error('Không thể xóa node', systemAdminErrorMessage(err, 'Vui lòng thử lại sau.'))
  }
}

onMounted(load)
</script>

<style scoped>
@import '../SystemAdmin.css';
</style>
