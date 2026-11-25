<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription">
    <template v-if="route.name === 'parent-dashboard'">
      <section class="parent-dashboard__hero" aria-labelledby="parent-welcome-title">
        <Card variant="elevated" padding="lg" class="parent-dashboard__welcome-card">
          <div class="parent-dashboard__welcome-content">
            <Badge variant="brand" size="sm" class="parent-dashboard__badge">PHỤ HUYNH</Badge>
            <h1 id="parent-welcome-title" class="parent-dashboard__welcome-title">Xin chào, Nguyễn Văn B</h1>
            <p class="parent-dashboard__welcome-description">
              Con: <strong>Nguyễn Văn A</strong> • Lớp 9A1 • THCS Lê Lợi
            </p>
            <div class="parent-dashboard__actions">
              <Button variant="primary" size="lg" icon="DocumentPlusIcon" @click="router.push('/parent/admission')">
                Đăng ký cho con
              </Button>
              <Button variant="outline" size="lg" icon="MagnifyingGlassIcon" @click="router.push('/parent/result')">
                Tra cứu kết quả
              </Button>
            </div>
          </div>

          <div class="parent-dashboard__stats" role="list" aria-label="Thống kê tuyển sinh">
            <div v-for="stat in quickStats" :key="stat.label" class="parent-dashboard__stat" role="listitem">
              <div class="parent-dashboard__stat-icon" :style="{ background: stat.bg, color: stat.color }">
                <component :is="stat.icon" class="icon" aria-hidden="true" />
              </div>
              <div>
                <p class="parent-dashboard__stat-value">{{ stat.value }}</p>
                <p class="parent-dashboard__stat-label">{{ stat.label }}</p>
              </div>
            </div>
          </div>
        </Card>
      </section>

      <div class="parent-dashboard__grid">
        <section class="parent-dashboard__section" aria-labelledby="applications-title">
          <div class="parent-dashboard__section-header">
            <h2 id="applications-title" class="parent-dashboard__section-title">Hồ sơ của con</h2>
            <Button variant="ghost" size="sm" @click="router.push('/parent/applications')">Xem tất cả</Button>
          </div>
          <Card variant="elevated" padding="none">
            <div class="parent-dashboard__applications">
              <article v-for="app in applications" :key="app.id" class="parent-dashboard__application">
                <div class="parent-dashboard__application-main">
                  <Badge :variant="app.statusVariant" size="sm" :dot="true">{{ app.status }}</Badge>
                  <h3>{{ app.school }}</h3>
                  <p>Nguyện vọng {{ app.wish }} • Nộp ngày {{ app.submitted }}</p>
                </div>
                <Button variant="ghost" size="sm" @click="viewApplication(app.id)">Chi tiết</Button>
              </article>
            </div>
          </Card>
        </section>

        <section class="parent-dashboard__section" aria-labelledby="notifications-title">
          <div class="parent-dashboard__section-header">
            <h2 id="notifications-title" class="parent-dashboard__section-title">Thông báo mới</h2>
            <Button variant="ghost" size="sm" @click="router.push('/parent/notifications')">Xem tất cả</Button>
          </div>
          <Card variant="elevated" padding="none">
            <div class="parent-dashboard__notifications">
              <button
                v-for="notification in notifications"
                :key="notification.id"
                type="button"
                class="parent-dashboard__notification"
                :class="{ 'parent-dashboard__notification--unread': !notification.read }"
                @click="markRead(notification.id)"
              >
                <div class="parent-dashboard__notification-icon">
                  <BellIcon class="icon" aria-hidden="true" />
                </div>
                <div>
                  <h3>{{ notification.title }}</h3>
                  <p>{{ notification.message }}</p>
                  <time>{{ notification.time }}</time>
                </div>
              </button>
            </div>
          </Card>
        </section>
      </div>
    </template>

    <section v-else class="parent-page">
      <template v-if="route.name === 'parent-profile'">
        <div class="parent-page__grid">
          <Card variant="elevated" padding="lg" class="parent-profile__card">
            <Avatar :name="child.name" size="xl" status="online" />
            <h2>{{ child.name }}</h2>
            <p>{{ child.code }}</p>
            <dl class="parent-profile__info">
              <div><dt>Ngày sinh</dt><dd>{{ child.dob }}</dd></div>
              <div><dt>Giới tính</dt><dd>{{ child.gender }}</dd></div>
              <div><dt>Trường</dt><dd>{{ child.school }}</dd></div>
              <div><dt>Lớp</dt><dd>{{ child.className }}</dd></div>
              <div><dt>Phụ huynh</dt><dd>{{ child.parent }}</dd></div>
              <div><dt>Liên hệ</dt><dd>{{ child.phone }}</dd></div>
            </dl>
            <Button variant="primary" icon="UserCircleIcon" @click="editingProfile = true">Cập nhật hồ sơ</Button>
          </Card>
          <Card variant="outlined" padding="lg">
            <h2 class="parent-page__title">Tiến trình tuyển sinh</h2>
            <div class="parent-profile__timeline">
              <div v-for="step in profileSteps" :key="step.title" class="parent-profile__step">
                <span :class="{ 'parent-profile__step--done': step.done }"></span>
                <div><h3>{{ step.title }}</h3><p>{{ step.detail }}</p></div>
              </div>
            </div>
          </Card>
        </div>
      </template>

      <template v-else-if="route.name === 'parent-result'">
        <Card variant="elevated" padding="lg" class="parent-result">
          <Badge variant="success" size="md" :dot="true">Kết quả chính thức</Badge>
          <h2>Nguyễn Văn A trúng tuyển</h2>
          <p class="parent-result__school">THPT Chuyên Phan Bội Châu</p>
          <dl class="parent-result__details">
            <div><dt>Mã hồ sơ</dt><dd>HS-2026-001</dd></div>
            <div><dt>Nguyện vọng</dt><dd>Nguyện vọng 1</dd></div>
            <div><dt>Điểm xét tuyển</dt><dd>32.5</dd></div>
            <div><dt>Trạng thái</dt><dd>Trúng tuyển</dd></div>
          </dl>
          <Button variant="primary" icon="DocumentListIcon" @click="downloadResult">Tải giấy báo trúng tuyển</Button>
        </Card>
      </template>

      <template v-else-if="route.name === 'parent-notifications'">
        <Card variant="elevated" padding="none">
          <div class="parent-list">
            <button v-for="notification in notifications" :key="notification.id" type="button" class="parent-list__item" @click="markRead(notification.id)">
              <div class="parent-list__icon"><BellIcon class="icon" aria-hidden="true" /></div>
              <div class="parent-list__content">
                <h3>{{ notification.title }}</h3>
                <p>{{ notification.message }}</p>
              </div>
              <div class="parent-list__meta">
                <Badge v-if="!notification.read" variant="brand" size="xs">Mới</Badge>
                <time>{{ notification.time }}</time>
              </div>
            </button>
          </div>
        </Card>
      </template>

      <template v-else-if="route.name === 'parent-help'">
        <Card variant="elevated" padding="lg">
          <h2 class="parent-page__title">Câu hỏi thường gặp</h2>
          <div class="parent-faq">
            <details v-for="faq in faqs" :key="faq.question">
              <summary>{{ faq.question }}</summary>
              <p>{{ faq.answer }}</p>
            </details>
          </div>
        </Card>
      </template>

      <template v-else-if="route.name === 'parent-contact'">
        <Card variant="elevated" padding="lg" class="parent-contact">
          <div>
            <h2 class="parent-page__title">Gửi yêu cầu hỗ trợ</h2>
            <p>Vui lòng mô tả vấn đề để cán bộ tuyển sinh hỗ trợ nhanh nhất.</p>
          </div>
          <form class="parent-contact__form" @submit.prevent="submitSupport">
            <label>Chủ đề<input v-model="supportSubject" type="text" required placeholder="Ví dụ: Bổ sung giấy tờ" /></label>
            <label>Nội dung<textarea v-model="supportMessage" required rows="5" placeholder="Mô tả vấn đề của bạn"></textarea></label>
            <Button native-type="submit" variant="primary" icon="EnvelopeIcon">Gửi yêu cầu</Button>
          </form>
        </Card>
      </template>

      <template v-else>
        <div class="parent-page__toolbar">
          <div class="parent-page__search">
            <MagnifyingGlassIcon class="icon" aria-hidden="true" />
            <input v-model="applicationSearch" type="search" placeholder="Tìm theo mã hồ sơ hoặc tên trường" aria-label="Tìm kiếm hồ sơ" />
          </div>
          <Button variant="primary" icon="DocumentPlusIcon" @click="router.push('/parent/admission')">Đăng ký mới</Button>
        </div>
        <div class="parent-page__stats">
          <div v-for="stat in quickStats" :key="stat.label" class="parent-page__stat">
            <span>{{ stat.label }}</span><strong>{{ stat.value }}</strong>
          </div>
        </div>
        <Card variant="elevated" padding="none">
          <div class="parent-list">
            <article v-for="app in filteredApplications" :key="app.id" class="parent-list__item">
              <div class="parent-list__icon"><DocumentListIcon class="icon" aria-hidden="true" /></div>
              <div class="parent-list__content">
                <h3>{{ app.school }}</h3>
                <p>{{ app.id }} • Nguyện vọng {{ app.wish }} • Nộp {{ app.submitted }}</p>
              </div>
              <div class="parent-list__meta">
                <Badge :variant="app.statusVariant" size="sm" :dot="true">{{ app.status }}</Badge>
                <Button variant="ghost" size="sm" @click="viewApplication(app.id)">Chi tiết</Button>
              </div>
            </article>
          </div>
        </Card>
      </template>
    </section>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Avatar from '@/components/ui/Avatar.vue'
