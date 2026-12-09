<script setup lang="ts">
import { onMounted, ref, type Component } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Table from '@/components/ui/Table.vue'
import Alert from '@/components/ui/Alert.vue'
import { SearchIcon, AwardIcon, BuildingOfficeIcon, MapPinIcon, CalendarIcon, BadgeCheckIcon, ShieldCheckIcon, EyeIcon, HistoryIcon, XIcon, MagnifyingGlassIcon, ClockIcon, AlertCircleIcon, InfoIcon, GraduationCapIcon } from '@/components/ui/icons'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/composables/useAuth'
import { studentApi, type StudentAdmissionResult, type StudentApplication } from '@/services/api'

const router = useRouter()
// Student records live in the node of the province the session uses.
const authStore = useAuthStore()

interface ResultView {
  id: string
  studentName: string
  school: string
  schoolLabel: string
  schoolType: string
  district: string
  schoolYear: string
  programCode: string
  method: string
  priority: string
  score: string
  priorityScore: string
  status: string
  statusText: string
  submittedAt: string
  publishedAt: string
}
interface SearchHistoryEntry {
  query: string
  result: ResultView | null
  timestamp: Date
}

const historyColumns = [
  { key: 'query', header: 'Mã hồ sơ', width: '160px' },
  { key: 'status', header: 'Trạng thái', width: '140px' },
  { key: 'result', header: 'Học sinh', width: '180px' },
  { key: 'time', header: 'Thời gian', width: '180px' },
  { key: 'actions', header: '', width: '60px', sortable: false }
]

const { success, error, warning, info } = useToast()
const searchQuery = ref('')
const isSearching = ref(false)
const searchResult = ref<ResultView | null>(null)
const unpublishedApplication = ref<StudentApplication | null>(null)
const searchHistory = ref<SearchHistoryEntry[]>([])
const hasSearched = ref(false)
const showHistory = ref(true)
const studentName = ref('')
const applications = ref<StudentApplication[]>([])
const applicationsLoaded = ref(false)
const publishedResults = ref<StudentAdmissionResult[]>([])
const loadError = ref('')
const HISTORY_KEY = 'student_result_search_history'

const formatDate = (value?: string | null) => {
  if (!value) return '—'
  return new Date(value).toLocaleString('vi-VN', {
    day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit'
  })
}

const translateMethod = (value?: string | null) => {
  const labels: Record<string, string> = {
    xet_tuyen_thang: 'Xét tuyển thẳng', xet_hoc_ba: 'Xét học bạ',
    thi_tuyen_sinh: 'Thi tuyển sinh', xet_ket_hop: 'Xét tuyển kết hợp', khac: 'Khác'
  }
  return value ? labels[value] || value : '—'
}

const translatePriority = (value?: string | null) => {
  const labels: Record<string, string> = {
    doi_tuong_uu_tien: 'Đối tượng ưu tiên', doi_tuong_khuyen_khich: 'Đối tượng khuyến khích',
    khong_uu_tien: 'Không ưu tiên'
  }
  return value ? labels[value] || value : '—'
}

const schoolTypeLabel = (value: string) => {
  const labels: Record<string, string> = {
    preschool: 'Mầm non',
    primary: 'Tiểu học',
    secondary: 'Trung học',
    lower_secondary: 'Trung học cơ sở',
    upper_secondary: 'Trung học phổ thông',
    combined: 'Liên cấp',
    other: 'Khác'
  }
  return labels[value] || value
}

