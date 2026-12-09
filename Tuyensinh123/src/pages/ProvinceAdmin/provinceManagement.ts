// Shared labels and error messages for the province administrator's write forms.

export const EXAM_STATUS_OPTIONS = [
  { value: 'draft', label: 'Bản nháp' },
  { value: 'published', label: 'Sắp mở' },
  { value: 'open', label: 'Đang mở' },
  { value: 'closed', label: 'Đã đóng' },
  { value: 'completed', label: 'Đã hoàn thành' },
  { value: 'cancelled', label: 'Đã hủy' },
] as const

export const EDUCATION_STAGE_OPTIONS = [
  { value: 'preschool', label: 'Mầm non' },
  { value: 'primary', label: 'Tiểu học (Cấp 1)' },
  { value: 'lower_secondary', label: 'THCS (Cấp 2)' },
  { value: 'upper_secondary', label: 'THPT (Cấp 3)' },
] as const

export const SCHOOL_TYPE_OPTIONS = [
  { value: 'preschool', label: 'Mầm non' },
  { value: 'primary', label: 'Tiểu học (Cấp 1)' },
  { value: 'lower_secondary', label: 'THCS (Cấp 2)' },
  { value: 'upper_secondary', label: 'THPT (Cấp 3)' },
  { value: 'combined', label: 'Liên cấp' },
  { value: 'other', label: 'Khác' },
] as const

const ERROR_MESSAGES: Record<string, string> = {
  province_assignment_missing: 'Tài khoản chưa được gán quản trị tỉnh.',
  permission_denied: 'Tài khoản không có quyền thực hiện thao tác này. Hãy đăng nhập lại nếu quyền vừa được cấp.',
  exam_not_found: 'Không tìm thấy kỳ thi.',
  exam_code_exists: 'Mã kỳ thi đã tồn tại.',
  academic_year_missing: 'Năm học không tồn tại.',
  invalid_exam_dates: 'Thời gian đóng nhận hồ sơ phải sau thời gian mở.',
  school_not_found: 'Không tìm thấy trường.',
  school_code_exists: 'Mã trường đã tồn tại.',
  district_missing: 'Huyện/quận không tồn tại.',
  province_unavailable: 'Cơ sở dữ liệu của tỉnh đang không khả dụng.',
  application_not_found: 'Hồ sơ không còn trong phạm vi xử lý hoặc đã bị rút. Vui lòng tải lại danh sách.',
  province_required: 'Vui lòng chọn tỉnh/thành phố làm việc.',
}

const VALIDATION_MESSAGES: Record<string, string> = {
  "Exam code must be 2-50 letters, digits, '.', '_' or '-'": 'Mã kỳ thi gồm 2–50 ký tự chữ, số, ".", "_" hoặc "-".',
  'Exam name is required': 'Vui lòng nhập tên kỳ thi.',
  'Academic year is required': 'Vui lòng chọn năm học.',
  'Education stage is invalid': 'Cấp học không hợp lệ.',
  'Application opening time is invalid': 'Thời gian mở nhận hồ sơ không hợp lệ.',
  'Application closing time is invalid': 'Thời gian đóng nhận hồ sơ không hợp lệ.',
  'Application closing time must be after opening time': 'Thời gian đóng nhận hồ sơ phải sau thời gian mở.',
  'Exam date must be a valid date (YYYY-MM-DD)': 'Ngày thi không hợp lệ.',
  'Exam status is invalid': 'Trạng thái kỳ thi không hợp lệ.',
  "School code must be 2-50 letters, digits, '.', '_' or '-'": 'Mã trường gồm 2–50 ký tự chữ, số, ".", "_" hoặc "-".',
  'School name is required': 'Vui lòng nhập tên trường.',
  'School type is invalid': 'Loại trường không hợp lệ.',
  'District is invalid': 'Huyện/quận không hợp lệ.',
  'Address is too long': 'Địa chỉ quá dài.',
  'Contact email is invalid': 'Email liên hệ không hợp lệ.',
  'Phone number is invalid': 'Số điện thoại không hợp lệ.',
  'Invalid application status': 'Trạng thái hồ sơ không hợp lệ.',
  'Support email is invalid': 'Email hỗ trợ không hợp lệ.',
  'Hotline is invalid': 'Hotline không hợp lệ.',
  'The notice is at most 1000 characters': 'Thông báo tối đa 1000 ký tự.',
  'The number of choices must be between 1 and 5': 'Số nguyện vọng phải từ 1 đến 5.',
}

export const provinceErrorMessage = (err: unknown, fallback: string): string => {
  const data = (err as { response?: { data?: { error?: string; message?: string } } })?.response?.data
  if (!data) return fallback
  if (data.error === 'validation_error' && data.message) return VALIDATION_MESSAGES[data.message] || data.message
  return (data.error && ERROR_MESSAGES[data.error]) || fallback
}

// <input type="datetime-local"> works in local time without a zone.
export const toLocalInput = (iso?: string | null): string => {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export const fromLocalInput = (value: string): string => value ? new Date(value).toISOString() : ''