import {
  BellIcon,
  DocumentPlusIcon,
  DocumentListIcon,
  MagnifyingGlassIcon,
  AwardIcon,
  ClockIcon,
  ShieldCheckIcon,
  UserCircleIcon,
  EnvelopeIcon
} from '@/components/ui/icons'

const route = useRoute()
const router = useRouter()
const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi hồ sơ tuyển sinh của con.'))

const applications = ref([
  { id: 'HS-2026-001', school: 'THPT Chuyên Phan Bội Châu', wish: 1, submitted: '20/05/2026', status: 'Chờ duyệt', statusVariant: 'warning' as const },
  { id: 'HS-2026-002', school: 'THPT Hà Nội - Amsterdam', wish: 2, submitted: '18/05/2026', status: 'Đã duyệt', statusVariant: 'success' as const }
])
const applicationSearch = ref('')
const filteredApplications = computed(() => {
  const query = applicationSearch.value.trim().toLowerCase()
  if (!query) return applications.value
  return applications.value.filter(app => `${app.id} ${app.school} ${app.status}`.toLowerCase().includes(query))
})

const notifications = ref([
  { id: 1, title: 'Kết quả tuyển sinh', message: 'Nguyễn Văn A trúng tuyển THPT Chuyên Phan Bội Châu.', time: '2 giờ trước', read: false },
  { id: 2, title: 'Hồ sơ được duyệt', message: 'Hồ sơ HS-2026-002 đã được Phòng GD&ĐT duyệt.', time: '1 ngày trước', read: false },
  { id: 3, title: 'Thông báo nhập học', message: 'Thông báo nhập học năm học 2026-2027 đã được phát hành.', time: '3 ngày trước', read: true }
])

