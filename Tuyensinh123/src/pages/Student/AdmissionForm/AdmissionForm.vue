<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Select from '@/components/ui/Select.vue'
import Alert from '@/components/ui/Alert.vue'
import { parentApi, studentApi, type StudentApplication, type StudentAdmissionOptions, type StudentProfile } from '@/services/api'
import { useToast } from '@/composables/useToast'
import { BuildingOfficeIcon, CalendarIcon, CheckCircleIcon, DocumentPlusIcon, GraduationCapIcon, UserCircleIcon } from '@/components/ui/icons'

const router = useRouter()
const route = useRoute()
const { success, error } = useToast()
const isParent = computed(() => route.path.startsWith('/parent'))
const options = ref<StudentAdmissionOptions>({ exams: [], schools: [] })
const children = ref<StudentProfile[]>([])
const selectedChildId = ref<string | null>(null)
const examId = ref<string | null>(null)
const schoolChoices = ref<Array<string | null>>([null])
const loadingOptions = ref(true)
const loadingSchools = ref(false)
const submitting = ref(false)
const loadError = ref('')
const submitError = ref('')
const submittedApplication = ref<StudentApplication | null>(null)

const selectedExam = computed(() => options.value.exams.find(exam => exam.id === examId.value))
const parentName = computed(() => children.value.find(child => child.id === selectedChildId.value)?.guardian?.full_name)
const childOptions = computed(() => children.value.map(child => ({
  value: child.id,
  label: `${child.full_name}${child.class_name ? ` · ${child.class_name}` : ''}`,
})))
const examOptions = computed(() => options.value.exams.map((exam) => ({
  value: exam.id,
  label: `${exam.exam_name} · ${exam.academic_year_name}`,
})))
const schoolOptions = computed(() => options.value.schools.map((school, index) => ({
  value: String(index),
  label: `${school.school_name} · ${school.program_name} · ${school.district_name || school.school_type}`,
})))
const canAddChoice = computed(() => schoolChoices.value.length < 3 &&
  new Set(options.value.schools.map(school => school.id)).size > schoolChoices.value.length)
const schoolOptionsFor = (choiceIndex: number) => options.value.schools
  .map((school, index) => ({ school, index }))
  .filter(({ school }) => schoolChoices.value.every((selected, index) =>
    index === choiceIndex || selected === null || options.value.schools[Number(selected)]?.id !== school.id
  ))
  .map(({ school, index }) => ({
    value: String(index),
    label: `${school.school_name} · ${school.program_name} · ${school.district_name || school.school_type}`,
  }))
const formatDate = (value?: string | null) => value
  ? new Date(value).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' })
  : '—'

onMounted(async () => {
  try {
    const [admissionOptions, linkedChildren] = await Promise.all([
      isParent.value ? parentApi.getAdmissionOptions() : studentApi.getAdmissionOptions(),
      isParent.value ? parentApi.getChildren() : Promise.resolve([]),
    ])
    options.value = admissionOptions
    children.value = linkedChildren
    selectedChildId.value = linkedChildren[0]?.id ?? null
  } catch {
    loadError.value = isParent.value
      ? 'Không thể tải danh sách học sinh hoặc đợt tuyển sinh. Vui lòng thử tải lại trang.'
      : 'Không thể tải đợt tuyển sinh. Vui lòng thử tải lại trang.'
  } finally {
    loadingOptions.value = false
  }
})

watch(examId, async (selectedExamId) => {
  schoolChoices.value = [null]
  options.value = { ...options.value, schools: [] }
  if (!selectedExamId) return

  loadingSchools.value = true
  loadError.value = ''
  try {
    const examOptions = isParent.value
      ? await parentApi.getAdmissionOptions(selectedExamId)
      : await studentApi.getAdmissionOptions(selectedExamId)
    if (examId.value === selectedExamId) {
      options.value = examOptions
    }
  } catch {
    if (examId.value === selectedExamId) {
      loadError.value = 'Không thể tải trường và chương trình tuyển sinh cho đợt đã chọn.'
    }
  } finally {
    if (examId.value === selectedExamId) {
      loadingSchools.value = false
    }
  }
})

