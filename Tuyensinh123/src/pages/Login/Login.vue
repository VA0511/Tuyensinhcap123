<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Card from '@/components/ui/Card.vue'
import { useToast } from '@/composables/useToast'
import { MailIcon, LockIcon, GraduationCapIcon, UsersIcon, BuildingOfficeIcon, BuildingOffice2Icon, BuildingLibraryIcon, GovernmentIcon, DocumentPlusIcon, MagnifyingGlassIcon, BellIcon } from '@/components/ui/icons'

const router = useRouter()
const { error: showError, success: showSuccess } = useToast()

const email = ref('')
const password = ref('')
const selectedRole = ref('student')
const error = ref('')
const loading = ref(false)

interface RoleConfig {
  id: string
  label: string
  description: string
  icon: string
  email: string
  bg: string
  color: string
}

const roles: RoleConfig[] = [
  { id: 'student', label: 'Học sinh', description: 'Đăng ký, tra cứu kết quả', icon: 'GraduationCapIcon', email: 'hocsinh@123.com', bg: 'var(--color-brand-100)', color: 'var(--color-brand-700)' },
  { id: 'parent', label: 'Phụ huynh', description: 'Theo dõi hồ sơ con', icon: 'UsersIcon', email: 'parent@123.com', bg: 'var(--color-success-50)', color: 'var(--color-success-700)' },
  { id: 'schooladmin', label: 'Admin trường', description: 'Quản lý tuyển sinh trường', icon: 'BuildingOfficeIcon', email: 'schooladmin@123.com', bg: 'var(--color-warning-50)', color: 'var(--color-warning-700)' },
  { id: 'departmentadmin', label: 'Admin phòng', description: 'Quản lý cấp phòng GD&ĐT', icon: 'BuildingOffice2Icon', email: 'departmentadmin@123.com', bg: 'var(--color-info-50)', color: 'var(--color-info-700)' },
  { id: 'districtadmin', label: 'Admin huyện', description: 'Quản lý cấp huyện', icon: 'BuildingLibraryIcon', email: 'districtadmin@123.com', bg: 'var(--color-error-50)', color: 'var(--color-error-700)' },
  { id: 'provinceadmin', label: 'Admin sở', description: 'Quản lý cấp sở GD&ĐT', icon: 'GovernmentIcon', email: 'provinceadmin@123.com', bg: 'var(--color-neutral-100)', color: 'var(--color-neutral-700)' }
]

const roleRoutes: Record<string, string> = {
  student: '/student/dashboard',
  parent: '/parent/dashboard',
  schooladmin: '/school-admin/dashboard',
  departmentadmin: '/department-admin/dashboard',
  districtadmin: '/district-admin/dashboard',
  provinceadmin: '/province-admin/dashboard'
}

const handleLogin = async () => {
  error.value = ''
  loading.value = true

  const role = roles.find(r => r.id === selectedRole.value)
  const validEmail = role?.email
  const validPassword = '123456'

  // Simulate API call
  await new Promise(resolve => setTimeout(resolve, 800))

  if (email.value === validEmail && password.value === validPassword) {
    showSuccess('Đăng nhập thành công', `Chào mừng ${role?.label}!`)
    setTimeout(() => router.push(roleRoutes[selectedRole.value] || '/'), 500)
  } else {
    error.value = 'Email hoặc mật khẩu không đúng!'
    showError('Đăng nhập thất bại', error.value)
  }
  loading.value = false
}

const selectRole = (roleId: string) => {
  selectedRole.value = roleId
  const role = roles.find(r => r.id === roleId)
  if (role) {
    email.value = role.email
    password.value = '123456'
  }
  error.value = ''
}

const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Enter' && !loading.value) handleLogin()
}

