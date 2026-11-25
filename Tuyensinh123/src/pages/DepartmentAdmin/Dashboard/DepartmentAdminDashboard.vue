<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Phòng GD&ĐT</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin Phòng</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">PG</span>
        <div>
          <h2>Chào mừng đến cổng quản trị Phòng GD&ĐT</h2>
          <p>Quản lý các trường trong phạm vi quản lý, kiểm soát hồ sơ và phân bổ chỉ tiêu.</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'department-admin-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f97316, #ea580c);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">12</p>
            <p class="stat-label">Trường quản lý</p>
          </div>
          <span class="stat-trend positive">1 trường mới</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">2,840</p>
            <p class="stat-label">Hồ sơ trong quản lý</p>
          </div>
          <span class="stat-trend positive">+156 tuần này</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">3,200 / 3,500</p>
            <p class="stat-label">Chỉ tiêu đã phân bổ</p>
          </div>
          <span class="stat-trend neutral">Còn 300 suất</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #ef4444, #dc2626);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"></path><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">47</p>
            <p class="stat-label">Hồ sơ cần kiểm tra</p>
          </div>
          <span class="stat-trend negative">Ưu tiên xử lý</span>
        </div>
      </section>

      <section class="charts-section" v-if="route.name === 'department-admin-dashboard'">
        <div class="chart-card">
          <div class="chart-header">
            <h3>Tỷ lệ hoàn thành hồ sơ theo trường</h3>
          </div>
          <div class="chart-placeholder school-progress">
            <div class="school-progress-row" v-for="school in schoolProgress" :key="school.id">
              <div class="school-info">
                <span class="school-name">{{ school.name }}</span>
                <span class="school-rate">{{ school.complete }}% hoàn thành</span>
              </div>
              <div class="progress-bar">
                <div class="progress-fill" :style="{ width: school.complete + '%', background: school.color }"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-header">
            <h3>Hồ sơ cần kiểm tra theo ngày</h3>
          </div>
          <div class="chart-placeholder mini-area">
            <canvas ref="inspectionChart" width="400" height="200"></canvas>
          </div>
        </div>
      </section>

      <section class="inspection-list" v-if="route.name === 'department-admin-dashboard'">
        <div class="section-header">
          <h3>Hồ sơ cần kiểm tra gấp</h3>
          <router-link to="/department-admin/inspections" class="view-all">Xem tất cả</router-link>
        </div>
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã hồ sơ</th>
                <th>Học sinh</th>
                <th>Trường</th>
                <th>Vấn đề</th>
                <th>Ngày nộp</th>
                <th>Mức độ</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in urgentInspections" :key="item.id">
                <td><code>{{ item.id }}</code></td>
                <td>{{ item.student }}</td>
                <td>{{ item.school }}</td>
                <td>{{ item.issue }}</td>
                <td>{{ item.date }}</td>
                <td><span class="priority-badge" :class="item.priorityClass">{{ item.priority }}</span></td>
                <td>
                  <button class="btn-icon" @click="inspect(item.id)" title="Kiểm tra">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"></path><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7"></path></svg>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <template v-if="route.name !== 'department-admin-dashboard'">
        <section class="department-work-page">
          <div v-if="route.name === 'department-admin-quotas'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="quotaSearch" type="search" placeholder="Tìm trường hoặc mã trường" aria-label="Tìm trường" />
              </div>
              <div class="department-filter">
                <select v-model="quotaStatus" aria-label="Lọc trạng thái chỉ tiêu">
                  <option value="">Tất cả trạng thái</option>
                  <option value="open">Đang mở</option>
                  <option value="full">Đã đầy</option>
                  <option value="submitted">Chờ duyệt</option>
                </select>
                <button type="button" class="department-primary" @click="openQuotaForm">Phân bổ chỉ tiêu</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Tổng chỉ tiêu</span><strong>3.500</strong></div>
              <div><span>Đã phân bổ</span><strong>3.200</strong></div>
              <div><span>Còn lại</span><strong>300</strong></div>
              <div><span>Trường đã nhận</span><strong>10/12</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã trường</th><th>Tên trường</th><th>Chỉ tiêu cấp sở</th><th>Đã phân bổ</th><th>Còn lại</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="quota in filteredQuotas" :key="quota.id">
                    <td><code>{{ quota.code }}</code></td><td>{{ quota.school }}</td><td>{{ quota.assigned }}</td><td>{{ quota.allocated }}</td><td>{{ quota.remaining }}</td>
                    <td><span :class="['department-badge', quota.status]">{{ quota.statusLabel }}</span></td>
                    <td><div class="department-actions"><button type="button" @click="editQuota(quota)">Sửa</button><button type="button" @click="submitQuota(quota)" :disabled="quota.status === 'submitted'">Gửi duyệt</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-inspections'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="inspectionSearch" type="search" placeholder="Tìm mã hồ sơ, học sinh hoặc trường" aria-label="Tìm hồ sơ cần kiểm tra" />
              </div>
              <div class="department-filter">
                <select v-model="inspectionPriority" aria-label="Lọc mức độ">
                  <option value="">Tất cả mức độ</option>
                  <option value="Cao">Cao</option>
                  <option value="Trung bình">Trung bình</option>
                  <option value="Thấp">Thấp</option>
                </select>
                <button type="button" class="department-primary" @click="approveAllInspections">Duyệt hồ sơ hợp lệ</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Chờ kiểm tra</span><strong>{{ inspections.length }}</strong></div>
              <div><span>Mức độ cao</span><strong>{{ inspections.filter(i => i.priority === 'Cao').length }}</strong></div>
              <div><span>Đã duyệt</span><strong>{{ approvedInspectionCount }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã hồ sơ</th><th>Học sinh</th><th>Trường</th><th>Vấn đề</th><th>Mức độ</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="item in filteredInspections" :key="item.id">
                    <td><code>{{ item.id }}</code></td><td>{{ item.student }}</td><td>{{ item.school }}</td><td>{{ item.issue }}</td>
                    <td><span :class="['department-badge', item.priorityClass]">{{ item.priority }}</span></td><td>{{ item.status }}</td>
                    <td><div class="department-actions"><button type="button" @click="inspectItem(item)">Kiểm tra</button><button type="button" :disabled="item.status !== 'Chờ kiểm tra'" @click="approveInspection(item)">Duyệt</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-reports'" class="department-table-card">
            <div class="department-toolbar">
              <div class="department-search">
                <MagnifyingGlassIcon class="icon" aria-hidden="true" />
                <input v-model="reportSearch" type="search" placeholder="Tìm tên báo cáo" aria-label="Tìm báo cáo" />
              </div>
              <div class="department-filter">
                <select v-model="reportPeriod" aria-label="Chọn kỳ báo cáo">
                  <option value="">Tất cả kỳ</option>
                  <option value="Tháng 5/2026">Tháng 5/2026</option>
                  <option value="Năm 2026">Năm 2026</option>
                </select>
                <button type="button" class="department-primary" @click="createReport">Tạo báo cáo</button>
              </div>
            </div>
            <div class="department-stats">
              <div><span>Tổng báo cáo</span><strong>{{ reports.length }}</strong></div>
              <div><span>Đã xuất</span><strong>{{ reports.filter(r => r.status === 'Đã xuất').length }}</strong></div>
              <div><span>Đang xử lý</span><strong>{{ reports.filter(r => r.status === 'Đang xử lý').length }}</strong></div>
            </div>
            <div class="department-table-wrap">
              <table class="department-table">
                <thead><tr><th>Mã báo cáo</th><th>Tên báo cáo</th><th>Kỳ dữ liệu</th><th>Ngày tạo</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
                <tbody>
                  <tr v-for="report in filteredReports" :key="report.id">
                    <td><code>{{ report.id }}</code></td><td>{{ report.title }}</td><td>{{ report.period }}</td><td>{{ report.created }}</td>
                    <td><span :class="['department-badge', report.statusClass]">{{ report.status }}</span></td>
                    <td><div class="department-actions"><button type="button" @click="previewReport(report)">Xem</button><button type="button" @click="exportReport(report)">Xuất</button></div></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else-if="route.name === 'department-admin-settings'" class="department-settings-card">
            <div class="department-settings-header"><h2>Cấu hình Phòng GD&ĐT</h2><p>Thông tin và quy tắc xử lý hồ sơ của đơn vị.</p></div>
            <div class="department-settings-grid">
              <label>Tên phòng GD&ĐT<input v-model="departmentSettings.name" type="text" /></label>
              <label>Mã đơn vị<input v-model="departmentSettings.code" type="text" /></label>
              <label>Email liên hệ<input v-model="departmentSettings.email" type="email" /></label>
              <label>Thời hạn bổ sung<input v-model="departmentSettings.deadline" type="date" /></label>
            </div>
            <fieldset class="department-options">
              <legend>Quy tắc xử lý</legend>
              <label><input v-model="departmentSettings.autoNotify" type="checkbox" /> Tự động gửi thông báo khi hồ sơ đổi trạng thái</label>
              <label><input v-model="departmentSettings.requireReview" type="checkbox" /> Bắt buộc rà soát trước khi duyệt</label>
              <label><input v-model="departmentSettings.allowSupplement" type="checkbox" /> Cho phép phụ huynh bổ sung hồ sơ</label>
            </fieldset>
            <div class="department-settings-actions"><button type="button" class="department-secondary" @click="resetSettings">Khôi phục</button><button type="button" class="department-primary" @click="saveSettings">Lưu cài đặt</button></div>
          </div>

          <div v-else class="department-table-card">
            <div class="department-toolbar"><div class="department-search"><MagnifyingGlassIcon class="icon" aria-hidden="true" /><input v-model="schoolSearch" type="search" placeholder="Tìm trường quản lý" aria-label="Tìm trường" /></div></div>
            <div class="department-table-wrap"><table class="department-table"><thead><tr><th>Mã trường</th><th>Tên trường</th><th>Cấp học</th><th>Hồ sơ</th><th>Chỉ tiêu</th><th>Trạng thái</th></tr></thead><tbody><tr v-for="school in filteredManagedSchools" :key="school.code"><td><code>{{ school.code }}</code></td><td>{{ school.name }}</td><td>{{ school.level }}</td><td>{{ school.applications }}</td><td>{{ school.quota }}</td><td><span class="department-badge open">Hoạt động</span></td></tr></tbody></table></div>
          </div>
        </section>
      </template>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'

const route = useRoute()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Quản lý tuyển sinh cấp phòng.'))

const schoolProgress = ref([
  { id: 1, name: 'THPT Chuyên A', complete: 92, color: '#10b981' },
  { id: 2, name: 'THPT B', complete: 78, color: '#3b82f6' },
  { id: 3, name: 'THCS C', complete: 65, color: '#f59e0b' },
  { id: 4, name: 'THPT D', complete: 88, color: '#10b981' },
  { id: 5, name: 'THCS E', complete: 45, color: '#f97316' },
  { id: 6, name: 'THPT F', complete: 71, color: '#3b82f6' },
  { id: 7, name: 'THCS G', complete: 83, color: '#10b981' },
  { id: 8, name: 'THPT H', complete: 56, color: '#f59e0b' },
])

const urgentInspections = ref([
  { id: 'HS-2026-045', student: 'Nguyễn Văn X', school: 'THPT Chuyên A', issue: 'CCCD không khớp', date: '24/05/2026', priority: 'Cao', priorityClass: 'high' },
  { id: 'HS-2026-052', student: 'Trần Thị Y', school: 'THPT B', issue: 'Học bạ thiếu trang', date: '24/05/2026', priority: 'Cao', priorityClass: 'high' },
  { id: 'HS-2026-067', student: 'Lê Văn Z', school: 'THCS C', issue: 'Địa chỉ không hợp lệ', date: '23/05/2026', priority: 'Trung bình', priorityClass: 'medium' },
  { id: 'HS-2026-071', student: 'Phạm Thị T', school: 'THPT D', issue: 'Ảnh hồ sơ mờ', date: '23/05/2026', priority: 'Thấp', priorityClass: 'low' },
  { id: 'HS-2026-089', student: 'Hoàng Văn U', school: 'THCS E', issue: 'Thiếu chữ ký phụ huynh', date: '22/05/2026', priority: 'Trung bình', priorityClass: 'medium' },
])

const quotaSearch = ref('')
const quotaStatus = ref('')
const quotas = ref([
  { id: 1, code: 'THPT-001', school: 'THPT Chuyên A', assigned: 500, allocated: 480, remaining: 20, status: 'open', statusLabel: 'Đang mở' },
  { id: 2, code: 'THPT-002', school: 'THPT B', assigned: 420, allocated: 420, remaining: 0, status: 'full', statusLabel: 'Đã đầy' },
  { id: 3, code: 'THCS-003', school: 'THCS C', assigned: 360, allocated: 300, remaining: 60, status: 'submitted', statusLabel: 'Chờ duyệt' },
  { id: 4, code: 'THPT-004', school: 'THPT D', assigned: 390, allocated: 370, remaining: 20, status: 'open', statusLabel: 'Đang mở' }
])

const filteredQuotas = computed(() => quotas.value.filter(quota =>
  (!quotaStatus.value || quota.status === quotaStatus.value) &&
  (!quotaSearch.value || `${quota.code} ${quota.school}`.toLowerCase().includes(quotaSearch.value.toLowerCase()))
))

const inspectionSearch = ref('')
const inspectionPriority = ref('')
const inspections = ref([
  { id: 'HS-2026-045', student: 'Nguyễn Văn X', school: 'THPT Chuyên A', issue: 'CCCD không khớp', priority: 'Cao', priorityClass: 'high', status: 'Chờ kiểm tra' },
  { id: 'HS-2026-052', student: 'Trần Thị Y', school: 'THPT B', issue: 'Học bạ thiếu trang', priority: 'Cao', priorityClass: 'high', status: 'Chờ kiểm tra' },
  { id: 'HS-2026-067', student: 'Lê Văn Z', school: 'THCS C', issue: 'Địa chỉ không hợp lệ', priority: 'Trung bình', priorityClass: 'medium', status: 'Chờ kiểm tra' },
  { id: 'HS-2026-071', student: 'Phạm Thị T', school: 'THPT D', issue: 'Ảnh hồ sơ mờ', priority: 'Thấp', priorityClass: 'low', status: 'Đã duyệt' }
])
const filteredInspections = computed(() => inspections.value.filter(item =>
  (!inspectionPriority.value || item.priority === inspectionPriority.value) &&
  (!inspectionSearch.value || `${item.id} ${item.student} ${item.school}`.toLowerCase().includes(inspectionSearch.value.toLowerCase()))
))
const approvedInspectionCount = computed(() => inspections.value.filter(item => item.status === 'Đã duyệt').length)

const reportSearch = ref('')
const reportPeriod = ref('')
const reports = ref([
  { id: 'BC-001', title: 'Báo cáo hồ sơ đăng ký', period: 'Tháng 5/2026', created: '25/05/2026', status: 'Đã xuất', statusClass: 'open' },
  { id: 'BC-002', title: 'Báo cáo phân bổ chỉ tiêu', period: 'Năm 2026', created: '24/05/2026', status: 'Đang xử lý', statusClass: 'submitted' },
  { id: 'BC-003', title: 'Báo cáo trường chưa đạt tiến độ', period: 'Tháng 5/2026', created: '23/05/2026', status: 'Đã xuất', statusClass: 'open' }
])
const filteredReports = computed(() => reports.value.filter(report =>
  (!reportPeriod.value || report.period === reportPeriod.value) &&
  (!reportSearch.value || `${report.id} ${report.title}`.toLowerCase().includes(reportSearch.value.toLowerCase()))
))

const schoolSearch = ref('')
const managedSchools = ref([
  { code: 'THPT-001', name: 'THPT Chuyên A', level: 'THPT', applications: 780, quota: 500 },
  { code: 'THPT-002', name: 'THPT B', level: 'THPT', applications: 420, quota: 420 },
  { code: 'THCS-003', name: 'THCS C', level: 'THCS', applications: 340, quota: 360 },
  { code: 'THPT-004', name: 'THPT D', level: 'THPT', applications: 390, quota: 390 }
])
const filteredManagedSchools = computed(() => managedSchools.value.filter(school =>
  !schoolSearch.value || `${school.code} ${school.name}`.toLowerCase().includes(schoolSearch.value.toLowerCase())
))

const departmentSettings = ref({
  name: 'Phòng GD&ĐT Quận 1',
  code: 'PGD-001',
  email: 'tuyensinh@example.com',
  deadline: '2026-07-10',
  autoNotify: true,
  requireReview: true,
  allowSupplement: true
})
const defaultDepartmentSettings = {
  name: 'Phòng GD&ĐT Quận 1',
  code: 'PGD-001',
  email: 'tuyensinh@example.com',
  deadline: '2026-07-10',
  autoNotify: true,
  requireReview: true,
  allowSupplement: true
}

const inspectionChart = ref<HTMLCanvasElement | null>(null)

onMounted(() => {
  if (inspectionChart.value) {
    const ctx = inspectionChart.value.getContext('2d')
    if (ctx) {
      drawMiniAreaChart(ctx)
    }
  }
})

const drawMiniAreaChart = (ctx: CanvasRenderingContext2D) => {
  const width = 400
  const height = 200
  const padding = 40
  const data = [5, 12, 8, 15, 22, 18, 10, 25, 30, 28, 20, 15]
  const maxVal = Math.max(...data)

  ctx.clearRect(0, 0, width, height)

  // Gradient area
  const gradient = ctx.createLinearGradient(0, 0, 0, height)
  gradient.addColorStop(0, 'rgba(249, 115, 22, 0.3)')
  gradient.addColorStop(1, 'rgba(249, 115, 22, 0)')

  ctx.beginPath()
  ctx.moveTo(padding, height - padding)

  data.forEach((val, i) => {
    const x = padding + (i / (data.length - 1)) * (width - 2 * padding)
    const y = height - padding - (val / maxVal) * (height - 2 * padding)
    if (i === 0) ctx.lineTo(x, y)
    else ctx.lineTo(x, y)
  })

  ctx.lineTo(width - padding, height - padding)
  ctx.closePath()
  ctx.fillStyle = gradient
  ctx.fill()

  // Line
  ctx.beginPath()
  data.forEach((val, i) => {
    const x = padding + (i / (data.length - 1)) * (width - 2 * padding)
    const y = height - padding - (val / maxVal) * (height - 2 * padding)
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  })
  ctx.strokeStyle = '#f97316'
  ctx.lineWidth = 2
  ctx.stroke()

  // Dots
  data.forEach((val, i) => {
    const x = padding + (i / (data.length - 1)) * (width - 2 * padding)
    const y = height - padding - (val / maxVal) * (height - 2 * padding)
    ctx.beginPath()
    ctx.arc(x, y, 4, 0, Math.PI * 2)
    ctx.fillStyle = '#f97316'
    ctx.fill()
    ctx.beginPath()
    ctx.arc(x, y, 2, 0, Math.PI * 2)
    ctx.fillStyle = '#fff'
    ctx.fill()
  })
}

const inspect = (id: string) => {
  alert(`Kiểm tra hồ sơ: ${id}`)
}

const openQuotaForm = () => {
  alert('Mở biểu mẫu phân bổ chỉ tiêu cho trường')
}

const editQuota = (quota: (typeof quotas.value)[number]) => {
  const input = window.prompt(`Chỉnh sửa chỉ tiêu đã phân bổ cho ${quota.school}`, String(quota.allocated))
  if (input === null) return
  const value = Number(input)
  if (!Number.isFinite(value) || value < 0 || value > quota.assigned) {
    alert('Chỉ tiêu không hợp lệ')
    return
  }
  quota.allocated = value
  quota.remaining = quota.assigned - value
  quota.status = quota.remaining === 0 ? 'full' : 'open'
  quota.statusLabel = quota.remaining === 0 ? 'Đã đầy' : 'Đang mở'
}

const submitQuota = (quota: (typeof quotas.value)[number]) => {
  quota.status = 'submitted'
  quota.statusLabel = 'Chờ duyệt'
}

const inspectItem = (item: (typeof inspections.value)[number]) => {
  alert(`Kiểm tra hồ sơ ${item.id}: ${item.issue}`)
}

const approveInspection = (item: (typeof inspections.value)[number]) => {
  item.status = 'Đã duyệt'
}

const approveAllInspections = () => {
  inspections.value
    .filter(item => item.status === 'Chờ kiểm tra')
    .forEach(item => { item.status = 'Đã duyệt' })
}

const createReport = () => {
  const nextId = reports.value.length + 1
  reports.value.unshift({
    id: `BC-${String(nextId).padStart(3, '0')}`,
    title: 'Báo cáo tuyển sinh mới',
    period: reportPeriod.value || 'Năm 2026',
    created: '25/05/2026',
    status: 'Đang xử lý',
    statusClass: 'submitted'
  })
}

const previewReport = (report: (typeof reports.value)[number]) => {
  alert(`Xem báo cáo ${report.id}: ${report.title}`)
}

const exportReport = (report: (typeof reports.value)[number]) => {
  const csv = `Mã báo cáo,Tên báo cáo,Kỳ,Ngày tạo,Trạng thái\n"${report.id}","${report.title}","${report.period}","${report.created}","${report.status}"`
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `${report.id}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

const saveSettings = () => {
  alert('Đã lưu cài đặt Phòng GD&ĐT')
}

const resetSettings = () => {
  departmentSettings.value = { ...defaultDepartmentSettings }
}
</script>

<style scoped>
.department-work-page { width: 100%; }
.department-table-card,
.department-settings-card {
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
}
.department-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  min-height: 76px;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-primary);
}
.department-search {
  position: relative;
  display: flex;
  align-items: center;
  width: min(420px, 100%);
}
.department-search .icon {
  position: absolute;
  left: 12px;
  width: 18px;
  height: 18px;
  color: var(--color-text-tertiary);
  pointer-events: none;
}
.department-search input {
  width: 100%;
  height: 44px;
  min-height: 44px;
  padding: 10px 12px 10px 40px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-filter,
.department-actions,
.department-settings-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}
.department-filter select {
  width: 180px;
  height: 44px;
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-primary,
.department-secondary,
.department-actions button {
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--radius-lg);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  cursor: pointer;
}
.department-primary {
  border: 1px solid var(--color-brand-600);
  background: var(--color-brand-600);
  color: white;
}
.department-secondary {
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}
.department-actions button {
  min-height: 36px;
  padding: 7px 10px;
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-brand-700);
}
.department-actions button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.department-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-4);
  padding: var(--space-5);
  background: var(--color-bg-primary);
  border-bottom: 1px solid var(--color-border-primary);
}
.department-stats div {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 72px;
  padding: var(--space-3) var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  background: var(--color-bg-secondary);
  text-align: left;
}
.department-stats span {
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-secondary);
}
.department-stats strong {
  font-size: 20px;
  line-height: 28px;
  color: var(--color-text-primary);
}
.department-table-wrap { width: 100%; overflow-x: auto; }
.department-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-table th,
.department-table td {
  height: 52px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--color-border-primary);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
}
.department-table th {
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.department-table tbody tr:hover { background: var(--color-bg-tertiary); }
.department-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 18px;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  white-space: nowrap;
}
.department-badge.open { background: var(--color-success-100); color: var(--color-success-700); }
.department-badge.full { background: var(--color-error-100); color: var(--color-error-700); }
.department-badge.submitted { background: var(--color-warning-100); color: var(--color-warning-700); }
.department-badge.high { background: var(--color-error-100); color: var(--color-error-700); }
.department-badge.medium { background: var(--color-warning-100); color: var(--color-warning-700); }
.department-badge.low { background: var(--color-info-100); color: var(--color-info-700); }
.department-settings-card { padding: var(--space-6); }
.department-settings-header h2 {
  margin: 0;
  font-size: 20px;
  line-height: 28px;
  text-align: left;
}
.department-settings-header p {
  margin: 6px 0 var(--space-5);
  font-size: 14px;
  color: var(--color-text-secondary);
  text-align: left;
}
.department-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}
.department-settings-grid label {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  text-align: left;
}
.department-options {
  display: grid;
  gap: var(--space-3);
  margin: var(--space-5) 0;
  padding: var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
}
.department-options legend {
  padding: 0 6px;
  font-size: 14px;
  font-weight: var(--weight-semibold);
}
.department-options label {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.department-options input[type='checkbox'] {
  width: 16px;
  min-height: 16px;
  height: 16px;
  margin: 0;
  padding: 0;
}
.department-settings-actions { justify-content: flex-end; }
@media (max-width: 768px) {
  .department-toolbar { align-items: stretch; flex-direction: column; }
  .department-search { width: 100%; }
  .department-filter { display: grid; width: 100%; }
  .department-filter select { width: 100%; }
  .department-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .department-settings-grid { grid-template-columns: 1fr; }
  .department-settings-actions { align-items: stretch; flex-direction: column-reverse; }
  .department-settings-actions button { width: 100%; }
}
@media (max-width: 480px) {
  .department-stats { grid-template-columns: 1fr; }
}
.department-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.department-admin-main {
  flex: 1;
  min-width: 0;
  padding: 44px clamp(24px, 5vw, 72px);
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 34px;
}

.eyebrow {
  margin: 0 0 8px;
  color: #f97316;
  font-size: 0.76rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

h1,
h2,
h3,
.page-description {
  margin: 0;
}

h1 {
  font-size: clamp(1.8rem, 3vw, 2.8rem);
  letter-spacing: -0.03em;
}

.page-description {
  margin-top: 10px;
  color: #64748b;
}

.admin-status {
  padding: 9px 14px;
  border: 1px solid #fdba74;
  border-radius: 999px;
  background: #fff7ed;
  color: #ea580c;
  font-size: 0.8rem;
  font-weight: 700;
  white-space: nowrap;
}

.welcome-panel {
  display: flex;
  align-items: center;
  gap: 18px;
  max-width: 760px;
  padding: 28px;
  border: 1px solid #fdba74;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(249, 115, 22, 0.08);
  margin-bottom: 32px;
}

.panel-mark {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 52px;
  height: 52px;
  border-radius: 14px;
  background: #ea580c;
  color: #fff;
  font-weight: 800;
}

h2 {
  font-size: 1.15rem;
}

.welcome-panel p {
  margin: 7px 0 0;
  color: #64748b;
  line-height: 1.6;
}

/* Stats Grid */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 32px;
}

.stat-card {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}

.stat-card:hover {
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  transform: translateY(-2px);
}

.stat-icon {
  display: grid;
  place-items: center;
  flex: 0 0 56px;
  width: 56px;
  height: 56px;
  border-radius: 14px;
  color: #fff;
}

.stat-content {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: 1.75rem;
  font-weight: 800;
  color: #0f172a;
  line-height: 1.2;
  margin: 0 0 4px;
}

.stat-label {
  font-size: 0.85rem;
  color: #64748b;
  margin: 0;
}

.stat-trend {
  font-size: 0.75rem;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 999px;
  white-space: nowrap;
}

.stat-trend.positive {
  background: #dcfce7;
  color: #166534;
}

.stat-trend.neutral {
  background: #fef3c7;
  color: #92400e;
}

.stat-trend.negative {
  background: #fee2e2;
  color: #991b1b;
}

/* Charts Section */
.charts-section {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
  margin-bottom: 32px;
}

.chart-card {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
}

.chart-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.chart-header h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
}

.school-progress {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.school-progress-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.school-info {
  flex: 0 0 160px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.school-name {
  font-size: 0.85rem;
  font-weight: 600;
  color: #1e293b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.school-rate {
  font-size: 0.75rem;
  color: #64748b;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background: #e2e8f0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  border-radius: 4px;
  transition: width 0.5s ease;
}

.mini-area {
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.mini-area canvas {
  width: 100%;
  height: 100%;
}

/* Inspection List */
.inspection-list {
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 24px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.section-header h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
}

.view-all {
  color: #f97316;
  text-decoration: none;
  font-size: 0.85rem;
  font-weight: 600;
}

.view-all:hover {
  text-decoration: underline;
}

.table-wrapper {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}

.data-table th,
.data-table td {
  padding: 12px 16px;
  text-align: left;
  border-bottom: 1px solid #f1f5f9;
}

.data-table th {
  font-weight: 600;
  color: #64748b;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  background: #f8fafc;
}

.data-table td {
  color: #1e293b;
}

.data-table code {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 0.8rem;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.priority-badge {
  display: inline-flex;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

.priority-badge.high {
  background: #fee2e2;
  color: #991b1b;
}

.priority-badge.medium {
  background: #fed7aa;
  color: #9a3412;
}

.priority-badge.low {
  background: #fef3c7;
  color: #92400e;
}

.btn-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: none;
  background: #f1f5f9;
  border-radius: 8px;
  color: #64748b;
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.btn-icon:hover {
  background: #f97316;
  color: #fff.
}

@media (max-width: 1200px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .charts-section {
    grid-template-columns: 1fr.
  }
}

@media (max-width: 768px) {
  .department-admin-layout {
    display: block.
  }

  .department-admin-main {
    padding: 28px 18px.
  }

  .page-header {
    display: block.
  }

  .admin-status {
    display: inline-block;
    margin-top: 18px.
  }

  .welcome-panel {
    flex-direction: column;
    text-align: center;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .school-progress-row {
    flex-wrap: wrap;
  }

  .school-info {
    flex: 0 0 100%;
    margin-bottom: 8px;
  }

  .progress-bar {
    flex: 1;
    width: 100%;
  }
}
</style>