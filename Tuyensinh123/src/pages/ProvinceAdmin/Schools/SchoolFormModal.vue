<template>
  <div class="modal-overlay" @click.self="close">
    <form class="modal" role="dialog" aria-modal="true" @submit.prevent="submit">
      <div class="modal-header">
        <h3>{{ schoolId ? 'Cập nhật trường' : 'Thêm trường' }}</h3>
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
              <label for="school-code">Mã trường</label>
              <input id="school-code" v-model="form.code" maxlength="50" placeholder="VD: HN-SCH-010" required />
            </div>
            <div class="form-field">
              <label for="school-type">Cấp học</label>
              <select id="school-type" v-model="form.type" required>
                <option v-for="type in SCHOOL_TYPE_OPTIONS" :key="type.value" :value="type.value">{{ type.label }}</option>
              </select>
            </div>
          </div>
          <div class="form-field">
            <label for="school-name">Tên trường</label>
            <input id="school-name" v-model="form.name" maxlength="250" placeholder="VD: Trường Mầm non Hoa Sen" required />
          </div>
          <div class="form-field">
            <label for="school-district">Huyện/quận quản lý</label>
            <select id="school-district" v-model="form.district_id">
              <option value="">Không thuộc huyện/quận nào</option>
              <option v-for="district in districts" :key="district.id" :value="district.id">{{ district.name }}</option>
            </select>
          </div>
          <div class="form-field">
            <label for="school-address">Địa chỉ</label>
            <input id="school-address" v-model="form.address" maxlength="500" placeholder="Không bắt buộc" />
          </div>
          <div class="form-row">
            <div class="form-field">
              <label for="school-email">Email liên hệ</label>
              <input id="school-email" v-model="form.contact_email" type="email" maxlength="255" placeholder="Không bắt buộc" />
            </div>
            <div class="form-field">
              <label for="school-phone">Số điện thoại</label>
              <input id="school-phone" v-model="form.phone" maxlength="20" placeholder="Không bắt buộc" />
            </div>
          </div>
          <label class="form-check">
            <input v-model="form.is_active" type="checkbox" />
            Trường đang hoạt động (nhận hồ sơ tuyển sinh)
          </label>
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
import { provinceAdminApi, provinceManagementApi, type AdminUnit, type SchoolDetail, type SchoolRequest } from '@/services/api'
import { SCHOOL_TYPE_OPTIONS, provinceErrorMessage } from '../provinceManagement'

const props = defineProps<{ schoolId?: string | null }>()
const emit = defineEmits<{ close: []; saved: [school: SchoolDetail] }>()

const districts = ref<AdminUnit[]>([])
const loading = ref(true)
const saving = ref(false)
const formError = ref('')
const form = reactive<SchoolRequest>({
  code: '',
  name: '',
  type: 'primary',
  district_id: '',
  address: '',
  contact_email: '',
  phone: '',
  is_active: true,
})

onMounted(async () => {
  try {
    // Reuse the existing province units endpoint for the district list.
    districts.value = (await provinceAdminApi.listUnits()).filter(unit => unit.type === 'district' && unit.is_active)
    if (props.schoolId) {
      const school = await provinceManagementApi.getSchool(props.schoolId)
      Object.assign(form, {
        code: school.code,
        name: school.name,
        type: school.type,
        district_id: school.district_id || '',
        address: school.address || '',
        contact_email: school.contact_email || '',
        phone: school.phone || '',
        is_active: school.is_active,
      })
    }
  } catch (err) {
    formError.value = provinceErrorMessage(err, 'Không thể tải dữ liệu trường.')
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
  try {
    const school = props.schoolId
      ? await provinceManagementApi.updateSchool(props.schoolId, { ...form })
      : await provinceManagementApi.createSchool({ ...form })
    emit('saved', school)
  } catch (err) {
    formError.value = provinceErrorMessage(err, 'Không thể lưu trường. Vui lòng thử lại.')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
@import '../../SystemAdmin/SystemAdmin.css';
</style>
