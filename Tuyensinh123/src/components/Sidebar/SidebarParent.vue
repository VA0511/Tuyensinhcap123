<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <img class="brand-logo" src="@/assets/graduation-hat.png" alt="Tuyensinh123 logo" />
      <div class="brand-title-group">
        <h3>Tuyensinh123</h3>
        <p>Cổng thông tin Phụ huynh</p>
      </div>
    </div>

    <div class="role-badge">
      <div class="role-icon">PH</div>
      <div>
        <strong>Nguyễn Văn B</strong>
        <span>Phụ huynh học sinh: Nguyễn Văn A</span>
      </div>
    </div>

    <nav class="sidebar-nav" aria-label="Điều hướng phụ huynh">
      <p class="nav-section-title">Thông tin con</p>
      <ul>
        <li class="nav-item">
          <router-link to="/parent/dashboard" exact-active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7"></rect><rect x="14" y="3" width="7" height="7"></rect><rect x="3" y="14" width="7" height="7"></rect><rect x="14" y="14" width="7" height="7"></rect></svg>
            <span>Tổng quan</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/parent/profile" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>
            <span>Hồ sơ con</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Tuyển sinh</p>
      <ul>
        <li class="nav-item">
          <router-link to="/parent/admission" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="12" y1="18" x2="12" y2="12"></line><line x1="9" y1="15" x2="15" y2="15"></line></svg>
            <span>Đăng ký tuyển sinh</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/parent/applications" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            <span>Hồ sơ đã nộp</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/parent/result" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
            <span>Tra cứu kết quả</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Thông báo</p>
      <ul>
        <li class="nav-item">
          <router-link to="/parent/notifications" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path><path d="M13.73 21a2 2 0 0 1-3.46 0"></path></svg>
            <span>Thông báo từ trường</span>
          </router-link>
        </li>
      </ul>

      <p class="nav-section-title">Hỗ trợ</p>
      <ul>
        <li class="nav-item">
          <router-link to="/parent/help" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"></path><line x1="12" y1="17" x2="12.01" y2="17"></line></svg>
            <span>Hướng dẫn & FAQ</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/parent/contact" active-class="active" class="nav-link">
            <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"></path></svg>
            <span>Liên hệ hỗ trợ</span>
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
  background: linear-gradient(180deg, #fefce8 0%, #fef3c7 100%);
  color: #172033;
  padding: 24px 16px;
  display: flex;
  flex-direction: column;
  box-shadow: 8px 0 30px rgba(245, 158, 11, 0.15);
  border-right: 1px solid #fde68a;
  z-index: 1000;
  flex-shrink: 0;
}

.sidebar-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 8px 20px;
  border-bottom: 1px solid #fde68a;
}

.brand-logo {
  width: 52px;
  height: 52px;
  object-fit: contain;
  border-radius: 14px;
  background: rgba(245, 158, 11, 0.16);
  padding: 6px;
}

.brand-title-group {
  display: flex;
  flex-direction: column;
}

.sidebar-header h3 {
  color: #78350f;
  font-size: 1rem;
}

.sidebar-header p {
  margin: 0;
  margin-top: 3px;
  font-size: 0.76rem;
  color: #a16207;
}

.role-badge {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 20px 4px 18px;
  padding: 12px;
  background: #fff;
  border: 1px solid #fde68a;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(245, 158, 11, 0.1);
}

.role-badge div {
  display: flex;
  flex-direction: column;
}

.role-badge strong {
  color: #78350f;
  font-size: 0.85rem;
}

.role-badge span {
  margin: 0;
  margin-top: 3px;
  font-size: 0.76rem;
  color: #a16207;
}

.role-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  margin: 0 !important;
  border-radius: 10px;
  background: #f59e0b;
  color: #fff !important;
  font-size: 0.7rem !important;
  font-weight: 800;
}

.sidebar-nav {
  flex: 1;
}

.nav-section-title {
  padding: 0 12px;
  margin: 18px 0 8px;
  color: #a16207;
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
  color: #4b452e;
  text-decoration: none;
  font-size: 0.9rem;
  transition: background 0.2s ease, color 0.2s ease, transform 0.2s ease;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-link:hover {
  background: #fde68a;
  color: #78350f;
  transform: translateX(3px);
}

.nav-link.active {
  background: linear-gradient(90deg, #f59e0b, #f97316);
  color: #fff;
  font-weight: 700;
  box-shadow: 0 8px 18px rgba(249, 115, 22, 0.24);
}

.nav-link svg {
  flex: 0 0 auto;
  width: 22px;
  height: 22px;
}

.sidebar-footer {
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid #fde68a;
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