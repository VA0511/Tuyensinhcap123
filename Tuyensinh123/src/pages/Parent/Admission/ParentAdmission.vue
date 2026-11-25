<template>
  <PageLayout title="Đăng ký tuyển sinh" subtitle="Nộp hồ sơ đăng ký tuyển sinh cho con trực tuyến">

      <section class="progress-stepper">
        <div class="step" :class="{ active: currentStep >= 1, completed: currentStep > 1 }">
          <div class="step-circle">1</div>
          <div class="step-label">Chọn trường & Cấp học</div>
        </div>
        <div class="step-line" :class="{ completed: currentStep > 1 }"></div>
        <div class="step" :class="{ active: currentStep >= 2, completed: currentStep > 2 }">
          <div class="step-circle">2</div>
          <div class="step-label">Thông tin học sinh</div>
        </div>
        <div class="step-line" :class="{ completed: currentStep > 2 }"></div>
        <div class="step" :class="{ active: currentStep >= 3, completed: currentStep > 3 }">
          <div class="step-circle">3</div>
          <div class="step-label">Thông tin phụ huynh</div>
        </div>
        <div class="step-line" :class="{ completed: currentStep > 3 }"></div>
        <div class="step" :class="{ active: currentStep >= 4 }">
          <div class="step-circle">4</div>
          <div class="step-label">Đính kèm & Xác nhận</div>
        </div>
      </section>

      <section class="form-section">
        <!-- Step 1: Chọn trường & Cấp học -->
        <div v-show="currentStep === 1" class="form-step">
          <fieldset class="form-fieldset">
            <legend>Chọn Tỉnh/Thành phố & Cấp học</legend>
            <div class="form-grid">
              <div class="form-group">
                <label>Tỉnh / Thành phố (*):</label>
                <select v-model="formData.province" required @change="onProvinceChange">
                  <option value="">-- Chọn Tỉnh / Thành phố --</option>
                  <option value="hanoi">Hà Nội</option>
                  <option value="hcm">Hồ Chí Minh</option>
                  <option value="danang">Đà Nẵng</option>
                  <option value="haiphong">Hải Phòng</option>
                  <option value="nghean">Nghệ An</option>
                </select>
              </div>
              <div class="form-group">
                <label>Năm học (*):</label>
                <select v-model="formData.schoolYear" required>
                  <option value="2025-2026">2025 - 2026</option>
                  <option value="2026-2027" selected>2026 - 2027</option>
                </select>
              </div>
              <div class="form-group">
                <label>Cấp học đăng ký (*):</label>
                <select v-model="formData.educationLevel" required @change="onEducationLevelChange">
                  <option value="">-- Chọn cấp học --</option>
                  <option value="CAP_1">Cấp 1 (Tiểu học)</option>
                  <option value="CAP_2">Cấp 2 (THCS)</option>
                  <option value="CAP_3">Cấp 3 (THPT)</option>
                </select>
              </div>
            </div>
          </fieldset>

          <fieldset class="form-fieldset" v-if="formData.educationLevel">
            <legend>Chọn trường nguyện vọng</legend>
            <div class="form-grid">
              <div class="form-group" v-for="i in 3" :key="i">
                <label>Nguyện vọng {{ i }} (*):</label>
                <select :value="getWishValue(i)" @change="updateWish(i, $event)" :disabled="!schools.length">
                  <option value="">-- Chọn trường --</option>
                  <option v-for="school in schools" :key="school.id" :value="school.id">
                    {{ school.name }} (Chỉ tiêu: {{ school.quota }})
                  </option>
                </select>
              </div>
            </div>
            <p class="form-hint">Chỉ tiêu hiển thị là số suất còn lại. Hãy chọn nguyện vọng theo thứ tự ưu tiên.</p>
          </fieldset>
        </div>

        <!-- Step 2: Thông tin học sinh -->
        <div v-show="currentStep === 2" class="form-step">
          <fieldset class="form-fieldset">
            <legend>Thông tin Học sinh</legend>
            <div class="form-grid">
              <div class="form-group">
                <label>Họ và tên học sinh (*):</label>
                <input type="text" v-model="formData.fullName" placeholder="NGUYỄN VĂN A" required style="text-transform: uppercase;" />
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
              <div class="form-group">
                <label>Địa chỉ thường trú (*):</label>
                <input type="text" v-model="formData.address" placeholder="Số nhà, đường, phường/xã, quận/huyện, tỉnh" required />
              </div>
              <div class="form-group">
                <label>Trường hiện tại (*):</label>
                <input type="text" v-model="formData.currentSchool" placeholder="Tên trường hiện tại đang học" required />
              </div>
            </div>
          </fieldset>
        </div>

        <!-- Step 3: Thông tin phụ huynh -->
        <div v-show="currentStep === 3" class="form-step">
          <fieldset class="form-fieldset">
            <legend>Thông tin Phụ huynh / Người giám hộ</legend>
            <div class="form-grid">
              <div class="form-group">
                <label>Họ tên phụ huynh (*):</label>
                <input type="text" v-model="formData.parentName" placeholder="NGUYỄN THỊ B" required style="text-transform: uppercase;" />
              </div>
              <div class="form-group">
                <label>Mối quan hệ (*):</label>
                <select v-model="formData.parentRelation" required>
                  <option value="BO">Bố</option>
                  <option value="ME">Mẹ</option>
                  <option value="GUARDIAN">Người giám hộ khác</option>
                </select>
              </div>
              <div class="form-group">
                <label>Số điện thoại liên hệ (*):</label>
                <input type="tel" v-model="formData.parentPhone" placeholder="09xxxxxxxx" required />
              </div>
              <div class="form-group">
                <label>Email phụ huynh:</label>
                <input type="email" v-model="formData.parentEmail" placeholder="parent@email.com" />
              </div>
              <div class="form-group">
                <label>Nghề nghiệp:</label>
                <input type="text" v-model="formData.parentJob" placeholder="Nghề nghiệp" />
              </div>
            </div>
          </fieldset>
        </div>

        <!-- Step 4: Đính kèm & Xác nhận -->
        <div v-show="currentStep === 4" class="form-step">
          <fieldset class="form-fieldset">
            <legend>Hồ sơ đính kèm</legend>
            <div class="upload-area" @click="triggerFileInput" @dragover.prevent @drop.prevent="handleDrop">
              <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="17 8 12 3 7 8"></polyline><line x1="12" y1="3" x2="12" y2="15"></line></svg>
              <p>Kéo thả hoặc nhấp để tải lên giấy tờ</p>
              <span>Hỗ trợ: PDF, JPG, PNG (tối đa 10MB/file)</span>
              <input type="file" ref="fileInput" multiple @change="handleFileUpload" accept=".pdf,.png,.jpg,.jpeg" style="display: none;" />
            </div>
            <div class="file-list" v-if="formData.documents.length > 0">
              <div class="file-item" v-for="(file, index) in formData.documents" :key="index">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline></svg>
                <span>{{ file.name }}</span>
                <span class="file-size">{{ formatFileSize(file.size) }}</span>
                <button type="button" class="btn-remove" @click="removeFile(index)" title="Xóa">×</button>
              </div>
            </div>
            <p class="form-hint">Các giấy tờ cần thiết: Giấy khai sinh, Học bạ/Chứng nhận tốt nghiệp, CCCD phụ huynh, Ảnh 3x4.</p>
          </fieldset>

          <fieldset class="form-fieldset confirmation">
            <legend>Xác nhận thông tin</legend>
            <div class="confirmation-item" v-for="item in confirmationData" :key="item.label">
              <span class="confirm-label">{{ item.label }}</span>
              <span class="confirm-value">{{ item.value || '—' }}</span>
            </div>
            <label class="checkbox-group">
              <input type="checkbox" v-model="formData.agreeTerms" required />
              <span>Tôi xác nhận thông tin trên là chính xác và chịu trách nhiệm về pháp luật.</span>
            </label>
          </fieldset>
        </div>
      </section>

      <div class="form-navigation">
        <button v-if="currentStep > 1" class="btn-secondary" @click="prevStep">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"></polyline></svg>
          Quay lại
        </button>
        <div class="nav-spacer" v-if="currentStep === 1"></div>
        <button v-if="currentStep < 4" class="btn-primary" @click="nextStep">
          Tiếp theo
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="9 18 15 12 9 6"></polyline></svg>
        </button>
        <button v-if="currentStep === 4" class="btn-primary" @click="submitForm" :disabled="!formData.agreeTerms || loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else>Nộp hồ sơ</span>
        </button>
      </div>
  </PageLayout>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'

