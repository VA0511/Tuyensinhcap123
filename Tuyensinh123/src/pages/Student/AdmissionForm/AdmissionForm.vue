<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Stepper from '@/components/ui/Stepper.vue'
import FileUpload from '@/components/ui/FileUpload.vue'
import Badge from '@/components/ui/Badge.vue'
import Alert from '@/components/ui/Alert.vue'
import { useToast } from '@/composables/useToast'
import { DocumentPlusIcon, CheckCircleIcon, ArrowRightIcon, UploadIcon, XIcon, AlertCircleIcon, InfoIcon, ArrowLeftIcon, UserIcon, UsersIcon, BadgeCheckIcon, ImageIcon, FileIcon, FileTextIcon, PhoneIcon, MapPinIcon, BuildingOfficeIcon, GraduationCapIcon, CalendarIcon, UserCircleIcon, ChevronRightIcon, ChevronLeftIcon } from '@/components/ui/icons'

const router = useRouter()
const { success, error, warning } = useToast()

// Step configuration
const steps = [
  { id: 'location', label: 'Chọn địa điểm', description: 'Tỉnh/Thành phố, năm học, cấp học', icon: 'MapPinIcon' },
  { id: 'school', label: 'Chọn trường', description: 'Trường nguyện vọng 1', icon: 'BuildingOfficeIcon' },
  { id: 'student', label: 'Thông tin HS', description: 'Họ tên, CCCD, ngày sinh, giới tính', icon: 'UserIcon' },
  { id: 'parent', label: 'Phụ huynh', description: 'Thông tin liên hệ, giấy tờ đính kèm', icon: 'UsersIcon' }
]

const currentStep = ref('location')
const currentStepIndex = computed(() => steps.findIndex(s => s.id === currentStep.value))

// Form data
const formData = reactive({
  // Step 1: Location
  provinceCode: '',
  schoolYear: '2026-2027',
  educationLevel: '',

  // Step 2: School
  schoolId: '',

  // Step 3: Student
  fullName: '',
  studentCode: '',
  dob: '',
  gender: 'NAM',

  // Step 4: Parent
  parentName: '',
  parentPhone: '',
  documents: [] as File[]
})

// Validation errors
const errors = reactive<Record<string, string>>({})

// Mock data
const provinces = ref([
  { value: 'NA', label: 'Nghệ An', code: 'NA' },
  { value: 'HN', label: 'Hà Nội', code: 'HN' },
  { value: 'HP', label: 'Hải Phòng', code: 'HP' },
  { value: 'DN', label: 'Đà Nẵng', code: 'DN' },
  { value: 'HCM', label: 'TP. Hồ Chí Minh', code: 'HCM' }
])

const educationLevels = ref([
  { value: 'MAM_NON', label: 'Mầm non' },
  { value: 'CAP_1', label: 'Cấp 1 (Tiểu học)' },
  { value: 'CAP_2', label: 'Cấp 2 (THCS)' },
  { value: 'CAP_3', label: 'Cấp 3 (THPT)' }
])

const schoolYears = ref([
  { value: '2026-2027', label: '2026 - 2027' },
  { value: '2025-2026', label: '2025 - 2026' }
])

const schools = ref<Record<string, Array<{value: string, label: string}>>>({
  'NA': [
    { value: 'TH01', label: 'THPT Chuyên Phan Bội Châu' },
    { value: 'TH02', label: 'THPT Chuyên Hồ Chí Minh' },
    { value: 'TH03', label: 'THPT Lê Quý Đôn' },
    { value: 'TH04', label: 'THPT Nguyễn Huệ' }
  ],
  'HN': [
    { value: 'TH05', label: 'THPT Chuyên Hà Nội - Amsterdam' },
    { value: 'TH06', label: 'THPT Chuyên Chu Văn An' },
    { value: 'TH07', label: 'THPT Nguyễn Trãi' }
  ],
  'HP': [
    { value: 'TH08', label: 'THPT Chuyên Trần Phú' },
    { value: 'TH09', label: 'THPT Lê Hồng Phong' }
  ]
})

const schoolList = computed(() => schools.value[formData.provinceCode] || [])

const loading = ref(false)
const submitSuccess = ref(false)

