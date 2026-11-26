<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/composables/useAuth'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'
import { useToast } from '@/composables/useToast'
import { CheckIcon, ShieldCheckIcon, ChartBarIcon, GlobeAltIcon, AcademicCapIcon } from '@/components/ui/icons'

const authStore = useAuthStore()
const { error: showError, success: showSuccess } = useToast()

const username = ref('')
const password = ref('')
const error = ref('')
const loading = computed(() => authStore.loading)

const features = [
  { icon: 'ShieldCheckIcon', title: 'An toàn & Bảo mật', desc: 'Dữ liệu được mã hóa end-to-end, tuân thủ tiêu chuẩn bảo mật quốc gia' },
  { icon: 'ChartBarIcon', title: 'Quản lý minh bạch', desc: 'Theo dõi quy trình tuyển sinh công khai, minh bạch từng bước' },
  { icon: 'GlobeAltIcon', title: 'Toàn quốc gia', desc: 'Hệ thống thống nhất cho 63 tỉnh/thành phố trên toàn quốc' },
  { icon: 'AcademicCapIcon', title: 'Thân thiện học sinh', desc: 'Giao diện trực quan, dễ sử dụng cho học sinh và phụ huynh' }
]

const handleLogin = async () => {
  error.value = ''

  if (!username.value || !password.value) {
    error.value = 'Vui lòng nhập tên đăng nhập và mật khẩu'
    return
  }

  const success = await authStore.login(username.value, password.value)

  if (success) {
    showSuccess('Đăng nhập thành công', `Chào mừng ${authStore.account?.display_name || ''}!`)
  } else {
    error.value = authStore.error || 'Đăng nhập thất bại'
    showError('Đăng nhập thất bại', error.value)
  }
}

const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Enter' && !loading.value) handleLogin()
}
</script>

