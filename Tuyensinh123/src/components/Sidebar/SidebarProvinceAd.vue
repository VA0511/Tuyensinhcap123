<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <img class="brand-logo" src="@/assets/graduation-hat.png" alt="Tuyensinh123 logo" />
      <div class="brand-title-group">
        <h3>Tuyensinh123</h3>
        <p>Cổng quản trị Sở GD&ĐT</p>
      </div>
    </div>

    <nav class="sidebar-nav" aria-label="Điều hướng quản trị sở">
      <p class="nav-section-title">Tổng quan</p>
      <ul>
        <li class="nav-item">
          <router-link to="/province-admin/dashboard" exact-active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7"></rect><rect x="14" y="3" width="7" height="7"></rect><rect x="3" y="14" width="7" height="7"></rect><rect x="14" y="14" width="7" height="7"></rect></svg>
            <span>Tổng quan toàn tỉnh</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Quản lý cấp dưới</p>
      <ul>
        <li class="nav-item">
          <router-link to="/province-admin/districts" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 10V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h3"></path><path d="M3 18h18"></path><path d="M10 22v-8"></path><path d="M14 22v-8"></path><path d="M18 22v-8"></path></svg>
            <span>Quản lý Huyện/Phòng</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/province-admin/schools" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M5 21V5l7-3 7 3v16"></path><path d="M9 9h1"></path><path d="M14 9h1"></path><path d="M9 13h1"></path><path d="M14 13h1"></path><path d="M10 21v-4h4v4"></path></svg>
            <span>Danh sách trường</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Quản lý tuyển sinh</p>
      <ul>
        <li class="nav-item">
          <router-link to="/province-admin/exams" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="8" y1="13" x2="16" y2="13"></line><line x1="8" y1="17" x2="13" y2="17"></line></svg>
            <span>Kỳ thi & chỉ tiêu tỉnh</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/province-admin/applications" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            <span>Hồ sơ học sinh toàn tỉnh</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/province-admin/quotas" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="M12 6v6l4 2"></path></svg>
            <span>Phân bổ chỉ tiêu</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Điều hành & Báo cáo</p>
      <ul>
        <li class="nav-item">
          <router-link to="/province-admin/accounts" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path><circle cx="12" cy="7" r="4"></circle></svg>
            <span>Tài khoản quản trị</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/province-admin/reports" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="20" x2="18" y2="10"></line><line x1="12" y1="20" x2="12" y2="4"></line><line x1="6" y1="20" x2="6" y2="14"></line><line x1="3" y1="20" x2="21" y2="20"></line></svg>
            <span>Báo cáo & thống kê</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/province-admin/settings" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
            <span>Cài đặt hệ thống</span>
          </router-link>
        </li>
      </ul>
    </nav>

    <div class="sidebar-footer">
      <router-link to="/" class="nav-link" @click.prevent="handleLogout">
        <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path><polyline points="16 17 21 12 16 7"></polyline><line x1="21" y1="12" x2="9" y2="12"></line></svg>
        <span>Đăng xuất</span>
      </router-link>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const handleLogout = () => {
  router.push('/')
}
</script>

<style scoped>
.sidebar {
  width: 280px;
  min-height: 100vh;
  position: sticky;
  top: 0;
  align-self: flex-start;
  overflow-y: auto;
  background: linear-gradient(180deg, #0f172a 0%, #1e3a8a 100%);
  color: #f8fafc;
  padding: 24px 16px;
  display: flex;
  flex-direction: column;
  box-shadow: 8px 0 30px rgba(30, 58, 138, 0.2);
  z-index: 1000;
  flex-shrink: 0;
}

.sidebar-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 8px 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.18);
}

.brand-logo {
  width: 52px;
  height: 52px;
  object-fit: contain;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.16);
  padding: 6px;
}

.brand-title-group {
  display: flex;
  flex-direction: column;
}

.sidebar-header h3,
.sidebar-header p,
.role-badge strong,
.role-badge span,
.nav-section-title {
  margin: 0;
}

.sidebar-header h3 {
  font-size: 1rem;
}

.sidebar-header p,
.role-badge span {
  margin-top: 3px;
  font-size: 0.76rem;
  color: #cbd5e1;
}

.role-badge {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 20px 4px 18px;
  padding: 12px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
}

.role-badge div {
  display: flex;
  flex-direction: column;
}

.role-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  margin: 0 !important;
  border-radius: 10px;
  background: #3b82f6;
  color: #172554 !important;
  font-size: 0.7rem !important;
  font-weight: 800;
}

.sidebar-nav {
  flex: 1;
}

.nav-section-title {
  padding: 0 12px;
  margin: 18px 0 8px;
  color: #93c5fd;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.sidebar-nav ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 12px;
  margin-bottom: 5px;
  border-radius: 10px;
  color: #e2e8f0;
  text-decoration: none;
  font-size: 0.9rem;
  transition: background 0.2s ease, color 0.2s ease, transform 0.2s ease;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-link:hover {
  background: rgba(255, 255, 255, 0.13);
  color: #fff;
  transform: translateX(3px);
}

.nav-link.active {
  background: linear-gradient(90deg, #3b82f6, #2563eb);
  color: #fff;
  font-weight: 700;
  box-shadow: 0 8px 18px rgba(59, 130, 246, 0.24);
}

.nav-link svg {
  flex: 0 0 auto;
  width: 22px;
  height: 22px;
}

.sidebar-footer {
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid rgba(255, 255, 255, 0.18);
}

@media (max-width: 768px) {
  .sidebar {
    width: 100%;
    min-height: auto;
    position: relative;
    padding: 16px 12px;
  }

  .sidebar-nav {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0 8px;
  }

  .nav-section-title {
    grid-column: 1 / -1;
  }
}
</style>