const currentStep = ref(1)
const loading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const schools = ref([
  { id: 'TH01', name: 'THPT Chuyên Phan Bội Châu', quota: 120 },
  { id: 'TH02', name: 'THPT Hà Nội - Amsterdam', quota: 80 },
  { id: 'TH03', name: 'THPT Chuyên Hà Nội', quota: 100 },
  { id: 'TH04', name: 'THPT Nguyễn Huệ', quota: 150 },
  { id: 'TH05', name: 'THPT Trần Phú', quota: 90 },
])

interface FormData {
  province: string
  schoolYear: string
  educationLevel: string
  wish1: string
  wish2: string
  wish3: string
  fullName: string
  studentCode: string
  dob: string
  gender: string
  address: string
  currentSchool: string
  parentName: string
  parentRelation: string
  parentPhone: string
  parentEmail: string
  parentJob: string
  documents: File[]
  agreeTerms: boolean
}

const formData = ref<FormData>({
  province: '',
  schoolYear: '2026-2027',
  educationLevel: '',
  wish1: '',
  wish2: '',
  wish3: '',
  fullName: '',
  studentCode: '',
  dob: '',
  gender: 'NAM',
  address: '',
  currentSchool: '',
  parentName: '',
  parentRelation: 'ME',
  parentPhone: '',
  parentEmail: '',
  parentJob: '',
  documents: [] as File[],
  agreeTerms: false,
})