const handleSubmit = async () => {
  submitError.value = ''
  const selectedSchools = schoolChoices.value.map(choice =>
    choice === null ? undefined : options.value.schools[Number(choice)]
  )
  if (!examId.value || selectedSchools.some(school => !school)) {
    submitError.value = 'Vui lòng chọn đợt tuyển sinh, trường và chương trình cho từng nguyện vọng.'
    return
  }

  submitting.value = true
  try {
    const applicationData = {
      exam_id: examId.value,
      choices: selectedSchools.map(school => ({
        school_id: school!.id,
        program_code: school!.program_code,
      })),
    }
    if (isParent.value) {
      if (!selectedChildId.value) {
        submitError.value = 'Chọn học sinh để tiếp tục.'
        return
      }
      submittedApplication.value = await parentApi.createChildApplication(selectedChildId.value, applicationData)
    } else {
      submittedApplication.value = await studentApi.createApplication(applicationData)
    }
    success('Nộp hồ sơ thành công', `Mã hồ sơ: ${submittedApplication.value.application_no}`)
  } catch (requestError: any) {
    submitError.value = requestError?.response?.data?.message || 'Không thể nộp hồ sơ. Vui lòng thử lại.'
    error('Nộp hồ sơ thất bại', submitError.value)
  } finally {
    submitting.value = false
  }
}

const addChoice = () => {
  if (canAddChoice.value) schoolChoices.value.push(null)
}

const updateChoice = (choiceIndex: number, value: string | number | null) => {
  schoolChoices.value[choiceIndex] = value === null ? null : String(value)
}

const removeChoice = (choiceIndex: number) => {
  if (schoolChoices.value.length > 1) schoolChoices.value.splice(choiceIndex, 1)
}
</script>

