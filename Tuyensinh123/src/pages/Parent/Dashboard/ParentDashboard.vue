<template>
  <div class="parent-layout">
    <SidebarParent />
    <main class="parent-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Cổng thông tin Phụ huynh</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
      </header>

      <section class="welcome-panel">
        <div class="child-avatar">A</div>
        <div class="welcome-content">
          <h2>Chào mừng, <strong>Nguyễn Văn B</strong></h2>
          <p>Con bạn: <strong>Nguyễn Văn A</strong> — Lớp 9A1, THCS Lê Lợi</p>
          <p class="school-year">Năm học 2026 - 2027 • Cấp 3 (THPT)</p>
        </div>
      </section>

      <section class="stats-grid" v-if="route.name === 'parent-dashboard'">
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="12" y1="18" x2="12" y2="12"></line><line x1="9" y1="15" x2="15" y2="15"></line></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">2</p>
            <p class="stat-label">Hồ sơ đã nộp</p>
          </div>
          <span class="stat-trend positive">1 đang chờ duyệt</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">1</p>
            <p class="stat-label">Kết quả trúng tuyển</p>
          </div>
          <span class="stat-trend positive">THPT Phan Bội Châu</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path><path d="M13.73 21a2 2 0 0 1-3.46 0"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">3</p>
            <p class="stat-label">Thông báo mới</p>
          </div>
          <span class="stat-trend neutral">2 chưa đọc</span>
        </div>
        <div class="stat-card">
          <div class="stat-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
          </div>
          <div class="stat-content">
            <p class="stat-value">180 / 200</p>
            <p class="stat-label">Chỉ tiêu nguyện vọng 1</p>
          </div>
          <span class="stat-trend warning">Còn 20 suất</span>
        </div>
      </section>

      <section class="application-cards" v-if="route.name === 'parent-dashboard'">
        <h3>Hồ sơ đăng ký của con</h3>
        <div class="card-grid">
          <article class="app-card" v-for="app in applications" :key="app.id">
            <div class="app-header">
              <span class="app-badge" :class="app.statusClass">{{ app.status }}</span>
              <span class="app-code">{{ app.code }}</span>
            </div>
            <div class="app-body">
              <h4>{{ app.school }}</h4>
              <p class="app-wish">Nguyện vọng {{ app.wish }} • {{ app.level }}</p>
              <div class="app-meta">
                <span><strong>Ngày nộp:</strong> {{ app.submitted }}</span>
                <span><strong>Trạng thái:</strong> {{ app.statusDetail }}</span>
              </div>
            </div>
            <div class="app-footer">
              <router-link :to="`/parent/applications/${app.id}`" class="btn-view">Xem chi tiết</router-link>
              <button v-if="app.status === 'Chờ duyệt'" class="btn-supplement" @click="supplement(app.id)">Bổ sung hồ sơ</button>
            </div>
          </article>
        </div>
      </section>

      <section class="notifications-section" v-if="route.name === 'parent-dashboard'">
        <div class="section-header">
          <h3>Thông báo mới nhất</h3>
          <router-link to="/parent/notifications" class="view-all">Xem tất cả</router-link>
        </div>
        <div class="notification-list">
          <article class="notification-item" v-for="notif in notifications" :key="notif.id" :class="{ unread: !notif.read }">
            <div class="notif-icon" :class="notif.type">
              <svg v-if="notif.type === 'admission'" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline></svg>
              <svg v-else-if="notif.type === 'result'" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
              <svg v-else width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path><path d="M13.73 21a2 2 0 0 1-3.46 0"></path></svg>
            </div>
            <div class="notif-content">
              <h4>{{ notif.title }}</h4>
              <p>{{ notif.message }}</p>
              <span class="notif-time">{{ notif.time }}</span>
            </div>
            <button v-if="!notif.read" class="mark-read" @click="markRead(notif.id)" title="Đánh dấu đã đọc">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </button>
          </article>
        </div>
      </section>

      <section class="quick-actions" v-if="route.name === 'parent-dashboard'">
        <h3>Thao tác nhanh</h3>
        <div class="action-grid">
          <router-link to="/parent/admission" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #f59e0b, #f97316);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="12" y1="18" x2="12" y2="12"></line><line x1="9" y1="15" x2="15" y2="15"></line></svg>
            </div>
            <div class="action-content">
              <h4>Đăng ký tuyển sinh mới</h4>
              <p>Nộp hồ sơ cho con trực tuyến</p>
            </div>
          </router-link>
          <router-link to="/parent/result" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #3b82f6, #2563eb);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
            </div>
            <div class="action-content">
              <h4>Tra cứu kết quả</h4>
              <p>Xem kết quả trúng tuyển</p>
            </div>
          </router-link>
          <router-link to="/parent/profile" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #10b981, #059669);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>
            </div>
            <div class="action-content">
              <h4>Cập nhật hồ sơ con</h4>
              <p>Thông tin cá nhân & liên hệ</p>
            </div>
          </router-link>
          <router-link to="/parent/contact" class="action-card">
            <div class="action-icon" style="background: linear-gradient(135deg, #8b5cf6, #7c3aed);">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"></path></svg>
            </div>
            <div class="action-content">
              <h4>Liên hệ hỗ trợ</h4>
              <p>Gửi yêu cầu đến trường/huyện</p>
            </div>
          </router-link>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import SidebarParent from '@/components/Sidebar/SidebarParent.vue'

