<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Sở GD&ĐT</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin Sở</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">Sở</span>
        <div>
          <h2>Chào mừng đến cổng quản trị Sở GD&ĐT</h2>
          <p>Quản lý toàn bộ dữ liệu tuyển sinh cấp tỉnh, điều phối các phòng, huyện và trường học.</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'province-admin-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">1,247</p>
            <p class="stat-label">Tổng học sinh đăng ký</p>
          </div>
          <span class="stat-trend positive">+12% so với năm ngoái</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">84</p>
            <p class="stat-label">Trường tham gia tuyển sinh</p>
          </div>
          <span class="stat-trend positive">5 trường mới năm nay</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">15,000</p>
            <p class="stat-label">Chỉ tiêu tuyển sinh tổng</p>
          </div>
          <span class="stat-trend neutral">Đang phân bổ</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">3</p>
            <p class="stat-label">Kỳ thi sắp tới</p>
          </div>
          <span class="stat-trend neutral">Kỳ thi chính: 15/06</span>
        </div>
      </section>

      <section class="charts-section" v-if="route.name === 'province-admin-dashboard'">
        <div class="chart-card">
          <div class="chart-header">
            <h3>Xu hướng đăng ký theo thời gian</h3>
            <select class="chart-period" v-model="selectedPeriod">
              <option value="week">7 ngày qua</option>
              <option value="month" selected>30 ngày qua</option>
              <option value="quarter">Quý này</option>
            </select>
          </div>
          <div class="chart-placeholder">
            <div class="chart-bars">
              <div class="bar" v-for="item in chartData" :key="item.label" :style="{ height: item.height + '%' }" :title="item.label + ': ' + item.value">
                <span class="bar-value">{{ item.value }}</span>
              </div>
            </div>
            <div class="chart-labels">
              <span v-for="item in chartData" :key="item.label">{{ item.label }}</span>
            </div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-header">
            <h3>Phân bố theo cấp học</h3>
          </div>
          <div class="chart-placeholder donut-chart">
            <div class="donut-svg-wrapper">
              <svg viewBox="0 0 120 120" class="donut-svg">
                <circle class="donut-bg" cx="60" cy="60" r="50"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="segment1" stroke="#3b82f6"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="segment2" stroke="#10b981" stroke-dashoffset="314"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="segment3" stroke="#f59e0b" stroke-dashoffset="440"></circle>
                <circle class="donut-segment" cx="60" cy="60" r="50" :stroke-dasharray="segment4" stroke="#ef4444" stroke-dashoffset="502"></circle>
              </svg>
              <div class="donut-center">
                <span class="donut-total">84</span>
                <span class="donut-unit">trường</span>
              </div>
            </div>
            <ul class="donut-legend">
              <li><span class="legend-dot" style="background: #3b82f6;"></span> Cấp 3: 28</li>
              <li><span class="legend-dot" style="background: #10b981;"></span> Cấp 2: 22</li>
              <li><span class="legend-dot" style="background: #f59e0b;"></span> Cấp 1: 24</li>
              <li><span class="legend-dot" style="background: #ef4444;"></span> Mầm non: 10</li>
            </ul>
          </div>
        </div>
      </section>

      <section class="quick-actions" v-if="route.name === 'province-admin-dashboard'">
        <h3>Thao tác nhanh</h3>
        <div class="action-grid">
          <router-link to="/province-admin/exams" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
            </div>
            <div class="action-content">
              <h4>Tạo kỳ thi mới</h4>
              <p>Thiết lập kỳ thi tuyển sinh cấp tỉnh</p>
            </div>
          </router-link>
          <router-link to="/province-admin/quotas" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
            </div>
            <div class="action-content">
              <h4>Phân bổ chỉ tiêu</h4>
              <p>Cấu hình chỉ tiêu cho các trường</p>
            </div>
          </router-link>
          <router-link to="/province-admin/districts" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 10V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h3"></path><path d="M3 18h18"></path><path d="M10 22v-8"></path><path d="M14 22v-8"></path><path d="M18 22v-8"></path></svg>
            </div>
            <div class="action-content">
              <h4>Quản lý Huyện/Phòng</h4>
              <p>Cấp quyền và theo dõi cấp dưới</p>
            </div>
          </router-link>
          <router-link to="/province-admin/reports" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="20" x2="18" y2="10"></line><line x1="12" y1="20" x2="12" y2="4"></line><line x1="6" y1="20" x2="6" y2="14"></line><line x1="3" y1="20" x2="21" y2="20"></line></svg>
            </div>
            <div class="action-content">
              <h4>Xuất báo cáo tổng hợp</h4>
              <p>Báo cáo tuyển sinh toàn tỉnh</p>
            </div>
          </router-link>
        </div>
      </section>

      <section v-else class="province-work-page">
        <div v-if="route.name === 'province-admin-exams'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="examSearch" type="search" placeholder="Tìm tên hoặc mã kỳ thi" aria-label="Tìm kỳ thi" /></div>
            <div class="province-filter">
              <select v-model="examStatus" aria-label="Lọc trạng thái kỳ thi"><option value="">Tất cả trạng thái</option><option value="Đang mở">Đang mở</option><option value="Sắp mở">Sắp mở</option><option value="Đã đóng">Đã đóng</option></select>
              <button type="button" class="province-primary" @click="createExam">Tạo kỳ thi</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Kỳ thi</span><strong>{{ exams.length }}</strong></div><div><span>Tổng chỉ tiêu</span><strong>15.000</strong></div><div><span>Đang đăng ký</span><strong>1.247</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã kỳ thi</th><th>Tên kỳ thi</th><th>Ngày thi</th><th>Chỉ tiêu</th><th>Đăng ký</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="exam in filteredExams" :key="exam.id"><td><code>{{ exam.id }}</code></td><td>{{ exam.name }}</td><td>{{ exam.date }}</td><td>{{ exam.quota }}</td><td>{{ exam.registered }}</td><td><span :class="['province-badge', exam.statusClass]">{{ exam.status }}</span></td><td><div class="province-actions"><button type="button" @click="toggleExam(exam)">{{ exam.status === 'Đang mở' ? 'Đóng kỳ thi' : 'Mở kỳ thi' }}</button><button type="button" @click="editExam(exam)">Sửa</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-applications'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="applicationSearch" type="search" placeholder="Tìm mã hồ sơ, học sinh hoặc trường" aria-label="Tìm hồ sơ" /></div>
            <div class="province-filter">
              <select v-model="applicationStatus" aria-label="Lọc trạng thái hồ sơ"><option value="">Tất cả trạng thái</option><option value="Chờ duyệt">Chờ duyệt</option><option value="Đã duyệt">Đã duyệt</option><option value="Cần bổ sung">Cần bổ sung</option><option value="Từ chối">Từ chối</option></select>
              <button type="button" class="province-primary" @click="exportApplications">Xuất danh sách</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tổng hồ sơ</span><strong>{{ provinceApplications.length }}</strong></div><div><span>Chờ duyệt</span><strong>{{ provinceApplications.filter(a => a.status === 'Chờ duyệt').length }}</strong></div><div><span>Đã duyệt</span><strong>{{ provinceApplications.filter(a => a.status === 'Đã duyệt').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã hồ sơ</th><th>Học sinh</th><th>Trường</th><th>Huyện/Phòng</th><th>Ngày nộp</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="application in filteredApplications" :key="application.id"><td><code>{{ application.id }}</code></td><td>{{ application.student }}</td><td>{{ application.school }}</td><td>{{ application.department }}</td><td>{{ application.date }}</td><td><span :class="['province-badge', application.statusClass]">{{ application.status }}</span></td><td><div class="province-actions"><button type="button" @click="viewProvinceApplication(application)">Xem</button><button type="button" :disabled="application.status === 'Đã duyệt'" @click="approveProvinceApplication(application)">Duyệt</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-accounts'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="accountSearch" type="search" placeholder="Tìm tên, email hoặc vai trò" aria-label="Tìm tài khoản" /></div>
            <div class="province-filter">
              <select v-model="accountRole" aria-label="Lọc vai trò"><option value="">Tất cả vai trò</option><option value="Admin sở">Admin sở</option><option value="Admin phòng">Admin phòng</option><option value="Admin trường">Admin trường</option></select>
              <button type="button" class="province-primary" @click="createAccount">Thêm tài khoản</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tài khoản</span><strong>{{ accounts.length }}</strong></div><div><span>Đang hoạt động</span><strong>{{ accounts.filter(a => a.status === 'Hoạt động').length }}</strong></div><div><span>Đã khóa</span><strong>{{ accounts.filter(a => a.status === 'Đã khóa').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã tài khoản</th><th>Họ và tên</th><th>Email</th><th>Vai trò</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="account in filteredAccounts" :key="account.id"><td><code>{{ account.id }}</code></td><td>{{ account.name }}</td><td>{{ account.email }}</td><td>{{ account.role }}</td><td><span :class="['province-badge', account.statusClass]">{{ account.status }}</span></td><td><div class="province-actions"><button type="button" @click="toggleAccount(account)">{{ account.status === 'Hoạt động' ? 'Khóa' : 'Mở khóa' }}</button><button type="button" @click="editAccount(account)">Sửa</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-reports'" class="province-card">
          <div class="province-toolbar">
            <div class="province-search"><input v-model="provinceReportSearch" type="search" placeholder="Tìm tên báo cáo" aria-label="Tìm báo cáo" /></div>
            <div class="province-filter">
              <select v-model="provinceReportPeriod" aria-label="Chọn kỳ báo cáo"><option value="">Tất cả kỳ</option><option value="Tháng 5/2026">Tháng 5/2026</option><option value="Năm 2026">Năm 2026</option></select>
              <button type="button" class="province-primary" @click="createProvinceReport">Tạo báo cáo</button>
            </div>
          </div>
          <div class="province-stats">
            <div><span>Tổng báo cáo</span><strong>{{ provinceReports.length }}</strong></div><div><span>Đã xuất</span><strong>{{ provinceReports.filter(r => r.status === 'Đã xuất').length }}</strong></div><div><span>Đang xử lý</span><strong>{{ provinceReports.filter(r => r.status === 'Đang xử lý').length }}</strong></div>
          </div>
          <div class="province-table-wrap"><table class="province-table"><thead><tr><th>Mã báo cáo</th><th>Tên báo cáo</th><th>Kỳ dữ liệu</th><th>Ngày tạo</th><th>Trạng thái</th><th>Thao tác</th></tr></thead><tbody>
            <tr v-for="report in filteredProvinceReports" :key="report.id"><td><code>{{ report.id }}</code></td><td>{{ report.title }}</td><td>{{ report.period }}</td><td>{{ report.created }}</td><td><span :class="['province-badge', report.statusClass]">{{ report.status }}</span></td><td><div class="province-actions"><button type="button" @click="previewProvinceReport(report)">Xem</button><button type="button" @click="exportProvinceReport(report)">Xuất CSV</button></div></td></tr>
          </tbody></table></div>
        </div>

        <div v-else-if="route.name === 'province-admin-settings'" class="province-settings-card">
          <div class="province-settings-header"><h2>Cấu hình hệ thống tuyển sinh</h2><p>Thiết lập thông tin tỉnh và quy tắc tuyển sinh.</p></div>
          <div class="province-settings-grid">
            <label>Tên tỉnh/thành<input v-model="provinceSettings.name" type="text" /></label>
            <label>Mã đơn vị<input v-model="provinceSettings.code" type="text" /></label>
            <label>Email hỗ trợ<input v-model="provinceSettings.email" type="email" /></label>
            <label>Hotline<input v-model="provinceSettings.hotline" type="tel" /></label>
            <label>Năm học<input v-model="provinceSettings.schoolYear" type="text" /></label>
            <label>Hạn nộp hồ sơ<input v-model="provinceSettings.deadline" type="date" /></label>
          </div>
          <fieldset class="province-options"><legend>Quy tắc hệ thống</legend><label><input v-model="provinceSettings.allowSupplement" type="checkbox" /> Cho phép bổ sung hồ sơ sau nộp</label><label><input v-model="provinceSettings.requireReview" type="checkbox" /> Yêu cầu rà soát cấp sở trước công bố</label><label><input v-model="provinceSettings.autoNotify" type="checkbox" /> Tự động gửi thông báo thay đổi trạng thái</label></fieldset>
          <div class="province-settings-actions"><button type="button" class="province-secondary" @click="resetProvinceSettings">Khôi phục</button><button type="button" class="province-primary" @click="saveProvinceSettings">Lưu cài đặt</button></div>
        </div>
      </section>
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'

const route = useRoute()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi tình hình tuyển sinh toàn tỉnh.'))

const selectedPeriod = ref('month')

const chartData = ref([
  { label: 'T2', value: 120, height: 45 },
  { label: 'T3', value: 180, height: 68 },
  { label: 'T4', value: 150, height: 56 },
  { label: 'T5', value: 210, height: 79 },
  { label: 'T6', value: 265, height: 100 },
  { label: 'T7', value: 200, height: 75 },
  { label: 'CN', value: 90, height: 34 },
])

const segment1 = computed(() => `${(28/84) * 314} 314`)
const segment2 = computed(() => `${(22/84) * 314} 314`)
const segment3 = computed(() => `${(24/84) * 314} 314`)
const segment4 = computed(() => `${(10/84) * 314} 314`)

const examSearch = ref('')
const examStatus = ref('')
const exams = ref([
  { id: 'KT-2026-01', name: 'Thi tuyển sinh lớp 10', date: '10/06/2026', quota: 15000, registered: 1247, status: 'Đang mở', statusClass: 'open' },
  { id: 'KT-2026-02', name: 'Thi tuyển sinh chuyên', date: '15/06/2026', quota: 2400, registered: 532, status: 'Sắp mở', statusClass: 'submitted' },
  { id: 'KT-2026-03', name: 'Xét tuyển bổ sung', date: '15/07/2026', quota: 800, registered: 0, status: 'Đã đóng', statusClass: 'full' }
])
const filteredExams = computed(() => exams.value.filter(exam =>
  (!examStatus.value || exam.status === examStatus.value) &&
  (!examSearch.value || `${exam.id} ${exam.name}`.toLowerCase().includes(examSearch.value.toLowerCase()))
))

const applicationSearch = ref('')
const applicationStatus = ref('')
const provinceApplications = ref([
  { id: 'HS-2026-045', student: 'Nguyễn Văn X', school: 'THPT Chuyên A', department: 'Phòng GD&ĐT Quận 1', date: '24/05/2026', status: 'Chờ duyệt', statusClass: 'submitted' },
  { id: 'HS-2026-052', student: 'Trần Thị Y', school: 'THPT B', department: 'Phòng GD&ĐT Quận 2', date: '24/05/2026', status: 'Đã duyệt', statusClass: 'open' },
  { id: 'HS-2026-067', student: 'Lê Văn Z', school: 'THCS C', department: 'Huyện Gia Lâm', date: '23/05/2026', status: 'Cần bổ sung', statusClass: 'supplement' }
])
const filteredApplications = computed(() => provinceApplications.value.filter(application =>
  (!applicationStatus.value || application.status === applicationStatus.value) &&
  (!applicationSearch.value || `${application.id} ${application.student} ${application.school} ${application.department}`.toLowerCase().includes(applicationSearch.value.toLowerCase()))
))

const accountSearch = ref('')
const accountRole = ref('')
const accounts = ref([
  { id: 'TK-001', name: 'Nguyễn Minh Hà', email: 'ha@example.com', role: 'Admin sở', status: 'Hoạt động', statusClass: 'open' },
  { id: 'TK-002', name: 'Trần Quốc Anh', email: 'anh@example.com', role: 'Admin phòng', status: 'Hoạt động', statusClass: 'open' },
  { id: 'TK-003', name: 'Lê Thu Trang', email: 'trang@example.com', role: 'Admin trường', status: 'Đã khóa', statusClass: 'full' }
])
const filteredAccounts = computed(() => accounts.value.filter(account =>
  (!accountRole.value || account.role === accountRole.value) &&
  (!accountSearch.value || `${account.id} ${account.name} ${account.email} ${account.role}`.toLowerCase().includes(accountSearch.value.toLowerCase()))
))

const provinceReportSearch = ref('')
const provinceReportPeriod = ref('')
const provinceReports = ref([
  { id: 'BC-001', title: 'Tổng hợp tuyển sinh toàn tỉnh', period: 'Tháng 5/2026', created: '25/05/2026', status: 'Đã xuất', statusClass: 'open' },
  { id: 'BC-002', title: 'Phân bổ chỉ tiêu theo khu vực', period: 'Năm 2026', created: '24/05/2026', status: 'Đang xử lý', statusClass: 'submitted' }
])
const filteredProvinceReports = computed(() => provinceReports.value.filter(report =>
  (!provinceReportPeriod.value || report.period === provinceReportPeriod.value) &&
  (!provinceReportSearch.value || `${report.id} ${report.title}`.toLowerCase().includes(provinceReportSearch.value.toLowerCase()))
))

const provinceSettings = ref({
  name: 'Tỉnh/Thành phố',
  code: 'SO-GD-001',
  email: 'tuyensinh@example.com',
  hotline: '1800-1234',
  schoolYear: '2026-2027',
  deadline: '2026-07-10',
  allowSupplement: true,
  requireReview: true,
  autoNotify: true
})
const defaultProvinceSettings = { ...provinceSettings.value }

const createExam = () => {
  const next = exams.value.length + 1
  exams.value.unshift({ id: `KT-2026-${String(next).padStart(2, '0')}`, name: 'Kỳ thi tuyển sinh mới', date: '01/08/2026', quota: 0, registered: 0, status: 'Sắp mở', statusClass: 'submitted' })
}
const toggleExam = (exam: (typeof exams.value)[number]) => {
  exam.status = exam.status === 'Đang mở' ? 'Đã đóng' : 'Đang mở'
  exam.statusClass = exam.status === 'Đang mở' ? 'open' : 'full'
}
const editExam = (exam: (typeof exams.value)[number]) => {
  const value = window.prompt(`Chỉnh sửa chỉ tiêu cho ${exam.name}`, String(exam.quota))
  if (value === null) return
  const quota = Number(value)
  if (Number.isFinite(quota) && quota >= 0) exam.quota = quota
}
const exportApplications = () => {
  exportCsv('ho-so-toan-tinh.csv', ['Mã hồ sơ', 'Học sinh', 'Trường', 'Đơn vị', 'Ngày nộp', 'Trạng thái'], provinceApplications.value.map(a => [a.id, a.student, a.school, a.department, a.date, a.status]))
}
const viewProvinceApplication = (application: (typeof provinceApplications.value)[number]) => alert(`Xem hồ sơ ${application.id}: ${application.student}`)
const approveProvinceApplication = (application: (typeof provinceApplications.value)[number]) => {
  application.status = 'Đã duyệt'
  application.statusClass = 'open'
}
const createAccount = () => {
  accounts.value.unshift({ id: `TK-${String(accounts.value.length + 1).padStart(3, '0')}`, name: 'Tài khoản mới', email: 'new@example.com', role: 'Admin trường', status: 'Hoạt động', statusClass: 'open' })
}
const toggleAccount = (account: (typeof accounts.value)[number]) => {
  account.status = account.status === 'Hoạt động' ? 'Đã khóa' : 'Hoạt động'
  account.statusClass = account.status === 'Hoạt động' ? 'open' : 'full'
}
const editAccount = (account: (typeof accounts.value)[number]) => {
  const value = window.prompt(`Chỉnh sửa tên tài khoản ${account.id}`, account.name)
  if (value?.trim()) account.name = value.trim()
}
const createProvinceReport = () => {
  provinceReports.value.unshift({ id: `BC-${String(provinceReports.value.length + 1).padStart(3, '0')}`, title: 'Báo cáo tuyển sinh mới', period: provinceReportPeriod.value || 'Năm 2026', created: '25/05/2026', status: 'Đang xử lý', statusClass: 'submitted' })
}
const previewProvinceReport = (report: (typeof provinceReports.value)[number]) => alert(`Xem báo cáo ${report.id}: ${report.title}`)
const exportProvinceReport = (report: (typeof provinceReports.value)[number]) => exportCsv(`${report.id}.csv`, ['Mã báo cáo', 'Tên báo cáo', 'Kỳ', 'Ngày tạo', 'Trạng thái'], [[report.id, report.title, report.period, report.created, report.status]])
const saveProvinceSettings = () => alert('Đã lưu cài đặt hệ thống tuyển sinh')
const resetProvinceSettings = () => { provinceSettings.value = { ...defaultProvinceSettings } }

const exportCsv = (filename: string, headers: string[], rows: (string | number)[][]) => {
  const csv = [headers, ...rows].map(row => row.map(value => `"${String(value).replaceAll('"', '""')}"`).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<style scoped>
.province-work-page { width: 100%; }
.province-card,
.province-settings-card {
  overflow: hidden;
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
  text-align: left;
}
.province-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  min-height: 76px;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-primary);
}
.province-search { width: min(420px, 100%); }
.province-search input {
  width: 100%;
  height: 44px;
  min-height: 44px;
  padding: 10px 12px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-filter,
.province-actions,
.province-settings-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}
.province-filter select {
  width: 180px;
  height: 44px;
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-primary,
.province-secondary,
.province-actions button {
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--radius-lg);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  cursor: pointer;
}
.province-primary {
  border: 1px solid var(--color-brand-600);
  background: var(--color-brand-600);
  color: white;
}
.province-secondary {
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}
.province-actions button {
  min-height: 36px;
  padding: 7px 10px;
  border: 1px solid var(--color-border-primary);
  background: var(--color-bg-secondary);
  color: var(--color-brand-700);
}
.province-actions button:disabled { opacity: 0.45; cursor: not-allowed; }
.province-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-4);
  padding: var(--space-5);
  background: var(--color-bg-primary);
  border-bottom: 1px solid var(--color-border-primary);
}
.province-stats div {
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
.province-stats span { font-size: 12px; line-height: 18px; color: var(--color-text-secondary); }
.province-stats strong { font-size: 20px; line-height: 28px; color: var(--color-text-primary); }
.province-table-wrap { width: 100%; overflow-x: auto; }
.province-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  line-height: 20px;
  text-align: left;
}
.province-table th,
.province-table td {
  height: 52px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--color-border-primary);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
}
.province-table th {
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 18px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.province-table tbody tr:hover { background: var(--color-bg-tertiary); }
.province-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 12px;
  line-height: 18px;
  white-space: nowrap;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
}
.province-badge.open { background: var(--color-success-100); color: var(--color-success-700); }
.province-badge.full { background: var(--color-error-100); color: var(--color-error-700); }
.province-badge.submitted { background: var(--color-warning-100); color: var(--color-warning-700); }
.province-badge.supplement { background: var(--color-info-100); color: var(--color-info-700); }
.province-settings-card { padding: var(--space-6); }
.province-settings-header h2 { margin: 0; font-size: 20px; line-height: 28px; text-align: left; }
.province-settings-header p { margin: 6px 0 var(--space-5); font-size: 14px; color: var(--color-text-secondary); text-align: left; }
.province-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}
.province-settings-grid label {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-semibold);
  text-align: left;
}
.province-settings-grid input { width: 100%; height: 44px; min-height: 44px; text-align: left; }
.province-options {
  display: grid;
  gap: var(--space-3);
  margin: var(--space-5) 0;
  padding: var(--space-4);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
}
.province-options legend { padding: 0 6px; font-size: 14px; font-weight: var(--weight-semibold); }
.province-options label { display: flex; align-items: center; gap: var(--space-2); margin: 0; font-size: 14px; line-height: 20px; text-align: left; }
.province-options input[type='checkbox'] { width: 16px; min-height: 16px; height: 16px; margin: 0; padding: 0; }
.province-settings-actions { justify-content: flex-end; }
@media (max-width: 768px) {
  .province-toolbar { align-items: stretch; flex-direction: column; }
  .province-search { width: 100%; }
  .province-filter { display: grid; width: 100%; }
  .province-filter select { width: 100%; }
  .province-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .province-settings-grid { grid-template-columns: 1fr; }
  .province-settings-actions { align-items: stretch; flex-direction: column-reverse; }
  .province-settings-actions button { width: 100%; }
}
@media (max-width: 480px) {
  .province-stats { grid-template-columns: 1fr; }
}
.province-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.province-admin-main {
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
  color: #3b82f6;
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
  font-size: 28px;
  line-height: 1.25;
  letter-spacing: -0.02em;
}