// Feature data for the left panel
const features = [
  {
    id: 1,
    title: 'Đăng ký trực tuyến',
    desc: 'Nộp hồ sơ tuyển sinh mọi lúc, mọi nơi chỉ với vài click',
    icon: 'DocumentPlusIcon',
    bg: 'var(--color-brand-100)',
    color: 'var(--color-brand-700)'
  },
  {
    id: 2,
    title: 'Tra cứu nhanh chóng',
    desc: 'Xem kết quả xét tuyển, thông báo nhập học tức thì',
    icon: 'MagnifyingGlassIcon',
    bg: 'var(--color-success-50)',
    color: 'var(--color-success-700)'
  },
  {
    id: 3,
    title: 'Quản lý đa cấp',
    desc: 'Hệ thống phân quyền Sở - Phòng - Huyện - Trường minh bạch',
    icon: 'BuildingOfficeIcon',
    bg: 'var(--color-warning-50)',
    color: 'var(--color-warning-700)'
  },
  {
    id: 4,
    title: 'Thông báo realtime',
    desc: 'Nhận cập nhật hồ sơ, lịch thi, chỉ tiêu qua email/SMS',
    icon: 'BellIcon',
    bg: 'var(--color-info-50)',
    color: 'var(--color-info-700)'
  }
]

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
      <!-- Brand Header -->
      <header class="login-page__header">
        <div class="login-page__brand">
          <div class="login-page__logo" aria-hidden="true">
            <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"></path>
            </svg>
          </div>
          <div class="login-page__brand-text">
            <h1 class="login-page__brand-name">Tuyensinh123</h1>
            <p class="login-page__brand-tagline">Hệ thống tuyển sinh thông minh</p>
          </div>
        </div>
      </header>

      <main class="login-page__main">
        <!-- Feature Introduction -->
        <section class="login-page__features" aria-labelledby="features-title">
          <div class="login-page__features-content">
            <h2 id="features-title" class="login-page__features-title">
              Nền tảng tuyển sinh <span class="login-page__highlight">hiện đại, minh bạch, dễ dùng</span>
            </h2>
            <p class="login-page__features-desc">
              Giải pháp toàn diện cho công tác tuyển sinh các cấp học: từ đăng ký hồ sơ,
              theo dõi tiến độ đến tra cứu kết quả - tất cả trong một nơi.
            </p>

            <ul class="login-page__features-list" role="list">
              <li v-for="feature in features" :key="feature.id" class="login-page__feature-item">
                <div class="login-page__feature-icon" :style="{ background: feature.bg, color: feature.color }" aria-hidden="true">
                  <component :is="feature.icon" class="icon" />
                </div>
                <div class="login-page__feature-text">
                  <h3 class="login-page__feature-title">{{ feature.title }}</h3>
                  <p class="login-page__feature-desc">{{ feature.desc }}</p>
                </div>
              </li>
            </ul>
          </div>
        </section>

        <!-- Login Form -->
        <section class="login-page__form-section" aria-labelledby="login-title">
          <Card variant="elevated" padding="xl" class="login-page__card">
            <header class="login-page__form-header">
              <h2 id="login-title" class="login-page__form-title">Đăng nhập hệ thống</h2>
              <p class="login-page__form-subtitle">Chọn vai trò và nhập thông tin để tiếp tục</p>
            </header>

            <!-- Role Selector -->
            <div class="login-page__role-selector">
              <label class="login-page__role-label" for="role-select">Đăng nhập với tư cách</label>
              <div class="login-page__role-grid" role="radiogroup" aria-label="Chọn vai trò đăng nhập">
                <button
                  v-for="role in roles"
                  :key="role.id"
                  type="button"
                  class="login-page__role-card"
                  :class="{ 'login-page__role-card--active': selectedRole === role.id }"
                  @click="selectRole(role.id)"
                  :aria-pressed="selectedRole === role.id"
                  :aria-describedby="`role-desc-${role.id}`"
                >
                  <div class="login-page__role-card-icon" :style="{ background: role.bg, color: role.color }" aria-hidden="true">
                    <component :is="role.icon" class="icon" />
                  </div>
                  <div class="login-page__role-card-content">
                    <span class="login-page__role-card-label">{{ role.label }}</span>
                    <span :id="`role-desc-${role.id}`" class="login-page__role-card-desc">{{ role.description }}</span>
                  </div>
                  <div v-if="selectedRole === role.id" class="login-page__role-card-check" aria-hidden="true">
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
                      <polyline points="20 6 9 17 4 12"></polyline>
                    </svg>
                  </div>
                </button>
              </div>
            </div>

            <!-- Error Message -->
            <div v-if="error" class="login-page__error" role="alert">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                <circle cx="12" cy="12" r="10"></circle>
                <line x1="12" y1="8" x2="12" y2="12"></line>
                <line x1="12" y1="16" x2="12.01" y2="16"></line>
              </svg>
              <span>{{ error }}</span>
            </div>

            <!-- Login Form -->
            <form @submit.prevent="handleLogin" @keydown="handleKeyDown" class="login-page__form" novalidate>
              <Input
                v-model="email"
                type="email"
                label="Email"
                placeholder="nhap.email@vidu.com"
                :error="error && !email ? 'Vui lòng nhập email' : undefined"
                :disabled="loading"
                autocomplete="email"
                icon="MailIcon"
                required
              />

              <Input
                v-model="password"
                type="password"
                label="Mật khẩu"
                placeholder="Nhập mật khẩu của bạn"
                :error="error && email && !password ? 'Vui lòng nhập mật khẩu' : undefined"
                :disabled="loading"
                autocomplete="current-password"
                icon="LockIcon"
                required
              />

              <div class="login-page__form-options">
                <label class="login-page__checkbox">
                  <input type="checkbox" checked />
                  <span class="login-page__checkbox-box" aria-hidden="true">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
                      <polyline points="20 6 9 17 4 12"></polyline>
                    </svg>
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
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                    <line x1="5" y1="12" x2="19" y2="12"></line>
                    <polyline points="12 5 19 12 12 19"></polyline>
                  </svg>
                </template>
              </Button>
            </form>

            <!-- Demo Credentials -->
            <div class="login-page__demo">
              <div class="login-page__demo-divider">
                <span>Thông tin demo</span>
              </div>
              <div class="login-page__demo-credentials">
                <div class="login-page__demo-item">
                  <span class="login-page__demo-label">Mật khẩu mặc định:</span>
                  <code class="login-page__demo-value">123456</code>
                </div>
                <div class="login-page__demo-item">
                  <span class="login-page__demo-label">Email theo vai trò:</span>
                  <div class="login-page__demo-emails">
                    <code v-for="role in roles" :key="role.id" class="login-page__demo-email">{{ role.email }}</code>
                  </div>
                </div>
              </div>
            </div>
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
      </main>
    </div>
  </div>
