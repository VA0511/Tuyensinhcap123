<script setup lang="ts">
import { ref, computed, Teleport, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import Table from '@/components/ui/Table.vue'
import Alert from '@/components/ui/Alert.vue'
import StudentProvinceSelect from '@/components/student/StudentProvinceSelect.vue'
import { DocumentPlusIcon, MagnifyingGlassIcon, AwardIcon, ClockIcon, ShieldCheckIcon, GraduationCapIcon, XIcon, UserIcon } from '@/components/ui/icons'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'
import { studentApi, type StudentApplication, type StudentAdmissionResult } from '@/services/api'

interface Application {
  id: string
  applicationId: string
  date: string
  examName: string
  schoolYear: string
  school: string
  schoolType: string
  district: string
  program: string
  status: string
  statusText: string
  reviewNote: string
}

const router = useRouter()
const { error } = useToast()
const authStore = useAuthStore()
// Applications and results are those of the province the session uses.
const hasProvince = computed(() => !!authStore.provinceCode)

const studentProfile = ref({
  name: '',
  code: '',
  avatar: undefined as string | undefined,
  class: '',
  classYear: '',
  school: ''
})

const applications = ref<Application[]>([])
const results = ref<StudentAdmissionResult[]>([])
const importantDates = ref<Array<{ date: string; label: string; type: string }>>([])
const loadError = ref('')
const toApplication = (application: StudentApplication): Application => {
  const choice = application.choices[0]
  const statuses: Record<string, { status: string; label: string }> = {
    draft: { status: 'pending', label: 'Bản nháp' },
    submitted: { status: 'pending', label: 'Đã nộp' },
    under_review: { status: 'pending', label: 'Đang xử lý' },
    needs_correction: { status: 'pending', label: 'Đang xử lý' },
    approved: { status: 'approved', label: 'Đã duyệt' },
    rejected: { status: 'rejected', label: 'Từ chối' },
    withdrawn: { status: 'rejected', label: 'Đã rút' }
  }
  const date = application.submitted_at || application.created_at
  return {
    id: application.application_no,
    applicationId: application.id,
    date: date ? new Date(date).toLocaleDateString('vi-VN') : '—',
    examName: application.exam_name,
    schoolYear: application.academic_year_name,
    school: choice?.school_name || '—',
    schoolType: choice?.school_type || '',
    district: choice?.district_name || '',
    program: choice?.program_name || choice?.program_code || '—',
    status: statuses[application.status]?.status || 'pending',
    statusText: statuses[application.status]?.label || application.status,
    reviewNote: application.review_note || ''
  }
}

const quickStats = computed(() => [
  { id: 'applications', label: 'Hồ sơ tuyển sinh', value: applications.value.length, icon: DocumentPlusIcon, color: 'var(--color-brand-500)', bg: 'var(--color-brand-100)', trend: 'Theo hồ sơ hiện có' },
  { id: 'approved', label: 'Đã duyệt', value: applications.value.filter(a => a.status === 'approved').length, icon: ShieldCheckIcon, color: 'var(--color-success-500)', bg: 'var(--color-success-50)', trend: 'Hồ sơ được duyệt' },
  { id: 'pending', label: 'Đang xử lý', value: applications.value.filter(a => a.status === 'pending').length, icon: ClockIcon, color: 'var(--color-warning-500)', bg: 'var(--color-warning-50)', trend: 'Chờ cập nhật' },
  { id: 'result', label: 'Kết quả', value: results.value.length, icon: AwardIcon, color: 'var(--color-accent-500)', bg: 'var(--color-accent-50)', trend: 'Đã công bố' }
])

const loading = ref(true)
const searchQuery = ref('')
const selectedApplication = ref<Application | null>(null)

const loadDashboard = async () => {
  loading.value = true
  loadError.value = ''
  studentProfile.value = { name: '', code: '', avatar: undefined, class: '', classYear: '', school: '' }
  applications.value = []
  results.value = []
  importantDates.value = []
  if (!hasProvince.value) {
    loading.value = false
    return
  }
  const [profileResult, applicationResult, resultsResult, optionsResult] = await Promise.allSettled([
    studentApi.getProfile(),
    studentApi.listApplications(),
    studentApi.listResults(),
    studentApi.getAdmissionOptions()
  ])
  if (profileResult.status === 'fulfilled') {
    studentProfile.value = {
      ...studentProfile.value,
      name: profileResult.value.full_name,
      code: profileResult.value.student_code,
      class: profileResult.value.class_name || '',
      classYear: profileResult.value.class_year_name || '',
      school: profileResult.value.school_name || ''
    }
  }
  if (applicationResult.status === 'fulfilled') {
    applications.value = applicationResult.value.map(toApplication)
  }
  if (resultsResult.status === 'fulfilled') {
    results.value = resultsResult.value
  }
  if (optionsResult.status === 'fulfilled') {
    importantDates.value = optionsResult.value.exams.flatMap(exam => [
      ...(exam.application_opens_at ? [{ date: exam.application_opens_at, label: `${exam.exam_name} — Mở nhận hồ sơ`, type: 'primary' }] : []),
      ...(exam.application_closes_at ? [{ date: exam.application_closes_at, label: `${exam.exam_name} — Hạn nộp hồ sơ`, type: 'warning' }] : []),
      ...(exam.exam_date ? [{ date: exam.exam_date, label: `${exam.exam_name} — Ngày thi`, type: 'info' }] : [])
    ]).sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime())
  }
  if ([profileResult, applicationResult, resultsResult, optionsResult].some(result => result.status === 'rejected')) {
    loadError.value = 'Một số thông tin học sinh chưa thể tải. Vui lòng thử lại sau.'
    error('Không tải được dữ liệu', loadError.value)
  }
  loading.value = false
}

