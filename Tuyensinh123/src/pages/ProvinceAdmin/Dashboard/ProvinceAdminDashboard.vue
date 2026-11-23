<template>
  <div class="province-admin-layout">
    <SidebarProvinceAd />
    <main class="province-admin-main">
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
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import SidebarProvinceAd from '@/components/Sidebar/SidebarProvinceAd.vue'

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
</script>

<style scoped>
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
  font-size: clamp(1.8rem, 3vw, 2.8rem);
  letter-spacing: -0.03em;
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