<template>
  <div class="dashboard-layout">
    <SidebarHocsinh />
    <div class="main-container">
      <main class="dashboard-main">
        <div class="registration-container">
          <h2>ĐĂNG KÝ TUYỂN SINH TRỰC TUYẾN</h2>
          <form @submit.prevent="handleSubmit" class="form-grid">
            <!-- Cấu hình vùng & Năm học (Bắt buộc để Gateway điều hướng Node DB) -->
            <fieldset class="section">
              <legend>1. Chọn Tỉnh / Thành phố & Cấp học</legend>
              <div class="form-group">
                <label>Tỉnh / Thành phố (*):</label>
                <select v-model="formData.provinceCode" required @change="onProvinceChange">
                  <option value="">-- Chọn Tỉnh / Thành phố --</option>
                  <option value="NODE_01">Nghệ An</option>
                  <option value="NODE_02">Hà Nội</option>
                  <option value="NODE_03">Hải Phòng</option>
                </select>
              </div>

              <div class="form-group">
                <label>Năm học (*):</label>
                <select v-model="formData.schoolYear" required>
                  <option value="2025-2026">2025 - 2026</option>
                  <option value="2026-2027">2026 - 2027</option>
                </select>
              </div>

              <div class="form-group">
                <label>Cấp học đăng ký (*):</label>
                <select v-model="formData.educationLevel" required>
                  <option value="MAM_NON">Mầm non</option>
                  <option value="CAP_1">Cấp 1 (Tiểu học)</option>
                  <option value="CAP_2">Cấp 2 (THCS)</option>
                  <option value="CAP_3">Cấp 3 (THPT)</option>
                </select>
              </div>

              <div class="form-group">
                <label>Trường nguyện vọng 1 (*):</label>
                <select v-model="formData.schoolId" required>
                  <option value="">-- Chọn trường --</option>
                  <option v-for="school in schoolList" :key="school.id" :value="school.id">
                    {{ school.name }}
                  </option>
                </select>
              </div>
            </fieldset>

            <!-- Thông tin học sinh -->
            <fieldset class="section">
              <legend>2. Thông tin Học sinh</legend>
              <div class="form-group">
                <label>Họ và tên học sinh (*):</label>
                <input type="text" v-model="formData.fullName" placeholder="NGUYỄN VĂN A" required />
              </div>

              <div class="form-group">
                <label>Mã định danh / CCCD / Mã học sinh (*):</label>
                <input type="text" v-model="formData.studentCode" placeholder="Mã định danh cá nhân" required />
              </div>

              <div class="form-group">
                <label>Ngày sinh (*):</label>
                <input type="date" v-model="formData.dob" required />
              </div>

              <div class="form-group">
                <label>Giới tính (*):</label>
                <select v-model="formData.gender" required>
                  <option value="NAM">Nam</option>
                  <option value="NU">Nữ</option>
                </select>
              </div>
            </fieldset>

            <!-- Thông tin phụ huynh & Đính kèm -->
            <fieldset class="section">
              <legend>3. Thông tin Phụ huynh & Hồ sơ đính kèm</legend>
              <div class="form-group">
                <label>Họ tên phụ huynh / Người giám hộ (*):</label>
                <input type="text" v-model="formData.parentName" required />
              </div>

              <div class="form-group">
                <label>Số điện thoại liên hệ (*):</label>
                <input type="tel" v-model="formData.parentPhone" required />
              </div>

              <div class="form-group full-width">
                <label>Đính kèm giấy tờ (Giấy khai sinh, Học bạ / Chứng nhận tốt nghiệp...):</label>
                <input type="file" multiple @change="handleFileUpload" accept=".pdf,.png,.jpg,.jpeg" />
              </div>
            </fieldset>

            <div class="actions">
              <button type="submit" :disabled="loading" class="btn-primary">
                {{ loading ? 'Đang gửi hồ sơ...' : 'Nộp Hồ Sơ Đăng Ký' }}
              </button>
            </div>
          </form>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import SidebarHocsinh from '@/components/Sidebar/SidebarHocsinh.vue';

const loading = ref(false);
const schoolList = ref([
  { id: 'TH01', name: 'Trường THPT Chuyên Phan Bội Châu' },
  { id: 'TH02', name: 'Trường THPT Hà Nội - Amsterdam' },
  { id: 'TH03', name: 'Trường THCS Lê Lợi' }
]);

const formData = reactive({
  provinceCode: '',
  schoolYear: '2026-2027',
  educationLevel: '',
  schoolId: '',
  fullName: '',
  studentCode: '',
  dob: '',
  gender: 'NAM',
  parentName: '',
  parentPhone: '',
  documents: []
});

const onProvinceChange = () => {
  // placeholder for future logic
};

const handleFileUpload = (event) => {
  formData.documents = Array.from(event.target.files);
};

const handleSubmit = async () => {
  loading.value = true;
  try {
    const response = await fetch('/api/v1/admissions/register', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Node-Code': formData.provinceCode,
        'X-School-Year': formData.schoolYear
      },
      body: JSON.stringify(formData)
    });

    if (response.ok) {
      alert('Nộp hồ sơ thành công! Mã hồ sơ của bạn đã được khởi tạo.');
    } else {
      alert('Đăng ký thất bại. Vui lòng kiểm tra lại thông tin.');
    }
  } catch (error) {
    console.error('Lỗi khi nộp hồ sơ:', error);
  } finally {
    loading.value = false;
  }
};
</script>

<style scoped>
.dashboard-layout {
  display: flex;
  min-height: 100vh;
}

.main-container {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.dashboard-main {
  padding: 24px;
  flex-grow: 1;
  overflow-y: auto;
}

.registration-container {
  max-width: 980px;
  margin: 0 auto;
  padding: 32px 24px;
  background: #ffffff;
  border-radius: 18px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.08);
}

.registration-container h2 {
  margin-bottom: 24px;
  font-size: 1.85rem;
  color: #102a43;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}

.section {
  border: 1px solid #e2e8f0;
  border-radius: 16px;
  padding: 20px;
  background: #f8fafc;
  grid-column: span 2;
}

.section legend {
  padding: 0 12px;
  font-weight: 700;
  color: #1e293b;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
}

.form-group.full-width {
  grid-column: span 2;
}

.form-group label {
  font-size: 0.95rem;
  color: #334155;
}

.form-group input,
.form-group select {
  width: 100%;
  min-height: 44px;
  border: 1px solid #cbd5e1;
  border-radius: 12px;
  padding: 0 14px;
  background: #ffffff;
  color: #0f172a;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.form-group input:focus,
.form-group select:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 4px rgba(59, 130, 246, 0.12);
}

input[type="file"] {
  padding: 8px 10px;
}

.actions {
  grid-column: span 2;
  display: flex;
  justify-content: flex-end;
}

.btn-primary {
  min-width: 210px;
  background: linear-gradient(90deg, #2563eb, #3b82f6);
  color: #ffffff;
  border: none;
  border-radius: 999px;
  padding: 14px 24px;
  cursor: pointer;
  font-weight: 700;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 14px 28px rgba(59, 130, 246, 0.18);
}

.btn-primary:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

@media (max-width: 900px) {
  .form-grid,
  .section {
    grid-column: span 1;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .actions {
    justify-content: stretch;
  }

  .btn-primary {
    width: 100%;
  }
}
</style>