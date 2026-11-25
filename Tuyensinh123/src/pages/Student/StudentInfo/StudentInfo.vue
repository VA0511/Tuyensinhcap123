<script setup lang="ts">
import { ref, computed } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Avatar from '@/components/ui/Avatar.vue'
import Button from '@/components/ui/Button.vue'
import Alert from '@/components/ui/Alert.vue'
import { UserCircleIcon, CalendarIcon, MapPinIcon, PhoneIcon, MailIcon, BadgeCheckIcon, BuildingOfficeIcon, GraduationCapIcon, AwardIcon, ShieldCheckIcon, EditIcon, DownloadIcon, ArrowRightIcon, XIcon, FileTextIcon, ImageIcon, ClockIcon, AlertCircleIcon, InfoIcon, UsersIcon, DocumentPlusIcon, MagnifyingGlassIcon } from '@/components/ui/icons'
import { useToast } from '@/composables/useToast'

const { info, success } = useToast()

// Mock student data
const student = ref({
  id: 'HS2026-001234',
  fullName: 'NGUYỄN VĂN A',
  dob: '12/05/2014',
  gender: 'NAM',
  idNumber: '001200012345',
  address: 'Số 12, đường Lê Lợi, phường Vinh, thành phố Vinh, Nghệ An',
  avatar: undefined,
  class: '12A1',
  school: 'THPT Chuyên Phan Bội Châu',
  province: 'Nghệ An',
  schoolYear: '2026 - 2027',
  educationLevel: 'Cấp 3 (THPT)',
  status: 'active',
  admissionStatus: 'approved'
})

const parent = ref({
  fullName: 'NGUYỄN THỊ B',
  phone: '0987654321',
  email: 'parent@example.com',
  relationship: 'Mẹ',
  idNumber: '001200012346',
  occupation: 'Giáo viên',
  address: 'Số 12, đường Lê Lợi, phường Vinh, thành phố Vinh, Nghệ An'
})

const admissionInfo = ref({
  province: 'Nghệ An',
  schoolYear: '2026 - 2027',
  educationLevel: 'Cấp 3 (THPT)',
  school: 'THPT Chuyên Phan Bội Châu',
  wish: 1,
  method: 'Xét tuyển thẳng',
  priority: 'Đối tượng ưu tiên',
  score: '38.5',
  status: 'approved',
  statusText: 'Đã trúng tuyển',
  submittedAt: '15/05/2024 14:30',
  reviewedAt: '20/06/2024 09:15'
})

const documents = ref([
  { id: 1, name: 'Giấy khai sinh.pdf', type: 'application/pdf', size: 245760, uploadedAt: '15/05/2024' },
  { id: 2, name: 'Hoc_ba.jpg', type: 'image/jpeg', size: 1024000, uploadedAt: '15/05/2024' },
  { id: 3, name: 'CCCD_phu_huynh.pdf', type: 'application/pdf', size: 512000, uploadedAt: '15/05/2024' },
  { id: 4, name: 'Anh_3x4.jpg', type: 'image/jpeg', size: 256000, uploadedAt: '15/05/2024' }
])

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

const getFileIcon = (type: string) => {
  if (type.includes('pdf')) return 'FileTextIcon'
  if (type.includes('image')) return 'ImageIcon'
  return 'FileTextIcon'
}

const getStatusIcon = (status: string) => {
  const icons = { approved: 'ShieldCheckIcon', pending: 'ClockIcon', supplement: 'AlertCircleIcon', rejected: 'XIcon' }
  return icons[status as keyof typeof icons] || 'InfoIcon'
}

const calculateAge = (dob: string) => {
  const parts = dob.split('/').map(Number)
  const d = parts[0] ?? 0
  const m = parts[1] ?? 0
  const y = parts[2] ?? 0
  const birth = new Date(y, m - 1, d)
  const today = new Date()
  let age = today.getFullYear() - birth.getFullYear()
  const mDiff = today.getMonth() - birth.getMonth()
  if (mDiff < 0 || (mDiff === 0 && today.getDate() < birth.getDate())) age--
  return age
}

const downloadDocument = (doc: any) => {
  info('Tải xuống', `Đang tải ${doc.name}...`)
}

const editProfile = () => {
  info('Chức năng đang phát triển', 'Cập nhật hồ sơ sẽ có sẵn trong phiên bản tới')
}

const downloadAllDocuments = () => {
  info('Tải xuống', 'Đang nén và tải xuống tất cả tài liệu...')
}
</script>