const toResultView = (result: StudentAdmissionResult): ResultView => {
  const application = applications.value.find(item => item.id === result.application_id)
  const choice = application?.choices[0]
  const states: Record<string, { status: string; label: string }> = {
    admitted: { status: 'approved', label: 'Trúng tuyển' },
    waitlisted: { status: 'pending', label: 'Danh sách chờ' },
    not_admitted: { status: 'rejected', label: 'Không trúng tuyển' },
    pending: { status: 'pending', label: 'Đang chờ kết quả' }
  }
  const state = states[result.result_code] || { status: 'pending', label: 'Đang chờ kết quả' }
  const score = result.total_score ?? result.score
  const isAdmitted = result.result_code === 'admitted'
  return {
    id: result.application_no,
    studentName: studentName.value || '—',
    school: result.admitted_school_name || choice?.school_name || '—',
    schoolLabel: isAdmitted ? 'Trường trúng tuyển' : 'Trường đăng ký nguyện vọng đầu',
    schoolType: result.admitted_school_type || choice?.school_type || '',
    district: result.admitted_district_name || choice?.district_name || '',
    schoolYear: application?.academic_year_name || '—',
    programCode: result.admitted_program_code || choice?.program_code || '',
    method: translateMethod(result.admission_method),
    priority: translatePriority(result.priority_category),
    score: score == null ? '—' : Number(score).toFixed(2),
    priorityScore: result.priority_score == null ? '' : Number(result.priority_score).toFixed(2),
    status: state.status,
    statusText: state.label,
    submittedAt: formatDate(result.submitted_at),
    publishedAt: formatDate(result.published_at)
  }
}

const saveHistory = () => {
  localStorage.setItem(HISTORY_KEY, JSON.stringify(searchHistory.value.slice(0, 20).map(item => ({
    query: item.query,
    timestamp: item.timestamp.toISOString()
  }))))
}

const loadHistory = () => {
  try {
    const saved = JSON.parse(localStorage.getItem(HISTORY_KEY) || '[]') as Array<{ query: string; timestamp: string }>
    const ownResults = new Map(publishedResults.value.map(result => [result.application_no.toUpperCase(), toResultView(result)]))
    searchHistory.value = saved
      .filter(item => ownResults.has(item.query.toUpperCase()))
      .map(item => ({
        query: item.query,
        result: ownResults.get(item.query.toUpperCase()) || null,
        timestamp: new Date(item.timestamp)
      }))
  } catch {
    searchHistory.value = []
  }
}

onMounted(async () => {
  // Nothing to load before the shared student account chooses a province.
  if (!authStore.provinceCode) return
  const [profileResult, applicationResult, resultsResult] = await Promise.allSettled([
    studentApi.getProfile(), studentApi.listApplications(), studentApi.listResults()
  ])
  if (profileResult.status === 'fulfilled') {
    studentName.value = profileResult.value.full_name
  }
  if (applicationResult.status === 'fulfilled') {
    applications.value = applicationResult.value
    applicationsLoaded.value = true
  }
  if (resultsResult.status === 'fulfilled') publishedResults.value = resultsResult.value
  if (profileResult.status === 'rejected' || applicationResult.status === 'rejected' || resultsResult.status === 'rejected') {
    loadError.value = 'Không thể tải dữ liệu kết quả của tài khoản này.'
    error('Không tải được dữ liệu', loadError.value)
  }
  loadHistory()
})

const validateRecordId = (id: string) => id.trim().length > 0 && id.trim().length <= 60

