<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Table from '@/components/ui/Table.vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import Alert from '@/components/ui/Alert.vue'
import { SearchIcon, AwardIcon, GraduationCapIcon, BuildingOfficeIcon, MapPinIcon, CalendarIcon, BadgeCheckIcon, ShieldCheckIcon, DownloadIcon, ArrowRightIcon, EyeIcon, HistoryIcon, ChevronRightIcon, XIcon, MagnifyingGlassIcon, ClockIcon, AlertCircleIcon, InfoIcon } from '@/components/ui/icons'
import { useToast } from '@/composables/useToast'

const historyColumns = [
  { key: 'query', label: 'Mã hồ sơ', width: '160px' },
  { key: 'status', label: 'Trạng thái', width: '140px' },
  { key: 'result', label: 'Học sinh', minWidth: '180px' },
  { key: 'timestamp', label: 'Thời gian', width: '180px' },
  { key: 'actions', label: '', width: '60px', sortable: false }
] as const

const router = useRouter()
const { success, error, warning, info } = useToast()

// Mock data for search results
const mockResults = [
  {
    id: 'HS2026-001234',
    studentName: 'NGUYỄN VĂN A',
    dob: '12/05/2014',
    school: 'THPT Chuyên Phan Bội Châu',
    province: 'Nghệ An',
    schoolYear: '2026 - 2027',
    educationLevel: 'Cấp 3 (THPT)',
    wish: 1,
    method: 'Xét tuyển thẳng',
    priority: 'Đối tượng ưu tiên',
    score: '38.5',
    status: 'approved',
    statusText: 'Trúng tuyển',
    submittedAt: '15/05/2024 14:30',
    reviewedAt: '20/06/2024 09:15',
    admissionLetter: true
  },
  {
    id: 'HS2026-001235',
    studentName: 'TRẦN THỊ B',
    dob: '23/08/2014',
    school: 'THPT Lương Thế Vinh',
    province: 'Hà Nội',
    schoolYear: '2026 - 2027',
    educationLevel: 'Cấp 3 (THPT)',
    wish: 2,
    method: 'Xét điểm thi',
    priority: 'Không',
    score: '32.75',
    status: 'approved',
    statusText: 'Trúng tuyển',
    submittedAt: '10/05/2024 09:15',
    reviewedAt: '22/06/2024 14:20',
    admissionLetter: true
  },
  {
    id: 'HS2026-001236',
    studentName: 'LÊ VĂN C',
    dob: '05/11/2014',
    school: 'THPT Nguyễn Huệ',
    province: 'TP. Hồ Chí Minh',
    schoolYear: '2026 - 2027',
    educationLevel: 'Cấp 3 (THPT)',
    wish: 1,
    method: 'Xét điểm thi',
    priority: 'Không',
    score: '28.00',
    status: 'rejected',
    statusText: 'Không trúng tuyển',
    submittedAt: '18/05/2024 16:45',
    reviewedAt: '25/06/2024 10:30',
    admissionLetter: false
  }
]

// Search state
const searchQuery = ref('')
const isSearching = ref(false)
const searchResult = ref<typeof mockResults[0] | null>(null)
const searchHistory = ref<Array<{ query: string; result: typeof mockResults[0] | null; timestamp: Date }>>([])
const hasSearched = ref(false)
const showHistory = ref(true)

// Load history from localStorage
onMounted(() => {
  const saved = localStorage.getItem('result_search_history')
  if (saved) {
    try {
      searchHistory.value = JSON.parse(saved).map((h: any) => ({
        ...h,
        timestamp: new Date(h.timestamp)
      }))
    } catch {
      searchHistory.value = []
    }
  }
})

const saveHistory = () => {
  localStorage.setItem('result_search_history', JSON.stringify(searchHistory.value.slice(0, 20)))
}

const validateRecordId = (id: string) => {
  // Format: HS + year + 6 digits or similar
  return /^HS\d{4}-\d{6}$/i.test(id.trim())
}