onMounted(loadDashboard)

const statusConfig: Record<string, { variant: 'default' | 'success' | 'warning' | 'error' | 'info' | 'brand'; label: string }> = {
  approved: { variant: 'success', label: 'Đã duyệt' },
  pending: { variant: 'warning', label: 'Đang xử lý' },
  rejected: { variant: 'error', label: 'Từ chối' }
}

const navigateToAdmission = () => router.push('/student/admission')
const navigateToResult = () => router.push('/student/result')
const viewApplication = (app: Application) => { selectedApplication.value = app }
const closeModal = () => { selectedApplication.value = null }
const formatDisplayDate = (date: string) => new Date(date).toLocaleDateString('vi-VN')
const isUpcoming = (date: string) => new Date(date).getTime() >= Date.now()

const applicationColumns = [
  { key: 'id', header: 'Mã hồ sơ', width: '120px' },
  { key: 'examName', header: 'Đợt tuyển sinh', minWidth: '180px' },
  { key: 'date', header: 'Ngày nộp', width: '110px' },
  { key: 'school', header: 'Trường / chương trình', minWidth: '200px' },
  { key: 'status', header: 'Trạng thái', width: '130px' },
  { key: 'actions', header: '', width: '80px', align: 'center' as const }
]

const filteredApplications = computed(() => {
  if (!searchQuery.value) return applications.value
  const q = searchQuery.value.toLowerCase()
  return applications.value.filter(app =>
    app.id.toLowerCase().includes(q) ||
    app.school.toLowerCase().includes(q) ||
    app.examName.toLowerCase().includes(q) ||
    app.program.toLowerCase().includes(q)
  )
})

const quickActions = [
  { id: 'new-admission', label: 'Đăng ký tuyển sinh mới', variant: 'primary' as const, icon: DocumentPlusIcon, onClick: navigateToAdmission },
  { id: 'view-result', label: 'Tra cứu kết quả', variant: 'outline' as const, icon: MagnifyingGlassIcon, onClick: navigateToResult },
  { id: 'view-profile', label: 'Xem hồ sơ', variant: 'ghost' as const, icon: UserIcon, onClick: () => router.push('/student/profile') }
]