// Validation rules per step
const validateStep = (stepId: string): boolean => {
  const newErrors: Record<string, string> = {}

  switch (stepId) {
    case 'location':
      if (!formData.provinceCode) newErrors.provinceCode = 'Vui lòng chọn tỉnh/thành phố'
      if (!formData.schoolYear) newErrors.schoolYear = 'Vui lòng chọn năm học'
      if (!formData.educationLevel) newErrors.educationLevel = 'Vui lòng chọn cấp học'
      break
    case 'school':
      if (!formData.schoolId) newErrors.schoolId = 'Vui lòng chọn trường nguyện vọng'
      break
    case 'student':
      if (!formData.fullName.trim()) newErrors.fullName = 'Vui lòng nhập họ tên học sinh'
      if (!formData.studentCode.trim()) newErrors.studentCode = 'Vui lòng nhập mã định danh/CCCD'
      if (!formData.dob) newErrors.dob = 'Vui lòng chọn ngày sinh'
      if (!formData.gender) newErrors.gender = 'Vui lòng chọn giới tính'
      // Check age for high school
      if (formData.dob && formData.educationLevel === 'CAP_3') {
        const birthYear = new Date(formData.dob).getFullYear()
        const currentYear = new Date().getFullYear()
        const age = currentYear - birthYear
        if (age < 14 || age > 18) newErrors.dob = 'Tuổi không phù hợp với cấp THPT (15-18 tuổi)'
      }
      break
    case 'parent':
      if (!formData.parentName.trim()) newErrors.parentName = 'Vui lòng nhập họ tên phụ huynh'
      if (!formData.parentPhone.trim()) newErrors.parentPhone = 'Vui lòng nhập số điện thoại'
      else if (!/^[0-9]{10,11}$/.test(formData.parentPhone)) newErrors.parentPhone = 'Số điện thoại không hợp lệ'
      break
  }

  Object.assign(errors, newErrors)
  return Object.keys(newErrors).length === 0
}

const nextStep = () => {
  if (validateStep(currentStep.value)) {
    const nextIndex = currentStepIndex.value + 1
    if (nextIndex < steps.length) {
      currentStep.value = steps[nextIndex].id
    }
  }
}

const prevStep = () => {
  const prevIndex = currentStepIndex.value - 1
  if (prevIndex >= 0) {
    currentStep.value = steps[prevIndex].id
  }
}

const goToStep = (stepId: string) => {
  // Only allow going to previous steps or current
  const targetIndex = steps.findIndex(s => s.id === stepId)
  if (targetIndex <= currentStepIndex.value) {
    currentStep.value = stepId
  }
}

const handleFileUpload = (files: File[]) => {
  formData.documents = [...formData.documents, ...files]
}

const removeDocument = (index: number) => {
  formData.documents.splice(index, 1)
}