<template>
  <div class="login-page">
    <!-- Background decorative elements -->
    <div class="login-page__bg" aria-hidden="true">
      <div class="login-page__orb login-page__orb--1" />
      <div class="login-page__orb login-page__orb--2" />
      <div class="login-page__orb login-page__orb--3" />
      <div class="login-page__grid" />
    </div>

    <div class="login-page__container">
      <!-- Main Content Wrapper - Centers both sides as a unit -->
      <main class="login-page__main">
        <!-- Two-column Layout: Left Brand + Right Login -->
        <div class="login-page__split">

          <!-- LEFT SIDE: Brand Card + System Description -->
          <aside class="login-page__brand-side" aria-labelledby="brand-title">
            <!-- Brand Card -->
            <Card variant="elevated" padding="none" class="login-page__brand-card">
              <div class="login-page__brand-content">
                <div class="login-page__logo" aria-hidden="true">
                  <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                    <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"></path>
                  </svg>
                </div>
                <div class="login-page__brand-text">
                  <h1 id="brand-title" class="login-page__brand-name">Tuyensinh123</h1>
                  <p class="login-page__brand-tagline">Hệ thống tuyển sinh thông minh</p>
                </div>
              </div>
            </Card>

            <!-- System Description Card -->
            <Card variant="elevated" padding="none" class="login-page__features-card">
              <header class="login-page__features-header">
                <h2 class="login-page__features-title">Tại sao chọn Tuyensinh123?</h2>
                <p class="login-page__features-subtitle">Nền tảng tuyển sinh số hóa hàng đầu Việt Nam</p>
              </header>
              <ul class="login-page__features-list" role="list">
                <li v-for="feature in features" :key="feature.title" class="login-page__feature-item">
                  <div class="login-page__feature-icon" aria-hidden="true">
                    <component :is="feature.icon" class="icon" />
                  </div>
                  <div class="login-page__feature-content">
                    <h3 class="login-page__feature-title">{{ feature.title }}</h3>
                    <p class="login-page__feature-desc">{{ feature.desc }}</p>
                  </div>
                </li>
              </ul>
            </Card>
          </aside>

          <!-- RIGHT SIDE: Login Box -->
          <section class="login-page__form-side" aria-labelledby="login-title">
            <Card variant="elevated" padding="none" class="login-page__login-card">
              <header class="login-page__form-header">
                <h2 id="login-title" class="login-page__form-title">Đăng nhập hệ thống</h2>
                <p class="login-page__form-subtitle">Nhập tên đăng nhập và mật khẩu tài khoản của bạn</p>
              </header>

              <!-- Error Message -->
              <div v-if="error" class="login-page__error" role="alert">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                  <circle cx="12" cy="12" r="10"></circle>
                  <line x1="12" y1="8" x2="12" y2="12"></line>
                  <line x1="12" y1="16" x2="12.01" y2="16"></line>
                </svg>
                <span>{{ error }}</span>
              </div>

              <!-- Login Form -->
              <form @submit.prevent="handleLogin" @keydown="handleKeyDown" class="login-page__form" novalidate>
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
                  placeholder="Nhập mật khẩu của bạn"
                  :error="error && username && !password ? 'Vui lòng nhập mật khẩu' : undefined"
                  :disabled="loading"
                  autocomplete="current-password"
                  icon="LockIcon"
                  required
                />

                <div class="login-page__form-options">
                  <label class="login-page__checkbox">
                    <input type="checkbox" checked />
                    <span class="login-page__checkbox-box" aria-hidden="true">
                      <CheckIcon class="icon" style="width: 12px; height: 12px;" />
                    </span>
                    <span>Ghi nhớ đăng nhập</span>
                  </label>
                  <a href="#" class="login-page__forgot-link">Quên mật khẩu?</a>
                </div>

                <Button
                  type="submit"
                  variant="primary"
                  size="lg"
                  fullWidth
                  :loading="loading"
                  class="login-page__submit-btn"
                >
                  Đăng nhập
                  <template #icon-right>
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                      <line x1="5" y1="12" x2="19" y2="12"></line>
                      <polyline points="12 5 19 12 12 19"></polyline>
                    </svg>
                  </template>
                </Button>
              </form>
            </Card>

            <!-- Footer Links -->
            <footer class="login-page__footer">
              <p>© 2026 Tuyensinh123. Hệ thống tuyển sinh trực tuyến toàn quốc.</p>
              <div class="login-page__footer-links">
                <a href="#">Chính sách bảo mật</a>
                <a href="#">Điều khoản sử dụng</a>
                <a href="#">Liên hệ hỗ trợ</a>
              </div>
            </footer>
          </section>

        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
/* ========================================
   LOGIN PAGE - Split Layout (Brand Left | Login Right)
   Bright warm background, glassmorphism cards, static viewport
   ======================================== */

