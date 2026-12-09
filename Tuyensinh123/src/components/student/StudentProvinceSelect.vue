<script setup lang="ts">
// Chooses the province a shared student account applies in. The account is
// shared by every province: choosing one moves the session there, and the
// first time the student's record is created in that province from the
// details entered at registration.
import { computed, onMounted, ref } from 'vue'
import Select from '@/components/ui/Select.vue'
import { MapPinIcon } from '@/components/ui/icons'
import { useAuthStore } from '@/composables/useAuth'
import { useToast } from '@/composables/useToast'
import { authApi, type StudentProvince } from '@/services/api'

withDefaults(defineProps<{ label?: string; hint?: string }>(), {
  label: 'Tỉnh/thành phố tuyển sinh',
  hint: 'Có thể đổi sang tỉnh/thành phố khác bất cứ lúc nào.',
})
const emit = defineEmits<{ changed: [provinceCode: string] }>()

const authStore = useAuthStore()
const toast = useToast()
const provinces = ref<StudentProvince[]>([])
const loading = ref(true)
const switching = ref(false)

const options = computed(() => provinces.value.map(province => ({
  value: province.code,
  label: province.enrolled ? `${province.name} · đã có hồ sơ` : province.name,
})))
const selected = computed(() => authStore.provinceCode || null)

const SELECT_ERRORS: Record<string, string> = {
  province_unavailable: 'Tỉnh/thành phố này hiện chưa nhận hồ sơ. Vui lòng chọn tỉnh/thành phố khác.',
  student_details_missing: 'Tài khoản chưa có thông tin cá nhân của học sinh. Vui lòng liên hệ đơn vị tuyển sinh.',
  token_expired: 'Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.',
}

const loadProvinces = async () => {
  try {
    provinces.value = await authApi.listStudentProvinces()
  } catch {
    toast.error('Không tải được danh sách tỉnh/thành phố', 'Vui lòng tải lại trang.')
  } finally {
    loading.value = false
  }
}

onMounted(loadProvinces)

const choose = async (value: string | number | null) => {
  const code = value === null ? '' : String(value)
  if (!code || code === authStore.provinceCode || switching.value) return
  switching.value = true
  try {
    await authStore.selectProvince(code)
    const name = provinces.value.find(province => province.code === code)?.name || code
    await loadProvinces()
    toast.success('Đã chọn tỉnh/thành phố', `Bạn đang đăng ký tuyển sinh tại ${name}.`)
    emit('changed', code)
  } catch (err: unknown) {
    const data = (err as { response?: { data?: { error?: string } } }).response?.data
    toast.error('Không thể chọn tỉnh/thành phố', (data?.error && SELECT_ERRORS[data.error]) || 'Vui lòng thử lại sau.')
  } finally {
    switching.value = false
  }
}
</script>

<template>
  <Select
    :model-value="selected"
    :options="options"
    :label="label"
    :hint="hint"
    placeholder="Chọn tỉnh/thành phố"
    :disabled="loading || switching || !options.length"
    searchable
    @update:model-value="choose"
  >
    <template #icon><MapPinIcon class="icon" aria-hidden="true" /></template>
  </Select>
</template>