const handleSubmit = async () => {
  // Validate all steps
  let allValid = true
  for (const step of steps) {
    if (!validateStep(step.id)) allValid = false
  }

  if (!allValid) {
    error('Thông tin chưa đầy đủ', 'Vui lòng kiểm tra lại các bước còn thiếu')
    // Go to first invalid step
    for (const step of steps) {
      if (!validateStep(step.id)) {
        currentStep.value = step.id
        break
      }
    }
    return
  }

  loading.value = true

  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500))

    // Success
    submitSuccess.value = true
    success('Nộp hồ sơ thành công!', `Mã hồ sơ của bạn: HS${Date.now().toString().slice(-6)}`)

    // Reset form after delay
    setTimeout(() => {
      submitSuccess.value = false
      router.push('/student/dashboard')
    }, 3000)
  } catch (err) {
    error('Nộp hồ sơ thất bại', 'Có lỗi xảy ra, vui lòng thử lại sau')
  } finally {
    loading.value = false
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

const getDocumentIcon = (type: string) => {
  if (type.includes('pdf')) return FileTextIcon
  if (type.includes('image')) return ImageIcon
  return FileIcon
}
</script>

<template>
  <PageLayout title="Đăng ký tuyển sinh" subtitle="Tạo hồ sơ xét tuyển mới cho năm học 2026-2027">
    <template #default>
      <!-- Progress Stepper -->
      <section class="admission__stepper-section" aria-label="Quy trình đăng ký">
        <Stepper :steps="steps" :current-step="currentStep" direction="horizontal" :clickable="true" @step-click="goToStep" />
      </section>

      <!-- Success State -->
      <div v-if="submitSuccess" class="admission__success" role="status" aria-live="polite">
        <div class="admission__success-icon">
          <CheckCircleIcon class="icon" aria-hidden="true" />
        </div>
        <h2 class="admission__success-title">Nộp hồ sơ thành công!</h2>
        <p class="admission__success-desc">Hồ sơ tuyển sinh của bạn đã được tiếp nhận. Mã hồ sơ sẽ được gửi qua email/SMS.</p>
        <div class="admission__success-code">HS2026{{ Date.now().toString().slice(-6) }}</div>
        <Button variant="primary" size="lg" @click="router.push('/student/dashboard')" class="admission__success-btn">
          <ArrowRightIcon class="icon" aria-hidden="true" />
          Về trang tổng quan
        </Button>
      </div>

      <!-- Form Steps -->
      <div v-else class="admission__form-container">
        <Card variant="elevated" padding="lg" class="admission__card">
          <!-- Step 1: Location -->
          <div v-if="currentStep === 'location'" class="admission__step-content" key="location">
            <header class="admission__step-header">
              <div class="admission__step-icon-wrapper">
                <MapPinIcon class="icon" aria-hidden="true" />
              </div>
              <div>
                <h2 class="admission__step-title">Chọn địa điểm & Năm học</h2>
                <p class="admission__step-desc">Thông tin này xác định cơ sở dữ liệu và chỉ tiêu tuyển sinh áp dụng</p>
              </div>
            </header>

            <form @submit.prevent="nextStep" class="admission__form">
              <div class="admission__form-grid">
                <Input
                  v-model="formData.provinceCode"
                  label="Tỉnh / Thành phố (*)"
                  placeholder="Chọn tỉnh/thành phố"
                  :error="errors.provinceCode"
                  required
                >
                  <template #icon>
                    <MapPinIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>

                <Select
                  v-model="formData.schoolYear"
                  :options="schoolYears"
                  label="Năm học (*)"
                  placeholder="Chọn năm học"
                  :error="errors.schoolYear"
                  required
                >
                  <template #icon>
                    <CalendarIcon class="icon" aria-hidden="true" />
                  </template>
                </Select>

                <Select
                  v-model="formData.educationLevel"
                  :options="educationLevels"
                  label="Cấp học đăng ký (*)"
                  placeholder="Chọn cấp học"
                  :error="errors.educationLevel"
                  required
                >
                  <template #icon>
                    <GraduationCapIcon class="icon" aria-hidden="true" />
                  </template>
                </Select>
              </div>
            </form>
          </div>

          <!-- Step 2: School -->
          <div v-if="currentStep === 'school'" class="admission__step-content" key="school">
            <header class="admission__step-header">
              <div class="admission__step-icon-wrapper">
                <BuildingOfficeIcon class="icon" aria-hidden="true" />
              </div>
              <div>
                <h2 class="admission__step-title">Chọn trường nguyện vọng 1</h2>
                <p class="admission__step-desc">Trường bạn muốn đăng ký xét tuyển ưu tiên nhất</p>
              </div>
            </header>

            <form @submit.prevent="nextStep" class="admission__form">
              <Alert v-if="!schoolList.length" type="info" title="Chưa chọn tỉnh/thành phố">
                Vui lòng quay lại bước trước để chọn tỉnh/thành phố trước khi chọn trường.
              </Alert>

              <Select
                v-else
                v-model="formData.schoolId"
                :options="schoolList"
                label="Trường nguyện vọng 1 (*)"
                placeholder="Chọn trường..."
                :error="errors.schoolId"
                required
                searchable
              >
                <template #icon>
                  <BuildingOfficeIcon class="icon" aria-hidden="true" />
                </template>
              </Select>
            </form>
          </div>

          <!-- Step 3: Student Info -->
          <div v-if="currentStep === 'student'" class="admission__step-content" key="student">
            <header class="admission__step-header">
              <div class="admission__step-icon-wrapper">
                <UserIcon class="icon" aria-hidden="true" />
              </div>
              <div>
                <h2 class="admission__step-title">Thông tin học sinh</h2>
                <p class="admission__step-desc">Nhập chính xác thông tin cá nhân để tránh sai sót khi xét tuyển</p>
              </div>
            </header>

            <form @submit.prevent="nextStep" class="admission__form">
              <div class="admission__form-grid">
                <Input
                  v-model="formData.fullName"
                  label="Họ và tên học sinh (*)"
                  placeholder="NGUYỄN VĂN A"
                  :error="errors.fullName"
                  required
                  autocomplete="name"
                  :maxlength="100"
                  :counter="100"
                >
                  <template #icon>
                    <UserIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>

                <Input
                  v-model="formData.studentCode"
                  label="Mã định danh / CCCD / Mã HS (*)"
                  placeholder="12 số CCCD hoặc mã học sinh"
                  :error="errors.studentCode"
                  required
                  autocomplete="off"
                  :maxlength="20"
                  :counter="20"
                >
                  <template #icon>
                    <BadgeCheckIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>

                <Input
                  v-model="formData.dob"
                  type="date"
                  label="Ngày sinh (*)"
                  :error="errors.dob"
                  required
                >
                  <template #icon>
                    <CalendarIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>

                <Select
                  v-model="formData.gender"
                  :options="[
                    { value: 'NAM', label: 'Nam' },
                    { value: 'NU', label: 'Nữ' }
                  ]"
                  label="Giới tính (*)"
                  placeholder="Chọn giới tính"
                  :error="errors.gender"
                  required
                >
                  <template #icon>
                    <UserCircleIcon class="icon" aria-hidden="true" />
                  </template>
                </Select>
              </div>
            </form>
          </div>

          <!-- Step 4: Parent & Documents -->
          <div v-if="currentStep === 'parent'" class="admission__step-content" key="parent">
            <header class="admission__step-header">
              <div class="admission__step-icon-wrapper">
                <UsersIcon class="icon" aria-hidden="true" />
              </div>
              <div>
                <h2 class="admission__step-title">Thông tin phụ huynh & Hồ sơ đính kèm</h2>
                <p class="admission__step-desc">Người đại diện pháp luật và các giấy tờ cần thiết</p>
              </div>
            </header>

            <form @submit.prevent="handleSubmit" class="admission__form">
              <div class="admission__form-grid">
                <Input
                  v-model="formData.parentName"
                  label="Họ tên phụ huynh / Người giám hộ (*)"
                  placeholder="NGUYỄN THỊ B"
                  :error="errors.parentName"
                  required
                  autocomplete="name"
                  :maxlength="100"
                  :counter="100"
                >
                  <template #icon>
                    <UserIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>

                <Input
                  v-model="formData.parentPhone"
                  type="tel"
                  label="Số điện thoại liên hệ (*)"
                  placeholder="09xxxxxxxx"
                  :error="errors.parentPhone"
                  required
                  autocomplete="tel"
                  :maxlength="11"
                  :counter="11"
                >
                  <template #icon>
                    <PhoneIcon class="icon" aria-hidden="true" />
                  </template>
                </Input>
              </div>

              <FileUpload
                v-model="formData.documents"
                label="Đính kèm giấy tờ"
                hint="Giấy khai sinh, Học bạ/Chứng nhận tốt nghiệp, CCCD, Ảnh 3x4... (PDF, JPG, PNG - tối đa 5MB/file)"
                accept=".pdf,.jpg,.jpeg,.png"
                multiple
                :max-files="10"
                :max-size="5242880"
                class="admission__file-upload"
              />

              <Alert type="info" class="admission__required-docs">
                <template #icon><InfoIcon class="icon" aria-hidden="true" /></template>
                <strong>Giấy tờ bắt buộc:</strong> Giấy khai sinh (bản sao), Học bạ/Chứng nhận tốt nghiệp (bản sao), CCCD phụ huynh (bản sao), 2 ảnh 3x4 mới nhất.
              </Alert>
            </form>
          </div>

          <!-- Navigation Buttons -->
          <footer class="admission__footer">
            <Button
              v-if="currentStepIndex > 0"
              variant="ghost"
              size="lg"
              icon="ArrowLeftIcon"
              @click="prevStep"
              class="admission__btn-prev"
            >
              Quay lại
            </Button>

            <div class="admission__footer-spacer" v-if="currentStepIndex > 0" />

            <Button
              v-if="currentStep !== 'parent'"
              variant="primary"
              size="lg"
              icon="ArrowRightIcon"
              icon-position="right"
              @click="nextStep"
              class="admission__btn-next"
            >
              Tiếp theo
            </Button>

            <Button
              v-else
              variant="primary"
              size="lg"
              :loading="loading"
              @click="handleSubmit"
              class="admission__btn-submit"
            >
              <DocumentPlusIcon class="icon" aria-hidden="true" />
              Nộp hồ sơ đăng ký
            </Button>
          </footer>
        </Card>

        <!-- Side Info Panel -->
        <aside class="admission__sidebar" aria-label="Hướng dẫn đăng ký">
          <Card variant="outlined" padding="lg" class="admission__guide-card">
            <h3 class="admission__guide-title">
              <DocumentPlusIcon class="icon" aria-hidden="true" />
              Hướng dẫn đăng ký
            </h3>
            <ol class="admission__guide-steps">
              <li>Chọn tỉnh/thành phố, năm học và cấp học phù hợp</li>
              <li>Chọn trường nguyện vọng 1 (có thể đổi sau)</li>
              <li>Nhập chính xác thông tin học sinh (theo CCCD)</li>
              <li>Điền thông tin phụ huynh và tải lên giấy tờ</li>
              <li>Kiểm tra lại và nộp hồ sơ</li>
            </ol>

            <div class="admission__guide-tips">
              <h4 class="admission__guide-tips-title">
                <InfoIcon class="icon" aria-hidden="true" />
                Lưu ý quan trọng
              </h4>
              <ul>
                <li>Mỗi học sinh chỉ được đăng ký 1 hồ sơ duy nhất</li>
                <li>Thông tin CCCD phải khớp với dữ liệu quốc gia</li>
                <li>Số điện thoại dùng để nhận OTP và thông báo</li>
                <li>File tải lên: PDF/JPG/PNG, max 5MB/file</li>
                <li>Sau khi nộp không thể sửa, chỉ được bổ sung</li>
              </ul>
            </div>

            <div class="admission__guide-contact">
              <h4 class="admission__guide-tips-title">
                <PhoneIcon class="icon" aria-hidden="true" />
                Hỗ trợ
              </h4>
              <p>Hotline: <strong>1800-1234</strong> (7:30-22:00)</p>
              <p>Email: <strong>tuyensinh@edu.vn</strong></p>
            </div>
          </Card>
        </aside>
      </div>
    </template>
  </PageLayout>
