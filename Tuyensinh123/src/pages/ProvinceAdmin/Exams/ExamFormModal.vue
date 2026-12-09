<template>
  <div class="modal-overlay" @click.self="close">
    <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
      <div class="modal-header">
        <h3>{{ examId ? 'Cập nhật kỳ thi' : 'Tạo kỳ thi' }}</h3>
        <button type="button" class="btn-icon" title="Đóng" @click="close">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
        </button>
      </div>
      <div class="modal-body">
        <div v-if="formError" class="form-error">{{ formError }}</div>
        <p v-if="loading" class="form-hint">Đang tải dữ liệu...</p>
        <template v-else>
          <div class="form-row">
            <div class="form-field">
              <label for="exam-code">Mã kỳ thi</label>
              <input id="exam-code" v-model="form.code" maxlength="50" placeholder="VD: TS10-2027" required />
            </div>
            <div class="form-field">
              <label for="exam-stage">Cấp học</label>
              <select id="exam-stage" v-model="form.education_stage">
                <option value="">Không xác định</option>
                <option v-for="stage in EDUCATION_STAGE_OPTIONS" :key="stage.value" :value="stage.value">{{ stage.label }}</option>
              </select>
            </div>
          </div>
          <div class="form-field">
            <label for="exam-name">Tên kỳ thi</label>
            <input id="exam-name" v-model="form.name" maxlength="250" placeholder="VD: Tuyển sinh vào lớp 10 năm học 2027-2028" required />
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="exam-year">Năm học</label>
              <select id="exam-year" v-model="form.academic_year_id" required>
                <option value="" disabled>Chọn năm học</option>
                <option v-for="year in years" :key="year.id" :value="year.id">{{ year.name }}{{ year.is_current ? ' (hiện tại)' : '' }}</option>
              </select>
            </div>
            <div class="form-field">
              <label for="exam-status">Trạng thái</label>
              <select id="exam-status" v-model="form.status">
                <option v-for="status in EXAM_STATUS_OPTIONS" :key="status.value" :value="status.value">{{ status.label }}</option>
              </select>
            </div>
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="exam-opens">Mở nhận hồ sơ</label>
              <input id="exam-opens" v-model="opensAt" type="datetime-local" />
            </div>
            <div class="form-field">
              <label for="exam-closes">Đóng nhận hồ sơ</label>
              <input id="exam-closes" v-model="closesAt" type="datetime-local" />
            </div>
          </div>
          <div class="form-field">
            <label for="exam-date">Ngày thi</label>
            <input id="exam-date" v-model="form.exam_date" type="date" />
            <span class="form-hint">Học sinh chỉ nộp được hồ sơ khi kỳ thi ở trạng thái "Đang mở".</span>
          </div>
        </template>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn-secondary" @click="close">Hủy</button>
        <button type="submit" class="btn-primary" :disabled="saving || loading">{{ saving ? 'Đang lưu...' : 'Lưu' }}</button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { provinceManagementApi, type ExamDetail, type ExamRequest, type ProvinceAcademicYear } from '@/services/api'
import {
  EDUCATION_STAGE_OPTIONS,
  EXAM_STATUS_OPTIONS,
  fromLocalInput,
  provinceErrorMessage,
  toLocalInput,
} from '../provinceManagement'

const props = defineProps<{ examId?: string | null }>()
const emit = defineEmits<{ close: []; saved: [exam: ExamDetail] }>()

const years = ref<ProvinceAcademicYear[]>([])
const loading = ref(true)
const saving = ref(false)
const formError = ref('')
const opensAt = ref('')
const closesAt = ref('')
const form = reactive<ExamRequest>({
  code: '',
  name: '',
  academic_year_id: '',
  education_stage: '',
  application_opens_at: '',
  application_closes_at: '',
  exam_date: '',
  status: 'draft',
})

onMounted(async () => {
  try {
    years.value = await provinceManagementApi.listAcademicYears()
    if (props.examId) {
      const exam = await provinceManagementApi.getExam(props.examId)
      Object.assign(form, {
        code: exam.code,
        name: exam.name,
        academic_year_id: exam.academic_year_id,
        education_stage: exam.education_stage || '',
        exam_date: exam.exam_date ? exam.exam_date.slice(0, 10) : '',
        status: exam.status,
      })
      opensAt.value = toLocalInput(exam.application_opens_at)
      closesAt.value = toLocalInput(exam.application_closes_at)
    } else {
      form.academic_year_id = years.value.find(year => year.is_current)?.id || ''
    }
  } catch (err) {
    formError.value = provinceErrorMessage(err, 'Không thể tải dữ liệu kỳ thi.')
  } finally {
    loading.value = false
  }
})

const close = () => {
  if (!saving.value) emit('close')
}

const submit = async () => {
  formError.value = ''
  saving.value = true
  const payload: ExamRequest = {
    ...form,
    application_opens_at: fromLocalInput(opensAt.value),
    application_closes_at: fromLocalInput(closesAt.value),
  }
  try {
    const exam = props.examId
      ? await provinceManagementApi.updateExam(props.examId, payload)
      : await provinceManagementApi.createExam(payload)
    emit('saved', exam)
  } catch (err) {
    formError.value = provinceErrorMessage(err, 'Không thể lưu kỳ thi. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
@import '../../SystemAdmin/SystemAdmin.css';
</style>
