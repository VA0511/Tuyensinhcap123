<template>
  <PageLayout :title="String($route.meta.title ?? 'Kỳ thi nhập học')" :subtitle="String($route.meta.description ?? 'Quản lý kỳ thi nhập học của trường.')">
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar"><div class="school-tab__search"><MagnifyingGlassIcon class="icon" /><input v-model="search" type="search" placeholder="Tìm kỳ thi" /></div></div>
      <div class="school-tab__stats"><div><span>Kỳ thi</span><strong>{{ records.length }}</strong></div><div><span>Thí sinh</span><strong>{{ applicantCount }}</strong></div><div><span>Đã chấm</span><strong>{{ completedCount }}</strong></div></div>
      <div class="school-tab__table-wrap"><table class="school-tab__table"><thead><tr><th>Mã kỳ thi</th><th>Tên kỳ thi</th><th>Ngày thi</th><th>Số thí sinh</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
        <tbody><tr v-for="exam in filtered" :key="exam.id"><td>{{ exam.exam_code }}</td><td>{{ exam.exam_name }}</td><td>{{ formatDate(exam.exam_date) }}</td><td>{{ exam.applicant_count }}</td><td><Badge :variant="exam.status === 'open' ? 'success' : exam.status === 'closed' ? 'error' : 'warning'" :dot="true">{{ statusLabel(exam.status) }}</Badge></td><td><Button variant="ghost" size="sm" icon="EyeIcon" @click="viewing = exam">Chi tiết</Button></td></tr></tbody>
      </table></div>
    </Card>
    <Teleport to="body"><div v-if="viewing" class="school-modal__overlay" @click.self="viewing = null"><section class="school-modal"><div class="school-modal__header"><h2>Chi tiết kỳ thi</h2><button class="school-modal__close" @click="viewing = null">×</button></div><dl class="school-modal__body school-modal__grid"><div><dt>Mã kỳ thi</dt><dd>{{ viewing.exam_code }}</dd></div><div><dt>Tên kỳ thi</dt><dd>{{ viewing.exam_name }}</dd></div><div><dt>Ngày thi</dt><dd>{{ formatDate(viewing.exam_date) }}</dd></div><div><dt>Số thí sinh</dt><dd>{{ viewing.applicant_count }}</dd></div></dl><div class="school-modal__footer"><Button variant="secondary" @click="viewing = null">Đóng</Button></div></section></div></Teleport>
  </PageLayout>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolEntranceExam } from '@/services/api'
import { useToast } from '@/composables/useToast'
const toast = useToast(), records = ref<SchoolEntranceExam[]>([]), search = ref(''), viewing = ref<SchoolEntranceExam | null>(null)
const filtered = computed(() => { const q = search.value.trim().toLowerCase(); return !q ? records.value : records.value.filter(item => `${item.exam_code} ${item.exam_name}`.toLowerCase().includes(q)) })
const applicantCount = computed(() => records.value.reduce((sum, item) => sum + item.applicant_count, 0))
const completedCount = computed(() => records.value.filter(item => item.status === 'completed').length)
const formatDate = (value?: string | null) => value ? new Date(value).toLocaleDateString('vi-VN') : '—'
const statusLabel = (status: string) => ({ open: 'Đang mở', closed: 'Đã đóng', completed: 'Đã hoàn thành', published: 'Sắp mở', draft: 'Bản nháp' }[status] ?? status)
onMounted(async () => { try { records.value = await schoolAdminApi.listEntranceExams() } catch (error) { toast.error('Không thể tải kỳ thi', 'Vui lòng thử lại sau.') } })
</script>
<style scoped src="./EntranceExams.css"></style>
