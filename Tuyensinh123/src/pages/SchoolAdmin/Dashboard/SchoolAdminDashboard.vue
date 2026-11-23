<template>
  <div class="school-admin-layout">
    <SidebarSchoolAd />
    <main class="school-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị Trường</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin Trường</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">TR</span>
        <div>
          <h2>Chào mừng đến cổng quản trị Trường</h2>
          <p>Quản lý hồ sơ đăng ký, chỉ tiêu, phân lớp và kỳ thi nhập học của trường.</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'school-admin-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">342</p>
            <p class="stat-label">Hồ sơ đăng ký</p>
          </div>
          <span class="stat-trend positive">+23 hôm nay</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">180 / 200</p>
            <p class="stat-label">Chỉ tiêu đã đầy</p>
          </div>
          <span class="stat-trend warning">Còn 20 suất</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">12</p>
            <p class="stat-label">Lớp học mới</p>
          </div>
          <span class="stat-trend neutral">Đang phân lớp</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">2</p>
            <p class="stat-label">Kỳ thi sắp tới</p>
          </div>
          <span class="stat-trend neutral">Kỳ thi chính: 20/06</span>
        </div>
      </section>

      <section class="charts-section" v-if="route.name === 'school-admin-dashboard'">
        <div class="chart-card">
          <div class="chart-header">
            <h3>Trạng thái hồ sơ</h3>
          </div>
          <div class="chart-placeholder status-bars">
            <div class="status-bar-row" v-for="item in statusData" :key="item.label">
              <span class="status-label">{{ item.label }}</span>
              <div class="status-bar-track">
                <div class="status-bar-fill" :style="{ width: item.percent + '%', background: item.color }"></div>
              </div>
              <span class="status-count">{{ item.count }}</span>
            </div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-header">
            <h3>Đăng ký theo ngày</h3>
          </div>
          <div class="chart-placeholder mini-chart">
            <div class="mini-bars">
              <div class="mini-bar" v-for="item in dailyData" :key="item.day" :style="{ height: item.height + '%' }" :title="item.day + ': ' + item.count">
                <span class="mini-bar-value">{{ item.count }}</span>
              </div>
            </div>
            <div class="mini-labels">
              <span v-for="item in dailyData" :key="item.day">{{ item.day }}</span>
            </div>
          </div>
        </div>
      </section>

      <section class="recent-applications" v-if="route.name === 'school-admin-dashboard'">
        <div class="section-header">
          <h3>Hồ sơ đăng ký gần đây</h3>
          <router-link to="/school-admin/applications" class="view-all">Xem tất cả</router-link>
        </div>
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Mã hồ sơ</th>
                <th>Học sinh</th>
                <th>Nguyện vọng</th>
                <th>Ngày nộp</th>
                <th>Trạng thái</th>
                <th>Thao tác</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="app in recentApps" :key="app.id">
                <td><code>{{ app.id }}</code></td>
                <td>{{ app.student }}</td>
                <td>{{ app.wish }}</td>
                <td>{{ app.date }}</td>
                <td><span class="status-badge" :class="app.statusClass">{{ app.status }}</span></td>
                <td>
                  <button class="btn-icon" @click="viewApplication(app.id)" title="Xem chi tiết">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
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
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import SidebarSchoolAd from '@/components/Sidebar/SidebarSchoolAd.vue'

const route = useRoute()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Quản lý tuyển sinh trường.'))

const statusData = ref([
  { label: 'Chờ duyệt', count: 89, percent: 45, color: '#f59e0b' },
  { label: 'Đã duyệt', count: 198, percent: 100, color: '#10b981' },
  { label: 'Cần bổ sung', count: 34, percent: 17, color: '#f97316' },
  { label: 'Từ chối', count: 21, percent: 10, color: '#ef4444' },
])

