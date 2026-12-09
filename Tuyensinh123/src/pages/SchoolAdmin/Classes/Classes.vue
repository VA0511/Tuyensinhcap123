<template>
  <PageLayout
    :title="String($route.meta.title ?? 'Phân lớp')"
    :subtitle="String($route.meta.description ?? 'Phân lớp cho học sinh trúng tuyển.')"
  >
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar">
        <div class="school-tab__search">
          <MagnifyingGlassIcon class="icon" />
          <input v-model="search" type="search" placeholder="Tìm lớp hoặc mã lớp" />
        </div>
      </div>
      <div class="school-tab__stats">
        <div><span>Số lớp</span><strong>{{ records.length }}</strong></div>
        <div><span>Đã phân lớp</span><strong>{{ assignedCount }}</strong></div>
        <div><span>Tổng học sinh</span><strong>{{ studentCount }}</strong></div>
      </div>
      <div class="school-tab__table-wrap">
        <table class="school-tab__table">
          <thead>
            <tr>
              <th>Mã lớp</th>
              <th>Tên lớp</th>
              <th>Khối</th>
              <th>Năm học</th>
              <th>Sĩ số</th>
              <th>Thao tác</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in filtered" :key="item.id">
              <td>{{ item.class_code }}</td>
              <td>{{ item.class_name }}</td>
              <td>{{ item.grade_level }}</td>
              <td>{{ item.academic_year_name }}</td>
              <td>{{ item.student_count }}</td>
              <td>
                <Button variant="ghost" size="sm" icon="AcademicCapIcon" @click="openAssign(item)">
                  Xếp lớp
                </Button>
              </td>
            </tr>
            <tr v-if="filtered.length === 0">
              <td colspan="6" class="school-tab__empty">Không tìm thấy lớp phù hợp.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>
    <Teleport to="body">
      <div v-if="showModal" class="school-modal__overlay" @click.self="closeModal">
        <section class="school-modal" role="dialog" aria-modal="true" aria-labelledby="assign-class-title">
          <div class="school-modal__header">
            <h2 id="assign-class-title">Xếp học sinh vào lớp</h2>
            <button class="school-modal__close" aria-label="Đóng" @click="closeModal">×</button>
          </div>
          <div class="school-modal__body">
            <p v-if="editing" class="school-modal__class">
              <strong>{{ editing.class_name }}</strong>
              · Khối {{ editing.grade_level }}
              · {{ editing.student_count }} học sinh
            </p>
            <label class="school-modal__field" for="class-student">Học sinh trúng tuyển</label>
            <select
              id="class-student"
              v-model="studentId"
              class="school-modal__select"
              :disabled="studentsLoading || eligibleStudents.length === 0"
            >
              <option value="" disabled>Chọn học sinh</option>
              <option v-for="student in eligibleStudents" :key="student.id" :value="student.id">
                {{ studentOptionLabel(student) }}
              </option>
            </select>
            <p v-if="studentsLoading" class="school-modal__hint" role="status">Đang tải danh sách học sinh…</p>
            <p v-else-if="eligibleStudents.length === 0" class="school-modal__hint">
              Chưa có học sinh trúng tuyển vào trường này. Hồ sơ nhà trường đã duyệt chỉ trở thành
              trúng tuyển sau khi Sở GD&amp;ĐT công bố kết quả của kỳ thi; khi đó học sinh sẽ xuất hiện tại đây.
            </p>
            <p v-else class="school-modal__hint">
              Chỉ hiển thị học sinh có kết quả trúng tuyển đã được Sở công bố vào trường đang quản lý.
              Hồ sơ mới duyệt nhưng chưa công bố kết quả sẽ chưa có trong danh sách.
            </p>
          </div>
          <div class="school-modal__footer">
            <Button variant="secondary" @click="closeModal">Hủy</Button>
            <Button
              :loading="saving"
              :disabled="studentsLoading || eligibleStudents.length === 0 || !studentId"
              @click="assign"
            >
              Xếp lớp
            </Button>
          </div>
        </section>
      </div>
    </Teleport>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolClass, type SchoolClassStudent } from '@/services/api'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const records = ref<SchoolClass[]>([])
const eligibleStudents = ref<SchoolClassStudent[]>([])
const search = ref('')
const showModal = ref(false)
const editing = ref<SchoolClass | null>(null)
const studentId = ref('')
const saving = ref(false)
const studentsLoading = ref(false)

const filtered = computed(() => {
  const query = search.value.trim().toLowerCase()
  if (!query) return records.value
  return records.value.filter(item =>
    `${item.class_code} ${item.class_name} ${item.academic_year_name}`.toLowerCase().includes(query)
  )
})

const studentCount = computed(() => records.value.reduce((sum, item) => sum + item.student_count, 0))
const assignedCount = computed(() => records.value.filter(item => item.student_count > 0).length)
const getError = (error: unknown) => (error as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Vui lòng thử lại sau.'

const studentOptionLabel = (student: SchoolClassStudent) => {
  const currentClass = student.current_class_name
    ? ` · Lớp hiện tại: ${student.current_class_name}${student.current_school_name ? ` (${student.current_school_name})` : ''}`
    : ''
  return `${student.full_name} (${student.student_code})${currentClass}`
}

const load = async () => {
  try {
    records.value = await schoolAdminApi.listClasses()
  } catch (error) {
    toast.error('Không thể tải danh sách lớp', getError(error))
  }
}

const loadEligibleStudents = async () => {
  studentsLoading.value = true
  try {
    eligibleStudents.value = await schoolAdminApi.listClassStudents()
  } catch (error) {
    toast.error('Không thể tải danh sách học sinh', getError(error))
  } finally {
    studentsLoading.value = false
  }
}

onMounted(load)

const openAssign = (item: SchoolClass) => {
  editing.value = item
  studentId.value = ''
  showModal.value = true
  void loadEligibleStudents()
}

const closeModal = () => {
  showModal.value = false
  editing.value = null
  studentId.value = ''
}

const assign = async () => {
  if (!editing.value || !studentId.value) {
    toast.error('Chưa chọn học sinh', 'Vui lòng chọn học sinh cần xếp lớp.')
    return
  }

  saving.value = true
  try {
    await schoolAdminApi.assignStudentToClass(studentId.value, editing.value.id)
    toast.success('Đã xếp lớp cho học sinh')
    closeModal()
    await load()
  } catch (error) {
    toast.error('Không thể xếp lớp', getError(error))
  } finally {
    saving.value = false
  }
}
</script>
<style scoped src="./Classes.css"></style>
<style scoped>
.school-tab__empty {
  padding: 24px;
  color: var(--color-text-secondary);
  text-align: center;
}

.school-modal__class {
  margin: 0 0 20px;
}

.school-modal__field {
  margin-bottom: 8px;
}

.school-modal__select {
  width: 100%;
  min-height: 44px;
  padding: 8px 12px;
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
}

.school-modal__hint {
  margin: 10px 0 0;
  color: var(--color-text-secondary);
  font-size: 13px;
}
</style>