</template>

<style scoped>
/* ========================================
   ADMISSION FORM - Modern Design
   ======================================== */

.admission__stepper-section {
  padding: var(--space-4) var(--space-6) 0;
  max-width: 1000px;
  margin: 0 auto;
}

.admission__form-container {
  display: grid;
  grid-template-columns: 1fr 340px;
  gap: var(--space-6);
  padding: 0 var(--space-6) var(--space-8);
  max-width: 1340px;
  margin: 0 auto;
  animation: fadeSlideUp var(--duration-slow) var(--ease-out);
}

.admission__card {
  min-height: 500px;
}

/* Stepper Integration */
:deep(.stepper) { width: 100%; }

/* Step Content */
.admission__step-content { animation: fadeSlideUp var(--duration-base) var(--ease-out); }

.admission__step-header {
  display: flex;
  gap: var(--space-4);
  margin-bottom: var(--space-8);
  padding-bottom: var(--space-6);
  border-bottom: 1px solid var(--color-border-primary);
}

.admission__step-icon-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: var(--radius-xl);
  background: var(--color-brand-gradient);
  color: white;
  flex-shrink: 0;
}
.admission__step-icon-wrapper .icon { width: 24px; height: 24px; }

.admission__step-title {
  margin: 0 0 var(--space-1);
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.admission__step-desc {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}

.admission__form { display: flex; flex-direction: column; gap: var(--space-5); }

.admission__form-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--space-5);
}

