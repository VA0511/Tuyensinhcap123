<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Avatar from '@/components/ui/Avatar.vue'
import Button from '@/components/ui/Button.vue'
import Alert from '@/components/ui/Alert.vue'
import { UserCircleIcon, CalendarIcon, MapPinIcon, PhoneIcon, MailIcon, BadgeCheckIcon, BuildingOfficeIcon, GraduationCapIcon, AwardIcon, ShieldCheckIcon, ArrowRightIcon, ClockIcon, UsersIcon, XIcon, AlertCircleIcon, InfoIcon } from '@/components/ui/icons'
import { useToast } from '@/composables/useToast'
import { studentApi, type StudentAdmissionResult, type StudentApplication } from '@/services/api'

const { error } = useToast()
const loadError = ref('')
const student = ref({
  id: '',
  fullName: '',
  dob: '',
  gender: '',
  address: '',
  avatar: undefined as string | undefined,
  class: '',
  classYear: '',
  school: '',
  schoolType: '',
  district: '',
  status: ''
})

const parent = ref({
  fullName: '—',
  phone: '—',
  email: '—',
  relationship: '—',
  occupation: '—',
  address: '—'
})

const admissionInfo = ref({
  hasApplication: false,
  hasResult: false,
  examName: '',
  schoolYear: '—',
  school: '—',
  schoolType: '',
  district: '',
  programCode: '',
  programName: '',
  method: '',
  priority: '',
  score: '',
  priorityScore: '',
  resultCode: '',
  status: 'pending',
  statusText: 'Chưa có hồ sơ tuyển sinh',
  submittedAt: '—',
  reviewedAt: '',
  publishedAt: '',
  reviewNote: ''
})

const genderLabel = computed(() => {
  const labels: Record<string, string> = { male: 'Nam', female: 'Nữ', other: 'Khác', unspecified: 'Chưa cập nhật' }
  return labels[student.value.gender] || 'Chưa cập nhật'
})
const studentStatusLabel = computed(() => {
  const labels: Record<string, string> = {
    active: 'Đang hoạt động',
    inactive: 'Không hoạt động',
    graduated: 'Đã tốt nghiệp',
    archived: 'Đã lưu trữ'
  }
  return labels[student.value.status] || 'Chưa cập nhật'
})
const schoolTypeLabel = (value: string) => {
  const labels: Record<string, string> = {
    primary: 'Tiểu học',
    secondary: 'Trung học',
    lower_secondary: 'Trung học cơ sở',
    upper_secondary: 'Trung học phổ thông',
    combined: 'Liên cấp',
    other: 'Khác'
  }
  return labels[value] || value
}