const search = async () => {
  const query = searchQuery.value.trim().toUpperCase()
  if (!query) {
    warning('Thiếu thông tin', 'Vui lòng nhập mã hồ sơ')
    return
  }
  if (!validateRecordId(query)) {
    error('Mã hồ sơ không hợp lệ', 'Mã hồ sơ không được vượt quá 60 ký tự')
    return
  }

  isSearching.value = true
  hasSearched.value = true
  showHistory.value = false
  searchResult.value = null
  unpublishedApplication.value = null
  try {
    const result = await studentApi.getResult(query)
    searchResult.value = toResultView(result)
    success('Tìm thấy kết quả', `Mã hồ sơ ${query} - ${searchResult.value.statusText}`)
  } catch (requestError: any) {
    if (requestError?.response?.status === 404) {
      unpublishedApplication.value = applications.value.find(
        application => application.application_no.toUpperCase() === query
      ) || null
      if (unpublishedApplication.value) {
        info('Chưa công bố kết quả', `Hồ sơ ${query} đã được ghi nhận nhưng chưa có kết quả công bố.`)
      } else if (!applicationsLoaded.value) {
        error('Chưa thể xác minh', 'Không thể đối chiếu mã hồ sơ với dữ liệu của tài khoản này. Vui lòng thử lại.')
      } else {
        error('Không tìm thấy', `Không tìm thấy hồ sơ của tài khoản này với mã ${query}.`)
      }
    } else {
      error('Tra cứu thất bại', 'Không thể kết nối để tra cứu kết quả. Vui lòng thử lại.')
    }
  } finally {
    searchHistory.value.unshift({ query, result: searchResult.value, timestamp: new Date() })
    searchHistory.value = searchHistory.value.slice(0, 20)
    saveHistory()
    isSearching.value = false
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  searchResult.value = null
  unpublishedApplication.value = null
  hasSearched.value = false
  showHistory.value = true
  info('Đã xóa', 'Đã xóa kết quả tra cứu')
}

const viewDetail = (record: string | SearchHistoryEntry) => {
  const recordId = typeof record === 'string' ? record : record.query
  const ownResult = publishedResults.value.find(result => result.application_no === recordId)
  if (!ownResult) return
  searchQuery.value = recordId
  searchResult.value = toResultView(ownResult)
  unpublishedApplication.value = null
  hasSearched.value = true
  showHistory.value = false
}

const getStatusConfig = (status: string) => {
  const configs: Record<string, { variant: 'success' | 'error' | 'warning' | 'info' | 'neutral'; icon: Component; label: string }> = {
    approved: { variant: 'success', icon: ShieldCheckIcon, label: 'Trúng tuyển' },
    rejected: { variant: 'error', icon: XIcon, label: 'Không trúng tuyển' },
    pending: { variant: 'warning', icon: ClockIcon, label: 'Đang xét duyệt' }
  }
  return configs[status] || { variant: 'neutral', icon: InfoIcon, label: status }
}

const formatHistoryDate = (date: Date) => date.toLocaleString('vi-VN', {
  day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit'
})
</script>

<template>
  <PageLayout title="Tra cứu kết quả" subtitle="Nhập mã hồ sơ để xem kết quả tuyển sinh của bạn">
    <template #default>
      <div class="result__container">
        <Alert
          v-if="!authStore.provinceCode"
          type="info"
          title="Chưa chọn tỉnh/thành phố"
          :action="{ label: 'Chọn tỉnh/thành phố', variant: 'primary' }"
          @action="router.push('/student/admission')"
        >
          Hồ sơ học sinh và kết quả được lưu theo từng tỉnh/thành phố. Chọn tỉnh/thành phố khi đăng ký tuyển sinh để xem.
        </Alert>
        <Alert v-if="loadError" type="warning" title="Dữ liệu chưa đầy đủ">{{ loadError }}</Alert>
        <!-- Search Hero Section -->
        <section class="result__search-section" aria-labelledby="search-title">
          <Card variant="elevated" padding="lg" class="result__search-card">
            <div class="result__search-content">
              <div class="result__search-header">
                <div>
                  <Badge variant="brand" size="sm" class="result__search-badge" dot>
                    <SearchIcon class="icon" style="width: 12px; height: 12px;" aria-hidden="true" />
                    TRA CỨU KẾT QUẢ
                  </Badge>
                  <h1 id="search-title" class="result__search-title">Tra cứu kết quả tuyển sinh</h1>
                  <p class="result__search-desc">Nhập mã hồ sơ của bạn để xem kết quả xét tuyển đã công bố</p>
                </div>
                <div class="result__search-illustration" aria-hidden="true">
                  <MagnifyingGlassIcon class="result__search-icon" />
                </div>
              </div>

              <div class="result__search-form">
                <div class="result__input-group">
                  <label for="record-id" class="result__input-label">Mã hồ sơ</label>
                  <Input
                    id="record-id"
                    v-model="searchQuery"
                    placeholder="Nhập mã hồ sơ đã được cấp"
                    :error="hasSearched && searchQuery && !validateRecordId(searchQuery) ? 'Mã hồ sơ tối đa 60 ký tự' : undefined"
                    :disabled="isSearching"
                    @keydown.enter="search"
                    autocomplete="off"
                    inputmode="text"
                    :maxlength="60"
                    class="result__input"
                  />
                  <div class="result__input-hint">
                    <span>Nhập chính xác mã hồ sơ đã được cấp</span>
                    <kbd class="result__kbd">Enter</kbd>
                    <span>để tra cứu</span>
                  </div>
                </div>

                <div class="result__search-actions">
                  <Button
                    variant="primary"
                    size="lg"
                    :loading="isSearching"
                    :disabled="!searchQuery.trim() || isSearching"
                    @click="search"
                    icon="SearchIcon"
                    class="result__search-btn"
                  >
                    Tra cứu ngay
                  </Button>
                  <Button
                    v-if="hasSearched"
                    variant="ghost"
                    size="lg"
                    @click="clearSearch"
                    icon="XIcon"
                    class="result__clear-btn"
                  >
                    Xóa kết quả
                  </Button>
                </div>
              </div>
            </div>
          </Card>
        </section>

        <!-- Result Display -->
        <section v-if="hasSearched && searchResult" class="result__detail-section" aria-labelledby="result-title">
          <Card variant="elevated" padding="lg" class="result__detail-card">
            <!-- Result Header -->
            <header class="result__detail-header">
              <div class="result__status-section">
                <Badge
                  :variant="getStatusConfig(searchResult.status).variant"
                  size="lg"
                  dot
                  class="result__status-badge"
                >
                  <component :is="getStatusConfig(searchResult.status).icon" class="icon" style="width: 14px; height: 14px;" aria-hidden="true" />
                  {{ getStatusConfig(searchResult.status).label }}
                </Badge>
                <div class="result__meta">
                  <h2 id="result-title" class="result__student-name">{{ searchResult.studentName }}</h2>
                  <p class="result__record-id">Mã hồ sơ: <strong>{{ searchResult.id }}</strong></p>
                </div>
              </div>

              <div class="result__detail-actions">
                <Button variant="primary" size="md" icon="EyeIcon" @click="$router.push('/student/info')">
                  Xem hồ sơ
                </Button>
              </div>
            </header>

            <!-- Admission Info Grid -->
            <div class="result__info-grid">
              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--school">
                  <BuildingOfficeIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">{{ searchResult.schoolLabel }}</span>
                  <p class="result__info-value">{{ searchResult.school }}</p>
                </div>
              </div>

              <div v-if="searchResult.schoolType" class="result__info-item">
                <div class="result__info-icon result__info-icon--location">
                  <GraduationCapIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Loại trường</span>
                  <p class="result__info-value">{{ schoolTypeLabel(searchResult.schoolType) }}</p>
                </div>
              </div>

              <div v-if="searchResult.district" class="result__info-item">
                <div class="result__info-icon result__info-icon--location">
                  <MapPinIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Quận / huyện</span>
                  <p class="result__info-value">{{ searchResult.district }}</p>
                </div>
              </div>

              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--year">
                  <CalendarIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Năm học</span>
                  <p class="result__info-value">{{ searchResult.schoolYear }}</p>
                </div>
              </div>

              <div v-if="searchResult.programCode" class="result__info-item">
                <div class="result__info-icon result__info-icon--wish">
                  <AwardIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Mã chương trình</span>
                  <p class="result__info-value">{{ searchResult.programCode }}</p>
                </div>
              </div>
              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--method">
                  <BadgeCheckIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Phương thức</span>
                  <p class="result__info-value">{{ searchResult.method }}</p>
                </div>
              </div>

              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--priority">
                  <ShieldCheckIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Đối tượng ưu tiên</span>
                  <p class="result__info-value">{{ searchResult.priority }}</p>
                </div>
              </div>

              <div class="result__info-item result__info-item--highlight">
                <div class="result__info-icon result__info-icon--score">
                  <BadgeCheckIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Điểm xét tuyển</span>
                  <p class="result__info-value result__score">{{ searchResult.score }} điểm</p>
                </div>
              </div>
              <div v-if="searchResult.priorityScore" class="result__info-item">
                <div class="result__info-icon result__info-icon--priority">
                  <ShieldCheckIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Điểm ưu tiên</span>
                  <p class="result__info-value">{{ searchResult.priorityScore }} điểm</p>
                </div>
              </div>
            </div>

            <!-- Notice Box -->
            <Alert
              v-if="searchResult.status === 'approved'"
              type="success"
              title="Chúc mừng! Bạn đã trúng tuyển"
              :description="`Học sinh ${searchResult.studentName} đã trúng tuyển vào trường ${searchResult.school}. Vui lòng chuẩn bị hồ sơ và đến làm thủ tục nhập học đúng hạn theo thông báo của trường.`"
              :closable="false"
              class="result__notice"
            />
            <Alert
              v-else-if="searchResult.status === 'rejected'"
              type="error"
              title="Kết quả chưa như mong đợi"
              :description="`Học sinh ${searchResult.studentName} không trúng tuyển vào trường ${searchResult.school}. Bạn có thể xem xét các nguyện vọng khác hoặc tham gia xét tuyển bổ sung (nếu có).`"
              :closable="false"
              class="result__notice"
            />
            <Alert
              v-else
              type="warning"
              title="Chưa có quyết định tuyển sinh"
              :description="`Kết quả cho mã hồ sơ ${searchResult.id} chưa có quyết định cuối cùng.`"
              :closable="false"
              class="result__notice"
            />

            <!-- Timeline -->
            <div class="result__timeline-section">
              <h3 class="result__timeline-title">
                <HistoryIcon class="icon" aria-hidden="true" />
                Lịch sử xử lý hồ sơ
              </h3>
              <div class="result__timeline">
                <div class="result__timeline-item result__timeline-item--completed">
                  <div class="result__timeline-marker" aria-hidden="true">
                    <span class="result__timeline-dot" />
                  </div>
                  <div class="result__timeline-content">
                    <time class="result__timeline-time">{{ searchResult.submittedAt }}</time>
                    <p class="result__timeline-label">Đã nộp hồ sơ đăng ký</p>
                  </div>
                </div>
                <div class="result__timeline-item result__timeline-item--completed">
                  <div class="result__timeline-marker" aria-hidden="true">
                    <span class="result__timeline-dot" />
                  </div>
                  <div class="result__timeline-content">
                    <time class="result__timeline-time">{{ searchResult.publishedAt }}</time>
                    <p class="result__timeline-label">Kết quả đã được công bố</p>
                  </div>
                </div>
              </div>
            </div>
          </Card>
        </section>

        <section v-else-if="hasSearched && unpublishedApplication" class="result__empty-section" aria-labelledby="unpublished-title">
          <Card variant="outlined" padding="lg" class="result__empty-card">
            <div class="result__empty-content">
              <div class="result__empty-icon" aria-hidden="true"><ClockIcon /></div>
              <h2 id="unpublished-title" class="result__empty-title">Hồ sơ chưa có kết quả công bố</h2>
              <p class="result__empty-desc">
                Mã hồ sơ <strong>{{ unpublishedApplication.application_no }}</strong> thuộc tài khoản của bạn
                cho đợt <strong>{{ unpublishedApplication.exam_name }}</strong>
                ({{ unpublishedApplication.academic_year_name }}). Kết quả sẽ hiển thị tại đây sau khi được công bố.
              </p>
              <Button variant="primary" size="lg" icon="SearchIcon" @click="clearSearch" class="result__empty-btn">
                Tra cứu mã khác
              </Button>
            </div>
          </Card>
        </section>

        <!-- Not Found State -->
        <section v-else-if="hasSearched && !searchResult" class="result__empty-section" aria-labelledby="empty-title">
          <Card variant="outlined" padding="lg" class="result__empty-card">
            <div class="result__empty-content">
              <div class="result__empty-icon" aria-hidden="true">
                <SearchIcon />
              </div>
              <h2 id="empty-title" class="result__empty-title">Không tìm thấy kết quả</h2>
              <p class="result__empty-desc">Không có hồ sơ nào khớp với mã <strong>{{ searchQuery.toUpperCase() }}</strong>. Vui lòng kiểm tra lại mã hồ sơ.</p>
              <div class="result__empty-tips">
                <h4>Một số lưu ý:</h4>
                <ul>
                  <li>Mã hồ sơ có thể bao gồm chữ cái, chữ số và dấu gạch nối</li>
                  <li>Kiểm tra kỹ năm học (ví dụ: 2026 cho năm học 2026-2027)</li>
                  <li>Mã hồ sơ phân biệt chữ hoa/chữ thường</li>
                  <li>Kết quả thường công bố vào cuối tháng 6</li>
                </ul>
              </div>
              <Button variant="primary" size="lg" icon="SearchIcon" @click="clearSearch" class="result__empty-btn">
                Tra cứu lại
              </Button>
            </div>
          </Card>
        </section>

        <!-- Search History -->
        <section v-if="showHistory && searchHistory.length > 0" class="result__history-section" aria-labelledby="history-title">
          <Card variant="outlined" padding="lg" class="result__history-card">
            <header class="result__history-header">
              <h3 id="history-title" class="result__history-title">
                <HistoryIcon class="icon" aria-hidden="true" />
                Lịch sử tra cứu gần đây
              </h3>
              <Badge variant="neutral" size="sm">{{ searchHistory.length }} lượt tra cứu</Badge>
            </header>

            <Table
              :columns="historyColumns"
              :data="searchHistory"
              :striped="true"
              :hoverable="true"
              :compact="true"
              @row-click="viewDetail"
              class="result__history-table"
            >
              <template #cell-query="{ row }">
                <div class="result__history-query">
                  <code class="result__history-code">{{ row.query }}</code>
                </div>
              </template>

              <template #cell-status="{ row }">
                <Badge
                  v-if="row.result"
                  :variant="getStatusConfig(row.result.status).variant"
                  size="sm"
                  dot
                >
                  {{ getStatusConfig(row.result.status).label }}
                </Badge>
                <Badge v-else variant="error" size="sm" dot> Không tìm thấy </Badge>
              </template>

              <template #cell-result="{ row }">
                <span v-if="row.result" class="result__history-student">{{ row.result.studentName }}</span>
                <span v-else class="result__history-none">—</span>
              </template>

              <template #cell-time="{ row }">
                <time class="result__history-time">{{ formatHistoryDate(row.timestamp) }}</time>
              </template>

              <template #cell-actions="{ row }">
                <Button
                  v-if="row.result"
                  variant="ghost"
                  size="sm"
                  icon="EyeIcon"
                  @click.stop="viewDetail(row.query)"
                  aria-label="Xem chi tiết {{ row.query }}"
                />
              </template>
            </Table>
          </Card>
        </section>

        <!-- Empty History -->
        <section v-if="showHistory && searchHistory.length === 0 && !hasSearched" class="result__empty-history" aria-labelledby="empty-history-title">
          <Card variant="outlined" padding="lg" class="result__empty-history-card">
            <div class="result__empty-history-content">
              <div class="result__empty-history-icon" aria-hidden="true">
                <HistoryIcon />
              </div>
              <h3 id="empty-history-title" class="result__empty-history-title">Chưa có lịch sử tra cứu</h3>
              <p class="result__empty-history-desc">Nhập mã hồ sơ ở trên để tra cứu kết quả tuyển sinh. Lịch sử tra cứu sẽ được lưu tại đây.</p>
            </div>
          </Card>
        </section>
      </div>
    </template>
  </PageLayout>
</template>

<style scoped>
/* ========================================
   STUDENT RESULT LOOKUP - Modern Design
   ======================================== */

.result__container {
  animation: fadeSlideUp var(--duration-slow) var(--ease-out);
}

/* Search Section */
.result__search-card {
  position: relative;
  overflow: hidden;
}
.result__search-card::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -50%;
  width: 100%;
  height: 100%;
  background: radial-gradient(ellipse, rgba(245, 158, 11, 0.1) 0%, transparent 70%);
  pointer-events: none;
}

