<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <img class="brand-logo" src="@/assets/graduation-hat.png" alt="Tuyensinh123 logo" />
      <div class="brand-title-group">
        <h3>Tuyensinh123</h3>
        <p>Hệ thống tuyển sinh</p>
      </div>
    </div>

    <nav class="sidebar-nav">
      <ul>
        <li class="nav-item">
          <router-link to="/student/dashboard" exact-active-class="active" class="nav-link">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path><polyline points="9 22 9 12 15 12 15 22"></polyline></svg>
            <span>Tổng quan</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/student/admission" exact-active-class="active" class="nav-link">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="12" y1="18" x2="12" y2="12"></line><line x1="9" y1="15" x2="15" y2="15"></line></svg>
            <span>Đăng ký Tuyển sinh</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/student/profile" exact-active-class="active" class="nav-link">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>
            <span>Hồ sơ học sinh</span>
          </router-link>
        </li>
        <li class="nav-item">
          <router-link to="/student/result" exact-active-class="active" class="nav-link">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
            <span>Tra cứu Kết quả</span>
          </router-link>
        </li>
      </ul>
    </nav>

    <div class="sidebar-footer">
      <nav class="sidebar-nav footer-nav">
        <ul>
          <li class="nav-item">
            <router-link to="/" class="nav-link" @click.prevent="handleLogout">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path><polyline points="16 17 21 12 16 7"></polyline><line x1="21" y1="12" x2="9" y2="12"></line></svg>
              <span>Đăng xuất</span>
            </router-link>
          </li>
        </ul>
      </nav>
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
    height: 100vh;
    position: sticky;
    top: 0;
    align-self: flex-start;
    overflow-y: auto;
    background: linear-gradient(180deg, #0f172a 0%, #2563eb 100%);
    color: #f8fafc;
    padding: 24px 16px;
    display: flex;
    flex-direction: column;
    box-shadow: 8px 0 30px rgba(37, 99, 235, 0.2);
    z-index: 1000;
    flex-shrink: 0;
  }
.sidebar-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 8px 24px;
  border-bottom: 1px solid rgba(255,255,255,0.18);
  margin-bottom: 18px;
}

.brand-logo {
  width: 54px;
  height: 54px;
  object-fit: contain;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.16);
  padding: 6px;
  box-shadow: 0 8px 18px rgba(15, 23, 42, 0.24);
}

.brand-title-group {
  display: flex;
  flex-direction: column;
}

.sidebar-header h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
}

.sidebar-header p {
  margin: 2px 0 0;
  font-size: 0.8rem;
  opacity: 0.8;
}

.sidebar-nav ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.nav-item a,
.nav-item .nav-link {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  margin-bottom: 8px;
  border-radius: 12px;
  color: #e2e8f0;
  text-decoration: none;
  transition: all 0.2s ease;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.nav-item a:hover,
.nav-item .nav-link:hover {
  background: rgba(255,255,255,0.14);
  transform: translateX(4px);
}

.nav-item .nav-link.active {
  background: linear-gradient(90deg, #f59e0b, #f97316);
  color: white;
  font-weight: 700;
  box-shadow: 0 10px 20px rgba(249, 115, 22, 0.25);
}

.nav-item .nav-link svg {
  flex: 0 0 auto;
  width: 24px;
  height: 24px;
}

.sidebar-footer {
  margin-top: auto;
  padding-top: 16px;
}

</style>