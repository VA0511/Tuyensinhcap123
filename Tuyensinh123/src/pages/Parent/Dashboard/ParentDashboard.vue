<template>
  <PageLayout :title="pageTitle" :subtitle="pageDescription" :user-name="parentName">
    <Alert v-if="loadError" type="error" title="Không tải được dữ liệu">{{ loadError }}</Alert>
    <p v-else-if="loading" class="parent-empty-state" role="status">Đang tải thông tin học sinh...</p>
    <template v-else>
      <div v-if="children.length > 1" class="parent-child-picker">
        <label for="parent-child-select">Học sinh</label>
        <select id="parent-child-select" v-model="selectedChildId" @change="loadChildData(selectedChildId)">
          <option v-for="child in children" :key="child.id" :value="child.id">{{ child.full_name }}</option>
        </select>
      </div>
      <Alert v-if="!children.length" type="info" title="Chưa có học sinh liên kết">
        Tài khoản này chưa được liên kết với hồ sơ học sinh. Vui lòng liên hệ đơn vị tuyển sinh.
      </Alert>
      <template v-else>
    <template v-if="route.name === 'parent-dashboard'">
      <section class="parent-dashboard__hero" aria-labelledby="parent-welcome-title">
        <Card variant="elevated" padding="lg" class="parent-dashboard__welcome-card">
          <div class="parent-dashboard__welcome-content">
            <Badge variant="brand" size="sm" class="parent-dashboard__badge">PHỤ HUYNH</Badge>
            <h1 id="parent-welcome-title" class="parent-dashboard__welcome-title">Xin chào, {{ parentName }}</h1>
            <p class="parent-dashboard__welcome-description">
              Học sinh: <strong>{{ childDisplay?.full_name }}</strong>
              <span v-if="childDisplay?.class_name"> • {{ childDisplay.class_name }}</span>
              <span v-if="childDisplay?.school_name"> • {{ childDisplay.school_name }}</span>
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
              <article v-for="app in applications.slice(0, 4)" :key="app.applicationId" class="parent-dashboard__application">
                <div class="parent-dashboard__application-main">
                  <Badge :variant="app.statusVariant" size="sm" :dot="true">{{ app.status }}</Badge>
                  <h3>{{ app.examName }}</h3>
                  <p>{{ app.id }} • {{ app.choicesSummary }} • Nộp ngày {{ app.submitted }}</p>
                </div>
                <Button variant="ghost" size="sm" @click="router.push('/parent/applications')">Hồ sơ</Button>
              </article>
              <p v-if="!applications.length" class="parent-empty-state">Chưa có hồ sơ tuyển sinh.</p>
            </div>
          </Card>
        </section>

        <section class="parent-dashboard__section" aria-labelledby="results-title">
          <div class="parent-dashboard__section-header">
            <h2 id="results-title" class="parent-dashboard__section-title">Kết quả tuyển sinh</h2>
            <Button variant="ghost" size="sm" @click="router.push('/parent/result')">Xem kết quả</Button>
          </div>
          <Card variant="elevated" padding="none">
            <div class="parent-dashboard__applications">
              <article v-for="result in results.slice(0, 3)" :key="result.application_id" class="parent-dashboard__application">
                <div class="parent-dashboard__application-main">
                  <Badge variant="success" size="sm" :dot="true">Đã công bố</Badge>
                  <h3>{{ result.admitted_school_name || result.result_code }}</h3>
                  <p>{{ result.application_no }} • {{ result.exam_name }}</p>
                </div>
                <strong v-if="result.total_score != null">{{ result.total_score }}</strong>
              </article>
              <p v-if="!results.length" class="parent-empty-state">Chưa có kết quả được công bố.</p>
            </div>
          </Card>
        </section>
      </div>
    </template>

    <section v-else class="parent-page">
      <template v-if="route.name === 'parent-profile'">
        <div class="parent-page__grid">
          <Card variant="elevated" padding="lg" class="parent-profile__card">
            <Avatar :name="childDisplay?.full_name || ''" size="xl" />
            <h2>{{ childDisplay?.full_name }}</h2>
            <p>{{ childDisplay?.student_code }}</p>
            <dl class="parent-profile__info">
              <div><dt>Ngày sinh</dt><dd>{{ formatDate(childDisplay?.date_of_birth) }}</dd></div>
              <div><dt>Giới tính</dt><dd>{{ childDisplay?.gender || '—' }}</dd></div>
              <div><dt>Trường</dt><dd>{{ childDisplay?.school_name || '—' }}</dd></div>
              <div><dt>Lớp</dt><dd>{{ childDisplay?.class_name || '—' }}</dd></div>
              <div><dt>Phụ huynh</dt><dd>{{ childDisplay?.guardian?.full_name || '—' }}</dd></div>
              <div><dt>Liên hệ</dt><dd>{{ childDisplay?.guardian?.phone || childDisplay?.guardian?.email || '—' }}</dd></div>
            </dl>
          </Card>
          <Card variant="outlined" padding="lg">
            <h2 class="parent-page__title">Tiến trình tuyển sinh</h2>
            <div class="parent-profile__timeline">
              <div v-for="app in applications" :key="app.applicationId" class="parent-profile__step">
                <span :class="{ 'parent-profile__step--done': app.status === 'Đã duyệt' }"></span>
                <div><h3>{{ app.examName }}</h3><p>{{ app.status }} • {{ app.id }}</p></div>
              </div>
              <p v-if="!applications.length" class="parent-empty-state">Chưa có hồ sơ tuyển sinh.</p>
            </div>
          </Card>
        </div>
      </template>

      <template v-else-if="route.name === 'parent-result'">
        <div class="parent-results">
          <Card v-for="result in results" :key="result.application_id" variant="elevated" padding="lg" class="parent-result">
            <Badge variant="success" size="md" :dot="true">Kết quả đã công bố</Badge>
            <h2>{{ childDisplay?.full_name }} · {{ result.result_code }}</h2>
            <p class="parent-result__school">{{ result.admitted_school_name || 'Chưa có trường trúng tuyển' }}</p>
            <dl class="parent-result__details">
              <div><dt>Mã hồ sơ</dt><dd>{{ result.application_no }}</dd></div>
              <div><dt>Kỳ tuyển sinh</dt><dd>{{ result.exam_name }}</dd></div>
              <div v-if="result.total_score != null"><dt>Điểm xét tuyển</dt><dd>{{ result.total_score }}</dd></div>
              <div v-if="result.admitted_program_code"><dt>Chương trình</dt><dd>{{ result.admitted_program_code }}</dd></div>
            </dl>
          </Card>
          <p v-if="!results.length" class="parent-empty-state">Chưa có kết quả được công bố cho {{ childDisplay?.full_name }}.</p>
        </div>
      </template>

      <template v-else-if="route.name === 'parent-notifications'">
        <Card variant="elevated" padding="none">
          <div class="parent-list">
            <p class="parent-empty-state">Chưa có thông báo tuyển sinh mới.</p>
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
                <h3>{{ app.examName }}</h3>
                <p>{{ app.id }} • {{ app.choicesSummary }} • Nộp {{ app.submitted }}</p>
              </div>
              <div class="parent-list__meta">
                <Badge :variant="app.statusVariant" size="sm" :dot="true">{{ app.status }}</Badge>
                <Button variant="ghost" size="sm" @click="router.push('/parent/applications')">Hồ sơ</Button>
              </div>
            </article>
          </div>
        </Card>
      </template>
    </section>
      </template>
    </template>
  </PageLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Avatar from '@/components/ui/Avatar.vue'
