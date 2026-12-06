<template>
  <PageLayout :title="String($route.meta.title ?? 'Phân lớp')" :subtitle="String($route.meta.description ?? 'Phân lớp cho học sinh trúng tuyển.')">
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar"><div class="school-tab__search"><MagnifyingGlassIcon class="icon" /><input v-model="search" type="search" placeholder="Tìm lớp hoặc mã lớp" /></div></div>
      <div class="school-tab__stats">
        <div><span>Số lớp</span><strong>{{ records.length }}</strong></div>
        <div><span>Đã phân lớp</span><strong>{{ assignedCount }}</strong></div>
        <div><span>Tổng học sinh</span><strong>{{ studentCount }}</strong></div>
      </div>
      <div class="school-tab__table-wrap"><table class="school-tab__table"><thead><tr><th>Mã lớp</th><th>Tên lớp</th><th>Khối</th><th>Sĩ số</th><th>Sức chứa</th><th>Thao tác</th></tr></thead>
        <tbody><tr v-for="item in filtered" :key="item.id"><td>{{ item.class_code }}</td><td>{{ item.class_name }}</td><td>{{ item.grade_level }}</td><td>{{ item.student_count }}</td><td>{{ item.max_capacity }}</td>
          <td><Button variant="ghost" size="sm" icon="AcademicCapIcon" @click="openAssign(item)">Xếp lớp</Button></td></tr></tbody>
      </table></div>
    </Card>
    <Teleport to="body"><div v-if="showModal" class="school-modal__overlay" @click.self="closeModal"><section class="school-modal"><div class="school-modal__header"><h2>Xếp lớp học sinh</h2><button class="school-modal__close" @click="closeModal">×</button></div><div class="school-modal__body"><p v-if="editing"><strong>{{ editing.class_name }}</strong> — {{ editing.student_count }}/{{ editing.max_capacity }}</p><label class="school-modal__field">UUID học sinh<input v-model="studentId" /></label></div><div class="school-modal__footer"><Button variant="secondary" @click="closeModal">Hủy</Button><Button :loading="saving" @click="assign">Xếp lớp</Button></div></section></div></Teleport>
  </PageLayout>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolClass } from '@/services/api'
import { useToast } from '@/composables/useToast'
const toast = useToast(), records = ref<SchoolClass[]>([]), search = ref(''), showModal = ref(false), editing = ref<SchoolClass | null>(null), studentId = ref(''), saving = ref(false)
const filtered = computed(() => { const q = search.value.trim().toLowerCase(); return !q ? records.value : records.value.filter(item => `${item.class_code} ${item.class_name}`.toLowerCase().includes(q)) })
const studentCount = computed(() => records.value.reduce((sum, item) => sum + item.student_count, 0))
const assignedCount = computed(() => records.value.filter(item => item.student_count > 0).length)
const getError = (error: unknown) => (error as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Vui lòng thử lại sau.'
const load = async () => { try { records.value = await schoolAdminApi.listClasses() } catch (error) { toast.error('Không thể tải danh sách lớp', getError(error)) } }
onMounted(load)
const openAssign = (item: SchoolClass) => { if (item.student_count >= item.max_capacity) { toast.error('Lớp đã đầy', 'Không thể tiếp tục xếp thêm học sinh.') ; return }; editing.value = item; studentId.value = ''; showModal.value = true }
const closeModal = () => { showModal.value = false; editing.value = null; studentId.value = '' }
const assign = async () => { if (!editing.value || !studentId.value.trim()) { toast.error('Thiếu thông tin', 'Vui lòng nhập UUID học sinh.') ; return }; saving.value = true; try { await schoolAdminApi.assignStudentToClass(studentId.value.trim(), editing.value.id); toast.success('Đã xếp lớp cho học sinh'); closeModal(); await load() } catch (error) { toast.error('Không thể xếp lớp', getError(error)) } finally { saving.value = false } }
</script>
<style scoped src="./Classes.css"></style>
