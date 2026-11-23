<template>
  <div class="department-admin-layout">
    <SidebarDepartmentAd />
    <main class="department-admin-main">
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
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import SidebarDepartmentAd from '@/components/Sidebar/SidebarDepartmentAd.vue'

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
</script>

<style scoped>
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