import Alert from '@/components/ui/Alert.vue'
import {
  DocumentPlusIcon,
  DocumentListIcon,
  MagnifyingGlassIcon,
  AwardIcon,
  ClockIcon,
  ShieldCheckIcon
} from '@/components/ui/icons'
import { useToast } from '@/composables/useToast'
import { parentApi, type StudentProfile, type StudentApplication, type StudentAdmissionResult } from '@/services/api'

const route = useRoute()
const router = useRouter()
const { error } = useToast()
const pageTitle = computed(() => String(route.meta.title ?? 'Tổng quan'))
const pageDescription = computed(() => String(route.meta.description ?? 'Theo dõi hồ sơ tuyển sinh của con.'))

const loading = ref(true)
const loadError = ref('')

// Children data
const children = ref<StudentProfile[]>([])
const selectedChildId = ref<string>('')

const childApplications = ref<Record<string, StudentApplication[]>>({})
const childResults = ref<Record<string, StudentAdmissionResult[]>>({})

const applicationSearch = ref('')
const supportSubject = ref('')
const supportMessage = ref('')
const faqs = [
  { question: 'Hồ sơ của con được lấy từ đâu?', answer: 'Thông tin hiển thị từ hồ sơ học sinh được liên kết với tài khoản phụ huynh.' },
  { question: 'Khi nào kết quả xuất hiện?', answer: 'Kết quả chỉ hiển thị sau khi đơn vị tuyển sinh công bố.' },
  { question: 'Không thấy học sinh cần theo dõi?', answer: 'Liên hệ đơn vị tuyển sinh để kiểm tra liên kết phụ huynh với hồ sơ học sinh.' },
]

// Format date helper
const formatDate = (value?: string | null, withTime = false) => {
  if (!value) return '—'
  const date = new Date(value)
  return date.toLocaleString('vi-VN', withTime
    ? { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }
    : { day: '2-digit', month: '2-digit', year: 'numeric' })
}