const formatDate = (value?: string | null, withTime = false) => {
  if (!value) return '—'
  const date = new Date(value)
  return date.toLocaleString('vi-VN', withTime
    ? { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }
    : { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const translateMethod = (value?: string | null) => {
  const labels: Record<string, string> = {
    xet_tuyen_thang: 'Xét tuyển thẳng',
    xet_hoc_ba: 'Xét học bạ',
    thi_tuyen_sinh: 'Thi tuyển sinh',
    xet_ket_hop: 'Xét tuyển kết hợp',
    khac: 'Khác'
  }
  return value ? labels[value] || value : '—'
}

const translatePriority = (value?: string | null) => {
  const labels: Record<string, string> = {
    doi_tuong_uu_tien: 'Đối tượng ưu tiên',
    doi_tuong_khuyen_khich: 'Đối tượng khuyến khích',
    khong_uu_tien: 'Không ưu tiên'
  }
  return value ? labels[value] || value : '—'
}

const applyApplication = (application: StudentApplication | undefined, result?: StudentAdmissionResult) => {
  if (!application) return
  const choice = application.choices[0]
  const resultStates: Record<string, { status: string; label: string }> = {
    admitted: { status: 'approved', label: 'Đã trúng tuyển' },
    waitlisted: { status: 'pending', label: 'Danh sách chờ' },
    not_admitted: { status: 'rejected', label: 'Không trúng tuyển' },
    pending: { status: 'pending', label: 'Đang chờ kết quả' }
  }
  const applicationStates: Record<string, { status: string; label: string }> = {
    draft: { status: 'pending', label: 'Bản nháp' },
    submitted: { status: 'pending', label: 'Đã nộp' },
    under_review: { status: 'pending', label: 'Đang xử lý' },
    needs_correction: { status: 'supplement', label: 'Cần bổ sung' },
    approved: { status: 'approved', label: 'Đã duyệt' },
    rejected: { status: 'rejected', label: 'Từ chối' },
    withdrawn: { status: 'rejected', label: 'Đã rút' }
  }
  const state = result
    ? resultStates[result.result_code] || applicationStates[application.status]
    : applicationStates[application.status]
  admissionInfo.value = {
    hasApplication: true,
    hasResult: Boolean(result),
    examName: application.exam_name,
    schoolYear: application.academic_year_name,
    school: result?.admitted_school_name || choice?.school_name || '—',
    schoolType: result?.admitted_school_type || choice?.school_type || '',
    district: result?.admitted_district_name || choice?.district_name || '',
    programCode: result?.admitted_program_code || choice?.program_code || '',
    programName: choice?.program_name || '',
    method: translateMethod(result?.admission_method),
    priority: translatePriority(result?.priority_category),
    score: result?.total_score != null ? String(result.total_score) : result?.score != null ? String(result.score) : '',
    priorityScore: result?.priority_score != null ? String(result.priority_score) : '',
    resultCode: result?.result_code || '',
    status: state?.status || 'pending',
    statusText: state?.label || application.status,
    submittedAt: formatDate(application.submitted_at || application.created_at, true),
    reviewedAt: application.reviewed_at ? formatDate(application.reviewed_at, true) : '',
    publishedAt: result?.published_at ? formatDate(result.published_at, true) : '',
    reviewNote: application.review_note || ''
  }
}

onMounted(async () => {
  const [profileResult, applicationResult, resultsResult] = await Promise.allSettled([
    studentApi.getProfile(),
    studentApi.listApplications(),
    studentApi.listResults()
  ])
  if (profileResult.status === 'fulfilled') {
    const profile = profileResult.value
    student.value = {
      ...student.value,
      id: profile.student_code,
      fullName: profile.full_name,
      dob: formatDate(profile.date_of_birth),
      gender: profile.gender || '',
      address: profile.address || '—',
      class: profile.class_name || '—',
      classYear: profile.class_year_name || '',
      school: profile.school_name || '—',
      schoolType: profile.school_type || '',
      district: profile.district_name || '',
      status: profile.status
    }
    if (profile.guardian) {
      parent.value = {
        fullName: profile.guardian.full_name,
        phone: profile.guardian.phone || '—',
        email: profile.guardian.email || '—',
        relationship: profile.guardian.relationship,
        occupation: profile.guardian.occupation || '—',
        address: profile.guardian.address || '—'
      }
    }
  }
  if (applicationResult.status === 'fulfilled') {
    const application = applicationResult.value[0]
    const result = resultsResult.status === 'fulfilled'
      ? resultsResult.value.find(item => item.application_id === application?.id)
      : undefined
    applyApplication(application, result)
  }
  if (profileResult.status === 'rejected' || applicationResult.status === 'rejected' || resultsResult.status === 'rejected') {
    loadError.value = 'Một số thông tin hồ sơ chưa thể tải.'
    error('Không tải được dữ liệu', loadError.value)
  }
})

const getStatusIcon = (status: string) => {
  const icons = { approved: ShieldCheckIcon, pending: ClockIcon, supplement: AlertCircleIcon, rejected: XIcon }
  return icons[status as keyof typeof icons] || InfoIcon
}

const calculateAge = (dob: string) => {
  const parts = dob.split('/').map(Number)
  const d = parts[0] ?? 0
  const m = parts[1] ?? 0
  const y = parts[2] ?? 0
  if (!d || !m || !y) return '—'
  const birth = new Date(y, m - 1, d)
  const today = new Date()
  let age = today.getFullYear() - birth.getFullYear()
  const mDiff = today.getMonth() - birth.getMonth()
  if (mDiff < 0 || (mDiff === 0 && today.getDate() < birth.getDate())) age--
  return age
}

</script>

<template>
  <PageLayout title="Hồ sơ học sinh" subtitle="Thông tin chi tiết hồ sơ tuyển sinh của bạn">
    <template #default>
      <Alert v-if="loadError" type="warning" title="Dữ liệu chưa đầy đủ">{{ loadError }}</Alert>
      <div class="profile__container">
        <!-- Hero Profile Card -->
        <section class="profile__hero" aria-labelledby="profile-name">
          <Card variant="elevated" padding="lg" class="profile__hero-card">
            <div class="profile__hero-content">
              <div class="profile__avatar-section">
                <Avatar :src="student.avatar" :name="student.fullName" size="2xl" shape="circle" />
                <Badge v-if="admissionInfo.hasApplication && admissionInfo.status === 'approved'" variant="success" size="md" class="profile__status-badge" dot>
                  {{ admissionInfo.statusText }}
                </Badge>
                <Badge v-else-if="admissionInfo.hasApplication && admissionInfo.status === 'pending'" variant="warning" size="md" class="profile__status-badge" dot>
                  {{ admissionInfo.statusText }}
                </Badge>
                <Badge v-else variant="neutral" size="md" class="profile__status-badge">
                  {{ admissionInfo.hasApplication ? admissionInfo.statusText : studentStatusLabel }}
                </Badge>
              </div>

              <div class="profile__info">
                <Badge variant="brand" size="sm" class="profile__role-badge">
                  <GraduationCapIcon class="icon" style="width: 12px; height: 12px;" aria-hidden="true" />
                  HỌC SINH
                </Badge>
                <h1 id="profile-name" class="profile__name">{{ student.fullName }}</h1>
                <p class="profile__meta">
                  <span>Mã học sinh: <strong>{{ student.id }}</strong></span>
                  <span class="profile__divider" aria-hidden="true">•</span>
                  <span>{{ student.class }}<template v-if="student.classYear"> ({{ student.classYear }})</template> • {{ student.school }}</span>
                </p>
              </div>

              <div class="profile__actions">
                <Button variant="primary" size="lg" icon="DocumentPlusIcon" @click="$router.push('/student/admission')">
                  Đăng ký tuyển sinh
                </Button>
              </div>
            </div>
          </Card>
        </section>

        <!-- Main Grid -->
        <div class="profile__grid">
          <!-- Left Column - Personal Info -->
          <div class="profile__col profile__col--main">
            <!-- Personal Information -->
            <section class="profile__section" aria-labelledby="personal-title">
              <header class="profile__section-header">
                <h2 id="personal-title" class="profile__section-title">
                  <UserCircleIcon class="icon" aria-hidden="true" />
                  Thông tin cá nhân
                </h2>
                <Badge variant="neutral" size="sm">{{ admissionInfo.submittedAt }} nộp hồ sơ</Badge>
              </header>

              <Card variant="outlined" padding="lg" class="profile__info-card">
                <dl class="profile__info-grid">
                  <div class="profile__info-item">
                    <dt>Họ và tên</dt>
                    <dd>{{ student.fullName }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Ngày sinh</dt>
                    <dd>
                      <CalendarIcon class="icon-inline" aria-hidden="true" />
                      {{ student.dob }} ({{ calculateAge(student.dob) }} tuổi)
                    </dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Giới tính</dt>
                    <dd>{{ genderLabel }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Trạng thái học sinh</dt>
                    <dd>{{ studentStatusLabel }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Mã học sinh</dt>
                    <dd>
                      <BadgeCheckIcon class="icon-inline" aria-hidden="true" />
                      {{ student.id }}
                    </dd>
                  </div>
                  <div class="profile__info-item profile__info-item--full">
                    <dt>Địa chỉ thường trú</dt>
                    <dd>
                      <MapPinIcon class="icon-inline" aria-hidden="true" />
                      {{ student.address }}
                    </dd>
                  </div>
                  <div v-if="student.schoolType" class="profile__info-item">
                    <dt>Loại trường hiện tại</dt>
                    <dd>{{ schoolTypeLabel(student.schoolType) }}</dd>
                  </div>
                  <div v-if="student.district" class="profile__info-item">
                    <dt>Quận / huyện</dt>
                    <dd>{{ student.district }}</dd>
                  </div>
                </dl>
              </Card>
            </section>

            <!-- Parent Information -->
            <section class="profile__section" aria-labelledby="parent-title">
              <header class="profile__section-header">
                <h2 id="parent-title" class="profile__section-title">
                  <UsersIcon class="icon" aria-hidden="true" />
                  Thông tin phụ huynh / Người giám hộ
                </h2>
              </header>

              <Card variant="outlined" padding="lg" class="profile__info-card">
                <dl class="profile__info-grid">
                  <div class="profile__info-item">
                    <dt>Họ tên phụ huynh</dt>
                    <dd>{{ parent.fullName }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Quan hệ</dt>
                    <dd>{{ parent.relationship }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Số điện thoại</dt>
                    <dd>
                      <PhoneIcon class="icon-inline" aria-hidden="true" />
                      {{ parent.phone }}
                    </dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Email</dt>
                    <dd>
                      <MailIcon class="icon-inline" aria-hidden="true" />
                      {{ parent.email }}
                    </dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>Nghề nghiệp</dt>
                    <dd>{{ parent.occupation }}</dd>
                  </div>
                  <div class="profile__info-item profile__info-item--full">
                    <dt>Địa chỉ</dt>
                    <dd>{{ parent.address }}</dd>
                  </div>
                </dl>
              </Card>
            </section>

          </div>

          <!-- Right Column - Admission Info -->
          <div class="profile__col profile__col--sidebar">
            <!-- Admission Status -->
            <section class="profile__section" aria-labelledby="admission-title">
              <header class="profile__section-header">
                <h2 id="admission-title" class="profile__section-title">
                  <AwardIcon class="icon" aria-hidden="true" />
                  Thông tin tuyển sinh
                </h2>
              </header>

              <Card v-if="admissionInfo.hasApplication" variant="elevated" padding="lg" class="profile__admission-card">
                <div class="profile__admission-status">
                  <div class="profile__admission-status-icon" :class="`profile__admission-status-icon--${admissionInfo.status}`">
                    <component :is="getStatusIcon(admissionInfo.status)" class="icon" aria-hidden="true" />
                  </div>
                  <div class="profile__admission-status-text">
                    <h3 class="profile__admission-status-label">Trạng thái xét tuyển</h3>
                    <p class="profile__admission-status-value">{{ admissionInfo.statusText }}</p>
                  </div>
                </div>

                <div class="profile__admission-divider" aria-hidden="true" />
                <Alert v-if="!admissionInfo.hasResult" type="info" title="Chưa công bố kết quả">
                  Hồ sơ của bạn đã được ghi nhận. Thông tin điểm và kết quả sẽ hiển thị sau khi được công bố.
                </Alert>

                <dl class="profile__admission-grid">
                  <div class="profile__admission-item">
                    <dt>Năm học</dt>
                    <dd>
                      <CalendarIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.schoolYear }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Đợt tuyển sinh</dt>
                    <dd>{{ admissionInfo.examName }}</dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Trường đăng ký</dt>
                    <dd>
                      <BuildingOfficeIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.school }}
                    </dd>
                  </div>
                  <div v-if="admissionInfo.district" class="profile__admission-item">
                    <dt>Quận / huyện</dt>
                    <dd>{{ admissionInfo.district }}</dd>
                  </div>
                  <div v-if="admissionInfo.schoolType" class="profile__admission-item">
                    <dt>Loại trường</dt>
                    <dd>{{ schoolTypeLabel(admissionInfo.schoolType) }}</dd>
                  </div>
                  <div v-if="admissionInfo.programCode" class="profile__admission-item">
                    <dt>Chương trình</dt>
                    <dd>{{ admissionInfo.programName || admissionInfo.programCode }}</dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Ngày nộp hồ sơ</dt>
                    <dd>{{ admissionInfo.submittedAt }}</dd>
                  </div>
                  <div v-if="admissionInfo.reviewedAt" class="profile__admission-item">
                    <dt>Ngày xử lý hồ sơ</dt>
                    <dd>{{ admissionInfo.reviewedAt }}</dd>
                  </div>
                  <div v-if="admissionInfo.hasResult && admissionInfo.score" class="profile__admission-item">
                    <dt>Điểm xét tuyển</dt>
                    <dd><strong>{{ admissionInfo.score }}</strong></dd>
                  </div>
                  <div v-if="admissionInfo.hasResult && admissionInfo.priorityScore" class="profile__admission-item">
                    <dt>Điểm ưu tiên</dt>
                    <dd>{{ admissionInfo.priorityScore }}</dd>
                  </div>
                  <div v-if="admissionInfo.hasResult" class="profile__admission-item">
                    <dt>Phương thức xét tuyển</dt>
                    <dd>{{ admissionInfo.method }}</dd>
                  </div>
                  <div v-if="admissionInfo.hasResult" class="profile__admission-item">
                    <dt>Đối tượng ưu tiên</dt>
                    <dd>{{ admissionInfo.priority }}</dd>
                  </div>
                </dl>
                <Alert v-if="admissionInfo.reviewNote" type="info" title="Ghi chú hồ sơ">{{ admissionInfo.reviewNote }}</Alert>
              </Card>
              <Card v-else variant="outlined" padding="lg">
                <p>Chưa có hồ sơ tuyển sinh được liên kết với tài khoản này.</p>
                <Button variant="primary" icon="DocumentPlusIcon" @click="$router.push('/student/admission')">Xem đợt tuyển sinh</Button>
              </Card>
            </section>

            <!-- Quick Actions -->
            <section class="profile__section" aria-labelledby="actions-title">
              <h2 id="actions-title" class="profile__section-title">
                <ArrowRightIcon class="icon" aria-hidden="true" />
                Thao tác nhanh
              </h2>

              <Card variant="outlined" padding="lg">
                <div class="profile__quick-actions">
                  <Button variant="primary" fullWidth icon="MagnifyingGlassIcon" @click="$router.push('/student/result')">
                    Tra cứu kết quả chi tiết
                  </Button>
                  <Button variant="ghost" fullWidth icon="DocumentPlusIcon" @click="$router.push('/student/admission')">
                    Đăng ký tuyển sinh mới
                  </Button>
                </div>
              </Card>
            </section>

            <!-- Timeline -->
            <section v-if="admissionInfo.hasApplication" class="profile__section" aria-labelledby="timeline-title">
              <h2 id="timeline-title" class="profile__section-title">
                <ClockIcon class="icon" aria-hidden="true" />
                Lịch sử hồ sơ
              </h2>

              <Card variant="outlined" padding="none" class="profile__timeline-card">
                <div class="profile__timeline">
                  <div v-if="admissionInfo.submittedAt !== '—'" class="profile__timeline-item profile__timeline-item--completed">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">{{ admissionInfo.submittedAt }}</time>
                      <p class="profile__timeline-label">Đã nộp hồ sơ đăng ký</p>
                    </div>
                  </div>
                  <div v-if="admissionInfo.reviewedAt" class="profile__timeline-item profile__timeline-item--completed">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">{{ admissionInfo.reviewedAt }}</time>
                      <p class="profile__timeline-label">Hồ sơ được xử lý</p>
                    </div>
                  </div>
                  <div v-if="admissionInfo.publishedAt" class="profile__timeline-item profile__timeline-item--current">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">{{ admissionInfo.publishedAt }}</time>
                      <p class="profile__timeline-label">Đã công bố kết quả tuyển sinh</p>
                    </div>
                  </div>
                </div>
              </Card>
            </section>
          </div>
        </div>
      </div>
    </template>
  </PageLayout>
</template>

<style scoped>
/* ========================================
   STUDENT PROFILE INFO - Modern Design
   ======================================== */

.profile__container { animation: fadeSlideUp var(--duration-slow) var(--ease-out); }

/* Hero Card */
.profile__hero-card { position: relative; overflow: hidden; }
.profile__hero-card::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -50%;
  width: 100%;
  height: 100%;
  background: radial-gradient(ellipse, rgba(245, 158, 11, 0.1) 0%, transparent 70%);
  pointer-events: none;
}

.profile__hero-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: var(--space-6);
  position: relative;
  z-index: 1;
}

.profile__avatar-section { position: relative; }
.profile__avatar-section :deep(.avatar--2xl) { box-shadow: var(--shadow-xl); }

.profile__status-badge {
  position: absolute;
  bottom: var(--space-2);
  right: var(--space-2);
  animation: pulse 2s ease-in-out infinite;
}

.profile__role-badge { margin-bottom: var(--space-2); }

.profile__name {
  margin: 0;
  font-size: var(--text-3xl);
  font-weight: var(--weight-extrabold);
  color: var(--color-text-primary);
  letter-spacing: -0.02em;
}

.profile__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: center;
  gap: var(--space-3);
  margin: 0;
  font-size: var(--text-base);
  color: var(--color-text-secondary);
}
.profile__meta strong { color: var(--color-brand-700); }
.profile__divider { color: var(--color-text-tertiary); }

.profile__actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  width: 100%;
  justify-content: center;
  margin-top: var(--space-2);
}

/* Grid Layout */
.profile__grid {
  display: grid;
  grid-template-columns: 1fr 380px;
  gap: var(--space-6);
  margin-top: var(--space-6);
}

/* Sections */
.profile__section { animation: fadeSlideUp var(--duration-base) var(--ease-out) both; }

.profile__section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--space-4);
  flex-wrap: wrap;
  gap: var(--space-3);
}