const route = useRoute()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi hồ sơ tuyển sinh của con.'))

const applications = ref([
  {
    id: 'HS-2026-001',
    code: 'HS-2026-001',
    school: 'THPT Chuyên Phan Bội Châu',
    wish: '1',
    level: 'Cấp 3 (THPT)',
    submitted: '20/05/2026',
    status: 'Chờ duyệt',
    statusClass: 'pending',
    statusDetail: 'Đang chờ phòng duyệt'
  },
  {
    id: 'HS-2026-002',
    code: 'HS-2026-002',
    school: 'THPT Hà Nội - Amsterdam',
    wish: '2',
    level: 'Cấp 3 (THPT)',
    submitted: '18/05/2026',
    status: 'Đã duyệt',
    statusClass: 'approved',
    statusDetail: 'Đã trúng tuyển nguyện vọng 1'
  },
])

const notifications = ref([
  { id: 1, type: 'result', title: 'Kết quả tuyển sinh', message: 'Con bạn Nguyễn Văn A đã trúng tuyển vào THPT Chuyên Phan Bội Châu (Nguyện vọng 1).', time: '2 giờ trước', read: false },
  { id: 2, type: 'admission', title: 'Hồ sơ được duyệt', message: 'Hồ sơ HS-2026-002 đã được duyệt bởi Phòng GD&ĐT.', time: '1 ngày trước', read: false },
  { id: 3, type: 'info', title: 'Thông báo nhập học', message: 'Thông báo nhập học năm học 2026-2027 đã được phát hành. Vui lòng kiểm tra.', time: '3 ngày trước', read: true },
  { id: 4, type: 'admission', title: 'Yêu cầu bổ sung hồ sơ', message: 'Hồ sơ HS-2026-001 cần bổ sungGiấy khai sinh bản chính.', time: '5 ngày trước', read: true },
])

const markRead = (id: number) => {
  const notif = notifications.value.find(n => n.id === id)
  if (notif) notif.read = true
}

const supplement = (id: string) => {
  alert(`Bổ sung hồ sơ cho: ${id}`)
}
</script>

<style scoped>
.parent-layout {
  min-height: 100vh;
  display: flex;
  background: #fefce8;
  color: #172033;
}

.parent-main {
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
  color: #f59e0b;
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

.welcome-panel {
  display: flex;
  align-items: center;
  gap: 24px;
  max-width: 760px;
  padding: 28px;
  border: 1px solid #fde68a;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 12px 30px rgba(245, 158, 11, 0.08);
  margin-bottom: 32px;
}

.child-avatar {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 64px;
  height: 64px;
  border-radius: 16px;
  background: linear-gradient(135deg, #f59e0b, #f97316);
  color: #fff;
  font-weight: 800;
  font-size: 1.5rem;
}

.welcome-content h2 {
  font-size: 1.25rem;
  color: #1e293b;
  margin-bottom: 6px;
}

.welcome-content p {
  margin: 0 0 4px;
  color: #475569;
  line-height: 1.6;
}

.school-year {
  font-size: 0.85rem !important;
  color: #a16207 !important;
  font-weight: 600;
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
  border: 1px solid #fde68a;
  border-radius: 16px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}

.stat-card:hover {
  box-shadow: 0 12px 30px rgba(245, 158, 11, 0.12);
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
  color: #1e293b;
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

.stat-trend.warning {
  background: #fed7aa;
  color: #9a3412;
}

/* Application Cards */
.application-cards {
  margin-bottom: 32px;
}

.application-cards h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 16px;
}

.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 20px;
}

.app-card {
  background: #fff;
  border: 1px solid #fde68a;
  border-radius: 16px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}

.app-card:hover {
  box-shadow: 0 12px 30px rgba(245, 158, 11, 0.12);
  transform: translateY(-2px);
}

.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.app-badge {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 700;
  text-transform: uppercase;
}

.app-badge.pending {
  background: #fef3c7;
  color: #92400e;
}

.app-badge.approved {
  background: #dcfce7;
  color: #166534;
}

.app-code {
  font-size: 0.75rem;
  color: #94a3b8;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.app-body {
  flex: 1;
}

.app-body h4 {
  margin: 0 0 6px;
  font-size: 1rem;
  font-weight: 700;
  color: #1e293b;
}

.app-wish {
  margin: 0 0 10px;
  font-size: 0.85rem;
  color: #64748b;
}

.app-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 0.8rem;
  color: #475569;
}

