<template>
  <div class="dashboard-layout">
    <SidebarHocsinh />
    <div class="main-container">
      <header class="dashboard-header">
        <div class="header-brand">
          <div class="brand-text">
            <h2>Hồ sơ học sinh</h2>
            <p>Thông tin cá nhân học sinh được hệ thống hiển thị tại đây</p>
          </div>
        </div>
      </header>

      <main class="dashboard-main">
        <div class="profile-shell">
          <section class="profile-card hero-card">
            <div class="avatar-circle">A</div>
            <div class="hero-content">
              <p class="hero-badge">HỌC SINH</p>
              <h3>NGUYỄN VĂN A</h3>
              <p>Mã hồ sơ: HS-2026-001</p>
            </div>
            
          </section>

          <section class="profile-card">
            <div class="card-title">Thông tin cá nhân</div>
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">Họ và tên</span>
                <strong>NGUYỄN VĂN A</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Ngày sinh</span>
                <strong>12/05/2014</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Giới tính</span>
                <strong>Nam</strong>
              </div>
              <div class="info-item">
                <span class="info-label">CCCD / Mã định danh</span>
                <strong>001200012345</strong>
              </div>
              <div class="info-item full-width">
                <span class="info-label">Địa chỉ thường trú</span>
                <strong>Số 12, đường Lê Lợi, phường Vinh, thành phố Vinh, Nghệ An</strong>
              </div>
            </div>
          </section>

          <section class="profile-card">
            <div class="card-title">Thông tin phụ huynh</div>
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">Họ tên phụ huynh</span>
                <strong>NGUYỄN THỊ B</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Số điện thoại</span>
                <strong>0987654321</strong>
              </div>
            </div>
          </section>

          <section class="profile-card">
            <div class="card-title">Thông tin tuyển sinh</div>
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">Tỉnh / Thành phố</span>
                <strong>Nghệ An</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Năm học</span>
                <strong>2026 - 2027</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Cấp học</span>
                <strong>Cấp 3 (THPT)</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Trường đăng ký</span>
                <strong>Trường THPT Chuyên Phan Bội Châu</strong>
              </div>
            </div>
          </section>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import SidebarHocsinh from '@/components/Sidebar/SidebarHocsinh.vue'
</script>

<style scoped>
.dashboard-layout {
  display: flex;
  min-height: 100vh;
  background: #f8fafc;
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.dashboard-header {
  padding: 24px 32px 0;
}

.brand-text h2 {
  margin: 0;
  color: #0f172a;
}

.brand-text p {
  margin: 4px 0 0;
  color: #64748b;
}

.dashboard-main {
  padding: 24px 32px 32px;
}

.profile-shell {
  display: grid;
  gap: 20px;
}

.profile-card {
  background: #fff;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08);
}

.hero-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  background: linear-gradient(135deg, #eff6ff, #ffffff);
}

.hero-content {
  margin-left: 0;
  flex: 1;
}

.avatar-circle {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #2563eb, #1d4ed8);
  color: white;
  font-size: 28px;
  font-weight: 700;
}

.hero-content h3 {
  margin: 4px 0;
  color: #0f172a;
}

.hero-content p {
  margin: 0;
  color: #475569;
}

.hero-badge {
  font-size: 12px;
  font-weight: 700;
  color: #2563eb;
  letter-spacing: 0.08em;
}

.hero-status {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.status-chip {
  padding: 8px 12px;
  border-radius: 999px;
  background: #dcfce7;
  color: #166534;
  font-size: 13px;
  font-weight: 600;
}

.status-chip.secondary {
  background: #dbeafe;
  color: #1d4ed8;
}

.card-title {
  font-size: 18px;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 16px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.info-item {
  padding: 12px 14px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.info-item.full-width {
  grid-column: 1 / -1;
}

.info-label {
  display: block;
  font-size: 13px;
  color: #64748b;
  margin-bottom: 4px;
}

@media (max-width: 900px) {
  .hero-card {
    flex-direction: column;
    align-items: flex-start;
  }

  .info-grid {
    grid-template-columns: 1fr;
  }
}
</style>