.profile__section-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}
.profile__section-title .icon { width: 20px; height: 20px; color: var(--color-brand-600); }

.profile__doc-count {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  background: var(--color-neutral-100);
  padding: var(--space-1) var(--space-3);
  border-radius: var(--radius-full);
}

/* Info Cards */
.profile__info-card { overflow: hidden; }

.profile__info-grid {
  display: grid;
  grid-template-columns: 180px 1fr;
  gap: var(--space-4) var(--space-6);
}

.profile__info-item { min-width: 0; }
.profile__info-item--full { grid-column: 1 / -1; }

.profile__info-item dt {
  margin: 0 0 var(--space-1);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.profile__info-item dd {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  font-weight: var(--weight-medium);
  word-break: break-word;
}

.icon-inline {
  display: inline-flex;
  align-items: center;
  width: 16px;
  height: 16px;
  margin-right: var(--space-2);
  color: var(--color-brand-600);
  flex-shrink: 0;
}

/* Documents */
.profile__documents-card { overflow: hidden; }

.profile__documents-list { max-height: 300px; overflow-y: auto; }

.profile__document-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-4);
  border-bottom: 1px solid var(--color-border-primary);
  transition: background var(--duration-fast);
}
.profile__document-item:last-child { border-bottom: none; }
.profile__document-item:hover { background: var(--color-bg-tertiary); }