.login-page {
  position: relative;
  height: 100vh;
  height: 100dvh;
  display: flex;
  flex-direction: column;
  font-family: var(--font-text);
  /* Bright warm educational background */
  background: linear-gradient(180deg, #fefce8 0%, #fef9e7 35%, #fdf6e3 70%, #fef3c7 100%);
  overflow: hidden;
}

/* Background Decorations */
.login-page__bg {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.login-page__orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(100px);
  opacity: 0.22;
  animation: orb-float 25s ease-in-out infinite;
}

.login-page__orb--1 {
  width: 420px;
  height: 420px;
  top: -100px;
  right: -100px;
  background: linear-gradient(135deg, #fde68a, #fbbf24);
  animation-delay: 0s;
}

.login-page__orb--2 {
  width: 320px;
  height: 320px;
  bottom: -60px;
  left: -100px;
  background: linear-gradient(135deg, #fcd34d, #f59e0b);
  animation-delay: -8s;
}

.login-page__orb--3 {
  width: 220px;
  height: 220px;
  top: 25%;
  left: 3%;
  background: linear-gradient(135deg, #fef08a, #fde047);
  animation-delay: -16s;
}

@keyframes orb-float {
  0%, 100% { transform: translate(0, 0) scale(1); opacity: 0.18; }
  25% { transform: translate(30px, -20px) scale(1.05); opacity: 0.25; }
  50% { transform: translate(-20px, 20px) scale(0.95); opacity: 0.22; }
  75% { transform: translate(15px, 10px) scale(1.02); opacity: 0.24; }
}

.login-page__grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(251, 191, 36, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(251, 191, 36, 0.035) 1px, transparent 1px);
  background-size: 60px 60px;
  animation: grid-move 40s linear infinite;
}

@keyframes grid-move {
  0% { background-position: 0 0; }
  100% { background-position: 60px 60px; }
}

/* Container */
.login-page__container {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  height: 100dvh;
}

/* Main - Top-aligned with safe padding, centered horizontally */
.login-page__main {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start; /* Prevents top clipping */
  padding: var(--s-6) var(--s-4) var(--s-4); /* Extra top padding for safety */
  width: 100%;
  max-width: 1000px; /* Contains both sides */
  margin: 0 auto;
  min-height: 0;
}

/* Split Layout - Two columns centered as one unit */
.login-page__split {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--s-5);
  width: 100%;
  max-width: 960px;
  align-items: start; /* Top-align so cards align at top */
}

/* ========================================
   LEFT SIDE: Brand + Features
   ======================================== */
.login-page__brand-side {
  display: flex;
  flex-direction: column;
  gap: var(--s-3); /* Reduced gap */
  height: 100%;
  min-height: 0;
}

/* Brand Card - Compact, prominent */
.login-page__brand-card {
  background: rgba(255, 255, 255, 0.95) !important;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(251, 191, 36, 0.2) !important;
  border-radius: var(--r-2xl) !important;
  padding: var(--s-4) var(--s-5) !important; /* Reduced padding */
  box-shadow:
    0 4px 24px rgba(217, 119, 6, 0.08),
    0 1px 4px rgba(217, 119, 6, 0.05) !important;
  flex-shrink: 0;
}

.login-page__brand-content {
  display: flex;
  align-items: center;
  gap: var(--s-3); /* Reduced gap */
}

.login-page__logo {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: var(--r-xl);
  background: linear-gradient(135deg, #f59e0b, #d97706);
  color: white;
  box-shadow: 0 8px 24px rgba(217, 119, 6, 0.35);
  flex-shrink: 0;
}

.login-page__brand-text { display: flex; flex-direction: column; }
.login-page__brand-name {
  margin: 0;
  font-size: var(--t-h3); /* Reduced from h2 */
  font-weight: var(--weight-bold);
  color: #1e293b;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
.login-page__brand-tagline {
  margin: 0;
  font-size: var(--t-small); /* Reduced from base */
  color: #64748b;
  font-weight: var(--weight-medium);
}

/* Features Card - Fills remaining space */
.login-page__features-card {
  background: rgba(255, 255, 255, 0.9) !important;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(251, 191, 36, 0.18) !important;
  border-radius: var(--r-2xl) !important;
  padding: var(--s-4) var(--s-5) !important; /* Reduced padding */
  box-shadow:
    0 4px 20px rgba(217, 119, 6, 0.06),
    0 1px 3px rgba(217, 119, 6, 0.04) !important;
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.login-page__features-header {
  text-align: center;
  margin-bottom: var(--s-4); /* Reduced margin */
  flex-shrink: 0;
}

.login-page__features-title {
  margin: 0 0 var(--s-1);
  font-size: var(--t-base); /* Reduced from h3 */
  font-weight: var(--weight-bold);
  color: #1e293b;
  line-height: 1.3;
}

.login-page__features-subtitle {
  margin: 0;
  font-size: var(--t-label); /* Reduced */
  color: #64748b;
  line-height: 1.5;
}

.login-page__features-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--s-3); /* Reduced gap */
  overflow-y: auto;
  padding-right: var(--s-1);
}

.login-page__feature-item {
  display: flex;
  gap: var(--s-2-5);
  padding: var(--s-2-5);
  background: rgba(254, 252, 232, 0.6);
  border: 1px solid rgba(251, 191, 36, 0.12);
  border-radius: var(--r-lg);
  transition: all var(--duration-fast);
}

.login-page__feature-item:hover {
  background: rgba(254, 252, 232, 0.9);
  border-color: rgba(245, 158, 11, 0.25);
  transform: translateX(2px);
}

.login-page__feature-icon {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--r-md);
  background: linear-gradient(135deg, rgba(245, 158, 11, 0.15), rgba(217, 119, 6, 0.1));
  color: #d97706;
  flex-shrink: 0;
}

.login-page__feature-icon .icon { width: 18px; height: 18px; }

.login-page__feature-content { flex: 1; min-width: 0; }
.login-page__feature-title {
  margin: 0 0 2px;
  font-size: var(--t-label);
  font-weight: var(--weight-semibold);
  color: #1e293b;
  line-height: 1.4;
}
.login-page__feature-desc {
  margin: 0;
  font-size: 11px;
  color: #64748b;
  line-height: 1.4;
}

/* ========================================
   RIGHT SIDE: Login Form
   ======================================== */
.login-page__form-side {
  display: flex;
  flex-direction: column;
  gap: var(--s-3); /* Reduced gap */
  height: 100%;
  min-height: 0;
}

.login-page__login-card {
  background: rgba(255, 255, 255, 0.95) !important;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(251, 191, 36, 0.2) !important;
  border-radius: var(--r-2xl) !important;
  padding: var(--s-4) var(--s-5) !important; /* Reduced padding */
  box-shadow:
    0 4px 24px rgba(217, 119, 6, 0.08),
    0 1px 4px rgba(217, 119, 6, 0.05) !important;
  flex-shrink: 0;
}

.login-page__form-header {
  text-align: center;
  margin-bottom: var(--s-3); /* Reduced margin */
}

.login-page__form-title {
  margin: 0 0 var(--s-1);
  font-size: var(--t-base); /* Reduced from h3 */
  font-weight: var(--weight-bold);
  color: #1e293b;
  line-height: 1.3;
}

.login-page__form-subtitle {
  margin: 0;
  font-size: var(--t-label); /* Reduced */
  color: #64748b;
  line-height: 1.5;
}

/* Error */
.login-page__error {
  display: flex;
  align-items: center;
  gap: var(--s-1-5);
  padding: var(--s-2) var(--s-2-5);
  margin-bottom: var(--s-2-5);
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.2);
  border-radius: var(--r-md);
  color: #b91c1c;
  font-size: var(--t-small);
  font-weight: var(--weight-medium);
  animation: shake 0.4s ease;
}

@keyframes shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-6px); }
  75% { transform: translateX(6px); }
}