<template>
  <PageLayout title="Hồ sơ học sinh" subtitle="Thông tin chi tiết hồ sơ tuyển sinh của bạn">
    <template #default>
      <div class="profile__container">
        <!-- Hero Profile Card -->
        <section class="profile__hero" aria-labelledby="profile-name">
          <Card variant="elevated" padding="lg" class="profile__hero-card">
            <div class="profile__hero-content">
              <div class="profile__avatar-section">
                <Avatar :src="student.avatar" :name="student.fullName" size="2xl" shape="circle" status="online" />
                <Badge v-if="admissionInfo.status === 'approved'" variant="success" size="md" class="profile__status-badge" dot>
                  {{ admissionInfo.statusText }}
                </Badge>
                <Badge v-else-if="admissionInfo.status === 'pending'" variant="warning" size="md" class="profile__status-badge" dot>
                  {{ admissionInfo.statusText }}
                </Badge>
                <Badge v-else variant="error" size="md" class="profile__status-badge" dot>
                  {{ admissionInfo.statusText }}
                </Badge>
              </div>

              <div class="profile__info">
                <Badge variant="brand" size="sm" class="profile__role-badge">
                  <GraduationCapIcon class="icon" style="width: 12px; height: 12px;" aria-hidden="true" />
                  HỌC SINH
                </Badge>
                <h1 id="profile-name" class="profile__name">{{ student.fullName }}</h1>
                <p class="profile__meta">
                  <span>Mã hồ sơ: <strong>{{ student.id }}</strong></span>
                  <span class="profile__divider" aria-hidden="true">•</span>
                  <span>{{ student.class }} • {{ student.school }}</span>
                </p>
              </div>

              <div class="profile__actions">
                <Button variant="outline" size="lg" icon="EditIcon" @click="editProfile">
                  Chỉnh sửa
                </Button>
                <Button variant="primary" size="lg" icon="DownloadIcon" @click="downloadAllDocuments">
                  Tải hồ sơ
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
                    <dd>{{ student.gender === 'NAM' ? 'Nam' : 'Nữ' }}</dd>
                  </div>
                  <div class="profile__info-item">
                    <dt>CCCD / Mã định danh</dt>
                    <dd>
                      <BadgeCheckIcon class="icon-inline" aria-hidden="true" />
                      {{ student.idNumber }}
                    </dd>
                  </div>
                  <div class="profile__info-item profile__info-item--full">
                    <dt>Địa chỉ thường trú</dt>
                    <dd>
                      <MapPinIcon class="icon-inline" aria-hidden="true" />
                      {{ student.address }}
                    </dd>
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
                    <dt>CCCD</dt>
                    <dd>{{ parent.idNumber }}</dd>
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

            <!-- Documents -->
            <section class="profile__section" aria-labelledby="documents-title">
              <header class="profile__section-header">
                <h2 id="documents-title" class="profile__section-title">
                  <FileTextIcon class="icon" aria-hidden="true" />
                  Hồ sơ đính kèm
                </h2>
                <span class="profile__doc-count">{{ documents.length }} tài liệu</span>
              </header>

              <Card variant="outlined" padding="none" class="profile__documents-card">
                <div class="profile__documents-list">
                  <div v-for="doc in documents" :key="doc.id" class="profile__document-item">
                    <div class="profile__document-icon" :class="`profile__document-icon--${getFileIcon(doc.type)}`">
                      <component :is="getFileIcon(doc.type)" class="icon" aria-hidden="true" />
                    </div>
                    <div class="profile__document-info">
                      <p class="profile__document-name">{{ doc.name }}</p>
                      <p class="profile__document-meta">
                        <span>{{ formatFileSize(doc.size) }}</span>
                        <span class="profile__divider" aria-hidden="true">•</span>
                        <span>Tải lên: {{ doc.uploadedAt }}</span>
                      </p>
                    </div>
                    <Button variant="ghost" size="sm" icon="DownloadIcon" @click="downloadDocument(doc)" aria-label="Tải xuống {{ doc.name }}" />
                  </div>
                </div>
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

              <Card variant="elevated" padding="lg" class="profile__admission-card">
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

                <dl class="profile__admission-grid">
                  <div class="profile__admission-item">
                    <dt>Tỉnh / Thành phố</dt>
                    <dd>
                      <MapPinIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.province }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Năm học</dt>
                    <dd>
                      <CalendarIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.schoolYear }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Cấp học</dt>
                    <dd>
                      <GraduationCapIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.educationLevel }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Trường đăng ký</dt>
                    <dd>
                      <BuildingOfficeIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.school }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Nguyện vọng</dt>
                    <dd>Nguyện vọng {{ admissionInfo.wish }}</dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Phương thức</dt>
                    <dd>{{ admissionInfo.method }}</dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Đối tượng ưu tiên</dt>
                    <dd>
                      <ShieldCheckIcon class="icon-inline" aria-hidden="true" />
                      {{ admissionInfo.priority }}
                    </dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Điểm xét tuyển</dt>
                    <dd><strong>{{ admissionInfo.score }}</strong></dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Ngày nộp hồ sơ</dt>
                    <dd>{{ admissionInfo.submittedAt }}</dd>
                  </div>
                  <div class="profile__admission-item">
                    <dt>Ngày duyệt</dt>
                    <dd>{{ admissionInfo.reviewedAt }}</dd>
                  </div>
                </dl>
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
                  <Button variant="outline" fullWidth icon="DownloadIcon" @click="downloadAllDocuments">
                    Tải thông báo nhập học
                  </Button>
                  <Button variant="ghost" fullWidth icon="DocumentPlusIcon" @click="$router.push('/student/admission')">
                    Đăng ký tuyển sinh mới
                  </Button>
                </div>
              </Card>
            </section>

            <!-- Timeline -->
            <section class="profile__section" aria-labelledby="timeline-title">
              <h2 id="timeline-title" class="profile__section-title">
                <ClockIcon class="icon" aria-hidden="true" />
                Lịch sử hồ sơ
              </h2>

              <Card variant="outlined" padding="none" class="profile__timeline-card">
                <div class="profile__timeline">
                  <div class="profile__timeline-item profile__timeline-item--completed">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">{{ admissionInfo.submittedAt }}</time>
                      <p class="profile__timeline-label">Đã nộp hồ sơ đăng ký</p>
                    </div>
                  </div>
                  <div class="profile__timeline-item profile__timeline-item--completed">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">{{ admissionInfo.reviewedAt }}</time>
                      <p class="profile__timeline-label">Hồ sơ được duyệt</p>
                    </div>
                  </div>
                  <div v-if="admissionInfo.status === 'approved'" class="profile__timeline-item profile__timeline-item--current">
                    <div class="profile__timeline-marker" aria-hidden="true">
                      <span class="profile__timeline-dot" />
                    </div>
                    <div class="profile__timeline-content">
                      <time class="profile__timeline-time">Chờ thông báo</time>
                      <p class="profile__timeline-label">Công bố kết quả & Thông báo nhập học</p>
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