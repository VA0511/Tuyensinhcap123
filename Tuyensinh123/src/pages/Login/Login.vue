<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/composables/useAuth'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Card from '@/components/ui/Card.vue'
import { useToast } from '@/composables/useToast'
import { CheckIcon, ShieldCheckIcon, ChartBarIcon, AcademicCapIcon } from '@/components/ui/icons'

const authStore = useAuthStore()
const route = useRoute()
const { error: showError, success: showSuccess } = useToast()

// The province is not chosen here: the backend signs each account in to the
// province it belongs to (a shared student account reopens the province it
// used last and chooses provinces when applying). Only an account with roles
// in several provinces is asked.
const username = ref('')
const password = ref('')
const provinceCode = ref('')
const rememberLogin = ref(true)
const error = ref('')
const loading = computed(() => authStore.loading)
const provinceChoices = computed(() => authStore.provinceChoices)
const provinceOptions = computed(() => provinceChoices.value.map(province => ({
  value: province.code,
  label: province.name,
})))

onMounted(() => {
  authStore.resetProvinceChoices()
  // Pre-fill the username after a registration.
  if (typeof route.query.username === 'string') {
    username.value = route.query.username
  }
})

// A different account may belong to other provinces: ask again.
watch(username, () => {
  if (provinceChoices.value.length) {
    authStore.resetProvinceChoices()
    provinceCode.value = ''
  }
})

const features = [
  { icon: ShieldCheckIcon, title: 'Bảo mật tài khoản', desc: 'Quyền truy cập theo vai trò' },
  { icon: ChartBarIcon, title: 'Theo dõi minh bạch', desc: 'Cập nhật trạng thái từng bước' },
  { icon: AcademicCapIcon, title: 'Dễ dàng sử dụng', desc: 'Một tài khoản cho mỗi học sinh' }
]

const handleLogin = async () => {
  error.value = ''

  if (!username.value || !password.value) {
    error.value = 'Vui lòng nhập tên đăng nhập và mật khẩu'
    return
  }

  if (provinceChoices.value.length && !provinceCode.value) {
    error.value = 'Vui lòng chọn tỉnh/thành phố'
    return
  }

  const success = await authStore.login(username.value, password.value, provinceCode.value)

  if (success) {
    showSuccess('Đăng nhập thành công', `Chào mừng ${authStore.account?.display_name || ''}!`)
  } else {
    error.value = authStore.error || 'Đăng nhập thất bại'
    if (!provinceChoices.value.length) {
      showError('Đăng nhập thất bại', error.value)
    }
  }
}
</script>

