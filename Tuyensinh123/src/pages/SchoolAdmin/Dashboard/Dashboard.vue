<template>
  <PageLayout :title="String($route.meta.title ?? 'Tổng quan trường')" :subtitle="String($route.meta.description ?? 'Theo dõi tình hình tuyển sinh trường.')">
    <section class="school-dashboard__hero" aria-labelledby="school-welcome-title">
      <Card variant="elevated" padding="lg" class="school-dashboard__welcome-card">
        <div class="school-dashboard__welcome-content">
          <Badge variant="brand" size="sm" class="school-dashboard__badge">ADMIN TRƯỜNG</Badge>
          <h1 id="school-welcome-title" class="school-dashboard__welcome-title">{{ settings.name || 'Thông tin trường' }}</h1>
          <p class="school-dashboard__welcome-description">Mã trường {{ settings.code || '—' }} • Quản lý hồ sơ, chỉ tiêu và nhập học.</p>
          <div class="school-dashboard__actions">
            <Button variant="primary" size="lg" icon="DocumentListIcon" @click="router.push('/school-admin/applications')">Duyệt hồ sơ</Button>
            <Button variant="outline" size="lg" icon="ChartBarIcon" @click="router.push('/school-admin/reports')">Xem báo cáo</Button>
          </div>
        </div>
        <div class="school-dashboard__stats" role="list" aria-label="Thống kê tuyển sinh">
          <div v-for="stat in quickStats" :key="stat.label" class="school-dashboard__stat" role="listitem">
            <div class="school-dashboard__stat-icon" :style="{ background: stat.bg, color: stat.color }">
              <component :is="stat.icon" class="icon" aria-hidden="true" />
            </div>
            <div><p class="school-dashboard__stat-value">{{ stat.value }}</p><p class="school-dashboard__stat-label">{{ stat.label }}</p></div>
          </div>
        </div>
      </Card>
    </section>

    <div class="school-dashboard__grid">
      <section class="school-dashboard__section" aria-labelledby="recent-title">
        <div class="school-dashboard__section-header">
          <h2 id="recent-title" class="school-dashboard__section-title">Hồ sơ đăng ký gần đây</h2>
          <Button variant="ghost" size="sm" @click="router.push('/school-admin/applications')">Xem tất cả</Button>
        </div>
        <Card variant="elevated" padding="none">
          <div class="school-dashboard__applications">
            <div v-for="app in recentApplications" :key="app.id" class="school-dashboard__application">
              <div class="school-dashboard__application-main">
                <Badge :variant="app.variant" size="sm" :dot="true">{{ app.status }}</Badge>
                <h3>{{ app.student }}</h3>
                <p>{{ app.id }} • Nguyện vọng {{ app.wish }} • {{ app.date }}</p>
              </div>
              <Button variant="ghost" size="sm" @click="openApplications">Chi tiết</Button>
            </div>
          </div>
        </Card>
      </section>

      <section class="school-dashboard__section" aria-labelledby="status-title">
        <div class="school-dashboard__section-header"><h2 id="status-title" class="school-dashboard__section-title">Trạng thái hồ sơ</h2></div>
        <Card variant="elevated" padding="lg">
          <div class="school-dashboard__status-list">
            <div v-for="item in statusData" :key="item.label" class="school-dashboard__status">
              <div><span>{{ item.label }}</span><strong>{{ item.count }}</strong></div>
              <div class="school-dashboard__status-track"><span :style="{ width: item.percent + '%' }" :class="`school-dashboard__status-fill--${item.type}`" /></div>
            </div>
          </div>
        </Card>
      </section>
    </div>
  </PageLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { DocumentListIcon, ChartBarIcon, AcademicCapIcon, ClockIcon, UserCircleIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolApplication } from '@/services/api'
import { useToast } from '@/composables/useToast'

const route = useRoute()
void route
const router = useRouter()
const toast = useToast()
const settings = ref({ name: '', code: '' })
const quickStats = ref([
  { label: 'Hồ sơ đăng ký', value: 0, icon: DocumentListIcon, color: 'var(--color-brand-700)', bg: 'var(--color-brand-100)' },
  { label: 'Chờ duyệt', value: 0, icon: ClockIcon, color: 'var(--color-warning-700)', bg: 'var(--color-warning-50)' },
  { label: 'Đã duyệt', value: 0, icon: UserCircleIcon, color: 'var(--color-success-700)', bg: 'var(--color-success-50)' },
  { label: 'Chỉ tiêu còn lại', value: 0, icon: AcademicCapIcon, color: 'var(--color-info-700)', bg: 'var(--color-info-50)' },
])
const recentApplications = ref<Array<{ id: string; student: string; wish: number; date: string; status: string; variant: 'warning' | 'success' | 'info' | 'error' }>>([])
const statusData = ref<Array<{ label: string; count: number; percent: number; type: string }>>([])

const formatDate = (value?: string | null) => value ? new Date(value).toLocaleDateString('vi-VN') : '—'
const applicationStatus = (status: string) => ({ submitted: 'Chờ duyệt', under_review: 'Chờ duyệt', approved: 'Đã duyệt', needs_correction: 'Cần bổ sung', rejected: 'Từ chối' }[status] ?? status)
const getApiError = (error: unknown) => {
  const response = error as { response?: { data?: { message?: string; error?: string } } }
  return response.response?.data?.message ?? response.response?.data?.error ?? 'Vui lòng thử lại sau.'
}

onMounted(async () => {
  try {
    const stats = await schoolAdminApi.getDashboard()
    quickStats.value = [
      { ...quickStats.value[0]!, value: stats.total_applications },
      { ...quickStats.value[1]!, value: stats.pending_review },
      { ...quickStats.value[2]!, value: stats.approved },
      { ...quickStats.value[3]!, value: stats.remaining_quota },
    ]
    const max = Math.max(stats.total_applications, 1)
    statusData.value = [
      { label: 'Chờ duyệt', count: stats.pending_review, percent: stats.pending_review / max * 100, type: 'warning' },
      { label: 'Đã duyệt', count: stats.approved, percent: stats.approved / max * 100, type: 'success' },
      { label: 'Cần bổ sung', count: stats.need_supplement, percent: stats.need_supplement / max * 100, type: 'info' },
      { label: 'Từ chối', count: stats.rejected, percent: stats.rejected / max * 100, type: 'error' },
    ]
  } catch (error) { toast.error('Không thể tải thống kê trường', getApiError(error)) }

  try {
    const applications: SchoolApplication[] = await schoolAdminApi.listApplications()
    recentApplications.value = applications.slice(0, 3).map(application => ({
      id: application.application_no,
      student: application.student_name,
      wish: application.wish,
      date: formatDate(application.submitted_at),
      status: applicationStatus(application.status),
      variant: application.status === 'approved' ? 'success' : application.status === 'rejected' ? 'error' : application.status === 'needs_correction' ? 'info' : 'warning',
    }))
  } catch (error) { toast.error('Không thể tải hồ sơ gần đây', getApiError(error)) }

  try {
    const loaded = await schoolAdminApi.getSettings()
    settings.value = { name: loaded.name, code: loaded.code }
  } catch (error) { toast.error('Không thể tải thông tin trường', getApiError(error)) }
})

const openApplications = () => router.push('/school-admin/applications')
</script>

<style scoped src="./Dashboard.css"></style>