.result__search-content {
  position: relative;
  z-index: 1;
  max-width: 720px;
  margin: 0 auto;
}

.result__search-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-6);
  margin-bottom: var(--space-8);
  flex-wrap: wrap;
}

.result__search-badge {
  margin-bottom: var(--space-3);
}

.result__search-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-2xl);
  font-weight: var(--weight-extrabold);
  color: var(--color-text-primary);
  letter-spacing: -0.02em;
}

.result__search-desc {
  margin: 0;
  font-size: var(--text-base);
  color: var(--color-text-secondary);
  max-width: 400px;
}

.result__search-illustration {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  border-radius: var(--radius-2xl);
  flex-shrink: 0;
}

.result__search-icon {
  width: 36px;
  height: 36px;
  color: var(--color-brand-700);
}

/* Search Form */
.result__search-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
}

.result__input-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.result__input-label {
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
}

.result__input {
  min-width: 0;
}

.result__input-hint {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  flex-wrap: wrap;
}
.result__input-hint strong { color: var(--color-text-secondary); }

.result__kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 28px;
  height: 20px;
  padding: 0 var(--space-2);
  font-family: var(--font-mono);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
  background: var(--color-neutral-200);
  border-radius: var(--radius-sm);
  border: 1px solid var(--color-border-primary);
}