</template>

<style scoped>
/* ========================================
   LOGIN PAGE - Modern Design
   ======================================== */

.login-page {
  position: relative;
  min-height: 100vh;
  display: flex;
  font-family: var(--font-sans);
  background: var(--color-bg-primary);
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
  filter: blur(80px);
  opacity: 0.4;
  animation: orb-float 20s ease-in-out infinite;
}

.login-page__orb--1 {
  width: 400px;
  height: 400px;
  top: -100px;
  right: -100px;
  background: var(--color-brand-500);
  animation-delay: 0s;
}

.login-page__orb--2 {
  width: 300px;
  height: 300px;
  bottom: 10%;
  left: -50px;
  background: var(--color-accent-500);
  animation-delay: -7s;
}

.login-page__orb--3 {
  width: 200px;
  height: 200px;
  top: 40%;
  left: 10%;
  background: var(--color-success-500);
  animation-delay: -14s;
}

@keyframes orb-float {
  0%, 100% { transform: translate(0, 0) scale(1); }
  25% { transform: translate(30px, -30px) scale(1.05); }
  50% { transform: translate(-20px, 20px) scale(0.95); }
  75% { transform: translate(10px, 10px) scale(1.02); }
}

.login-page__grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(37, 99, 235, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(37, 99, 235, 0.03) 1px, transparent 1px);
  background-size: 60px 60px;
  animation: grid-move 20s linear infinite;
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
  width: 100%;
  min-height: 100vh;
}

/* Header */
.login-page__header {
  position: absolute;
  top: var(--space-6);
  left: var(--space-6);
  z-index: 10;
}