/* Form */
.login-page__form { display: flex; flex-direction: column; gap: var(--s-2-5); }

/* Input overrides */
:deep(.input-wrapper) { gap: var(--space-1); }

:deep(.input__label) {
  color: #334155 !important;
  font-weight: var(--weight-medium);
  font-size: var(--text-sm);
}

:deep(.input__required) { color: #ef4444 !important; }

:deep(.input__container) {
  background: rgba(255, 255, 255, 0.9) !important;
  backdrop-filter: blur(8px);
  border: 1.5px solid rgba(251, 191, 36, 0.25) !important;
  border-radius: var(--radius-lg);
  transition: all var(--duration-fast);
}

:deep(.input__container:hover):not(.input__container--disabled):not(.input__container--readonly) {
  border-color: rgba(245, 158, 11, 0.4) !important;
}

:deep(.input__container--focused) {
  border-color: #f59e0b !important;
  box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.2) !important;
}

:deep(.input__container--error) {
  border-color: rgba(239, 68, 68, 0.5) !important;
  box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.15) !important;
}

:deep(.input__field) {
  color: #1e293b !important;
  font-size: var(--text-base);
  padding: var(--space-3) var(--space-1);
}

:deep(.input__field::placeholder) { color: #94a3b8 !important; }

:deep(.input__icon) { color: #94a3b8 !important; }

:deep(.input__icon--leading) { border-right-color: rgba(251, 191, 36, 0.2) !important; }

:deep(.input__icon--trailing) { border-left-color: rgba(251, 191, 36, 0.2) !important; }

:deep(.input__icon--button) { color: #94a3b8 !important; }

:deep(.input__icon--button:hover) { color: #f59e0b !important; }

:deep(.input__message--error) { color: #dc2626 !important; }

:deep(.input__message--error .icon) { color: #ef4444 !important; }

:deep(.input__message--hint) { color: #64748b !important; }

.login-page__form-options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: var(--s-0-5) 0;
}

.login-page__checkbox {
  display: flex;
  align-items: center;
  gap: var(--s-1-5);
  cursor: pointer;
  font-size: var(--t-small);
  color: #334155;
  user-select: none;
}
.login-page__checkbox input { position: absolute; opacity: 0; pointer-events: none; }
.login-page__checkbox-box {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: 1.5px solid rgba(251, 191, 36, 0.3);
  border-radius: var(--r-sm);
  color: white;
  transition: all var(--duration-fast);
  background: transparent;
}
.login-page__checkbox input:checked + .login-page__checkbox-box {
  background: #f59e0b;
  border-color: #f59e0b;
}
.login-page__checkbox input:focus-visible + .login-page__checkbox-box {
  box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.2);
}

.login-page__forgot-link {
  font-size: var(--t-small);
  color: #d97706;
  font-weight: var(--weight-medium);
  transition: color var(--duration-fast);
}
.login-page__forgot-link:hover { color: #b45309; text-decoration: underline; }

.login-page__submit-btn { margin-top: var(--s-0-5); }

/* Footer */
.login-page__footer {
  margin-top: var(--s-1-5);
  padding-top: var(--s-2-5);
  text-align: center;
  color: #64748b;
  font-size: var(--t-label);
  flex-shrink: 0;
  border-top: 1px solid rgba(251, 191, 36, 0.15);
}

.login-page__footer-links {
  display: flex;
  justify-content: center;
  gap: var(--s-3);
  margin-top: var(--s-1-5);
}
.login-page__footer-links a {
  font-size: var(--t-label);
  color: #64748b;
  transition: color var(--duration-fast);
}
.login-page__footer-links a:hover { color: #d97706; }

/* Animations */
@keyframes slideUp {
  from { opacity: 0; transform: translateY(12px); }
  to { opacity: 1; transform: translateY(0); }
}

/* ========================================
   RESPONSIVE
   ======================================== */
@media (max-width: 900px) {
  .login-page__split {
    grid-template-columns: 1fr;
    max-width: 480px;
    gap: var(--s-4);
    align-items: stretch;
  }

  .login-page__brand-side {
    order: 1;
    flex: 0 0 auto;
  }

  .login-page__form-side {
    order: 2;
    flex: 0 0 auto;
  }

  .login-page__features-card {
    flex: 0 0 auto;
    max-height: 320px;
  }
}

@media (max-width: 640px) {
  .login-page__main { padding: var(--s-2) var(--s-3); }

  .login-page__brand-card { padding: var(--s-4) var(--s-5) !important; }

  .login-page__brand-content { gap: var(--s-3); }

  .login-page__logo { width: 48px; height: 48px; }

  .login-page__brand-name { font-size: var(--t-h3); }
  .login-page__brand-tagline { font-size: var(--t-small); }

  .login-page__features-card { padding: var(--s-4) var(--s-4) !important; }

  .login-page__features-title { font-size: var(--t-base); }

  .login-page__feature-item { padding: var(--s-2-5) var(--s-3); gap: var(--s-2-5); }
  .login-page__feature-icon { width: 36px; height: 36px; }
  .login-page__feature-title { font-size: var(--t-label); }
  .login-page__feature-desc { font-size: 11px; }

  .login-page__login-card { padding: var(--s-4) var(--s-5) !important; }

  .login-page__form-title { font-size: var(--t-h3); }

  .login-page__form-options { flex-direction: column; gap: var(--s-1-5); align-items: flex-start; }

  .login-page__footer-links { flex-wrap: wrap; gap: var(--s-2); }
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .login-page__orb,
  .login-page__grid,
  .login-page__feature-item {
    animation: none !important;
    transition: none !important;
  }
}
</style>