.result__search-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
}

.result__search-btn {
  flex: 1;
  min-width: 200px;
}
.result__clear-btn {
  flex-shrink: 0;
}

/* Detail Section */
.result__detail-card {
  animation: slideUpFade var(--duration-base) var(--ease-out);
}

.result__detail-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-6);
  margin-bottom: var(--space-8);
  padding-bottom: var(--space-6);
  border-bottom: 1px solid var(--color-border-primary);
  flex-wrap: wrap;
}

.result__status-section {
  display: flex;
  align-items: flex-start;
  gap: var(--space-4);
  flex: 1;
  min-width: 280px;
}

.result__status-badge {
  flex-shrink: 0;
  margin-top: 2px;
}

.result__meta { display: flex; flex-direction: column; gap: var(--space-1); }
.result__student-name {
  margin: 0;
  font-size: var(--text-2xl);
  font-weight: var(--weight-extrabold);
  color: var(--color-text-primary);
  letter-spacing: -0.02em;
}
.result__record-id {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}
.result__record-id strong { color: var(--color-brand-700); }

.result__detail-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  flex-shrink: 0;
}

/* Info Grid */
.result__info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--space-4);
  margin-bottom: var(--space-6);
}

.result__info-item {
  display: flex;
  gap: var(--space-4);
  padding: var(--space-4);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  transition: all var(--duration-fast);
}
.result__info-item:hover {
  border-color: var(--color-brand-300);
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}

