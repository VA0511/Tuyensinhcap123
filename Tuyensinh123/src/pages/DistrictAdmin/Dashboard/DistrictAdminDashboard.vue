<template>
  <div class="district-admin-layout">
    <SidebarDistrictAd />
    <main class="district-admin-main">
      <header class="page-header">
        <div>
          <p class="eyebrow">Khu vực quản trị tỉnh</p>
          <h1>{{ pageTitle }}</h1>
          <p class="page-description">{{ pageDescription }}</p>
        </div>
        <div class="admin-status">Admin tỉnh</div>
      </header>

      <section class="welcome-panel">
        <span class="panel-mark">AD</span>
        <div>
          <h2>Chào mừng đến cổng quản trị tuyển sinh</h2>
          <p>Chọn một chức năng trên thanh bên để bắt đầu quản lý dữ liệu tuyển sinh.</p>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import SidebarDistrictAd from '@/components/Sidebar/SidebarDistrictAd.vue'

const route = useRoute()

const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi tình hình tuyển sinh trong tỉnh.'))
</script>

<style scoped>
.district-admin-layout {
  min-height: 100vh;
  display: flex;
  background: #f1f5f9;
  color: #172033;
}

.district-admin-main {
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
  color: #2563eb;
  font-size: 0.76rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

h1,
h2,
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

@media (max-width: 768px) {
  .district-admin-layout {
    display: block;
  }

  .district-admin-main {
    padding: 28px 18px;
  }

  .page-header {
    display: block;
  }

  .admin-status {
    display: inline-block;
    margin-top: 18px;
  }
}
</style>