<template>
  <main class="login-page">
    <section class="login-shell" aria-label="Đăng nhập Tuyensinh123">
      <aside class="login-brand" aria-labelledby="brand-title">
        <div class="login-brand__top">
          <a class="login-brand__mark" href="/" aria-label="Tuyensinh123 - Trang chủ">
            <span class="login-brand__mark-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 9.5 12 4l9 5.5-9 5.5-9-5.5Z" />
                <path d="M7 12v4.5c3.2 2.2 6.8 2.2 10 0V12" />
              </svg>
            </span>
            <span>Tuyensinh123</span>
          </a>

          <div class="login-brand__badge">
            <ShieldCheckIcon class="icon" aria-hidden="true" />
            Cổng thông tin chính thức
          </div>
        </div>

        <div class="login-brand__copy">
          <p class="login-brand__eyebrow">Hệ thống tuyển sinh</p>
          <h1 id="brand-title">Thông tin tuyển sinh <span>rõ ràng, thuận tiện.</span></h1>
          <p class="login-brand__description">
            Theo dõi hồ sơ, tra cứu kết quả và thực hiện các bước tuyển sinh tại một nơi.
          </p>
        </div>

        <div class="login-brand__visual" aria-hidden="true">
          <div class="login-brand__document">
            <div class="login-brand__document-head">
              <span>Hồ sơ tuyển sinh</span>
              <span class="login-brand__status">Đang xử lý</span>
            </div>
            <div class="login-brand__document-line login-brand__document-line--long" />
            <div class="login-brand__document-line" />
            <div class="login-brand__steps">
              <span class="is-active">1</span>
              <span class="is-active">2</span>
              <span>3</span>
            </div>
          </div>
          <img
            class="login-brand__hat"
            src="@/assets/graduation-hat.png"
            alt=""
          />
        </div>

        <ul class="login-brand__features" aria-label="Điểm nổi bật">
          <li v-for="feature in features" :key="feature.title">
            <span class="login-brand__feature-icon">
              <component :is="feature.icon" class="icon" aria-hidden="true" />
            </span>
            <span>
              <strong>{{ feature.title }}</strong>
              <small>{{ feature.desc }}</small>
            </span>
          </li>
        </ul>
      </aside>

      <section class="login-form-panel" aria-labelledby="login-title">
        <Card variant="elevated" padding="lg" class="login-card">
          <header class="login-card__header">
            <p class="login-card__eyebrow">Tài khoản của bạn</p>
            <h2 id="login-title">Đăng nhập</h2>
            <p>Nhập thông tin tài khoản để tiếp tục.</p>
          </header>

          <div v-if="error" class="login-error" role="alert">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
              <circle cx="12" cy="12" r="10" />
              <line x1="12" y1="8" x2="12" y2="12" />
              <line x1="12" y1="16" x2="12.01" y2="16" />
            </svg>
            <span>{{ error }}</span>
          </div>

          <form class="login-form" novalidate @submit.prevent="handleLogin">
            <Input
              v-model="username"
              type="text"
              label="Tên đăng nhập"
              placeholder="Nhập tên đăng nhập"
              :error="error && !username ? 'Vui lòng nhập tên đăng nhập' : undefined"
              :disabled="loading"
              autocomplete="username"
              icon="MailIcon"
              required
            />

            <Input
              v-model="password"
              type="password"
              label="Mật khẩu"
              placeholder="Nhập mật khẩu"
              :error="error && username && !password ? 'Vui lòng nhập mật khẩu' : undefined"
              :disabled="loading"
              autocomplete="current-password"
              icon="LockIcon"
              required
            />

            <Select
              v-if="provinceChoices.length"
              v-model="provinceCode"
              label="Tỉnh/Thành phố"
              placeholder="Chọn tỉnh/thành phố"
              :options="provinceOptions"
              :error="error && !provinceCode ? 'Vui lòng chọn tỉnh/thành phố' : undefined"
              :disabled="loading"
              :required="true"
            />

            <div class="login-form__options">
              <label class="login-form__remember">
                <input v-model="rememberLogin" type="checkbox" />
                <span class="login-form__check" aria-hidden="true">
                  <CheckIcon class="icon" />
                </span>
                <span>Ghi nhớ đăng nhập</span>
              </label>
              <a href="/forgot-password" class="login-form__forgot">Quên mật khẩu?</a>
            </div>

            <Button
              native-type="submit"
              variant="primary"
              size="lg"
              full-width
              :loading="loading"
              class="login-form__submit"
            >
              Đăng nhập
            </Button>

            <p class="login-form__register">
              Học sinh chưa có tài khoản?
              <RouterLink to="/register" class="login-form__mode">Đăng ký tài khoản học sinh</RouterLink>
            </p>
          </form>
        </Card>

        <footer class="login-form-panel__footer">
          <p>© 2026 Tuyensinh123</p>
          <nav aria-label="Liên kết hỗ trợ">
            <a href="/privacy">Chính sách bảo mật</a>
            <a href="/terms">Điều khoản</a>
            <a href="/support">Hỗ trợ</a>
          </nav>
        </footer>
      </section>
    </section>
  </main>
</template>

<style scoped>
.login-page {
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

.login-shell {
  width: min(1120px, 100%);
  min-height: 660px;
  display: grid;
  grid-template-columns: minmax(0, 1.12fr) minmax(380px, 0.88fr);
  overflow: hidden;
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-2xl);
  background: var(--color-neutral-0);
  box-shadow: var(--shadow-xl);
}

.login-brand {
  min-width: 0;
  display: flex;
  flex-direction: column;
  padding: var(--space-8);
  background: var(--color-neutral-900);
  color: var(--color-neutral-0);
}

.login-brand__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
}

.login-brand__mark {
  display: inline-flex;
  align-items: center;
  gap: var(--space-3);
  color: var(--color-neutral-0);
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
}

.login-brand__mark-icon {
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  border-radius: var(--radius-lg);
  background: var(--color-brand-500);
  color: var(--color-neutral-950);
}

.login-brand__mark-icon svg {
  width: 24px;
  height: 24px;
}

.login-brand__badge {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  min-height: 36px;
  padding: 0 var(--space-3);
  border: 1px solid var(--color-neutral-700);
  border-radius: var(--radius-full);
  color: var(--color-neutral-300);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
}

.login-brand__badge .icon {
  width: 16px;
  height: 16px;
  color: var(--color-brand-400);
}

.login-brand__copy {
  max-width: 520px;
  margin-top: var(--space-12);
}

