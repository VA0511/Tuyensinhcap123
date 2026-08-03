<template>
  <div class="dashboard-layout">
    <SidebarHocsinh />
    <div class="main-container">
      <header class="dashboard-header">
        <div class="header-brand">
          <div class="brand-text">
            <h2>Tra cứu kết quả</h2>
            <p>Xem kết quả tuyển sinh theo mã hồ sơ</p>
          </div>
        </div>
      </header>

      <main class="dashboard-main">
        <div class="result-shell">
          <section class="result-card search-card">
            <div class="card-title">Nhập mã hồ sơ</div>
            <div class="search-row">
              <input v-model="recordId" placeholder="Ví dụ: HS12345" />
              <button @click="searchResult">Tra cứu</button>
            </div>
            <p class="helper-text">Bạn có thể tra cứu bằng mã hồ sơ đã được cấp khi nộp đơn.</p>
          </section>

          <section v-if="result" class="result-card result-detail">
            <div class="result-header">
              <div>
                <p class="result-label">KẾT QUẢ TUYỂN SINH</p>
                <h3>{{ result.studentName }}</h3>
              </div>
              <span class="result-badge" :class="result.statusClass">{{ result.status }}</span>
            </div>

            <div class="result-grid">
              <div class="info-item">
                <span class="info-label">Mã hồ sơ</span>
                <strong>{{ result.recordId }}</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Trường trúng tuyển</span>
                <strong>{{ result.school }}</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Tỉnh / Thành phố</span>
                <strong>{{ result.province }}</strong>
              </div>
              <div class="info-item">
                <span class="info-label">Năm học</span>
                <strong>{{ result.schoolYear }}</strong>
              </div>
            </div>

            <div class="notice-box">
              <h4>Thông báo nhập học</h4>
              <p>Học sinh {{ result.studentName }} đã trúng tuyển vào trường {{ result.school }}.</p>
              <p>Vui lòng chuẩn bị hồ sơ và đến làm thủ tục nhập học đúng hạn.</p>
            </div>
          </section>

          <section v-else-if="searched" class="result-card empty-state">
            <h3>Không tìm thấy kết quả</h3>
            <p>Không có hồ sơ phù hợp với mã bạn nhập. Vui lòng kiểm tra lại mã hồ sơ.</p>
          </section>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import SidebarHocsinh from '@/components/Sidebar/SidebarHocsinh.vue'

const recordId = ref('')
const searched = ref(false)
const result = ref<null | {
  recordId: string
  studentName: string
  school: string
  province: string
  schoolYear: string
  status: string
  statusClass: string
}>(null)

const searchResult = () => {
  searched.value = true

  if (recordId.value.trim().toUpperCase() === 'HS12345') {
    result.value = {
      recordId: 'HS12345',
      studentName: 'NGUYỄN VĂN A',
      school: 'THPT Phan Bội Châu',
      province: 'Nghệ An',
      schoolYear: '2026 - 2027',
      status: 'TRÚNG TUYỂN',
      statusClass: 'pass'
    }
  } else {
    result.value = null
  }
}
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

.result-shell {
  display: grid;
  gap: 20px;
}

.result-card {
  background: #fff;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08);
}

.card-title {
  font-size: 18px;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 12px;
}

.search-row {
  display: flex;
  gap: 12px;
}

.search-row input {
  flex: 1;
  padding: 12px 14px;
  border: 1px solid #cbd5e1;
  border-radius: 10px;
  font-size: 14px;
}

.search-row button {
  border: none;
  border-radius: 10px;
  padding: 12px 16px;
  background: linear-gradient(90deg, #2563eb, #1d4ed8);
  color: white;
  font-weight: 700;
  cursor: pointer;
}

.helper-text {
  margin-top: 10px;
  color: #64748b;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.result-label {
  margin: 0 0 4px;
  color: #2563eb;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.result-header h3 {
  margin: 0;
  color: #0f172a;
}

.result-badge {
  padding: 8px 12px;
  border-radius: 999px;
  font-weight: 700;
}

.result-badge.pass {
  background: #dcfce7;
  color: #166534;
}

.result-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 16px;
}

.info-item {
  padding: 12px 14px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.info-label {
  display: block;
  font-size: 13px;
  color: #64748b;
  margin-bottom: 4px;
}

.notice-box {
  border-radius: 14px;
  padding: 16px;
  background: #eff6ff;
  color: #1e3a8a;
}

.notice-box h4 {
  margin-top: 0;
  margin-bottom: 8px;
}

.empty-state {
  text-align: center;
  color: #475569;
}

@media (max-width: 900px) {
  .search-row,
  .result-header {
    flex-direction: column;
    align-items: stretch;
  }

  .result-grid {
    grid-template-columns: 1fr;
  }
}
</style>