</script>

<template>
  <PageLayout title="Tổng quan" subtitle="Theo dõi tình hình hồ sơ tuyển sinh của bạn">
    <template #default>
      <section class="dashboard__province" aria-label="Tỉnh/thành phố tuyển sinh">
        <StudentProvinceSelect @changed="loadDashboard" />
      </section>
      <Alert
        v-if="!hasProvince"
        type="info"
        title="Chưa chọn tỉnh/thành phố"
        :action="{ label: 'Đăng ký tuyển sinh', variant: 'primary' }"
        @action="navigateToAdmission"
      >
        Tài khoản dùng được cho mọi tỉnh/thành phố. Chọn tỉnh/thành phố ở trên hoặc khi đăng ký tuyển sinh để xem hồ sơ và kết quả.
      </Alert>
      <Alert v-if="loadError" type="warning" title="Dữ liệu chưa đầy đủ">{{ loadError }}</Alert>
      <!-- Welcome Hero Card -->
      <section class="dashboard__hero" aria-labelledby="hero-title">
        <Card variant="elevated" padding="lg" class="dashboard__welcome-card">
          <div class="dashboard__welcome-content">
            <div class="dashboard__welcome-text">
              <h1 id="hero-title" class="dashboard__welcome-name">{{ studentProfile.name }}</h1>
              <p class="dashboard__welcome-meta">
                <span class="dashboard__welcome-code">Mã học sinh: <strong>{{ studentProfile.code }}</strong></span>
                <span class="dashboard__welcome-divider" aria-hidden="true">•</span>
                <span>{{ studentProfile.class }}<template v-if="studentProfile.classYear"> ({{ studentProfile.classYear }})</template> • {{ studentProfile.school }}</span>
              </p>
            </div>
            <div class="dashboard__welcome-actions">
              <Button variant="primary" size="lg" icon="DocumentPlusIcon" @click="navigateToAdmission">
                Đăng ký tuyển sinh mới
              </Button>
              <Button variant="outline" size="lg" icon="MagnifyingGlassIcon" @click="navigateToResult">
                Tra cứu kết quả
              </Button>
            </div>
          </div>

          <!-- Quick Stats -->
          <div class="dashboard__quick-stats" role="list" aria-label="Thống kê nhanh">
            <div v-for="stat in quickStats" :key="stat.id" class="dashboard__stat" role="listitem">
              <div class="dashboard__stat-icon" :style="{ background: stat.bg, color: stat.color }">
                <component :is="stat.icon" class="icon" aria-hidden="true" />
              </div>
              <div class="dashboard__stat-content">
                <p class="dashboard__stat-value">{{ stat.value }}</p>
                <p class="dashboard__stat-label">{{ stat.label }}</p>
                <p class="dashboard__stat-trend">{{ stat.trend }}</p>
              </div>
            </div>
          </div>
        </Card>
      </section>

      <!-- Main Grid -->
      <div class="dashboard__grid">
        <!-- Left Column -->
        <div class="dashboard__col dashboard__col--main">
          <!-- Applications Table -->
          <section class="dashboard__section" aria-labelledby="applications-title">
            <div class="dashboard__section-header">
              <h2 id="applications-title" class="dashboard__section-title">Hồ sơ của tôi</h2>
              <Button variant="ghost" size="sm" icon="ArrowRightIcon" icon-position="right" @click="router.push('/student/admission')">
                Xem tất cả
              </Button>
            </div>

            <Card variant="elevated" padding="none">
              <Table
                :columns="applicationColumns"
                :data="filteredApplications"
                key-field="id"
                :striped="true"
                :hoverable="true"
                :loading="loading"
                empty-text="Chưa có hồ sơ tuyển sinh nào. Hãy nộp hồ sơ đầu tiên của bạn!"
                @row-click="viewApplication"
              >
                <template #school="{ row }">
                  <span>{{ row.school }}</span>
                  <small v-if="row.program" class="dashboard__program">{{ row.program }}</small>
                </template>
                <template #status="{ row }">
                  <Badge :variant="statusConfig[row.status]?.variant || 'default'" size="sm" :dot="row.status === 'pending'">
                    {{ statusConfig[row.status]?.label || row.status }}
                  </Badge>
                </template>
                <template #actions="{ row }">
                  <div class="dashboard__table-actions">
                    <Button variant="ghost" size="sm" icon="EyeIcon" @click.stop="viewApplication(row)" aria-label="Xem chi tiết" />
                  </div>
                </template>
              </Table>
            </Card>
          </section>

          <!-- Important Dates -->
          <section class="dashboard__section" aria-labelledby="dates-title">
            <div class="dashboard__section-header">
              <h2 id="dates-title" class="dashboard__section-title">Mốc thời gian quan trọng</h2>
            </div>

            <Card variant="outlined" padding="none" class="dashboard__timeline-card">
              <div class="dashboard__timeline">
                <p v-if="!importantDates.length" class="dashboard__timeline-label">Chưa có mốc tuyển sinh được công bố cho các đợt đang mở.</p>
                <div v-for="date in importantDates" :key="date.date" class="dashboard__timeline-item" :class="{ 'dashboard__timeline-item--active': isUpcoming(date.date) }">
                  <div class="dashboard__timeline-marker" :class="`dashboard__timeline-marker--${date.type}`" aria-hidden="true">
                    <span class="dashboard__timeline-dot" />
                  </div>
                  <div class="dashboard__timeline-content">
                    <time class="dashboard__timeline-date" :datetime="date.date">{{ formatDisplayDate(date.date) }}</time>
                    <p class="dashboard__timeline-label">{{ date.label }}</p>
                  </div>
                </div>
              </div>
            </Card>
          </section>
        </div>

        <!-- Right Column -->
        <div class="dashboard__col dashboard__col--sidebar">
          <!-- Quick Actions -->
          <section class="dashboard__section" aria-labelledby="actions-title">
            <h2 id="actions-title" class="dashboard__section-title">Thao tác nhanh</h2>

            <Card variant="outlined" padding="lg">
              <div class="dashboard__quick-actions">
                <Button
                  v-for="action in quickActions"
                  :key="action.id"
                  :variant="action.variant"
                  size="md"
                  fullWidth
                  :icon="action.icon"
                  @click="action.onClick"
                  class="dashboard__quick-action"
                >
                  {{ action.label }}
                </Button>
              </div>
            </Card>
          </section>

        </div>
      </div>
    </template>
  </PageLayout>

  <!-- Application Detail Modal -->
  <Teleport to="body">
    <transition name="modal">
      <div v-if="selectedApplication" class="modal-overlay" @click="closeModal" role="dialog" aria-modal="true" aria-labelledby="modal-title">
        <div class="modal-container" @click.stop>
          <header class="modal-header">
            <h2 id="modal-title" class="modal-title">Chi tiết hồ sơ #{{ selectedApplication.id }}</h2>
            <button type="button" class="modal-close" @click="closeModal" aria-label="Đóng">
              <XIcon class="icon" aria-hidden="true" />
            </button>
          </header>

          <div class="modal-body">
            <div class="modal-section">
              <h3 class="modal-section-title">Thông tin chung</h3>
              <dl class="modal-info-grid">
                <div><dt>Mã hồ sơ</dt><dd>{{ selectedApplication.id }}</dd></div>
                <div><dt>Đợt tuyển sinh</dt><dd>{{ selectedApplication.examName }} ({{ selectedApplication.schoolYear }})</dd></div>
                <div><dt>Ngày nộp</dt><dd>{{ selectedApplication.date }}</dd></div>
                <div>
                  <dt>Trạng thái</dt>
                  <dd>
                    <Badge :variant="statusConfig[selectedApplication.status]?.variant || 'default'" size="sm">
                      {{ statusConfig[selectedApplication.status]?.label || selectedApplication.statusText || selectedApplication.status }}
                    </Badge>
                  </dd>
                </div>
              </dl>
            </div>

            <div class="modal-section">
              <h3 class="modal-section-title">Thông tin trường</h3>
              <dl class="modal-info-grid">
                <div><dt>Trường</dt><dd>{{ selectedApplication.school }}</dd></div>
                <div><dt>Chương trình</dt><dd>{{ selectedApplication.program }}</dd></div>
                <div v-if="selectedApplication.schoolType"><dt>Loại trường</dt><dd>{{ selectedApplication.schoolType }}</dd></div>
                <div v-if="selectedApplication.district"><dt>Quận / huyện</dt><dd>{{ selectedApplication.district }}</dd></div>
              </dl>
            </div>

            <div v-if="selectedApplication.reviewNote" class="modal-section">
              <Alert type="info" title="Ghi chú hồ sơ">{{ selectedApplication.reviewNote }}</Alert>
            </div>
          </div>

          <footer class="modal-footer">
            <Button variant="ghost" @click="closeModal">Đóng</Button>
            <Button variant="primary" @click="router.push('/student/result'); closeModal()" icon="MagnifyingGlassIcon">
              Tra cứu kết quả
            </Button>
          </footer>
        </div>
      </div>
    </transition>
  </Teleport>