.login-brand__eyebrow,
.login-card__eyebrow {
  margin: 0 0 var(--space-2);
  color: var(--color-brand-400);
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.login-brand__copy h1 {
  max-width: 520px;
  margin: 0;
  color: var(--color-neutral-0);
  font-size: clamp(36px, 4vw, 52px);
  line-height: 1.06;
  letter-spacing: -0.04em;
}

.login-brand__copy h1 span {
  display: block;
  color: var(--color-brand-400);
}

.login-brand__description {
  max-width: 470px;
  margin: var(--space-5) 0 0;
  color: var(--color-neutral-300);
  font-size: var(--text-base);
  line-height: var(--leading-relaxed);
}

.login-brand__visual {
  position: relative;
  height: 150px;
  margin-top: var(--space-8);
  border: 1px solid var(--color-neutral-700);
  border-radius: var(--radius-xl);
  background: var(--color-neutral-800);
  overflow: hidden;
}

.login-brand__document {
  position: absolute;
  left: var(--space-5);
  top: 24px;
  width: 68%;
  height: 112px;
  padding: var(--space-4);
  border-radius: var(--radius-lg);
  background: var(--color-neutral-0);
  color: var(--color-neutral-900);
  box-shadow: var(--shadow-lg);
  transform: rotate(-1deg);
}

.login-brand__document-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  font-size: var(--text-xs);
  font-weight: var(--weight-bold);
}

.login-brand__status {
  padding: 4px 8px;
  border-radius: var(--radius-full);
  background: var(--color-brand-100);
  color: var(--color-brand-800);
  font-size: 10px;
}

.login-brand__document-line {
  width: 58%;
  height: 5px;
  margin-top: var(--space-3);
  border-radius: var(--radius-full);
  background: var(--color-neutral-200);
}

.login-brand__document-line--long {
  width: 82%;
  margin-top: var(--space-4);
}

.login-brand__steps {
  display: flex;
  gap: var(--space-2);
  margin-top: var(--space-4);
}

.login-brand__steps span {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  border: 1px solid var(--color-neutral-300);
  border-radius: var(--radius-full);
  color: var(--color-neutral-500);
  font-size: 10px;
  font-weight: var(--weight-bold);
}

.login-brand__steps .is-active {
  border-color: var(--color-brand-500);
  background: var(--color-brand-500);
  color: var(--color-neutral-950);
}

.login-brand__hat {
  position: absolute;
  right: var(--space-5);
  bottom: -18px;
  width: 142px;
  height: 142px;
  object-fit: contain;
  filter: drop-shadow(0 14px 16px rgba(0, 0, 0, 0.28));
  transform: rotate(8deg);
}

.login-brand__features {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-3);
  margin-top: auto;
  padding-top: var(--space-6);
  list-style: none;
}

.login-brand__features li {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  min-width: 0;
}

.login-brand__feature-icon {
  width: 34px;
  height: 34px;
  flex: 0 0 34px;
  display: grid;
  place-items: center;
  border: 1px solid var(--color-neutral-700);
  border-radius: var(--radius-lg);
  color: var(--color-brand-400);
}

.login-brand__feature-icon .icon {
  width: 17px;
  height: 17px;
}

.login-brand__features strong,
.login-brand__features small {
  display: block;
}

.login-brand__features strong {
  color: var(--color-neutral-100);
  font-size: var(--text-xs);
  line-height: 1.35;
}

.login-brand__features small {
  margin-top: 3px;
  color: var(--color-neutral-400);
  font-size: 11px;
  line-height: 1.35;
}

.login-form-panel {
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: var(--space-8);
  background: var(--color-neutral-0);
}

.login-card {
  width: 100%;
  border: 1px solid var(--color-border-primary) !important;
  box-shadow: var(--shadow-sm) !important;
}

.login-card__header {
  margin-bottom: var(--space-6);
}

.login-card__header h2 {
  margin: 0;
  color: var(--color-neutral-900);
  font-size: var(--text-3xl);
  line-height: 1.2;
}

.login-card__header > p:last-child {
  margin: var(--space-2) 0 0;
  color: var(--color-neutral-500);
  font-size: var(--text-sm);
}

.login-card__eyebrow {
  color: var(--color-brand-700);
}

.login-error {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  margin-bottom: var(--space-4);
  padding: var(--space-3);
  border: 1px solid var(--color-error-200);
  border-radius: var(--radius-lg);
  background: var(--color-error-50);
  color: var(--color-error-700);
  font-size: var(--text-sm);
  line-height: 1.45;
}

.login-error svg {
  flex: 0 0 18px;
  margin-top: 1px;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

:deep(.input-wrapper) {
  gap: var(--space-2);
}

:deep(.input__container) {
  min-height: 48px;
  border-radius: var(--radius-lg);
}

:deep(.input__container--focused) {
  border-color: var(--color-brand-500) !important;
  box-shadow: 0 0 0 3px var(--color-brand-100) !important;
}

.login-form__options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  margin-top: var(--space-1);
}