.admission__form-grid > *:nth-child(odd):last-child {
  grid-column: span 2;
}

/* File Upload */
.admission__file-upload { margin-top: var(--space-2); }

/* Alerts */
.admission__required-docs {
  margin-top: var(--space-4);
  padding: var(--space-4);
  background: var(--color-bg-info);
  border-color: var(--color-info-100);
  border-radius: var(--radius-lg);
}

/* Footer */
.admission__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: var(--space-8);
  padding-top: var(--space-6);
  border-top: 1px solid var(--color-border-primary);
  gap: var(--space-4);
}

.admission__btn-prev { flex-shrink: 0; }
.admission__footer-spacer { flex: 1; }
.admission__btn-next { flex-shrink: 0; min-width: 160px; }
.admission__btn-submit { flex-shrink: 0; min-width: 200px; }

/* Success State */
.admission__success {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: var(--space-12) var(--space-6);
  animation: scaleIn var(--duration-slower) var(--ease-spring);
}

.admission__success-icon {
  width: 80px;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--color-success-100);
  color: var(--color-success-600);
  margin-bottom: var(--space-6);
  animation: pulse 1s ease-out;
}
.admission__success-icon .icon { width: 40px; height: 40px; }

.admission__success-title {
  margin: 0 0 var(--space-3);
  font-size: var(--text-2xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.admission__success-desc {
  margin: 0 0 var(--space-4);
  font-size: var(--text-base);
  color: var(--color-text-secondary);
  max-width: 400px;
}

.admission__success-code {
  display: inline-flex;
  align-items: center;
  padding: var(--space-3) var(--space-6);
  margin-bottom: var(--space-6);
  font-family: var(--font-mono);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-brand-700);
  background: var(--color-brand-50);
  border: 1px solid var(--color-brand-200);
  border-radius: var(--radius-xl);
  letter-spacing: 0.1em;
}

.admission__success-btn { min-width: 220px; }

/* Sidebar Guide */
.admission__sidebar { position: sticky; top: calc(var(--header-height) + var(--space-6)); height: fit-content; }

.admission__guide-card { height: fit-content; }

.admission__guide-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-4);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}
.admission__guide-title .icon { width: 20px; height: 20px; color: var(--color-brand-600); }