</template>

<style scoped>
/* ========================================
   STUDENT DASHBOARD
   ======================================== */

.dashboard__province { max-width: 420px; margin-bottom: var(--space-5); }
.dashboard__hero { margin-bottom: var(--space-6); }

.dashboard__welcome-card { position: relative; overflow: hidden; }

.dashboard__welcome-card::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -50%;
  width: 100%;
  height: 100%;
  background: radial-gradient(ellipse, rgba(245, 158, 11, 0.1) 0%, transparent 70%);
  pointer-events: none;
}

.dashboard__welcome-content {
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  position: relative;
  z-index: 1;
}

.dashboard__welcome-badge { margin-bottom: var(--space-2); }

.dashboard__welcome-name {
  margin: 0 0 var(--space-2);
  font-size: var(--text-3xl);
  font-weight: var(--weight-extrabold);
  color: var(--color-text-primary);
  letter-spacing: -0.02em;
}

.dashboard__welcome-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin: 0;
  font-size: var(--text-base);
  color: var(--color-text-secondary);
}
.dashboard__welcome-code strong { color: var(--color-text-primary); }
.dashboard__welcome-divider { color: var(--color-text-tertiary); }

.dashboard__welcome-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  margin-top: var(--space-2);
}

/* Quick Stats */
.dashboard__quick-stats {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--space-4);
  margin-top: var(--space-4);
  padding-top: var(--space-6);
  border-top: 1px solid var(--color-border-primary);
}