.login-page__brand {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.login-page__logo {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: var(--radius-xl);
  background: var(--color-brand-gradient);
  color: var(--color-text-inverse);
  box-shadow: var(--shadow-lg);
  flex-shrink: 0;
}

.login-page__brand-text { display: flex; flex-direction: column; }
.login-page__brand-name {
  margin: 0;
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  letter-spacing: -0.02em;
}
.login-page__brand-tagline {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-medium);
}

/* Main Layout */
.login-page__main {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  padding: var(--space-8) var(--space-6);
  gap: var(--space-12);
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
}

/* Features Panel */
.login-page__features {
  flex: 1;
  max-width: 560px;
  padding: var(--space-8);
  animation: slideUp var(--duration-slower) var(--ease-out);
}

.login-page__features-content { height: 100%; }

.login-page__features-title {
  margin: 0 0 var(--space-4);
  font-size: var(--text-4xl);
  font-weight: var(--weight-extrabold);
  line-height: var(--leading-tight);
  color: var(--color-text-primary);
  letter-spacing: -0.03em;
}

.login-page__highlight {
  background: var(--color-brand-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.login-page__features-desc {
  margin: 0 0 var(--space-8);
  font-size: var(--text-lg);
  line-height: var(--leading-relaxed);
  color: var(--color-text-secondary);
  max-width: 480px;
}

.login-page__features-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.login-page__feature-item {
  display: flex;
  gap: var(--space-4);
  padding: var(--space-4);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  transition: all var(--duration-base) var(--ease-out);
  animation: fadeSlideUp var(--duration-slow) var(--ease-out) both;
}

.login-page__feature-item:nth-child(1) { animation-delay: 100ms; }
.login-page__feature-item:nth-child(2) { animation-delay: 200ms; }
.login-page__feature-item:nth-child(3) { animation-delay: 300ms; }
.login-page__feature-item:nth-child(4) { animation-delay: 400ms; }

.login-page__feature-item:hover {
  transform: translateX(4px);
  border-color: var(--color-brand-300);
  box-shadow: var(--shadow-lg);
}

.login-page__feature-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
}

.login-page__feature-icon .icon { width: 24px; height: 24px; }

.login-page__feature-text { flex: 1; min-width: 0; }
.login-page__feature-title {
  margin: 0 0 var(--space-1);
  font-size: var(--text-base);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
}
.login-page__feature-desc {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  line-height: var(--leading-normal);
}

/* Form Section */
.login-page__form-section {
  flex: 0 0 440px;
  max-width: 440px;
  width: 100%;
  animation: slideUp var(--duration-slower) var(--ease-out) 100ms both;
}

.login-page__card { width: 100%; }

.login-page__form-header {
  text-align: center;
  margin-bottom: var(--space-8);
}

.login-page__form-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-2xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.login-page__form-subtitle {
  margin: 0;
  font-size: var(--text-base);
  color: var(--color-text-tertiary);
}

/* Role Selector */
.login-page__role-selector { margin-bottom: var(--space-6); }

.login-page__role-label {
  display: block;
  margin-bottom: var(--space-3);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.login-page__role-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--space-3);
}

.login-page__role-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-4);
  background: var(--color-bg-secondary);
  border: 2px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  cursor: pointer;
  transition: all var(--duration-base) var(--ease-out);
  text-align: left;
}

.login-page__role-card:hover {
  border-color: var(--color-brand-300);
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.login-page__role-card--active {
  border-color: transparent;
  background: var(--color-brand-gradient);
  color: var(--color-text-inverse);
  box-shadow: var(--shadow-lg), 0 0 0 1px var(--color-brand-500);
}

.login-page__role-card-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
  transition: all var(--duration-base);
}

.login-page__role-card-icon .icon { width: 20px; height: 20px; }

.login-page__role-card--active .login-page__role-card-icon {
  background: rgba(255, 255, 255, 0.2);
}