.result__info-item--highlight {
  grid-column: 1 / -1;
  background: linear-gradient(135deg, var(--color-brand-50) 0%, var(--color-warning-50) 100%);
  border-color: var(--color-brand-200);
}
.result__info-item--highlight:hover {
  border-color: var(--color-brand-400);
}

.result__info-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-lg);
  flex-shrink: 0;
  color: white;
}
.result__info-icon--school { background: linear-gradient(135deg, var(--color-brand-500), var(--color-brand-600)); }
.result__info-icon--location { background: linear-gradient(135deg, var(--color-success-500), var(--color-success-600)); }
.result__info-icon--year { background: linear-gradient(135deg, var(--color-info-500), var(--color-info-600)); }
.result__info-icon--level { background: linear-gradient(135deg, var(--color-warning-500), var(--color-warning-600)); }
.result__info-icon--wish { background: linear-gradient(135deg, var(--color-brand-500), var(--color-brand-600)); }
.result__info-icon--method { background: linear-gradient(135deg, var(--color-success-500), var(--color-success-600)); }
.result__info-icon--priority { background: linear-gradient(135deg, var(--color-info-500), var(--color-info-600)); }
.result__info-icon--score { background: linear-gradient(135deg, var(--color-warning-500), var(--color-brand-600)); }
.result__info-icon svg { width: 20px; height: 20px; }

