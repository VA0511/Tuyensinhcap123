// Vietnamese messages for system-admin API errors.
const ERROR_MESSAGES: Record<string, string> = {
  province_not_found: 'Không tìm thấy tỉnh/thành phố.',
  province_exists: 'Mã tỉnh/thành phố đã tồn tại.',
  node_not_found: 'Không tìm thấy node.',
  node_exists: 'Mã node đã tồn tại.',
  node_in_use: 'Node đang được dùng trong mapping tỉnh – năm học, không thể xóa.',
  academic_year_not_found: 'Không tìm thấy năm học.',
  academic_year_exists: 'Mã năm học đã tồn tại.',
  route_not_found: 'Không tìm thấy mapping.',
  route_reference_missing: 'Tỉnh, năm học hoặc node không tồn tại.',
  forbidden: 'Bạn không có quyền System Admin.',
}

// Validation messages returned by the backend, translated for display.
const VALIDATION_MESSAGES: Record<string, string> = {
  'Province code must be 2-20 letters, digits or underscores': 'Mã tỉnh gồm 2–20 ký tự chữ, số hoặc dấu gạch dưới.',
  'Province name is required': 'Vui lòng nhập tên tỉnh/thành phố.',
  "Node code must be 2-60 letters, digits, '_' or '-'": 'Mã node gồm 2–60 ký tự chữ, số, "_" hoặc "-".',
  'Node name is required': 'Vui lòng nhập tên node.',
  'Connection variable must start with PROVINCE_DATABASE_URL_ or NODE_DATABASE_URL_':
    'Biến kết nối phải bắt đầu bằng PROVINCE_DATABASE_URL_ hoặc NODE_DATABASE_URL_.',
  'Status must be active, maintenance or disabled': 'Trạng thái không hợp lệ.',
  'Academic year code must look like 2026-2027': 'Mã năm học phải có dạng 2026-2027.',
  'Display name is required': 'Vui lòng nhập tên hiển thị.',
  'Start date must be a valid date (YYYY-MM-DD)': 'Ngày bắt đầu không hợp lệ.',
  'End date must be a valid date (YYYY-MM-DD)': 'Ngày kết thúc không hợp lệ.',
  'End date must not be before the start date': 'Ngày kết thúc phải sau ngày bắt đầu.',
  'Province, academic year and node are required': 'Vui lòng chọn tỉnh, năm học và node.',
}

export const systemAdminErrorMessage = (err: unknown, fallback: string): string => {
  const data = (err as { response?: { data?: { error?: string; message?: string } } })?.response?.data
  if (!data) return fallback
  if (data.error === 'validation_error' && data.message) {
    return VALIDATION_MESSAGES[data.message] || data.message
  }
  return (data.error && ERROR_MESSAGES[data.error]) || fallback
}

export const formatDate = (value?: string | null): string => {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString('vi-VN')
}

export const NODE_STATUS_LABELS: Record<string, string> = {
  active: 'Hoạt động',
  maintenance: 'Bảo trì',
  disabled: 'Vô hiệu',
}