.login-page__role-card-content { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.login-page__role-card-label {
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: inherit;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.login-page__role-card-desc {
  font-size: var(--text-xs);
  opacity: 0.8;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.login-page__role-card-check {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: var(--color-brand-600);
  flex-shrink: 0;
}

.login-page__role-card--active .login-page__role-card-check { color: var(--color-text-inverse); }

/* Error */
.login-page__error {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-3) var(--space-4);
  margin-bottom: var(--space-5);
  background: var(--color-bg-error);
  border: 1px solid var(--color-error-100);
  border-radius: var(--radius-lg);
  color: var(--color-error-700);
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  animation: shake 0.4s ease;
}

@keyframes shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-6px); }
  75% { transform: translateX(6px); }
}

/* Form */
.login-page__form { display: flex; flex-direction: column; gap: var(--space-5); }

.login-page__form-options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: var(--space-2) 0;
}

.login-page__checkbox {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  cursor: pointer;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  user-select: none;
}
.login-page__checkbox input { position: absolute; opacity: 0; pointer-events: none; }
.login-page__checkbox-box {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 1.5px solid var(--color-border-primary);
  border-radius: var(--radius-sm);
  color: var(--color-text-inverse);
  transition: all var(--duration-fast);
}
.login-page__checkbox input:checked + .login-page__checkbox-box {
  background: var(--color-brand-600);
  border-color: var(--color-brand-600);
}
.login-page__checkbox input:focus-visible + .login-page__checkbox-box {
  box-shadow: 0 0 0 var(--focus-ring-width) var(--focus-ring-color);
}

.login-page__forgot-link {
  font-size: var(--text-sm);
  color: var(--color-brand-600);
  font-weight: var(--weight-medium);
  transition: color var(--duration-fast);
}
.login-page__forgot-link:hover { color: var(--color-brand-700); text-decoration: underline; }

.login-page__submit-btn { margin-top: var(--space-2); }

/* Demo Credentials */
.login-page__demo { margin-top: var(--space-8); padding-top: var(--space-6); border-top: 1px solid var(--color-border-primary); }

.login-page__demo-divider {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin-bottom: var(--space-4);
  color: var(--color-text-tertiary);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.login-page__demo-divider::before,
.login-page__demo-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--color-border-primary);
}

.login-page__demo-credentials { display: flex; flex-direction: column; gap: var(--space-3); }
.login-page__demo-item { display: flex; flex-direction: column; gap: var(--space-2); }
.login-page__demo-label { font-size: var(--text-xs); font-weight: var(--weight-medium); color: var(--color-text-tertiary); text-transform: uppercase; letter-spacing: 0.03em; }
.login-page__demo-value,
.login-page__demo-email {
  font-size: var(--text-sm);
  font-family: var(--font-mono);
  background: var(--color-bg-tertiary);
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-md);
  color: var(--color-text-primary);
  word-break: break-all;
}
.login-page__demo-emails { display: flex; flex-wrap: wrap; gap: var(--space-2); }

/* Footer */
.login-page__footer {
  margin-top: var(--space-8);
  padding-top: var(--space-6);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.login-page__footer-links {
  display: flex;
  justify-content: center;
  gap: var(--space-6);
  margin-top: var(--space-3);
}
.login-page__footer-links a {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  transition: color var(--duration-fast);
}
.login-page__footer-links a:hover { color: var(--color-brand-600); }

/* Responsive */
@media (max-width: 1024px) {
  .login-page__main {
    flex-direction: column;
    gap: var(--space-8);
    max-width: 520px;
    padding: var(--space-6) var(--space-4);
  }

  .login-page__features {
    max-width: 100%;
    text-align: center;
    padding: 0;
  }

  .login-page__features-title { font-size: var(--text-3xl); }
  .login-page__features-desc { max-width: 100%; }
  .login-page__feature-item { text-align: left; }

  .login-page__form-section { max-width: 100%; }

  .login-page__header { position: static; margin-bottom: var(--space-4); }
}

@media (max-width: 640px) {
  .login-page__main { padding: var(--space-4); }

  .login-page__features-title { font-size: var(--text-2xl); }
  .login-page__features-desc { font-size: var(--text-base); }

  .login-page__role-grid { grid-template-columns: 1fr; }

  .login-page__form-options { flex-direction: column; gap: var(--space-3); align-items: flex-start; }

  .login-page__demo-emails { flex-direction: column; }
}
</style>