.app-meta strong {
  color: #1e293b;
}

.app-footer {
  display: flex;
  gap: 8px;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #fde68a;
}

.btn-view,
.btn-supplement {
  flex: 1;
  padding: 10px 16px;
  border-radius: 10px;
  font-size: 0.85rem;
  font-weight: 600;
  text-decoration: none;
  text-align: center;
  transition: all 0.2s ease;
}

.btn-view {
  background: #fef3c7;
  color: #92400e;
  border: 1px solid #fde68a;
}

.btn-view:hover {
  background: #fde68a;
}

.btn-supplement {
  background: linear-gradient(135deg, #f59e0b, #f97316);
  color: #fff;
  border: none;
  cursor: pointer;
}

.btn-supplement:hover {
  box-shadow: 0 4px 12px rgba(249, 115, 22, 0.3);
}

/* Notifications */
.notifications-section {
  margin-bottom: 32px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-header h3 {
  font-size: 1.05rem;
  font-weight: 700;
  color: #0f172a;
}

.view-all {
  color: #f59e0b;
  text-decoration: none;
  font-size: 0.85rem;
  font-weight: 600;
}

.view-all:hover {
  text-decoration: underline;
}

.notification-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.notification-item {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 16px;
  background: #fff;
  border: 1px solid #fde68a;
  border-radius: 12px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.notification-item.unread {
  border-color: #f59e0b;
  box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.1);
}

.notification-item:hover {
  border-color: #f59e0b;
}

.notif-icon {
  display: grid;
  place-items: center;
  flex: 0 0 40px;
  width: 40px;
  height: 40px;
  border-radius: 10px;
  color: #fff;
}

.notif-icon.admission {
  background: linear-gradient(135deg, #3b82f6, #2563eb);
}

.notif-icon.result {
  background: linear-gradient(135deg, #10b981, #059669);
}

.notif-icon.info {
  background: linear-gradient(135deg, #f59e0b, #f97316);
}

.notif-content {
  flex: 1;
  min-width: 0;
}

.notif-content h4 {
  margin: 0 0 4px;
  font-size: 0.9rem;
  font-weight: 700;
  color: #1e293b;
}

.notif-content p {
  margin: 0 0 6px;
  font-size: 0.85rem;
  color: #475569;
  line-height: 1.5;
}

.notif-time {
  font-size: 0.7rem;
  color: #94a3b8;
}

.mark-read {
  display: grid;
  place-items: center;
  flex: 0 0 32px;
  width: 32px;
  height: 32px;
  border: none;
  background: #fef3c7;
  border-radius: 8px;
  color: #92400e;
  cursor: pointer;
  transition: background 0.2s ease, color 0.2s ease;
}

.mark-read:hover {
  background: #fde68a;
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
  border: 1px solid #fde68a;
  border-radius: 16px;
  background: #fff;
  text-decoration: none;
  color: inherit;
  transition: box-shadow 0.2s ease, transform 0.2s ease, border-color 0.2s ease;
}

.action-card:hover {
  box-shadow: 0 12px 30px rgba(245, 158, 11, 0.12);
  transform: translateY(-2px);
  border-color: #f59e0b;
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
}

@media (max-width: 768px) {
  .parent-layout {
    display: block;
  }

  .parent-main {
    padding: 28px 18px;
  }

  .page-header {
    display: block;
  }

  .welcome-panel {
    flex-direction: column;
    text-align: center;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .card-grid {
    grid-template-columns: 1fr;
  }

  .action-grid {
    grid-template-columns: 1fr;
  }
}
</style>