const search = async () => {
  const query = searchQuery.value.trim().toUpperCase()

  if (!query) {
    warning('Thiếu thông tin', 'Vui lòng nhập mã hồ sơ')
    return
  }

  if (!validateRecordId(query)) {
    error('Mã hồ sơ không hợp lệ', 'Mã hồ sơ phải có định dạng: HS2026-001234')
    return
  }

  isSearching.value = true
  hasSearched.value = true
  showHistory.value = false

  // Simulate API call
  await new Promise(resolve => setTimeout(resolve, 800))

  const found = mockResults.find(r => r.id.toUpperCase() === query)
  searchResult.value = found || null

  // Add to history
  searchHistory.value.unshift({
    query,
    result: found || null,
    timestamp: new Date()
  })
  searchHistory.value = searchHistory.value.slice(0, 20)
  saveHistory()

  isSearching.value = false

  if (found) {
    success('Tìm thấy kết quả', `Mã hồ sơ ${query} - ${found.statusText}`)
  } else {
    error('Không tìm thấy', `Không có hồ sơ nào khớp với mã ${query}`)
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  searchResult.value = null
  hasSearched.value = false
  showHistory.value = true
  info('Đã xóa', 'Đã xóa kết quả tra cứu')
}

const viewDetail = (recordId: string) => {
  const found = mockResults.find(r => r.id === recordId)
  if (found) {
    searchQuery.value = recordId
    searchResult.value = found
    hasSearched.value = true
    showHistory.value = false
  }
}

const downloadAdmissionLetter = (record: typeof mockResults[0]) => {
  if (record.admissionLetter) {
    success('Đang tải xuống', `Thông báo nhập học cho ${record.studentName}`)
  } else {
    warning('Không có thông báo', 'Hồ sơ này không có thông báo nhập học')
  }
}

const getStatusConfig = (status: string) => {
  const configs: Record<string, { variant: 'success' | 'error' | 'warning' | 'info' | 'neutral'; icon: string; label: string }> = {
    approved: { variant: 'success', icon: 'ShieldCheckIcon', label: 'Trúng tuyển' },
    rejected: { variant: 'error', icon: 'XIcon', label: 'Không trúng tuyển' },
    pending: { variant: 'warning', icon: 'ClockIcon', label: 'Đang xét duyệt' },
    supplement: { variant: 'info', icon: 'AlertCircleIcon', label: 'Bổ sung hồ sơ' }
  }
  return configs[status] || { variant: 'neutral', icon: 'InfoIcon', label: status }
}

const formatDate = (date: Date) => {
  return date.toLocaleString('vi-VN', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}
</script>

<template>
  <PageLayout title="Tra cứu kết quả" subtitle="Nhập mã hồ sơ để xem kết quả tuyển sinh của bạn">
    <template #default>
      <div class="result__container">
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
                  <p class="result__search-desc">Nhập mã hồ sơ (ví dụ: HS2026-001234) để xem kết quả xét tuyển của bạn</p>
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
                    placeholder="HS2026-001234"
                    :loading="isSearching"
                    :error="hasSearched && searchQuery && !validateRecordId(searchQuery) ? 'Mã hồ sơ không đúng định dạng (HS2026-001234)' : undefined"
                    @keydown.enter="search"
                    autocomplete="off"
                    inputmode="text"
                    class="result__input"
                  />
                  <div class="result__input-hint">
                    <span>Mã hồ sơ bắt đầu bằng <strong>HS</strong> + năm + 6 số</span>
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
                <Button variant="outline" size="md" icon="DownloadIcon" @click="downloadAdmissionLetter(searchResult)" :disabled="!searchResult.admissionLetter">
                  Tải thông báo
                </Button>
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
                  <span class="result__info-label">Trường trúng tuyển</span>
                  <p class="result__info-value">{{ searchResult.school }}</p>
                </div>
              </div>

              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--location">
                  <MapPinIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Tỉnh / Thành phố</span>
                  <p class="result__info-value">{{ searchResult.province }}</p>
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

              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--level">
                  <GraduationCapIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Cấp học</span>
                  <p class="result__info-value">{{ searchResult.educationLevel }}</p>
                </div>
              </div>

              <div class="result__info-item">
                <div class="result__info-icon result__info-icon--wish">
                  <AwardIcon aria-hidden="true" />
                </div>
                <div class="result__info-content">
                  <span class="result__info-label">Nguyện vọng</span>
                  <p class="result__info-value">Nguyện vọng {{ searchResult.wish }}</p>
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
              title="Hồ sơ đang được xử lý"
              :description="`Kết quả xét tuyển cho mã hồ sơ ${searchResult.id} chưa công bố. Vui lòng theo dõi thông báo từ Sở Giáo dục & Đào tạo. Thời gian dự kiến: cuối tháng 6.`"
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
                <div class="result__timeline-item" :class="searchResult.status === 'approved' ? 'result__timeline-item--completed' : 'result__timeline-item--current'">
                  <div class="result__timeline-marker" aria-hidden="true">
                    <span class="result__timeline-dot" />
                  </div>
                  <div class="result__timeline-content">
                    <time class="result__timeline-time">{{ searchResult.reviewedAt }}</time>
                    <p class="result__timeline-label">{{ searchResult.status === 'approved' ? 'Hồ sơ được duyệt' : 'Đang chờ kết quả duyệt' }}</p>
                  </div>
                </div>
                <div v-if="searchResult.status === 'approved'" class="result__timeline-item result__timeline-item--current">
                  <div class="result__timeline-marker" aria-hidden="true">
                    <span class="result__timeline-dot" />
                  </div>
                  <div class="result__timeline-content">
                    <time class="result__timeline-time">Chờ thông báo</time>
                    <p class="result__timeline-label">Công bố kết quả & Thông báo nhập học</p>
                  </div>
                </div>
              </div>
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
                  <li>Mã hồ sơ đúng định dạng: <code>HS2026-001234</code></li>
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
                <time class="result__history-time">{{ formatDate(row.timestamp) }}</time>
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
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(8px);
  border: 2px solid rgba(255, 255, 255, 0.3);
  box-shadow: var(--shadow-md);
}
.result__input:focus {
  border-color: white;
  box-shadow: var(--shadow-lg), 0 0 0 4px rgba(255, 255, 255, 0.3);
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