.admission__guide-steps {
  margin: 0 0 var(--space-6);
  padding-left: var(--space-6);
  counter-reset: step;
}
.admission__guide-steps li {
  position: relative;
  margin-bottom: var(--space-3);
  padding-left: var(--space-3);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: var(--leading-relaxed);
}
.admission__guide-steps li::before {
  counter-increment: step;
  content: counter(step);
  position: absolute;
  left: -var(--space-6);
  top: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-brand-gradient);
  color: white;
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
  border-radius: 50%;
}

.admission__guide-tips {
  padding: var(--space-4);
  background: var(--color-bg-brand);
  border-radius: var(--radius-lg);
  margin-bottom: var(--space-4);
}

.admission__guide-tips-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-3);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-brand-700);
}
.admission__guide-tips-title .icon { width: 16px; height: 16px; }

.admission__guide-tips ul {
  margin: 0;
  padding-left: var(--space-5);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: var(--leading-relaxed);
}
.admission__guide-tips li { margin-bottom: var(--space-2); }

.admission__guide-contact {
  padding: var(--space-4);
  background: var(--color-neutral-50);
  border-radius: var(--radius-lg);
}
.admission__guide-contact p { margin: var(--space-1) 0; font-size: var(--text-sm); color: var(--color-text-secondary); }
.admission__guide-contact strong { color: var(--color-text-primary); }

/* Responsive */
@media (max-width: 1024px) {
  .admission__form-container {
    grid-template-columns: 1fr;
    max-width: 640px;
  }
  .admission__sidebar {
    position: static;
    order: -1;
  }
  .admission__guide-card { display: none; } /* Hide on mobile, could be accordion */
}

@media (max-width: 768px) {
  .admission__stepper-section { padding: var(--space-3) var(--space-4) 0; }
  .admission__form-container { padding: 0 var(--space-4) var(--space-6); }
  .admission__card { padding: var(--space-5); }
  .admission__step-header { flex-direction: column; text-align: center; gap: var(--space-3); }
  .admission__form-grid { grid-template-columns: 1fr; }
  .admission__footer { flex-direction: column; gap: var(--space-3); }
  .admission__btn-prev,
  .admission__btn-next,
  .admission__btn-submit { width: 100%; }
  .admission__footer-spacer { display: none; }
}

@media (max-width: 480px) {
  .admission__step-title { font-size: var(--text-lg); }
}
</style>