<script setup lang="ts">
// The student edits the personal details entered at registration. They are
// kept with the shared account and copied to the student record of every
// province the student applied in, so this page works before a province is
// chosen too.
import { computed, onMounted, reactive, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Alert from '@/components/ui/Alert.vue'
import { useAuthStore } from '@/composables/useAuth'
import { useToast } from '@/composables/useToast'
import { authApi, type GuardianRelationship, type StudentDetails, type StudentGender } from '@/services/api'

const authStore = useAuthStore()
const { success: showSuccess, error: showError, warning: showWarning } = useToast()

const form = reactive({
  lastName: '',
  firstName: '',
  dateOfBirth: '',
  gender: '' as StudentGender | '',
  email: '',
  phone: '',
  guardianName: '',
  guardianRelationship: '' as GuardianRelationship | '',
  guardianPhone: '',
  guardianEmail: '',
  guardianOccupation: '',
  guardianAddress: '',
})

const loading = ref(true)
const loadError = ref('')
const incomplete = ref(false)
const saving = ref(false)
const submitted = ref(false)
const error = ref('')

const genderOptions = [
  { value: 'male', label: 'Nam' },
  { value: 'female', label: 'Nữ' },
  { value: 'other', label: 'Khác' },
]
const relationshipOptions = [
  { value: 'mother', label: 'Mẹ' },
  { value: 'father', label: 'Bố' },
  { value: 'guardian', label: 'Người giám hộ' },
  { value: 'other', label: 'Khác' },
]

const fillForm = (details: StudentDetails) => {
  form.lastName = details.last_name || ''
  form.firstName = details.first_name || ''
  form.dateOfBirth = details.date_of_birth || ''
  form.gender = details.gender === 'unspecified' ? '' : (details.gender || '')
  form.email = details.email || ''
  form.phone = details.phone || ''
  form.guardianName = details.guardian?.full_name || ''
  form.guardianRelationship = details.guardian?.relationship || ''
  form.guardianPhone = details.guardian?.phone || ''
  form.guardianEmail = details.guardian?.email || ''
  form.guardianOccupation = details.guardian?.occupation || ''
  form.guardianAddress = details.guardian?.address || ''
  incomplete.value = !details.complete
}

onMounted(async () => {
  try {
    fillForm(await authApi.getStudentDetails())
  } catch {
    loadError.value = 'Không thể tải thông tin cá nhân. Vui lòng tải lại trang.'
  } finally {
    loading.value = false
  }
})

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^[0-9+ .-]{8,20}$/
const today = new Date().toISOString().slice(0, 10)

// Field errors are shown once the student has tried to save.
const fieldErrors = computed(() => {
  const errors: Partial<Record<keyof typeof form, string>> = {}
  if (!form.lastName.trim()) errors.lastName = 'Vui lòng nhập họ và tên đệm'
  if (!form.firstName.trim()) errors.firstName = 'Vui lòng nhập tên'
  if (!form.dateOfBirth) errors.dateOfBirth = 'Vui lòng nhập ngày sinh'
  else if (form.dateOfBirth >= today) errors.dateOfBirth = 'Ngày sinh không hợp lệ'
  if (form.email.trim() && !EMAIL_PATTERN.test(form.email.trim())) errors.email = 'Email không hợp lệ'
  if (form.phone.trim() && !PHONE_PATTERN.test(form.phone.trim())) errors.phone = 'Số điện thoại không hợp lệ'
  if (!form.guardianName.trim()) errors.guardianName = 'Vui lòng nhập họ tên phụ huynh'
  if (!form.guardianRelationship) errors.guardianRelationship = 'Vui lòng chọn quan hệ với học sinh'
  if (!PHONE_PATTERN.test(form.guardianPhone.trim())) errors.guardianPhone = 'Vui lòng nhập số điện thoại hợp lệ của phụ huynh'
  if (form.guardianEmail.trim() && !EMAIL_PATTERN.test(form.guardianEmail.trim())) {
    errors.guardianEmail = 'Email phụ huynh không hợp lệ'
  }
  return errors
})
const shownError = (field: keyof typeof form) => (submitted.value ? fieldErrors.value[field] : undefined)

const SAVE_ERRORS: Record<string, string> = {
  email_taken: 'Email đã được sử dụng cho tài khoản khác.',
  validation_error: 'Thông tin chưa hợp lệ. Vui lòng kiểm tra lại.',
}

const handleSave = async () => {
  submitted.value = true
  error.value = ''
  if (Object.keys(fieldErrors.value).length) {
    error.value = 'Vui lòng kiểm tra lại các thông tin được đánh dấu.'
    return
  }

  saving.value = true
  try {
    const saved = await authApi.updateStudentDetails({
      last_name: form.lastName.trim(),
      first_name: form.firstName.trim(),
      date_of_birth: form.dateOfBirth,
      gender: form.gender || undefined,
      email: form.email.trim() || undefined,
      phone: form.phone.trim() || undefined,
      guardian: {
        full_name: form.guardianName.trim(),
        relationship: form.guardianRelationship as GuardianRelationship,
        phone: form.guardianPhone.trim(),
        email: form.guardianEmail.trim() || undefined,
        occupation: form.guardianOccupation.trim() || undefined,
        address: form.guardianAddress.trim() || undefined,
      },
    })
    fillForm(saved)
    submitted.value = false
    if (authStore.account) {
      authStore.account.display_name = `${saved.last_name} ${saved.first_name}`
      authStore.account.email = saved.email || null
      authStore.account.phone = saved.phone || null
    }
    if (saved.unsynced_provinces?.length) {
      showWarning(
        'Đã lưu thông tin cá nhân',
        `Hồ sơ tại ${saved.unsynced_provinces.join(', ')} chưa cập nhật được. Vui lòng lưu lại sau.`,
      )
    } else {
      showSuccess('Đã lưu thông tin cá nhân', 'Hồ sơ học sinh tại các tỉnh/thành phố đã được cập nhật.')
    }
  } catch (err: unknown) {
    const data = (err as { response?: { data?: { error?: string; message?: string } } }).response?.data
    error.value = (data?.error && SAVE_ERRORS[data.error]) || 'Không thể lưu thông tin. Vui lòng thử lại.'
    showError('Lưu thất bại', error.value)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <PageLayout
    :title="String($route.meta.title ?? 'Thông tin cá nhân')"
    :subtitle="String($route.meta.description ?? 'Cập nhật thông tin học sinh và phụ huynh')"
  >
    <div class="account-info">
      <Card variant="elevated" padding="lg" class="account-info__card">
        <Alert v-if="loadError" type="error" title="Không tải được dữ liệu">{{ loadError }}</Alert>
        <Alert v-else-if="incomplete && !loading" type="info" title="Bổ sung thông tin">
          Tài khoản chưa có đủ thông tin cá nhân. Vui lòng điền và lưu lại để dùng khi đăng ký tuyển sinh.
        </Alert>
        <div v-if="error" class="account-form__error" role="alert">{{ error }}</div>

        <form class="account-form" novalidate @submit.prevent="handleSave">
          <fieldset class="account-form__section">
            <legend>Thông tin học sinh</legend>
            <div class="account-form__row">
              <Input
                v-model="form.lastName"
                label="Họ và tên đệm"
                placeholder="Nguyễn Văn"
                :error="shownError('lastName')"
                :disabled="loading || saving"
                :maxlength="120"
                autocomplete="family-name"
                required
              />
              <Input
                v-model="form.firstName"
                label="Tên"
                placeholder="An"
                :error="shownError('firstName')"
                :disabled="loading || saving"
                :maxlength="120"
                autocomplete="given-name"
                required
              />
            </div>
            <div class="account-form__row">
              <Input
                v-model="form.dateOfBirth"
                type="date"
                label="Ngày sinh"
                :error="shownError('dateOfBirth')"
                :disabled="loading || saving"
                autocomplete="bday"
                required
              />
              <Select
                v-model="form.gender"
                label="Giới tính"
                placeholder="Chọn giới tính"
                :options="genderOptions"
                :disabled="loading || saving"
              />
            </div>
            <div class="account-form__row">
              <Input
                v-model="form.email"
                type="email"
                label="Email (không bắt buộc)"
                placeholder="email@example.com"
                :error="shownError('email')"
                :disabled="loading || saving"
                autocomplete="email"
              />
              <Input
                v-model="form.phone"
                type="tel"
                label="Số điện thoại (không bắt buộc)"
                placeholder="0912 345 678"
                :error="shownError('phone')"
                :disabled="loading || saving"
                autocomplete="tel"
                inputmode="tel"
              />
            </div>
          </fieldset>

          <fieldset class="account-form__section">
            <legend>Thông tin phụ huynh / người giám hộ</legend>
            <div class="account-form__row">
              <Input
                v-model="form.guardianName"
                label="Họ và tên phụ huynh"
                placeholder="Nguyễn Thị Lan"
                :error="shownError('guardianName')"
                :disabled="loading || saving"
                :maxlength="250"
                autocomplete="off"
                required
              />
              <Select
                v-model="form.guardianRelationship"
                label="Quan hệ với học sinh"
                placeholder="Chọn quan hệ"
                :options="relationshipOptions"
                :error="shownError('guardianRelationship')"
                :disabled="loading || saving"
                :required="true"
              />
            </div>
            <div class="account-form__row">
              <Input
                v-model="form.guardianPhone"
                type="tel"
                label="Số điện thoại phụ huynh"
                placeholder="0912 345 678"
                :error="shownError('guardianPhone')"
                :disabled="loading || saving"
                autocomplete="off"
                inputmode="tel"
                required
              />
              <Input
                v-model="form.guardianEmail"
                type="email"
                label="Email phụ huynh (không bắt buộc)"
                placeholder="email@example.com"
                :error="shownError('guardianEmail')"
                :disabled="loading || saving"
                autocomplete="off"
              />
            </div>
            <div class="account-form__row">
              <Input
                v-model="form.guardianOccupation"
                label="Nghề nghiệp (không bắt buộc)"
                placeholder="Kế toán"
                :disabled="loading || saving"
                :maxlength="100"
                autocomplete="off"
              />
              <Input
                v-model="form.guardianAddress"
                label="Địa chỉ liên hệ (không bắt buộc)"
                placeholder="Số nhà, đường, phường/xã"
                :disabled="loading || saving"
                :maxlength="500"
                autocomplete="off"
              />
            </div>
          </fieldset>

          <p class="account-form__note">
            Thay đổi được cập nhật vào hồ sơ học sinh ở mọi tỉnh/thành phố bạn đã đăng ký tuyển sinh.
          </p>
          <div class="account-form__actions">
            <Button native-type="submit" variant="primary" size="lg" :loading="saving" :disabled="loading || !!loadError">
              Lưu thông tin
            </Button>
          </div>
        </form>
      </Card>
    </div>
  </PageLayout>
</template>

<style scoped>
.account-info {
  max-width: 820px;
  animation: fadeSlideUp var(--duration-slow) var(--ease-out) both;
}

.account-info__card :deep(.alert) {
  margin-bottom: var(--space-5);
}

.account-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}

.account-form__error {
  margin-bottom: var(--space-4);
  padding: var(--space-3);
  border: 1px solid var(--color-error-200);
  border-radius: var(--radius-lg);
  background: var(--color-error-50);
  color: var(--color-error-700);
  font-size: var(--text-sm);
  line-height: 1.45;
}

.account-form__section {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  margin: 0;
  padding: 0;
  border: 0;
}

.account-form__section legend {
  margin-bottom: var(--space-3);
  padding: 0;
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
}

.account-form__row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}

.account-form__note {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
  line-height: var(--leading-relaxed);
}

.account-form__actions {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 640px) {
  .account-form__row {
    grid-template-columns: 1fr;
  }

  .account-form__actions :deep(button) {
    width: 100%;
  }
}

@keyframes fadeSlideUp {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
