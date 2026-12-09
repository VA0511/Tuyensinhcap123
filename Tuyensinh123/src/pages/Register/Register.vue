<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Card from '@/components/ui/Card.vue'
import { useAuthStore } from '@/composables/useAuth'
import { useToast } from '@/composables/useToast'
import { authApi, type GuardianRelationship, type ProvinceResponse, type StudentGender } from '@/services/api'

// A student account is shared by the whole system: the province is chosen
// once, here. Every later sign-in opens the data of that province. Parents
// have no account: their details are entered here and shown on the student
// profile.
const router = useRouter()
const authStore = useAuthStore()
const { success: showSuccess, error: showError } = useToast()

const form = reactive({
  provinceCode: '',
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
  username: '',
  password: '',
  confirmPassword: '',
})

const provinces = ref<ProvinceResponse[]>([])
const provincesLoading = ref(true)
const provincesError = ref('')
const submitting = ref(false)
const submitted = ref(false)
const error = ref('')

const provinceOptions = computed(() => provinces.value.map(province => ({
  value: province.code,
  label: province.name,
})))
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
const selectedProvinceName = computed(
  () => provinces.value.find(province => province.code === form.provinceCode)?.name || '',
)

onMounted(async () => {
  try {
    provinces.value = await authApi.listProvinces()
    const onlyProvince = provinces.value[0]
    if (provinces.value.length === 1 && onlyProvince) {
      form.provinceCode = onlyProvince.code
    }
  } catch {
    provincesError.value = 'Không thể tải danh sách tỉnh/thành phố. Vui lòng tải lại trang.'
  } finally {
    provincesLoading.value = false
  }
})

const USERNAME_PATTERN = /^[A-Za-z0-9._-]{3,60}$/
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^[0-9+ .-]{8,20}$/
const today = new Date().toISOString().slice(0, 10)

// Field errors are shown once the student has tried to submit.
const fieldErrors = computed(() => {
  const errors: Partial<Record<keyof typeof form, string>> = {}
  if (!form.provinceCode) errors.provinceCode = 'Vui lòng chọn tỉnh/thành phố'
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
  if (!USERNAME_PATTERN.test(form.username.trim())) {
    errors.username = 'Từ 3–60 ký tự: chữ không dấu, số, dấu chấm, gạch dưới hoặc gạch ngang'
  }
  if (form.password.length < 8 || form.password.length > 72) errors.password = 'Mật khẩu cần từ 8 đến 72 ký tự'
  if (form.confirmPassword !== form.password) errors.confirmPassword = 'Mật khẩu nhập lại không khớp'
  return errors
})
const shownError = (field: keyof typeof form) => (submitted.value ? fieldErrors.value[field] : undefined)

const REGISTER_ERRORS: Record<string, string> = {
  username_taken: 'Tên đăng nhập đã được sử dụng. Vui lòng chọn tên khác.',
  email_taken: 'Email đã được sử dụng cho tài khoản khác.',
  province_unavailable: 'Tỉnh/thành phố đã chọn hiện chưa nhận đăng ký. Vui lòng thử lại sau.',
  validation_error: 'Thông tin đăng ký chưa hợp lệ. Vui lòng kiểm tra lại.',
}