// Transform application for UI
const transformApplication = (app: StudentApplication) => {
  const statuses: Record<string, { variant: 'default' | 'success' | 'warning' | 'error' | 'info' | 'brand'; label: string }> = {
    draft: { variant: 'default', label: 'Bản nháp' },
    submitted: { variant: 'warning', label: 'Đã nộp' },
    under_review: { variant: 'warning', label: 'Đang xử lý' },
    needs_correction: { variant: 'warning', label: 'Đang xử lý' },
    approved: { variant: 'success', label: 'Đã duyệt' },
    rejected: { variant: 'error', label: 'Từ chối' },
    withdrawn: { variant: 'error', label: 'Đã rút' }
  }
  const statusConfig = statuses[app.status] || { variant: 'default' as const, label: app.status }
  return {
    id: app.application_no,
    applicationId: app.id,
    examName: app.exam_name,
    choicesSummary: app.choices.map(item => `${item.choice_number}. ${item.school_name}`).join(' · ') || 'Chưa có nguyện vọng',
    submitted: formatDate(app.submitted_at || app.created_at),
    status: statusConfig.label,
    statusVariant: statusConfig.variant,
  }
}

// Quick stats computed from real data
const quickStats = computed(() => {
  const childApps = childApplications.value[selectedChildId.value] || []
  const childAdmissions = childResults.value[selectedChildId.value] || []
  const submittedCount = childApps.length
  const approvedCount = childApps.filter(a => a.status === 'approved').length
  const pendingCount = childApps.filter(a => a.status === 'submitted' || a.status === 'under_review').length
  const resultCount = childAdmissions.length
  return [
    { label: 'Hồ sơ đã nộp', value: submittedCount, icon: DocumentListIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
    { label: 'Đã duyệt', value: approvedCount, icon: ShieldCheckIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
    { label: 'Đang xử lý', value: pendingCount, icon: ClockIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' },
    { label: 'Kết quả', value: resultCount, icon: AwardIcon, color: 'var(--color-accent-700)', bg: 'var(--color-accent-50)' }
  ]
})

// Filtered applications for applications page
const filteredApplications = computed(() => {
  const allApps = applications.value
  const query = applicationSearch.value.trim().toLowerCase()
  if (!query) return allApps
  return allApps.filter(app => `${app.id} ${app.examName} ${app.choicesSummary} ${app.status}`.toLowerCase().includes(query))
})

const childDisplay = computed(() => {
  if (!selectedChildId.value) return null
  return children.value.find(c => c.id === selectedChildId.value) || null
})
const parentName = computed(() => childDisplay.value?.guardian?.full_name || 'Phụ huynh')
const applications = computed(() => (childApplications.value[selectedChildId.value] || []).map(transformApplication))
const results = computed(() => childResults.value[selectedChildId.value] || [])

onMounted(async () => {
  try {
    children.value = await parentApi.getChildren()
    const firstChild = children.value[0]
    if (firstChild) {
      selectedChildId.value = firstChild.id
      await loadChildData(selectedChildId.value)
    }
  } catch {
    loadError.value = 'Không thể tải danh sách học sinh liên kết.'
    error('Không tải được dữ liệu', loadError.value)
  } finally {
    loading.value = false
  }
})

const loadChildData = async (studentId: string) => {
  selectedChildId.value = studentId
  loadError.value = ''
  try {
    const [apps, admissions] = await Promise.all([
      parentApi.listChildApplications(studentId),
      parentApi.listChildResults(studentId)
    ])
    childApplications.value[studentId] = apps
    childResults.value[studentId] = admissions
  } catch {
    loadError.value = 'Không thể tải hồ sơ hoặc kết quả của học sinh đã chọn.'
    error('Không tải được dữ liệu', loadError.value)
  }
}

const submitSupport = () => {
  error('Chưa thể gửi yêu cầu', 'Kênh hỗ trợ trực tuyến chưa được kết nối.')
}
</script>

<style scoped>
.parent-dashboard__hero { margin-bottom: var(--space-6); }
.parent-child-picker { display: flex; align-items: center; gap: var(--space-3); margin-bottom: var(--space-5); }
.parent-child-picker label { color: var(--color-text-secondary); font-size: var(--text-sm); font-weight: var(--weight-semibold); }
.parent-child-picker select { min-height: 44px; min-width: min(320px, 100%); padding: 0 var(--space-3); border: 1px solid var(--color-border-primary); border-radius: var(--radius-lg); background: var(--color-bg-secondary); color: var(--color-text-primary); font: inherit; }
.parent-empty-state { margin: 0; padding: var(--space-5); color: var(--color-text-secondary); text-align: center; }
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
  .parent-child-picker { align-items: stretch; flex-direction: column; }
  .parent-child-picker select { width: 100%; }
  .parent-dashboard__stats, .parent-page__stats, .parent-profile__info, .parent-result__details { grid-template-columns: 1fr; }
  .parent-dashboard__actions, .parent-page__toolbar { flex-direction: column; align-items: stretch; }
  .parent-dashboard__actions :deep(.btn), .parent-page__toolbar :deep(.btn) { width: 100%; }
  .parent-page__search { width: 100%; }
  .parent-list__item { grid-template-columns: 44px minmax(0, 1fr); }
  .parent-list__meta { grid-column: 2; justify-content: flex-start; flex-wrap: wrap; }
  .parent-contact { grid-template-columns: 1fr; }
}
</style>
