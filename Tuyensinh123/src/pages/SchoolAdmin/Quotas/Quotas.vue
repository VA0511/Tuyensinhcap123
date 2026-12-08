<template>
  <PageLayout :title="String($route.meta.title ?? 'Chỉ tiêu tuyển sinh')" :subtitle="String($route.meta.description ?? 'Quản lý chỉ tiêu tuyển sinh của trường.')">
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar">
        <div class="school-tab__search"><MagnifyingGlassIcon class="icon" /><input v-model="search" type="search" placeholder="Tìm theo tên khối hoặc lớp" /></div>
        <Button variant="primary" icon="DocumentPlusIcon" :disabled="records.length === 0" @click="openFirstQuota()">Cập nhật chỉ tiêu</Button>
      </div>
      <div class="school-tab__stats">
        <div v-for="stat in stats" :key="stat.label"><span>{{ stat.label }}</span><strong>{{ stat.value }}</strong></div>
      </div>
      <div class="school-tab__table-wrap">
        <table class="school-tab__table">
          <thead><tr><th>Mã lớp</th><th>Lớp dự kiến</th><th>Chỉ tiêu</th><th>Đã đăng ký</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
          <tbody><tr v-for="quota in filtered" :key="quota.id">
            <td>{{ quota.exam_name }} · {{ quota.program_code }}</td><td>{{ quota.program_name }}</td><td>{{ quota.allocated_seats }}</td><td>{{ quota.used_seats }}</td>
            <td><Badge :variant="quota.remaining_seats > 0 ? 'success' : 'error'" :dot="true">{{ quota.remaining_seats > 0 ? `Còn ${quota.remaining_seats}` : 'Đã đầy' }}</Badge></td>
            <td><Button variant="ghost" size="sm" icon="EditIcon" aria-label="Cập nhật chỉ tiêu" @click="openModal(quota)" /></td>
          </tr></tbody>
          <tbody v-if="filtered.length === 0">
            <tr><td colspan="6" class="school-tab__empty">{{ records.length === 0 ? 'Trường chưa có chỉ tiêu tuyển sinh.' : 'Không tìm thấy chỉ tiêu phù hợp.' }}</td></tr>
          </tbody>
        </table>
      </div>
    </Card>
    <Teleport to="body">
      <div v-if="showModal" class="school-modal__overlay" @click.self="closeModal">
        <section class="school-modal" role="dialog" aria-modal="true">
          <div class="school-modal__header"><h2>Cập nhật chỉ tiêu</h2><button type="button" class="school-modal__close" aria-label="Đóng" @click="closeModal">×</button></div>
          <div class="school-modal__body">
            <div v-if="editing" class="school-modal__info"><p><strong>Kỳ thi:</strong> {{ editing.exam_name }}</p><p><strong>Chương trình:</strong> {{ editing.program_name }}</p><p><strong>Đã dùng:</strong> {{ editing.used_seats }} / {{ editing.allocated_seats }}</p></div>
            <label class="school-modal__field">Chỉ tiêu mới <input v-model.number="allocatedSeats" type="number" min="0" /></label>
          </div>
          <div class="school-modal__footer"><Button variant="secondary" @click="closeModal">Hủy</Button><Button variant="primary" :loading="saving" @click="save">Cập nhật</Button></div>
        </section>
      </div>
    </Teleport>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolQuota } from '@/services/api'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const records = ref<SchoolQuota[]>([])
const search = ref('')
const showModal = ref(false)
const editing = ref<SchoolQuota | null>(null)
const allocatedSeats = ref(0)
const saving = ref(false)
const getError = (error: unknown) => (error as { response?: { data?: { message?: string } } }).response?.data?.message ?? 'Vui lòng thử lại sau.'

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return !q ? records.value : records.value.filter(item => `${item.exam_name} ${item.program_name} ${item.program_code}`.toLowerCase().includes(q))
})
const stats = computed(() => {
  const total = records.value.reduce((sum, item) => sum + item.allocated_seats, 0)
  const used = records.value.reduce((sum, item) => sum + item.used_seats, 0)
  return [{ label: 'Tổng chỉ tiêu', value: String(total) }, { label: 'Đã đăng ký', value: String(used) }, { label: 'Còn lại', value: String(Math.max(total - used, 0)) }]
})

const load = async () => { try { records.value = await schoolAdminApi.listQuotas() } catch (error) { toast.error('Không thể tải chỉ tiêu', getError(error)) } }
onMounted(load)
const openFirstQuota = () => {
  const quota = records.value[0]
  if (quota) openModal(quota)
}
const openModal = (quota: SchoolQuota) => { editing.value = quota; allocatedSeats.value = quota.allocated_seats; showModal.value = true }
const closeModal = () => { showModal.value = false; editing.value = null; allocatedSeats.value = 0 }
const save = async () => {
  if (!editing.value) return
  if (!Number.isInteger(allocatedSeats.value) || allocatedSeats.value < editing.value.used_seats) {
    toast.error('Chỉ tiêu không hợp lệ', 'Chỉ tiêu phải là số nguyên không nhỏ hơn số đã đăng ký.')
    return
  }
  saving.value = true
  try { await schoolAdminApi.updateQuota(editing.value.exam_id, editing.value.program_code, allocatedSeats.value); toast.success('Đã cập nhật chỉ tiêu'); closeModal(); await load() }
  catch (error) { toast.error('Không thể cập nhật chỉ tiêu', getError(error)) }
  finally { saving.value = false }
}
</script>

<style scoped src="./Quotas.css"></style>