.profile__document-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
}
.profile__document-icon--FileTextIcon { background: var(--color-error-50); color: var(--color-error-600); }
.profile__document-icon--ImageIcon { background: var(--color-success-50); color: var(--color-success-600); }
.profile__document-icon--FileIcon { background: var(--color-neutral-100); color: var(--color-neutral-600); }
.profile__document-icon .icon { width: 20px; height: 20px; }

.profile__document-info { flex: 1; min-width: 0; }
.profile__document-name {
  margin: 0 0 2px;
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.profile__document-meta {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

/* Admission Card */
.profile__admission-card { position: sticky; top: calc(var(--header-height) + var(--space-6)); height: fit-content; }

.profile__admission-status {
  display: flex;
  gap: var(--space-4);
  margin-bottom: var(--space-4);
  padding-bottom: var(--space-4);
  border-bottom: 1px solid var(--color-border-primary);
}

.profile__admission-status-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: var(--radius-xl);
  flex-shrink: 0;
}
.profile__admission-status-icon--approved { background: var(--color-success-100); color: var(--color-success-600); }
.profile__admission-status-icon--pending { background: var(--color-warning-50); color: var(--color-warning-600); }
.profile__admission-status-icon--supplement { background: var(--color-info-50); color: var(--color-info-600); }
.profile__admission-status-icon--rejected { background: var(--color-error-50); color: var(--color-error-600); }
.profile__admission-status-icon .icon { width: 24px; height: 24px; }

.profile__admission-status-text { display: flex; flex-direction: column; justify-content: center; min-width: 0; }
.profile__admission-status-label {
  margin: 0 0 2px;
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.profile__admission-status-value {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.profile__admission-divider { height: 1px; background: var(--color-border-primary); margin: var(--space-4) 0; }

.profile__admission-grid {
  display: grid;
  grid-template-columns: 130px 1fr;
  gap: var(--space-3) var(--space-4);
}

.profile__admission-item dt {
  margin: 0;
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.profile__admission-item dd {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  font-weight: var(--weight-medium);
  word-break: break-word;
}
.profile__admission-item dd strong { color: var(--color-brand-700); }

/* Quick Actions */
.profile__quick-actions { display: flex; flex-direction: column; gap: var(--space-3); }

/* Timeline */
.profile__timeline-card { overflow: hidden; }

.profile__timeline { position: relative; padding-left: var(--space-6); }

.profile__timeline::before {
  content: '';
  position: absolute;
  left: 11px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: var(--color-border-primary);
  border-radius: 1px;
}

.profile__timeline-item {
  position: relative;
  display: flex;
  gap: var(--space-4);
  padding: var(--space-4) 0;
  min-height: 60px;
}

.profile__timeline-item:last-child { padding-bottom: 0; }

.profile__timeline-marker {
  position: absolute;
  left: -var(--space-6);
  top: var(--space-4);
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 1;
}

.profile__timeline-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--color-bg-secondary);
  border: 3px solid var(--color-brand-500);
  box-shadow: var(--shadow-sm);
  z-index: 2;
}

.profile__timeline-marker::after {
  content: '';
  position: absolute;
  top: 20px;
  bottom: -var(--space-4);
  left: 5px;
  width: 2px;
  background: var(--color-border-primary);
}
.profile__timeline-item:last-child .profile__timeline-marker::after { display: none; }

.profile__timeline-item--completed .profile__timeline-dot {
  background: var(--color-success-500);
  border-color: var(--color-success-500);
}

.profile__timeline-item--current .profile__timeline-dot {
  background: var(--color-brand-500);
  border-color: var(--color-brand-500);
  box-shadow: 0 0 0 4px var(--color-brand-100);
  animation: pulse 2s ease-in-out infinite;
}

.profile__timeline-content { flex: 1; min-width: 0; }
.profile__timeline-time {
  display: block;
  margin-bottom: var(--space-1);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-brand-600);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.profile__timeline-label {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  line-height: var(--leading-normal);
}

.profile__timeline-item--completed .profile__timeline-label { color: var(--color-text-secondary); }

/* Responsive */
@media (max-width: 1024px) {
  .profile__grid { grid-template-columns: 1fr; }
  .profile__col--sidebar { order: -1; }
  .profile__admission-card { position: static; }
}

@media (max-width: 768px) {
  .profile__hero-content { text-align: center; }
  .profile__actions { justify-content: center; }

  .profile__info-grid { grid-template-columns: 1fr; gap: var(--space-3); }
  .profile__info-item dt { font-weight: var(--weight-semibold); color: var(--color-text-secondary); }
  .profile__info-item--full { grid-column: auto; }

  .profile__admission-grid { grid-template-columns: 1fr; gap: var(--space-2) var(--space-4); }
  .profile__admission-item dt { font-weight: var(--weight-semibold); color: var(--color-text-secondary); }
}
</style>