const quickStats = [
  { label: 'Hồ sơ đã nộp', value: 2, icon: DocumentListIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Trúng tuyển', value: 1, icon: AwardIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Đang xử lý', value: 1, icon: ClockIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' },
  { label: 'Thông báo mới', value: 2, icon: BellIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' }
]

const child = {
  name: 'Nguyễn Văn A',
  code: 'HS12345',
  dob: '12/05/2011',
  gender: 'Nam',
  school: 'THCS Lê Lợi',
  className: '9A1',
  parent: 'Nguyễn Văn B',
  phone: '09xx xxx xxx'
}

const profileSteps = [
  { title: 'Hoàn tất hồ sơ', detail: 'Thông tin học sinh đã được xác nhận.', done: true },
  { title: 'Nộp nguyện vọng', detail: 'Đã nộp 2 hồ sơ đăng ký.', done: true },
  { title: 'Chờ xét tuyển', detail: 'Phòng GD&ĐT đang xử lý hồ sơ.', done: true },
  { title: 'Nhập học', detail: 'Chờ xác nhận nhập học chính thức.', done: false }
]

const faqs = [
  { question: 'Cách bổ sung hồ sơ tuyển sinh?', answer: 'Mở Hồ sơ đã nộp, chọn hồ sơ cần bổ sung và tải tài liệu theo danh sách yêu cầu.' },
  { question: 'Khi nào công bố kết quả?', answer: 'Kết quả được công bố trên mục Tra cứu kết quả sau khi Phòng GD&ĐT hoàn tất xét tuyển.' },
  { question: 'Có thể thay đổi nguyện vọng sau khi nộp?', answer: 'Việc thay đổi phụ thuộc thời hạn điều chỉnh của kỳ tuyển sinh. Vui lòng liên hệ trường hoặc Phòng GD&ĐT.' }
]

const editingProfile = ref(false)
const supportSubject = ref('')
const supportMessage = ref('')

const markRead = (id: number) => {
  const item = notifications.value.find(notification => notification.id === id)
  if (item) item.read = true
}

const viewApplication = (id: string) => {
  router.push('/parent/applications')
}

const downloadResult = () => {
  window.print()
}

const submitSupport = () => {
  supportSubject.value = ''
  supportMessage.value = ''
  window.alert('Yêu cầu hỗ trợ đã được gửi.')
}
</script>

<style scoped>
.parent-dashboard__hero { margin-bottom: var(--space-6); }
.parent-dashboard__welcome-card { position: relative; overflow: hidden; }
.parent-dashboard__welcome-card::before {
  content: '';
  position: absolute;
  top: -60%;
  right: -35%;
  width: 90%;
  height: 140%;
  background: radial-gradient(ellipse, rgba(245, 158, 11, 0.12) 0%, transparent 68%);
  pointer-events: none;
}
.parent-dashboard__welcome-content { position: relative; z-index: 1; max-width: 680px; }
.parent-dashboard__badge { margin-bottom: var(--space-3); }
.parent-dashboard__welcome-title { margin: 0 0 var(--space-2); font-size: 28px; line-height: 1.25; letter-spacing: -0.02em; color: var(--color-text-primary); }
.parent-dashboard__welcome-description { margin: 0; color: var(--color-text-secondary); line-height: var(--leading-relaxed); }
.parent-dashboard__actions { display: flex; flex-wrap: wrap; gap: var(--space-3); margin-top: var(--space-5); }
.parent-dashboard__stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--space-4); margin-top: var(--space-6); padding-top: var(--space-6); border-top: 1px solid var(--color-border-primary); position: relative; z-index: 1; }
.parent-dashboard__stat { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-3); background: var(--color-bg-secondary); border: 1px solid var(--color-border-primary); border-radius: var(--radius-xl); }
.parent-dashboard__stat-icon { display: grid; place-items: center; width: 44px; height: 44px; border-radius: var(--radius-lg); flex-shrink: 0; }
.parent-dashboard__stat-icon .icon { width: 22px; height: 22px; }
.parent-dashboard__stat-value { margin: 0; font-size: var(--text-xl); font-weight: var(--weight-bold); color: var(--color-text-primary); }
.parent-dashboard__stat-label { margin: 2px 0 0; font-size: var(--text-xs); color: var(--color-text-secondary); }
.parent-dashboard__grid { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(320px, 0.85fr); gap: var(--space-6); }
.parent-dashboard__section { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }
.parent-dashboard__section-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: var(--space-4); }
.parent-dashboard__section-title { margin: 0; font-size: var(--text-lg); color: var(--color-text-primary); }
.parent-dashboard__applications { padding: var(--space-2); }
.parent-dashboard__application { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); border-radius: var(--radius-lg); transition: background var(--duration-fast); }
.parent-dashboard__application:hover { background: var(--color-bg-tertiary); }
.parent-dashboard__application h3 { margin: var(--space-2) 0 var(--space-1); font-size: var(--text-base); color: var(--color-text-primary); }
.parent-dashboard__application p { margin: 0; font-size: var(--text-sm); color: var(--color-text-secondary); }
.parent-dashboard__notifications { padding: var(--space-2); }
.parent-dashboard__notification { display: grid; grid-template-columns: 40px minmax(0, 1fr); gap: var(--space-3); width: 100%; padding: var(--space-4); text-align: left; border: 0; border-left: 3px solid transparent; border-radius: var(--radius-lg); background: transparent; cursor: pointer; }
.parent-dashboard__notification:hover { background: var(--color-bg-tertiary); }
.parent-dashboard__notification--unread { border-left-color: var(--color-brand-500); background: var(--color-brand-50); }
.parent-dashboard__notification-icon { display: grid; place-items: center; width: 40px; height: 40px; border-radius: var(--radius-lg); background: var(--color-brand-100); color: var(--color-brand-700); }
.parent-dashboard__notification-icon .icon { width: 20px; height: 20px; }
.parent-dashboard__notification h3 { margin: 0 0 var(--space-1); font-size: var(--text-sm); color: var(--color-text-primary); }
.parent-dashboard__notification p { margin: 0 0 var(--space-1); font-size: var(--text-sm); color: var(--color-text-secondary); }
.parent-dashboard__notification time { font-size: var(--text-xs); color: var(--color-text-tertiary); }
.parent-page { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }
.parent-page__grid { display: grid; grid-template-columns: minmax(280px, 0.75fr) minmax(0, 1.25fr); gap: var(--space-6); }
.parent-page__title { margin: 0 0 var(--space-5); font-size: var(--text-lg); color: var(--color-text-primary); }
.parent-profile__card { text-align: left; }
.parent-profile__card h2 { margin: var(--space-3) 0 var(--space-1); }
.parent-profile__card > p { margin: 0 0 var(--space-5); color: var(--color-text-secondary); }
.parent-profile__info { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); margin: 0 0 var(--space-5); text-align: left; }
.parent-profile__info div { padding: var(--space-3); border-radius: var(--radius-lg); background: var(--color-bg-secondary); }
.parent-profile__info dt { font-size: var(--text-xs); color: var(--color-text-tertiary); }
.parent-profile__info dd { margin: var(--space-1) 0 0; font-size: var(--text-sm); color: var(--color-text-primary); }
.parent-profile__timeline { display: flex; flex-direction: column; gap: var(--space-5); }
.parent-profile__step { display: grid; grid-template-columns: 12px minmax(0, 1fr); gap: var(--space-3); }
.parent-profile__step > span { width: 10px; height: 10px; margin-top: 5px; border-radius: 50%; background: var(--color-border-secondary); }
.parent-profile__step > span.parent-profile__step--done { background: var(--color-success-500); box-shadow: 0 0 0 4px var(--color-success-100); }
.parent-profile__step h3 { margin: 0; font-size: var(--text-sm); }
.parent-profile__step p { margin: var(--space-1) 0 0; font-size: var(--text-sm); color: var(--color-text-secondary); }
.parent-result { max-width: 720px; }
.parent-result h2 { margin: var(--space-5) 0 var(--space-2); font-size: var(--text-2xl); }
.parent-result__school { margin: 0 0 var(--space-5); color: var(--color-brand-700); font-size: var(--text-lg); font-weight: var(--weight-bold); }
.parent-result__details { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); margin: 0 0 var(--space-5); }
.parent-result__details div { padding: var(--space-4); border-radius: var(--radius-lg); background: var(--color-bg-secondary); }
.parent-result__details dt { font-size: var(--text-xs); color: var(--color-text-tertiary); }
.parent-result__details dd { margin: var(--space-1) 0 0; font-weight: var(--weight-semibold); }
.parent-page__toolbar { display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); margin-bottom: var(--space-5); }
.parent-page__search { display: flex; align-items: center; gap: var(--space-2); width: min(480px, 100%); min-height: 44px; padding: 0 var(--space-3); border: 1px solid var(--color-border-primary); border-radius: var(--radius-lg); background: var(--color-bg-secondary); }
.parent-page__search:focus-within { border-color: var(--color-brand-500); box-shadow: 0 0 0 3px var(--color-brand-100); }
.parent-page__search .icon { width: 18px; height: 18px; }
.parent-page__search input { width: 100%; border: 0; outline: 0; background: transparent; color: var(--color-text-primary); }
.parent-page__stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--space-4); margin-bottom: var(--space-5); }
.parent-page__stat { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-4); border: 1px solid var(--color-border-primary); border-radius: var(--radius-xl); background: var(--color-bg-secondary); }
.parent-page__stat span { font-size: var(--text-xs); color: var(--color-text-secondary); }
.parent-page__stat strong { font-size: var(--text-xl); }
.parent-list { overflow: hidden; }
.parent-list__item { display: grid; grid-template-columns: 44px minmax(0, 1fr) auto; align-items: center; gap: var(--space-3); width: 100%; min-height: 84px; padding: var(--space-4) var(--space-5); border: 0; border-bottom: 1px solid var(--color-border-primary); border-radius: 0; background: var(--color-bg-secondary); text-align: left; cursor: default; }
button.parent-list__item { cursor: pointer; }
.parent-list__item:last-child { border-bottom: 0; }
.parent-list__item:hover { background: var(--color-bg-tertiary); }
.parent-list__icon { display: grid; place-items: center; width: 44px; height: 44px; border-radius: var(--radius-lg); background: var(--color-brand-100); color: var(--color-brand-700); }
.parent-list__icon .icon { width: 22px; height: 22px; }
.parent-list__content h3 { margin: 0 0 var(--space-1); font-size: var(--text-sm); }
.parent-list__content p { margin: 0; font-size: var(--text-sm); color: var(--color-text-secondary); }
.parent-list__meta { display: flex; align-items: center; gap: var(--space-3); }
.parent-list__meta time { font-size: var(--text-xs); color: var(--color-text-tertiary); }
.parent-faq details { border-bottom: 1px solid var(--color-border-primary); }
.parent-faq summary { min-height: 56px; display: flex; align-items: center; cursor: pointer; font-weight: var(--weight-semibold); }
.parent-faq details p { margin: 0; padding: 0 0 var(--space-4); color: var(--color-text-secondary); line-height: var(--leading-relaxed); }
.parent-contact { display: grid; grid-template-columns: minmax(220px, 0.7fr) minmax(300px, 1.3fr); gap: var(--space-6); }
.parent-contact p { color: var(--color-text-secondary); }
.parent-contact__form { display: flex; flex-direction: column; gap: var(--space-4); }
.parent-contact__form label { display: flex; flex-direction: column; gap: var(--space-2); font-size: var(--text-sm); font-weight: var(--weight-semibold); }
.parent-contact__form input,
.parent-contact__form textarea { width: 100%; padding: var(--space-3) var(--space-4); border: 1px solid var(--color-border-primary); border-radius: var(--radius-lg); background: var(--color-bg-secondary); color: var(--color-text-primary); outline: 0; font-family: inherit; }
.parent-contact__form input:focus,
.parent-contact__form textarea:focus { border-color: var(--color-brand-500); box-shadow: 0 0 0 3px var(--color-brand-100); }
@keyframes fadeSlideUp { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
@media (max-width: 1024px) {
  .parent-dashboard__stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .parent-dashboard__grid, .parent-page__grid { grid-template-columns: 1fr; }
  .parent-page__stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .parent-dashboard__stats, .parent-page__stats, .parent-profile__info, .parent-result__details { grid-template-columns: 1fr; }
  .parent-dashboard__actions, .parent-page__toolbar { flex-direction: column; align-items: stretch; }
  .parent-dashboard__actions :deep(.btn), .parent-page__toolbar :deep(.btn) { width: 100%; }
  .parent-page__search { width: 100%; }
  .parent-list__item { grid-template-columns: 44px minmax(0, 1fr); }
  .parent-list__meta { grid-column: 2; justify-content: flex-start; flex-wrap: wrap; }
  .parent-contact { grid-template-columns: 1fr; }
}
</style>