.dashboard__stat {
  display: flex;
  gap: var(--space-3);
  padding: var(--space-3);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  transition: all var(--duration-base) var(--ease-out);
}
.dashboard__stat:hover { background: var(--color-bg-tertiary); transform: translateY(-2px); }

.dashboard__stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
}
.dashboard__stat-icon .icon { width: 22px; height: 22px; }

.dashboard__stat-content { display: flex; flex-direction: column; justify-content: center; min-width: 0; }
.dashboard__stat-value {
  margin: 0;
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  line-height: 1;
}
.dashboard__stat-label {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.dashboard__stat-trend {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

/* Grid Layout */
.dashboard__grid {
  display: grid;
  grid-template-columns: 1fr 360px;
  gap: var(--space-6);
}

.dashboard__col { display: flex; flex-direction: column; gap: var(--space-6); }

/* Sections */
.dashboard__section { animation: fadeSlideUp var(--duration-slow) var(--ease-out) both; }

.dashboard__section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--space-4);
  flex-wrap: wrap;
  gap: var(--space-3);
}

.dashboard__section-title {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

/* Timeline Card */
.dashboard__timeline-card { overflow: hidden; }

.dashboard__timeline { position: relative; padding-left: var(--space-6); }

.dashboard__timeline::before {
  content: '';
  position: absolute;
  left: 11px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: var(--color-border-primary);
  border-radius: 1px;
}

.dashboard__timeline-item {
  position: relative;
  display: flex;
  gap: var(--space-4);
  padding: var(--space-4) 0;
  min-height: 60px;
}

.dashboard__timeline-item:last-child { padding-bottom: 0; }

.dashboard__timeline-marker {
  position: absolute;
  left: -var(--space-6);
  top: var(--space-4);
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 1;
}

.dashboard__timeline-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--color-bg-secondary);
  border: 3px solid currentColor;
  box-shadow: var(--shadow-sm);
  z-index: 2;
}