.result__info-content { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.result__info-label {
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.result__info-value {
  margin: 0;
  font-size: var(--text-base);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
  word-break: break-word;
}

.result__score {
  font-size: var(--text-xl);
  font-weight: var(--weight-extrabold);
  color: var(--color-brand-700);
  font-family: var(--font-mono);
}

/* Notice */
.result__notice { margin-bottom: var(--space-6); }

/* Timeline */
.result__timeline-section { margin-top: var(--space-2); }

.result__timeline-title {
  margin: 0 0 var(--space-5);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.result__timeline-title .icon { width: 20px; height: 20px; color: var(--color-brand-600); }

.result__timeline {
  position: relative;
  padding-left: var(--space-6);
}
.result__timeline::before {
  content: '';
  position: absolute;
  left: 11px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: var(--color-border-primary);
  border-radius: 1px;
}

.result__timeline-item {
  position: relative;
  display: flex;
  gap: var(--space-4);
  padding: var(--space-4) 0;
  min-height: 60px;
}
.result__timeline-item:last-child { padding-bottom: 0; }

.result__timeline-marker {
  position: absolute;
  left: -var(--space-6);
  top: var(--space-4);
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 1;
}

.result__timeline-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--color-bg-secondary);
  border: 3px solid var(--color-brand-500);
  box-shadow: var(--shadow-sm);
  z-index: 2;
}

.result__timeline-marker::after {
  content: '';
  position: absolute;
  top: 20px;
  bottom: -var(--space-4);
  left: 5px;
  width: 2px;
  background: var(--color-border-primary);
}
.result__timeline-item:last-child .result__timeline-marker::after { display: none; }

.result__timeline-item--completed .result__timeline-dot {
  background: var(--color-success-500);
  border-color: var(--color-success-500);
}

.result__timeline-item--current .result__timeline-dot {
  background: var(--color-brand-500);
  border-color: var(--color-brand-500);
  box-shadow: 0 0 0 4px var(--color-brand-100);
  animation: pulse 2s ease-in-out infinite;
}

.result__timeline-content { flex: 1; min-width: 0; }
.result__timeline-time {
  display: block;
  margin-bottom: var(--space-1);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-brand-600);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.result__timeline-label {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  line-height: var(--leading-normal);
}

.result__timeline-item--completed .result__timeline-label { color: var(--color-text-secondary); }

/* Empty State */
.result__empty-card { max-width: 520px; margin: 0 auto; }

.result__empty-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: var(--space-5);
}