.page-description {
  margin-top: 10px;
  color: #64748b;
}

.admin-status {
  padding: 9px 14px;
  border: 1px solid #bfdbfe;
  border-radius: 999px;
  background: #eff6ff;
  color: #1d4ed8;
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
  border: 1px solid #dbeafe;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(30, 64, 175, 0.08);
  margin-bottom: 32px;
}

.panel-mark {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 52px;
  height: 52px;
  border-radius: 14px;
  background: #1d4ed8;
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

.chart-period {
  padding: 6px 12px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 0.8rem;
  background: #fff;
  color: #374151;
}

.chart-placeholder {
  height: 200px;
  display: flex;
  flex-direction: column;
}

.chart-bars {
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  gap: 8px;
  padding-bottom: 24px;
}

.bar {
  flex: 1;
  max-width: 48px;
  background: linear-gradient(180deg, #3b82f6, #2563eb);
  border-radius: 6px 6px 0 0;
  position: relative;
  transition: height 0.5s ease;
}

.bar-value {
  position: absolute;
  bottom: -22px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 0.7rem;
  font-weight: 700;
  color: #64748b;
  white-space: nowrap;
}

.chart-labels {
  display: flex;
  justify-content: space-around;
  font-size: 0.7rem;
  color: #94a3b8;
  padding: 0 12px;
}

.donut-chart {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 24px;
  height: 200px;
}

.donut-svg-wrapper {
  position: relative;
  width: 160px;
  height: 160px;
}

.donut-svg {
  transform: rotate(-90deg);
  width: 100%;
  height: 100%;
}

.donut-bg {
  fill: none;
  stroke: #e2e8f0;
  stroke-width: 10;
}

.donut-segment {
  fill: none;
  stroke-width: 10;
  stroke-linecap: round;
  transition: stroke-dashoffset 0.8s ease;
}

.donut-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
}

.donut-total {
  display: block;
  font-size: 1.5rem;
  font-weight: 800;
  color: #0f172a;
  line-height: 1.2;
}

.donut-unit {
  font-size: 0.75rem;
  color: #64748b;
}

.donut-legend {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.donut-legend li {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.85rem;
  color: #374151;
}

.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

/* Quick Actions */
.quick-actions {
  margin-bottom: 24px;
}

.quick-actions h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 16px;
}

.action-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.action-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 24px;
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  background: #fff;
  text-decoration: none;
  color: inherit;
  transition: box-shadow 0.2s ease, transform 0.2s ease, border-color 0.2s ease;
}

.action-card:hover {
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  transform: translateY(-2px);
  border-color: #bfdbfe;
}

.action-icon {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border-radius: 14px;
  color: #fff;
  margin-bottom: 14px;
}

.action-content h4 {
  margin: 0 0 6px;
  font-size: 0.95rem;
  font-weight: 700;
  color: #0f172a;
}

.action-content p {
  margin: 0;
  font-size: 0.8rem;
  color: #64748b;
  line-height: 1.5;
}

@media (max-width: 1200px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .action-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .charts-section {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .province-admin-layout {
    display: block;
  }

  .province-admin-main {
    padding: 28px 18px;
  }

  .page-header {
    display: block;
  }

  .admin-status {
    display: inline-block;
    margin-top: 18px;
  }

  .welcome-panel {
    flex-direction: column;
    text-align: center;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .action-grid {
    grid-template-columns: 1fr;
  }

  .donut-chart {
    flex-direction: column;
    height: auto;
    gap: 16px;
  }
}
</style>