.dashboard__timeline-marker--primary .dashboard__timeline-dot { color: var(--color-brand-500); }
.dashboard__timeline-marker--success .dashboard__timeline-dot { color: var(--color-success-500); }
.dashboard__timeline-marker--warning .dashboard__timeline-dot { color: var(--color-warning-500); }
.dashboard__timeline-marker--info .dashboard__timeline-dot { color: var(--color-info-500); }
.dashboard__timeline-marker--error .dashboard__timeline-dot { color: var(--color-error-500); }

.dashboard__timeline-marker::after {
  content: '';
  position: absolute;
  top: 20px;
  bottom: -var(--space-4);
  left: 5px;
  width: 2px;
  background: var(--color-border-primary);
}
.dashboard__timeline-item:last-child .dashboard__timeline-marker::after { display: none; }

.dashboard__timeline-item--active .dashboard__timeline-dot {
  box-shadow: 0 0 0 4px var(--color-brand-100);
  animation: pulse 2s ease-in-out infinite;
}

.dashboard__timeline-content { flex: 1; min-width: 0; }
.dashboard__timeline-date {
  display: block;
  margin-bottom: var(--space-1);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-brand-600);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.dashboard__timeline-label {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  line-height: var(--leading-normal);
}

.dashboard__timeline-item--active .dashboard__timeline-label { font-weight: var(--weight-semibold); }

/* Announcements */
.dashboard__announcements { padding: var(--space-2); }

.dashboard__announcement {
  display: flex;
  gap: var(--space-3);
  padding: var(--space-4);
  border-radius: var(--radius-lg);
  transition: all var(--duration-fast);
  border-left: 3px solid transparent;
}
.dashboard__announcement:hover { background: var(--color-bg-tertiary); }
.dashboard__announcement--unread { background: var(--color-brand-50); border-left-color: var(--color-brand-500); }

.dashboard__announcement-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--radius-md);
  flex-shrink: 0;
}
.dashboard__announcement-icon--primary { background: var(--color-brand-100); color: var(--color-brand-700); }
.dashboard__announcement-icon--info { background: var(--color-info-50); color: var(--color-info-700); }
.dashboard__announcement-icon--warning { background: var(--color-warning-50); color: var(--color-warning-700); }
.dashboard__announcement-icon--success { background: var(--color-success-50); color: var(--color-success-700); }

.dashboard__announcement-content { flex: 1; min-width: 0; }
.dashboard__announcement-title {
  margin: 0 0 var(--space-1);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
  line-height: var(--leading-snug);
}
.dashboard__announcement-date {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

/* Quick Actions */
.dashboard__quick-actions { display: flex; flex-direction: column; gap: var(--space-3); }

.dashboard__quick-action {
  justify-content: flex-start;
  gap: var(--space-3);
  text-align: left;
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-lg);
  transition: all var(--duration-fast);
}
.dashboard__quick-action:hover { transform: translateX(4px); }

/* Support Card */
.dashboard__support-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}
.dashboard__support-desc {
  margin: 0 0 var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}