const dailyData = ref([
  { day: 'T2', count: 12, height: 40 },
  { day: 'T3', count: 18, height: 60 },
  { day: 'T4', count: 15, height: 50 },
  { day: 'T5', count: 22, height: 73 },
  { day: 'T6', count: 30, height: 100 },
  { day: 'T7', count: 20, height: 67 },
  { day: 'CN', count: 8, height: 27 },
])

const recentApps = ref([
  { id: 'HS-2026-001', student: 'Nguyễn Văn A', wish: '10A1', date: '25/05/2026', status: 'Chờ duyệt', statusClass: 'pending' },
  { id: 'HS-2026-002', student: 'Trần Thị B', wish: '10A2', date: '25/05/2026', status: 'Đã duyệt', statusClass: 'approved' },
  { id: 'HS-2026-003', student: 'Lê Văn C', wish: '10A1', date: '24/05/2026', status: 'Cần bổ sung', statusClass: 'supplement' },
  { id: 'HS-2026-004', student: 'Phạm Thị D', wish: '10A3', date: '24/05/2026', status: 'Đã duyệt', statusClass: 'approved' },
  { id: 'HS-2026-005', student: 'Hoàng Văn E', wish: '10A2', date: '23/05/2026', status: 'Từ chối', statusClass: 'rejected' },
])

const viewApplication = (id: string) => {
  alert(`Xem chi tiết hồ sơ: ${id}`)
}
</script>

<style scoped>
.school-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.school-admin-main {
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
  color: #10b981;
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
  border: 1px solid #a7f3d0;
  border-radius: 999px;
  background: #ecfdf5;
  color: #059669;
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
  border: 1px solid #a7f3d0;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(16, 185, 129, 0.08);
  margin-bottom: 32px;
}

.panel-mark {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 52px;
  height: 52px;
  border-radius: 14px;
  background: #059669;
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

.stat-trend.warning {
  background: #fed7aa;
  color: #9a3412;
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

.status-bars {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.status-bar-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-label {
  flex: 0 0 100px;
  font-size: 0.85rem;
  color: #374151;
  font-weight: 500;
}

.status-bar-track {
  flex: 1;
  height: 8px;
  background: #e2e8f0;
  border-radius: 4px;
  overflow: hidden;
}

.status-bar-fill {
  height: 100%;
  border-radius: 4px;
  transition: width 0.5s ease;
}

.status-count {
  flex: 0 0 50px;
  font-size: 0.85rem;
  font-weight: 700;
  color: #0f172a;
  text-align: right;
}

.mini-chart {
  height: 200px;
  display: flex;
  flex-direction: column;
}

.mini-bars {
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  gap: 8px;
  padding-bottom: 24px;
}

.mini-bar {
  flex: 1;
  max-width: 32px;
  background: linear-gradient(180deg, #10b981, #059669);
  border-radius: 4px 4px 0 0;
  position: relative;
}

.mini-bar-value {
  position: absolute;
  bottom: -20px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 0.65rem;
  font-weight: 700;
  color: #64748b;
  white-space: nowrap;
}

.mini-labels {
  display: flex;
  justify-content: space-around;
  font-size: 0.7rem;
  color: #94a3b8;
  padding: 0 12px;
}

/* Recent Applications */
.recent-applications {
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
  color: #10b981;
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

.status-badge {
  display: inline-flex;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

.status-badge.pending {
  background: #fef3c7;
  color: #92400e;
}

.status-badge.approved {
  background: #dcfce7;
  color: #166534;
}

.status-badge.supplement {
  background: #fed7aa;
  color: #9a3412;
}

.status-badge.rejected {
  background: #fee2e2;
  color: #991b1b;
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
  background: #10b981;
  color: #fff;
}

@media (max-width: 1200px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .charts-section {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .school-admin-layout {
    display: block;
  }

  .school-admin-main {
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

  .status-bar-row {
    flex-wrap: wrap;
  }

  .status-label {
    flex: 0 0 100%;
    margin-bottom: 4px;
  }

  .status-bar-track {
    flex: 1;
  }

  .status-count {
    flex: 0 0 100%;
    text-align: left;
    margin-top: 4px;
  }
}
</style>