.result__empty-icon,
.result__empty-history-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  border-radius: var(--radius-2xl);
  background: var(--color-brand-100);
  color: var(--color-brand-600);
}
.result__empty-icon svg,
.result__empty-history-icon svg { width: 36px; height: 36px; }

.result__empty-title,
.result__empty-history-title {
  margin: 0;
  font-size: var(--text-xl);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}

.result__empty-desc,
.result__empty-history-desc {
  margin: 0;
  font-size: var(--text-base);
  color: var(--color-text-secondary);
  max-width: 400px;
}
.result__empty-desc strong { color: var(--color-brand-700); }

.result__empty-tips {
  width: 100%;
  max-width: 400px;
  padding: var(--space-5);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  text-align: left;
}
.result__empty-tips h4 {
  margin: 0 0 var(--space-3);
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
}
.result__empty-tips ul {
  margin: 0;
  padding-left: var(--space-5);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: var(--leading-relaxed);
}
.result__empty-tips li { margin-bottom: var(--space-2); }
.result__empty-tips li:last-child { margin-bottom: 0; }
.result__empty-tips code {
  font-family: var(--font-mono);
  font-size: var(--text-sm);
  background: var(--color-neutral-200);
  padding: 2px var(--space-2);
  border-radius: var(--radius-sm);
  color: var(--color-brand-700);
}

.result__empty-btn { min-width: 200px; }

/* History Section */
.result__history-card { overflow: hidden; }

.result__history-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--space-5);
  flex-wrap: wrap;
  gap: var(--space-3);
}

.result__history-title {
  margin: 0;
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--color-text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.result__history-title .icon { width: 20px; height: 20px; color: var(--color-brand-600); }

.result__history-table { width: 100%; }

.result__history-query { display: flex; align-items: center; }
.result__history-code {
  font-family: var(--font-mono);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--color-text-primary);
  background: var(--color-neutral-100);
  padding: var(--space-1) var(--space-3);
  border-radius: var(--radius-md);
}

.result__history-student {
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
}

.result__history-none {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.result__history-time {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums;
}

/* Empty History */
.result__empty-history-card { max-width: 520px; margin: 0 auto; }

.result__empty-history-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: var(--space-4);
}

/* Animations */
@keyframes slideUpFade {
  from {
    opacity: 0;
    transform: translateY(16px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* Responsive */
@media (max-width: 1024px) {
  .result__detail-header { flex-direction: column; align-items: flex-start; }
  .result__detail-actions { width: 100%; }
  .result__detail-actions :deep(.btn) { flex: 1; }
  .result__info-grid { grid-template-columns: 1fr; }
  .result__info-item--highlight { grid-column: auto; }
}

@media (max-width: 768px) {
  .result__search-header { flex-direction: column; align-items: stretch; text-align: center; }
  .result__search-illustration { margin: 0 auto; }
  .result__search-desc { max-width: none; }
  .result__search-actions { flex-direction: column; }
  .result__search-btn,
  .result__clear-btn { width: 100%; }

  .result__status-section { width: 100%; }
  .result__detail-actions { width: 100%; }
  .result__detail-actions :deep(.btn) { flex: 1; }

  .result__info-item { padding: var(--space-3); }
  .result__info-icon { width: 40px; height: 40px; }
}
</style>