.dashboard__support-channels { display: flex; flex-direction: column; gap: var(--space-2); }

.dashboard__support-channels .btn {
  justify-content: flex-start;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
}
.dashboard__support-channels .btn__content { flex: 1; display: flex; flex-direction: column; gap: 2px; }
.dashboard__support-time { font-size: var(--text-xs); color: var(--color-text-tertiary); font-weight: var(--weight-normal); }

/* Wish Badge */
.dashboard__wish-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-full);
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
}

/* Table Actions */
.dashboard__table-actions { display: flex; gap: var(--space-1); }

/* Modal */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: var(--color-bg-overlay);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-4);
  z-index: var(--z-modal);
  animation: fadeIn var(--duration-fast) var(--ease-out);
}

.modal-container {
  width: 100%;
  max-width: 520px;
  max-height: 90vh;
  background: var(--color-bg-secondary);
  border-radius: var(--radius-2xl);
  box-shadow: var(--shadow-2xl);
  overflow: hidden;
  animation: scaleIn var(--duration-base) var(--ease-spring);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border-primary);
}

.modal-title {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.modal-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  color: var(--color-text-tertiary);
  border-radius: var(--radius-md);
  transition: all var(--duration-fast);
}
.modal-close:hover { background: var(--color-bg-tertiary); color: var(--color-text-primary); }

.modal-body { padding: var(--space-6); max-height: 60vh; overflow-y: auto; }

.modal-section { margin-bottom: var(--space-6); }
.modal-section:last-child { margin-bottom: 0; }
.modal-section--warning { background: var(--color-bg-warning); border-radius: var(--radius-lg); padding: var(--space-4); }

.modal-section-title {
  margin: 0 0 var(--space-4);
  font-size: var(--text-base);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
  padding-bottom: var(--space-2);
  border-bottom: 1px solid var(--color-border-primary);
}

.modal-info-grid {
  display: grid;
  grid-template-columns: 140px 1fr;
  gap: var(--space-3) var(--space-6);
}
.modal-info-grid dt {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-medium);
}
.modal-info-grid dd {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  font-weight: var(--weight-medium);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
  padding: var(--space-4) var(--space-6);
  border-top: 1px solid var(--color-border-primary);
  background: var(--color-bg-tertiary);
}

@keyframes fadeIn { from { opacity: 0; } to { opacity: 1; } }
@keyframes scaleIn { from { opacity: 0; transform: scale(0.95); } to { opacity: 1; transform: scale(1); } }
@keyframes pulse { 0%, 100% { box-shadow: 0 0 0 4px var(--color-brand-100); } 50% { box-shadow: 0 0 0 8px var(--color-brand-100); } }

.modal-enter-active,
.modal-leave-active { transition: all var(--duration-fast) var(--ease-out); }
.modal-enter-from,
.modal-leave-to { opacity: 0; transform: scale(0.95); }

/* Responsive */
@media (max-width: 1024px) {
  .dashboard__grid { grid-template-columns: 1fr; }
  .dashboard__col--sidebar { order: -1; }
  .dashboard__quick-stats { grid-template-columns: repeat(4, 1fr); }
}

@media (max-width: 768px) {
  .dashboard__welcome-content { text-align: center; align-items: center; }
  .dashboard__welcome-meta { justify-content: center; }
  .dashboard__welcome-actions { justify-content: center; }
  .dashboard__quick-stats { grid-template-columns: repeat(2, 1fr); }
  .dashboard__quick-actions .btn { justify-content: center; }

  .modal-info-grid { grid-template-columns: 1fr; gap: var(--space-1) var(--space-4); }
  .modal-info-grid dt { font-weight: var(--weight-semibold); color: var(--color-text-secondary); }
}

@media (max-width: 480px) {
  .dashboard__quick-stats { grid-template-columns: 1fr; }
  .dashboard__welcome-name { font-size: var(--text-2xl); }
}
</style>