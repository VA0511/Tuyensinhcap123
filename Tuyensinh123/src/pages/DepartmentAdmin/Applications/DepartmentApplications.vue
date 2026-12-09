<template>
  <PageLayout title="Hồ sơ học sinh" subtitle="Kiểm tra và xử lý hồ sơ tuyển sinh trong phạm vi quản lý">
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
            <option value="submitted">Chờ duyệt</option>
            <option value="under_review">Đang xử lý</option>
            <option value="approved">Đã duyệt</option>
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
                <th>Trạng thái hồ sơ</th>
                <th>Ngày nộp</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="app in paginatedApps" :key="app.key">
                <td><code>{{ app.id }}</code></td>
                <td>{{ app.student }}</td>
                <td>{{ app.school }}</td>
                <td><span class="wish-badge">{{ app.wish }}</span></td>
                <td><span class="status-badge" :class="app.statusClass">{{ app.status }}</span></td>
                <td>{{ app.submitted }}</td>
                <td>
                  <div class="action-buttons">
                    <button class="btn-icon" @click="viewDetail(app)" title="Xem chi tiết">
                      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
                    </button>
                    <template v-if="canReview && app.pending">
                      <button class="btn-icon success" :disabled="reviewing === app.uuid" @click="review(app, 'approved')" title="Duyệt">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"></polyline></svg>
                      </button>
                      <button class="btn-icon danger" :disabled="reviewing === app.uuid" @click="review(app, 'rejected')" title="Từ chối">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
                      </button>
                    </template>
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
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import { departmentAdminApi, type AdminApplication } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'

interface Application {
  key: string
  uuid: string
  pending: boolean
  id: string
  student: string
  school: string
  wish: string
  status: string
  statusCode: string
  statusClass: string
  submitted: string
}

const toast = useToast()
const authStore = useAuthStore()
const canReview = computed(() => authStore.hasPermission('application.review'))
const reviewing = ref('')
const schools = ref<string[]>([])
const applications = ref<Application[]>([])
const searchQuery = ref('')
const schoolFilter = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 10
const statusLabels: Record<string, string> = {
  submitted: 'Chờ duyệt', under_review: 'Đang xử lý', needs_correction: 'Đang xử lý',
  approved: 'Đã duyệt', rejected: 'Từ chối',
}
const statusClass = (status: string) => status === 'approved' ? 'approved'
  : status === 'rejected' ? 'rejected'
    : 'pending'

const filteredApps = computed(() => applications.value.filter(app => {
  const matchesSearch = `${app.student} ${app.id} ${app.school}`.toLowerCase().includes(searchQuery.value.toLowerCase())
  const matchesSchool = !schoolFilter.value || app.school === schoolFilter.value
  const matchesStatus = !statusFilter.value || app.statusCode === statusFilter.value
  return matchesSearch && matchesSchool && matchesStatus
}))
const totalPages = computed(() => Math.max(1, Math.ceil(filteredApps.value.length / pageSize)))
const paginatedApps = computed(() => filteredApps.value.slice((currentPage.value - 1) * pageSize, currentPage.value * pageSize))

watch([searchQuery, schoolFilter, statusFilter], () => {
  currentPage.value = 1
})

const loadApplications = async () => {
  try {
    const records = await departmentAdminApi.listApplications()
    applications.value = records.map((application: AdminApplication) => ({
      key: `${application.id}-${application.choice_number}`,
      uuid: application.id,
      pending: ['submitted', 'under_review', 'needs_correction'].includes(application.status),
      id: application.application_no,
      student: application.student_name,
      school: application.school_name,
      wish: String(application.choice_number),
      statusCode: application.status,
      status: statusLabels[application.status] ?? application.status,
      statusClass: statusClass(application.status),
      submitted: application.submitted_at ? new Date(application.submitted_at).toLocaleDateString('vi-VN') : '—',
    }))
    schools.value = [...new Set(applications.value.map(application => application.school))]
  } catch {
    toast.error('Không thể tải hồ sơ trong phạm vi Phòng', 'Vui lòng thử lại sau.')
  }
}

onMounted(loadApplications)

const REVIEW_ERRORS: Record<string, string> = {
  application_not_found: 'Hồ sơ không còn trong phạm vi xử lý hoặc đã bị rút. Vui lòng tải lại danh sách.',
  permission_denied: 'Tài khoản không có quyền duyệt hồ sơ.',
}

// Approves or rejects an application in the department's scope, then reloads.
const review = async (app: Application, status: 'approved' | 'rejected') => {
  if (status === 'rejected' && !confirm(`Từ chối hồ sơ ${app.id} của ${app.student}?`)) return
  reviewing.value = app.uuid
  try {
    await departmentAdminApi.reviewApplications({ application_ids: [app.uuid], status })
    await loadApplications()
    toast.success(status === 'approved' ? 'Đã duyệt hồ sơ' : 'Đã từ chối hồ sơ', `${app.id} · ${app.student}`)
  } catch (error: unknown) {
    const code = (error as { response?: { data?: { error?: string } } }).response?.data?.error
    toast.error('Không thể cập nhật hồ sơ', (code && REVIEW_ERRORS[code]) || 'Vui lòng thử lại sau.')
  } finally {
    reviewing.value = ''
  }
}

const viewDetail = (app: Application) => toast.info(app.student, `${app.id} · ${app.school} · ${app.status}`)
</script>

<style scoped>
@import './DepartmentApplications.css';
</style>