<template>
  <PageLayout :title="isParent ? 'Đăng ký cho con' : 'Đăng ký tuyển sinh'" :subtitle="isParent ? 'Chọn học sinh, đợt tuyển sinh và trường nguyện vọng' : 'Chọn đợt tuyển sinh và trường nguyện vọng'" :user-name="isParent ? parentName : undefined">
    <div class="admission__form-container">
      <Card variant="elevated" padding="lg" class="admission__card">
        <div v-if="submittedApplication" class="admission__success" role="status" aria-live="polite">
          <div class="admission__success-icon"><CheckCircleIcon class="icon" aria-hidden="true" /></div>
          <h2 class="admission__success-title">Nộp hồ sơ thành công!</h2>
          <p class="admission__success-desc">Hồ sơ đã được tiếp nhận và đang chờ xử lý.</p>
          <div class="admission__success-code">{{ submittedApplication.application_no }}</div>
          <Button variant="primary" size="lg" @click="router.push(isParent ? '/parent/dashboard' : '/student/dashboard')" class="admission__success-btn">
            Về trang tổng quan
          </Button>
        </div>

        <template v-else>
          <header class="admission__step-header">
            <div class="admission__step-icon-wrapper"><DocumentPlusIcon class="icon" aria-hidden="true" /></div>
            <div>
              <h2 class="admission__step-title">Thông tin đăng ký</h2>
              <p class="admission__step-desc">Hồ sơ được tạo từ thông tin học sinh đã xác thực trong tài khoản.</p>
            </div>
          </header>

          <Alert v-if="loadError" type="error" title="Không tải được dữ liệu">{{ loadError }}</Alert>
          <Alert v-else-if="isParent && !children.length" type="info" title="Chưa có học sinh liên kết">
            Tài khoản này chưa được liên kết với hồ sơ học sinh. Vui lòng liên hệ đơn vị tuyển sinh.
          </Alert>
          <Alert v-else-if="!loadingOptions && !options.exams.length" type="info" title="Chưa có đợt tuyển sinh">
            Hiện chưa có đợt tuyển sinh nào đang mở trên cơ sở dữ liệu được kết nối.
          </Alert>
          <Alert v-if="examId && !loadingSchools && !schoolOptions.length" type="info" title="Chưa có chỉ tiêu trường">
            Đợt tuyển sinh này chưa có trường và chương trình được phân bổ chỉ tiêu.
          </Alert>
          <Alert v-if="submitError" type="error" title="Không thể nộp hồ sơ">{{ submitError }}</Alert>

          <form class="admission__form" @submit.prevent="handleSubmit">
            <Select
              v-if="isParent"
              v-model="selectedChildId"
              :options="childOptions"
              label="Học sinh (*)"
              placeholder="Chọn học sinh"
              :disabled="loadingOptions || !childOptions.length || submitting"
              required
            />
            <Select
              v-model="examId"
              :options="examOptions"
              label="Đợt tuyển sinh (*)"
              placeholder="Chọn đợt tuyển sinh"
              :disabled="loadingOptions || !examOptions.length || submitting || (isParent && !selectedChildId)"
              searchable
              required
            >
              <template #icon><CalendarIcon class="icon" aria-hidden="true" /></template>
            </Select>
            <dl v-if="selectedExam" class="admission__exam-dates">
              <div v-if="selectedExam.application_opens_at">
                <dt>Mở nhận hồ sơ</dt><dd>{{ formatDate(selectedExam.application_opens_at) }}</dd>
              </div>
              <div v-if="selectedExam.application_closes_at">
                <dt>Hạn nộp hồ sơ</dt><dd>{{ formatDate(selectedExam.application_closes_at) }}</dd>
              </div>
              <div v-if="selectedExam.exam_date">
                <dt>Ngày thi</dt><dd>{{ formatDate(selectedExam.exam_date) }}</dd>
              </div>
            </dl>
            <div v-for="(_, choiceIndex) in schoolChoices" :key="choiceIndex" class="admission__choice">
              <div class="admission__choice-header">
                <span>Nguyện vọng {{ choiceIndex + 1 }} (*)</span>
                <button
                  v-if="choiceIndex > 0"
                  type="button"
                  class="admission__choice-remove"
                  :disabled="submitting"
                  @click="removeChoice(choiceIndex)"
                >Xóa</button>
              </div>
              <Select
                :model-value="schoolChoices[choiceIndex] ?? null"
                :options="schoolOptionsFor(choiceIndex)"
                :label="`Trường nguyện vọng ${choiceIndex + 1} (*)`"
                placeholder="Chọn trường và chương trình"
                @update:model-value="updateChoice(choiceIndex, $event)"
                :disabled="loadingOptions || loadingSchools || !examId || !schoolOptions.length || submitting"
                searchable
                required
              >
                <template #icon><BuildingOfficeIcon class="icon" aria-hidden="true" /></template>
              </Select>
            </div>
            <Button
              v-if="canAddChoice"
              variant="outline"
              type="button"
              :disabled="loadingSchools || submitting"
              @click="addChoice"
            >Thêm nguyện vọng</Button>
            <div class="admission__footer">
              <Button variant="ghost" size="lg" type="button" @click="router.push(isParent ? '/parent/dashboard' : '/student/dashboard')">Hủy</Button>
              <Button variant="primary" size="lg" type="submit" :loading="submitting" :disabled="loadingOptions || loadingSchools || !examOptions.length || !schoolOptions.length || schoolChoices.some(choice => choice === null)">
                <DocumentPlusIcon class="icon" aria-hidden="true" />
                Nộp hồ sơ
              </Button>
            </div>
          </form>
        </template>
      </Card>

      <aside class="admission__sidebar" aria-label="Hướng dẫn đăng ký">
        <Card variant="outlined" padding="lg" class="admission__guide-card">
          <h3 class="admission__guide-title"><GraduationCapIcon class="icon" aria-hidden="true" /> Lưu ý</h3>
          <p>Chỉ các đợt đang mở và trường đang hoạt động trong cơ sở dữ liệu hiện tại mới xuất hiện ở đây.</p>
          <p>{{ isParent ? 'Hồ sơ được tạo cho học sinh đang chọn và đồng bộ với tài khoản học sinh.' : 'Hồ sơ được tạo từ tài khoản học sinh đang đăng nhập.' }}</p>
          <p><UserCircleIcon class="icon" aria-hidden="true" /> Nếu chưa có hồ sơ học sinh liên kết, vui lòng liên hệ đơn vị tuyển sinh.</p>
        </Card>
      </aside>
    </div>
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
.admission__choice { display: flex; flex-direction: column; gap: var(--space-2); }
.admission__choice-header { display: flex; align-items: center; justify-content: space-between; color: var(--color-text-secondary); font-size: var(--text-sm); }
.admission__choice-remove { border: 0; padding: 4px 8px; background: transparent; color: var(--color-error-600); cursor: pointer; }
.admission__choice-remove:disabled { cursor: not-allowed; opacity: 0.5; }

.admission__exam-dates {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: var(--space-3);
  margin: calc(-1 * var(--space-3)) 0 0;
  padding: var(--space-4);
  border-radius: var(--radius-lg);
  background: var(--color-bg-tertiary);
}
.admission__exam-dates dt { color: var(--color-text-secondary); font-size: var(--text-sm); }
.admission__exam-dates dd { margin: var(--space-1) 0 0; color: var(--color-text-primary); font-weight: var(--weight-semibold); }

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