const getWishValue = (num: number): string => {
  const key = `wish${num}` as keyof FormData
  return formData.value[key] as string
}

const updateWish = (num: number, event: Event) => {
  const target = event.target as HTMLSelectElement
  const key = `wish${num}` as 'wish1' | 'wish2' | 'wish3'
  formData.value[key] = target.value
}

const triggerFileInput = () => {
  fileInput.value?.click()
}

const onProvinceChange = () => {
  // Filter schools by province
}

const onEducationLevelChange = () => {
  formData.value.wish1 = ''
  formData.value.wish2 = ''
  formData.value.wish3 = ''
}

const handleFileUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files) {
    formData.value.documents = [...formData.value.documents, ...Array.from(target.files)]
  }
  target.value = ''
}

const handleDrop = (event: DragEvent) => {
  if (event.dataTransfer?.files) {
    formData.value.documents = [...formData.value.documents, ...Array.from(event.dataTransfer.files)]
  }
}

const removeFile = (index: number) => {
  formData.value.documents.splice(index, 1)
}

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

const confirmationData = computed(() => [
  { label: 'Tỉnh/Thành phố', value: formData.value.province ? getProvinceName(formData.value.province) : '' },
  { label: 'Năm học', value: formData.value.schoolYear },
  { label: 'Cấp học', value: getEducationLevelName(formData.value.educationLevel) },
  { label: 'Nguyện vọng 1', value: getSchoolName(formData.value.wish1) },
  { label: 'Nguyện vọng 2', value: getSchoolName(formData.value.wish2) },
  { label: 'Nguyện vọng 3', value: getSchoolName(formData.value.wish3) },
  { label: 'Họ tên học sinh', value: formData.value.fullName },
  { label: 'Ngày sinh', value: formData.value.dob },
  { label: 'Giới tính', value: formData.value.gender === 'NAM' ? 'Nam' : 'Nữ' },
  { label: 'Phụ huynh', value: formData.value.parentName },
  { label: 'Điện thoại', value: formData.value.parentPhone },
  { label: 'Số file đính kèm', value: formData.value.documents.length.toString() },
])