const handleRegister = async () => {
  submitted.value = true
  error.value = ''
  if (Object.keys(fieldErrors.value).length) {
    error.value = 'Vui lòng kiểm tra lại các thông tin được đánh dấu.'
    return
  }

  submitting.value = true
  try {
    const username = form.username.trim()
    await authApi.registerStudent({
      province_code: form.provinceCode,
      username,
      password: form.password,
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
    showSuccess('Đăng ký thành công', `Tài khoản học sinh thuộc ${selectedProvinceName.value} đã được tạo.`)

    // Sign straight in: the account opens the province chosen above.
    const signedIn = await authStore.login(username, form.password)
    if (!signedIn) {
      await router.push({ path: '/', query: { username } })
    }
  } catch (err: unknown) {
    const data = (err as { response?: { data?: { error?: string; message?: string } } }).response?.data
    error.value = (data?.error && REGISTER_ERRORS[data.error]) || 'Đăng ký thất bại. Vui lòng thử lại.'
    showError('Đăng ký thất bại', error.value)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <main class="register-page">
    <Card variant="elevated" padding="lg" class="register-card">
      <header class="register-card__header">
        <RouterLink class="register-card__brand" to="/" aria-label="Tuyensinh123 - Đăng nhập">
          <span class="register-card__brand-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M3 9.5 12 4l9 5.5-9 5.5-9-5.5Z" />
              <path d="M7 12v4.5c3.2 2.2 6.8 2.2 10 0V12" />
            </svg>
          </span>
          <span>Tuyensinh123</span>
        </RouterLink>
        <p class="register-card__eyebrow">Tài khoản học sinh</p>
        <h1>Đăng ký tài khoản</h1>
        <p>
          Chọn tỉnh/thành phố nơi bạn tham gia tuyển sinh. Sau khi đăng ký, mỗi lần đăng nhập
          hệ thống sẽ tự mở dữ liệu của tỉnh/thành phố này.
        </p>
      </header>

      <div v-if="error || provincesError" class="register-error" role="alert">
        {{ error || provincesError }}
      </div>

      <form class="register-form" novalidate @submit.prevent="handleRegister">
        <fieldset class="register-form__section">
          <legend>Nơi tham gia tuyển sinh</legend>
          <Select
            v-model="form.provinceCode"
            label="Tỉnh/Thành phố"
            placeholder="Chọn tỉnh/thành phố"
            :options="provinceOptions"
            :error="shownError('provinceCode')"
            hint="Không thể thay đổi sau khi đăng ký."
            :disabled="submitting || provincesLoading || !!provincesError"
            :required="true"
          />
        </fieldset>

        <fieldset class="register-form__section">
          <legend>Thông tin học sinh</legend>
          <div class="register-form__row">
            <Input
              v-model="form.lastName"
              label="Họ và tên đệm"
              placeholder="Nguyễn Văn"
              :error="shownError('lastName')"
              :disabled="submitting"
              :maxlength="120"
              autocomplete="family-name"
              required
            />
            <Input
              v-model="form.firstName"
              label="Tên"
              placeholder="An"
              :error="shownError('firstName')"
              :disabled="submitting"
              :maxlength="120"
              autocomplete="given-name"
              required
            />
          </div>
          <div class="register-form__row">
            <Input
              v-model="form.dateOfBirth"
              type="date"
              label="Ngày sinh"
              :error="shownError('dateOfBirth')"
              :disabled="submitting"
              autocomplete="bday"
              required
            />
            <Select
              v-model="form.gender"
              label="Giới tính"
              placeholder="Chọn giới tính"
              :options="genderOptions"
              :disabled="submitting"
            />
          </div>
          <div class="register-form__row">
            <Input
              v-model="form.email"
              type="email"
              label="Email (không bắt buộc)"
              placeholder="email@example.com"
              :error="shownError('email')"
              :disabled="submitting"
              autocomplete="email"
            />
            <Input
              v-model="form.phone"
              type="tel"
              label="Số điện thoại (không bắt buộc)"
              placeholder="0912 345 678"
              :error="shownError('phone')"
              :disabled="submitting"
              autocomplete="tel"
              inputmode="tel"
            />
          </div>
        </fieldset>

        <fieldset class="register-form__section">
          <legend>Thông tin phụ huynh / người giám hộ</legend>
          <p class="register-form__note">
            Phụ huynh không cần tài khoản riêng. Thông tin này được lưu trong hồ sơ học sinh
            để nhà trường liên hệ khi cần.
          </p>
          <div class="register-form__row">
            <Input
              v-model="form.guardianName"
              label="Họ và tên phụ huynh"
              placeholder="Nguyễn Thị Lan"
              :error="shownError('guardianName')"
              :disabled="submitting"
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
              :disabled="submitting"
              :required="true"
            />
          </div>
          <div class="register-form__row">
            <Input
              v-model="form.guardianPhone"
              type="tel"
              label="Số điện thoại phụ huynh"
              placeholder="0912 345 678"
              :error="shownError('guardianPhone')"
              :disabled="submitting"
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
              :disabled="submitting"
              autocomplete="off"
            />
          </div>
          <div class="register-form__row">
            <Input
              v-model="form.guardianOccupation"
              label="Nghề nghiệp (không bắt buộc)"
              placeholder="Kế toán"
              :disabled="submitting"
              :maxlength="100"
              autocomplete="off"
            />
            <Input
              v-model="form.guardianAddress"
              label="Địa chỉ liên hệ (không bắt buộc)"
              placeholder="Số nhà, đường, phường/xã"
              :disabled="submitting"
              :maxlength="500"
              autocomplete="off"
            />
          </div>
        </fieldset>

        <fieldset class="register-form__section">
          <legend>Thông tin đăng nhập</legend>
          <Input
            v-model="form.username"
            label="Tên đăng nhập"
            placeholder="vd: nguyenvanan2011"
            :error="shownError('username')"
            :disabled="submitting"
            autocomplete="username"
            icon="MailIcon"
            required
          />
          <div class="register-form__row">
            <Input
              v-model="form.password"
              type="password"
              label="Mật khẩu"
              placeholder="Ít nhất 8 ký tự"
              :error="shownError('password')"
              :disabled="submitting"
              autocomplete="new-password"
              icon="LockIcon"
              show-password-toggle
              required
            />
            <Input
              v-model="form.confirmPassword"
              type="password"
              label="Nhập lại mật khẩu"
              placeholder="Nhập lại mật khẩu"
              :error="shownError('confirmPassword')"
              :disabled="submitting"
              autocomplete="new-password"
              icon="LockIcon"
              required
            />
          </div>
        </fieldset>

        <Button
          native-type="submit"
          variant="primary"
          size="lg"
          full-width
          :loading="submitting"
          :disabled="provincesLoading || !!provincesError"
        >
          Đăng ký và đăng nhập
        </Button>

        <p class="register-form__login">
          Đã có tài khoản?
          <RouterLink to="/">Đăng nhập</RouterLink>
        </p>
      </form>
    </Card>
  </main>
</template>

<style scoped>
.register-page {
  min-height: 100vh;
  min-height: 100dvh;
  display: grid;
  place-items: center;
  padding: var(--space-6);
  background:
    linear-gradient(rgba(217, 119, 6, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(217, 119, 6, 0.035) 1px, transparent 1px),
    var(--color-neutral-50);
  background-size: 40px 40px;
  color: var(--color-text-primary);
  font-family: var(--font-sans);
}

.register-card {
  width: min(720px, 100%);
  border: 1px solid var(--color-border-primary) !important;
  box-shadow: var(--shadow-xl) !important;
}

.register-card__header {
  margin-bottom: var(--space-6);
}

.register-card__brand {
  display: inline-flex;
  align-items: center;
  gap: var(--space-3);
  margin-bottom: var(--space-6);
  color: var(--color-neutral-900);
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
}

.register-card__brand-icon {
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: var(--radius-lg);
  background: var(--color-brand-500);
  color: var(--color-neutral-950);
}

.register-card__brand-icon svg {
  width: 22px;
  height: 22px;
}

.register-card__eyebrow {
  margin: 0 0 var(--space-2);
  color: var(--color-brand-700);
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.register-card__header h1 {
  margin: 0;
  color: var(--color-neutral-900);
  font-size: var(--text-3xl);
  line-height: 1.2;
}

.register-card__header > p:last-child {
  max-width: 560px;
  margin: var(--space-2) 0 0;
  color: var(--color-neutral-500);
  font-size: var(--text-sm);
  line-height: var(--leading-relaxed);
}

.register-error {
  margin-bottom: var(--space-4);
  padding: var(--space-3);
  border: 1px solid var(--color-error-200);
  border-radius: var(--radius-lg);
  background: var(--color-error-50);
  color: var(--color-error-700);
  font-size: var(--text-sm);
  line-height: 1.45;
}

.register-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}

.register-form__section {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  margin: 0;
  padding: 0;
  border: 0;
}

.register-form__section legend {
  margin-bottom: var(--space-3);
  padding: 0;
  color: var(--color-neutral-900);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
}

.register-form__note {
  margin: calc(var(--space-2) * -1) 0 0;
  color: var(--color-neutral-500);
  font-size: var(--text-sm);
  line-height: var(--leading-relaxed);
}

.register-form__row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
}

:deep(.input__container) {
  min-height: 48px;
  border-radius: var(--radius-lg);
}

:deep(.input__container--focused) {
  border-color: var(--color-brand-500) !important;
  box-shadow: 0 0 0 3px var(--color-brand-100) !important;
}

.register-form__login {
  margin: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-1);
  color: var(--color-neutral-500);
  font-size: var(--text-sm);
}

.register-form__login a {
  min-height: 44px;
  display: inline-flex;
  align-items: center;
  padding: 0 var(--space-1);
  color: var(--color-brand-700);
  font-weight: var(--weight-semibold);
}

.register-form__login a:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

@media (max-width: 640px) {
  .register-page {
    padding: 0;
    place-items: start center;
    background: var(--color-neutral-0);
  }

  .register-card {
    border: 0 !important;
    border-radius: 0 !important;
    box-shadow: none !important;
    padding: var(--space-5) var(--space-4) !important;
  }

  .register-form__row {
    grid-template-columns: 1fr;
  }

  .register-card__header h1 {
    font-size: var(--text-2xl);
  }
}
</style>