.login-form__remember {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  min-height: 44px;
  color: var(--color-neutral-700);
  cursor: pointer;
  font-size: var(--text-sm);
  user-select: none;
}

.login-form__remember input {
  position: absolute;
  width: 1px;
  height: 1px;
  opacity: 0;
}

.login-form__check {
  width: 18px;
  height: 18px;
  display: grid;
  place-items: center;
  border: 1.5px solid var(--color-neutral-300);
  border-radius: var(--radius-sm);
  color: transparent;
  background: var(--color-neutral-0);
  transition: 150ms ease;
}

.login-form__check .icon {
  width: 12px;
  height: 12px;
}

.login-form__remember input:checked + .login-form__check {
  border-color: var(--color-brand-500);
  background: var(--color-brand-500);
  color: var(--color-neutral-950);
}

.login-form__remember input:focus-visible + .login-form__check {
  box-shadow: 0 0 0 3px var(--color-brand-100);
}

.login-form__forgot {
  min-height: 44px;
  display: inline-flex;
  align-items: center;
  color: var(--color-brand-700);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
}

.login-form__forgot:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.login-form__register {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 0 var(--space-1);
  color: var(--color-neutral-500);
  font-size: var(--text-sm);
}

.login-form__mode {
  min-height: 44px;
  display: inline-flex;
  align-items: center;
  padding: 0 var(--space-1);
  color: var(--color-brand-700);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
}

.login-form__mode:hover {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.login-form__submit {
  min-height: 48px;
  margin-top: var(--space-1);
  transition: transform var(--duration-fast) var(--ease-out), background var(--duration-fast) var(--ease-out);
}

.login-form__submit:hover:not(:disabled) {
  transform: translateY(-2px);
}

.login-form-panel__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  margin-top: var(--space-5);
  color: var(--color-neutral-500);
  font-size: var(--text-xs);
}

.login-form-panel__footer nav {
  display: flex;
  gap: var(--space-4);
}

.login-form-panel__footer a {
  min-height: 44px;
  display: inline-flex;
  align-items: center;
}

.login-form-panel__footer a:hover {
  color: var(--color-brand-700);
}

@media (max-width: 900px) {
  .login-page {
    min-height: 100dvh;
    place-items: start center;
    padding: var(--space-4);
  }

  .login-shell {
    min-height: 0;
    grid-template-columns: 1fr;
  }

  .login-brand {
    min-height: 360px;
    padding: var(--space-6);
  }

  .login-brand__copy {
    margin-top: var(--space-8);
  }

  .login-brand__copy h1 {
    max-width: 620px;
    font-size: clamp(32px, 8vw, 44px);
  }

  .login-brand__visual {
    display: none;
  }

  .login-brand__features {
    margin-top: var(--space-8);
  }

  .login-form-panel {
    padding: var(--space-6);
  }
}

@media (max-width: 640px) {
  .login-page {
    padding: 0;
    background: var(--color-neutral-0);
  }

  .login-shell {
    width: 100%;
    border: 0;
    border-radius: 0;
    box-shadow: none;
  }

  .login-brand {
    min-height: 310px;
    padding: var(--space-5) var(--space-4);
  }

  .login-brand__top {
    align-items: flex-start;
  }

  .login-brand__mark-icon {
    width: 38px;
    height: 38px;
  }

  .login-brand__badge {
    max-width: 150px;
    line-height: 1.25;
  }

  .login-brand__copy {
    margin-top: var(--space-6);
  }

  .login-brand__copy h1 {
    font-size: 32px;
  }

  .login-brand__description {
    margin-top: var(--space-3);
  }

  .login-brand__features {
    grid-template-columns: 1fr 1fr 1fr;
    gap: var(--space-2);
    margin-top: var(--space-5);
  }

  .login-brand__features li {
    display: block;
  }

  .login-brand__feature-icon {
    width: 32px;
    height: 32px;
    margin-bottom: var(--space-2);
  }

  .login-brand__features small {
    display: none;
  }

  .login-form-panel {
    padding: var(--space-5) var(--space-4) var(--space-4);
  }

  .login-card {
    padding: var(--space-5) !important;
  }

  .login-card__header {
    margin-bottom: var(--space-5);
  }

  .login-card__header h2 {
    font-size: var(--text-2xl);
  }

  .login-form__options {
    align-items: flex-start;
  }

  .login-form-panel__footer {
    flex-direction: column;
    align-items: flex-start;
  }

  .login-form-panel__footer nav {
    width: 100%;
    justify-content: space-between;
  }
}

@media (prefers-reduced-motion: reduce) {
  .login-form__submit,
  .login-form__check {
    transition: none;
  }
}
</style>