const getProvinceName = (code: string) => {
  const map: Record<string, string> = {
    hanoi: 'Hà Nội',
    hcm: 'Hồ Chí Minh',
    danang: 'Đà Nẵng',
    haiphong: 'Hải Phòng',
    nghean: 'Nghệ An',
  }
  return map[code] || code
}

const getEducationLevelName = (code: string) => {
  const map: Record<string, string> = {
    CAP_1: 'Cấp 1 (Tiểu học)',
    CAP_2: 'Cấp 2 (THCS)',
    CAP_3: 'Cấp 3 (THPT)',
  }
  return map[code] || code
}

const getSchoolName = (id: string) => {
  const school = schools.value.find(s => s.id === id)
  return school?.name || ''
}

const nextStep = () => {
  if (validateStep(currentStep.value)) {
    currentStep.value++
  }
}

const prevStep = () => {
  currentStep.value--
}

const validateStep = (step: number): boolean => {
  if (step === 1) {
    if (!formData.value.province || !formData.value.educationLevel || !formData.value.wish1) {
      alert('Vui lòng điền đầy đủ thông tin bắt buộc (*)')
      return false
    }
  } else if (step === 2) {
    if (!formData.value.fullName || !formData.value.studentCode || !formData.value.dob || !formData.value.address || !formData.value.currentSchool) {
      alert('Vui lòng điền đầy đủ thông tin học sinh (*)')
      return false
    }
  } else if (step === 3) {
    if (!formData.value.parentName || !formData.value.parentPhone) {
      alert('Vui lòng điền đầy đủ thông tin phụ huynh (*)')
      return false
    }
  }
  return true
}

const submitForm = async () => {
  if (!validateStep(4)) return

  loading.value = true
  await new Promise(resolve => setTimeout(resolve, 1500))
  loading.value = false

  alert('Nộp hồ sơ thành công! Mã hồ sơ của bạn: HS-2026-' + Math.floor(Math.random() * 1000).toString().padStart(3, '0'))

  // Reset form
  formData.value = {
    province: '',
    schoolYear: '2026-2027',
    educationLevel: '',
    wish1: '',
    wish2: '',
    wish3: '',
    fullName: '',
    studentCode: '',
    dob: '',
    gender: 'NAM',
    address: '',
    currentSchool: '',
    parentName: '',
    parentRelation: 'ME',
    parentPhone: '',
    parentEmail: '',
    parentJob: '',
    documents: [],
    agreeTerms: false,
  }
  currentStep.value = 1
}
</script>

<style scoped>
@import './ParentAdmission.css';

.progress-stepper,
.form-section,
.form-navigation {
  animation: fadeSlideUp var(--duration-slow) var(--ease-out) both;
}

.form-section {
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-secondary);
  box-shadow: var(--shadow-sm);
}

.step-circle,
.step.active .step-circle {
  border: 0;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  box-shadow: none;
}

.step.active .step-circle {
  background: var(--color-brand-gradient);
  color: var(--color-text-inverse);
  box-shadow: var(--shadow-sm);
}

.step.completed .step-circle {
  background: var(--color-success-500);
  color: white;
}

.step-line.completed { background: var(--color-success-500); }

.form-fieldset legend {
  color: var(--color-text-primary);
  border-bottom: 1px solid var(--color-border-primary);
}

.form-group input,
.form-group select {
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  min-height: 44px;
  font-size: 14px;
  line-height: 20px;
}

.form-group input:focus,
.form-group select:focus {
  border-color: var(--color-brand-500);
  box-shadow: 0 0 0 3px var(--color-brand-100);
}

.upload-area,
.confirmation,
.file-item {
  border-radius: var(--radius-xl);
}

.btn-primary,
.btn-secondary {
  min-height: 44px;
  border-radius: var(--radius-lg);
  transition: all var(--duration-fast) var(--ease-out);
}

.btn-primary {
  background: var(--action);
  border-color: var(--action);
}

.btn-primary:hover { transform: translateY(-1px); box-shadow: var(--shadow-md); }
.btn-secondary { background: var(--color-bg-secondary); border: 1px solid var(--color-border-primary); }

@keyframes fadeSlideUp {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>