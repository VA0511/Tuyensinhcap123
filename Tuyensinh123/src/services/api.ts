import type { AxiosInstance, AxiosRequestConfig, AxiosResponse, AxiosError } from 'axios'
import axios from 'axios'
import router from '@/router'

// API Base URL - uses Vite proxy in dev (proxies /api to backend:8080/api/v1)
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'

// Token storage keys
const ACCESS_TOKEN_KEY = 'access_token'
const REFRESH_TOKEN_KEY = 'refresh_token'

const refreshAccessToken = async (): Promise<void> => {
  const refreshToken = localStorage.getItem(REFRESH_TOKEN_KEY)
  if (!refreshToken) {
    throw new Error('No refresh token available')
  }

  const response = await axios.post<RefreshTokenResponse>(
    `${API_BASE_URL}/auth/refresh`,
    { refresh_token: refreshToken },
    { timeout: 30000, headers: { 'Content-Type': 'application/json' } }
  )
  localStorage.setItem(ACCESS_TOKEN_KEY, response.data.access_token)
  localStorage.setItem(REFRESH_TOKEN_KEY, response.data.refresh_token)
}

// Types
export interface LoginRequest {
  username: string
  password: string
  // Optional: when omitted the backend uses the province of the account's
  // roles (a student uses the province chosen at registration). Needed only
  // when the account belongs to several provinces.
  province_code?: string
  // Optional academic year; the backend uses the current year when omitted.
  year_code?: string
}

// System admin (gateway configuration)
export interface SystemOverview {
  province_count: number
  active_province_count: number
  node_count: number
  active_node_count: number
  route_count: number
  account_count: number
  province_admin_count: number
  current_year_code: string
  unrouted_provinces: string[]
}

export interface ManagedProvince {
  code: string
  name: string
  is_active: boolean
  route_count: number
  current_node?: string | null
  admin_count: number
  account_count: number
  created_at: string
  updated_at: string
}

export type DatabaseNodeStatus = 'active' | 'maintenance' | 'disabled'

export interface DatabaseNode {
  code: string
  name: string
  connection_env: string
  status: DatabaseNodeStatus
  description?: string | null
  route_count: number
  env_configured: boolean
  created_at: string
  updated_at: string
}

export interface NodeHealth {
  code: string
  env_configured: boolean
  reachable: boolean
  latency_ms: number
  message: string
}

export interface ManagedAcademicYear {
  code: string
  display_name: string
  starts_on: string
  ends_on: string
  is_current: boolean
  route_count: number
}

// Province management (exam configuration, schools, result publication)
export type EducationStage = 'preschool' | 'primary' | 'lower_secondary' | 'upper_secondary'
export type ExamStatus = 'draft' | 'published' | 'open' | 'closed' | 'completed' | 'cancelled'

export interface ProvinceAcademicYear {
  id: string
  code: string
  name: string
  is_current: boolean
}

export interface ExamDetail {
  id: string
  code: string
  name: string
  academic_year_id: string
  academic_year_code: string
  education_stage?: EducationStage | null
  application_opens_at?: string | null
  application_closes_at?: string | null
  exam_date?: string | null
  status: ExamStatus
  application_count: number
  published_result_count: number
}

export interface ExamRequest {
  code: string
  name: string
  academic_year_id: string
  education_stage: EducationStage | ''
  application_opens_at: string
  application_closes_at: string
  exam_date: string
  status: ExamStatus
}

export interface SchoolDetail {
  id: string
  code: string
  name: string
  type: string
  district_id?: string | null
  district_name: string
  address?: string | null
  contact_email?: string | null
  phone?: string | null
  is_active: boolean
}

export interface SchoolRequest {
  code: string
  name: string
  type: string
  district_id: string
  address: string
  contact_email: string
  phone: string
  is_active: boolean
}

export interface ResultPublication {
  exam_id: string
  admitted: number
  waitlisted: number
  not_admitted: number
  pending: number
  published_at: string
}

// User management (account creation by administrators)
export type ManagedRoleCode = 'province_admin' | 'department_admin' | 'district_admin' | 'school_admin' | 'teacher'
export type ManagedUnitType = 'province' | 'department' | 'district' | 'school'

export interface ManagedUser {
  id: string
  username: string
  display_name: string
  email?: string | null
  phone?: string | null
  status: string
  role_code: ManagedRoleCode
  province_code: string
  province_name: string
  unit_type: ManagedUnitType | ''
  unit_id?: string | null
  unit_name: string
  created_at: string
  last_login_at?: string | null
}

export interface UserManagementOptions {
  actor_role: 'system_admin' | 'province_admin' | 'department_admin' | 'district_admin'
  province_code: string
  roles: Array<{ role_code: ManagedRoleCode; unit_type: ManagedUnitType }>
  units: Array<{ id: string; code: string; name: string; type: ManagedUnitType; is_active: boolean }>
  provinces: Array<{ code: string; name: string; has_admin: boolean }>
}

export interface CreateUserRequest {
  username: string
  password: string
  display_name: string
  email: string
  phone: string
  role_code: ManagedRoleCode
  province_code?: string
  unit_id?: string
}

export interface ProvinceYearRoute {
  province_code: string
  province_name: string
  year_code: string
  year_name: string
  is_current_year: boolean
  node_code: string
  node_name: string
  node_status: DatabaseNodeStatus
  is_active: boolean
  updated_at: string
}

export interface ProvinceResponse {
  code: string
  name: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  account: AccountResponse
  // Province the session is bound to (empty for the system admin gateway).
  province_code: string
}

// 409 body when an account belongs to several provinces.
export interface ProvinceSelectionError {
  error: 'province_selection_required'
  message: string
  provinces: ProvinceResponse[]
}

export type StudentGender = 'male' | 'female' | 'other' | 'unspecified'
export type GuardianRelationship = 'mother' | 'father' | 'guardian' | 'other'

// Parents and guardians have no account: they are entered with the student.
export interface RegisterGuardianRequest {
  full_name: string
  relationship: GuardianRelationship
  phone: string
  email?: string
  occupation?: string
  address?: string
}

// A student account is shared by every province: the province is chosen when
// applying (authApi.selectProvince), not at registration.
export interface RegisterStudentRequest {
  username: string
  password: string
  last_name: string
  first_name: string
  // YYYY-MM-DD
  date_of_birth: string
  gender?: StudentGender | ''
  email?: string
  phone?: string
  guardian: RegisterGuardianRequest
}

export interface RegisterStudentResponse {
  account_id: string
  username: string
  display_name: string
}

// An item of the session's menu, returned by the gateway (GET /auth/menu).
export interface MenuItem {
  role_code: string
  key: string
  label: string
  path: string
  icon?: string
}

// Personal details of a shared student account, editable after registration.
export interface StudentDetails {
  last_name: string
  first_name: string
  // YYYY-MM-DD
  date_of_birth?: string
  gender?: StudentGender | ''
  email?: string
  phone?: string
  guardian?: RegisterGuardianRequest
  // false when the student still has to fill the details in
  complete: boolean
  // After an edit: provinces whose student record could not be updated yet.
  unsynced_provinces?: string[]
}

export type UpdateStudentDetailsRequest = Omit<RegisterStudentRequest, 'username' | 'password'>

// A province a student may apply in.
export interface StudentProvince {
  code: string
  name: string
  // The province already holds the student's record.
  enrolled: boolean
  student_code?: string | null
  // The province the session uses.
  current: boolean
}

export interface RefreshTokenRequest {
  refresh_token: string
}

export interface RefreshTokenResponse {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface AccountResponse {
  id: string
  username: string
  email: string | null
  display_name: string
  phone: string | null
  status: string
  roles: RoleResponse[]
  // Permissions of the roles active in the signed-in province (menu/route checks).
  permissions?: string[]
  // The province the session uses ('' when none is chosen yet).
  province_code?: string
}

export interface RoleResponse {
  role_code: string
  scope: string
  province_code: string | null
}

export interface UpdateProfileRequest {
  display_name?: string
  phone?: string
  email?: string
}

export interface ChangePasswordRequest {
  current_password: string
  new_password: string
}

export interface StudentGuardian {
  full_name: string
  phone?: string | null
  email?: string | null
  relationship: string
  occupation?: string | null
  address?: string | null
}

export interface StudentProfile {
  id: string
  student_code: string
  first_name: string
  last_name: string
  full_name: string
  date_of_birth: string
  gender?: string | null
  address?: string | null
  status: string
  school_name?: string | null
  school_type?: string | null
  district_name?: string | null
  class_name?: string | null
  class_year_name?: string | null
  guardian?: StudentGuardian | null
}

export interface StudentApplicationChoice {
  choice_number: number
  school_id: string
  school_code: string
  school_name: string
  school_type: string
  district_name?: string | null
  program_code?: string | null
  program_name?: string | null
}

export interface StudentApplication {
  id: string
  application_no: string
  exam_id: string
  exam_code: string
  exam_name: string
  academic_year_code: string
  academic_year_name: string
  application_opens_at?: string | null
  application_closes_at?: string | null
  exam_date?: string | null
  status: string
  current_school_name?: string | null
  submitted_at?: string | null
  reviewed_at?: string | null
  review_note?: string | null
  created_at: string
  choices: StudentApplicationChoice[]
}

export interface StudentAdmissionOptions {
  exams: Array<{
    id: string
    exam_code: string
    exam_name: string
    academic_year_code: string
    academic_year_name: string
    application_opens_at?: string | null
    application_closes_at?: string | null
    exam_date?: string | null
  }>
  schools: Array<{
    id: string
    school_code: string
    school_name: string
    school_type: string
    district_name?: string | null
    program_code: string
    program_name: string
  }>
  // Number of school choices an application may list (province setting).
  max_choices?: number
  // The province's admission contact details and notice.
  contact?: { support_email?: string; hotline?: string; notice?: string }
}

export interface StudentAdmissionResult {
  application_id: string
  application_no: string
  exam_name: string
  result_code: string
  score?: number | null
  priority_score?: number | null
  total_score?: number | null
  admission_method?: string | null
  priority_category?: string | null
  admitted_school_name?: string | null
  admitted_school_type?: string | null
  admitted_district_name?: string | null
  admitted_program_code?: string | null
  published_at?: string | null
  submitted_at?: string | null
}

export interface SchoolDashboardStats {
  total_applications: number
  pending_review: number
  approved: number
  rejected: number
  remaining_quota: number
  total_quota: number
}

export interface SchoolApplicationChoice {
  choice_number: number
  school_id: string
  school_code: string
  school_name: string
  school_type: string
  district_name?: string | null
  program_code?: string | null
  program_name?: string | null
}

export interface SchoolApplication {
  id: string
  application_no: string
  student_id: string
  student_name: string
  student_code: string
  date_of_birth: string
  current_school_name?: string | null
  current_class_name?: string | null
  wish: number
  school_name: string
  program_code?: string | null
  program_name?: string | null
  status: string
  submitted_at?: string | null
  reviewed_at?: string | null
  review_note?: string | null
  created_at: string
  choices: SchoolApplicationChoice[]
}

export interface SchoolQuota {
  id: string
  exam_id: string
  exam_name: string
  program_code: string
  program_name: string
  allocated_seats: number
  used_seats: number
  remaining_seats: number
  status: string
}

export interface SchoolClass {
  id: string
  class_code: string
  class_name: string
  grade_level: number
  academic_year_id: string
  academic_year_name: string
  student_count: number
}

export interface SchoolClassStudent {
  id: string
  student_code: string
  full_name: string
  current_class_name?: string | null
  current_school_name?: string | null
}

export interface SchoolEntranceExam {
  id: string
  exam_code: string
  exam_name: string
  application_opens_at?: string | null
  application_closes_at?: string | null
  exam_date?: string | null
  status: string
  applicant_count: number
}

export interface SchoolAnnouncement {
  id: string
  title: string
  body: string
  target_type: string
  target_id?: string | null
  published_at?: string | null
  expires_at?: string | null
  created_at: string
  updated_at: string
}

export interface SchoolReport {
  id: string
  report_type: string
  report_name: string
  period: string
  requested_by: string
  status: string
  created_at: string
  completed_at?: string | null
}

export interface SchoolSettings {
  id: string
  name: string
  code: string
  address: string
  email: string
  phone: string
  updated_at: string
}

export interface DistrictDashboardStats {
  district_name: string
  total_schools: number
  active_schools: number
  total_applications: number
  pending_applications: number
  approved_applications: number
  total_quota: number
  total_accounts: number
}

export interface DistrictSchool {
  id: string
  code: string
  name: string
  type: string
  district_name: string
  address: string
  email: string
  phone: string
  is_active: boolean
  application_count: number
  allocated_seats: number
  used_seats: number
}

export interface DistrictExam {
  id: string
  code: string
  name: string
  exam_date?: string | null
  status: string
  application_count: number
  allocated_seats: number
  used_seats: number
}

export interface DistrictApplication {
  id: string
  application_no: string
  student_name: string
  student_code: string
  date_of_birth: string
  school_name: string
  wish: number
  status: string
  submitted_at?: string | null
}

export interface DistrictAccount {
  id: string
  username: string
  display_name: string
  email?: string | null
  role_code: string
  status: string
  is_active: boolean
}

export interface DistrictReport {
  id: string
  report_type: string
  report_name: string
  period: string
  requested_by: string
  status: string
  created_at: string
  completed_at?: string | null
}

export interface ProvinceAdminStats {
  districts: number
  departments: number
  schools: number
  applications: number
  pending: number
  total_quota: number
  active_exams: number
}

export interface DepartmentAdminStats {
  name: string
  schools: number
  applications: number
  pending: number
  total_quota: number
  used_quota: number
  inspections: number
}

export interface AdminUnit {
  id: string
  code: string
  name: string
  type: 'district' | 'department'
  school_count: number
  student_count: number
  is_active: boolean
  created_at: string
}

export interface AdminSchool {
  id: string
  code: string
  name: string
  type: string
  district_name: string
  application_count: number
  allocated_seats: number
  used_seats: number
  is_active: boolean
}

// An administrator's decision on applications (POST .../applications/bulk-status).
export interface ApplicationReviewRequest {
  application_ids: string[]
  status: 'approved' | 'rejected'
  review_note?: string
}

// A province's admission rules and the contact details shown to students.
export interface AdmissionSettings {
  support_email: string
  hotline: string
  notice: string
  max_application_choices: number
  updated_at?: string
}

export interface AdmissionSettingsResponse {
  province_code: string
  province_name: string
  academic_year: string
  department_code?: string
  department_name?: string
  // The caller may change the settings.
  editable: boolean
  settings: AdmissionSettings
}

export interface AdminExam {
  id: string
  code: string
  name: string
  exam_date?: string | null
  status: string
  application_count: number
  allocated_seats: number
  used_seats: number
}

export interface AdminApplication {
  id: string
  application_no: string
  student_name: string
  student_code: string
  school_name: string
  district_name: string
  choice_number: number
  status: string
  submitted_at?: string | null
}

export interface ProvinceAdminQuota {
  id: string
  exam_id: string
  exam_name: string
  school_id: string
  school_code: string
  school_name: string
  school_type: string
  program_code: string
  program_name: string
  allocated_seats: number
  used_seats: number
}

export interface DepartmentAdminQuota {
  id: string
  exam_id: string
  exam_name: string
  program_code: string
  program_name: string
  allocated_seats: number
  used_seats: number
}

export interface AdminInspection {
  id: string
  school_name: string
  exam_name?: string | null
  inspection_type: string
  status: string
  scheduled_at?: string | null
  completed_at?: string | null
  findings?: string | null
}

export interface AdminReport {
  id: string
  report_type: string
  report_name: string
  period: string
  status: string
  created_at: string
  completed_at?: string | null
}

export interface ApiError {
  error: string
  message?: string
  code?: string
}

// Create axios instance
const createApiClient = (): AxiosInstance => {
  const client = axios.create({
    baseURL: API_BASE_URL,
    timeout: 30000,
    headers: {
      'Content-Type': 'application/json',
    },
  })

  // Request interceptor - add auth token
  client.interceptors.request.use(
    (config) => {
      const token = getAccessToken()
      if (token && config.headers) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    },
    (error) => Promise.reject(error)
  )

  // Response interceptor - handle token refresh
  client.interceptors.response.use(
    (response) => response,
    async (error: AxiosError<ApiError>) => {
      const originalRequest = error.config as AxiosRequestConfig & { _retry?: boolean }

      // If 401 and we haven't retried yet
      const isPublicAuthRequest = ['/auth/login', '/auth/register', '/auth/refresh', '/auth/logout', '/auth/select-province']
        .some((path) => originalRequest.url?.endsWith(path))

      if (error.response?.status === 401 && !isPublicAuthRequest && !originalRequest._retry) {
        originalRequest._retry = true

        try {
          await refreshAccessToken()
          // Retry original request with new token
          const token = getAccessToken()
          if (token && originalRequest.headers) {
            originalRequest.headers.Authorization = `Bearer ${token}`
          }
          return client(originalRequest)
        } catch (refreshError) {
          // Refresh failed - logout user
          clearTokens()
          router.push('/')
          return Promise.reject(refreshError)
        }
      }

      return Promise.reject(error)
    }
  )

  return client
}

// Token management
export const getAccessToken = (): string | null => {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export const getRefreshToken = (): string | null => {
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

export const setTokens = (accessToken: string, refreshToken: string): void => {
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
}

export const clearTokens = (): void => {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

export const isAuthenticated = (): boolean => {
  return !!getAccessToken()
}

// API client instance
const apiClient = createApiClient()

// Auth API
export const authApi = {
  async listProvinces(): Promise<ProvinceResponse[]> {
    const response = await apiClient.get<ProvinceResponse[]>('/auth/provinces')
    return response.data
  },

  // Login
  async login(credentials: LoginRequest): Promise<LoginResponse> {
    const response = await apiClient.post<LoginResponse>('/auth/login', credentials)
    return response.data
  },

  // Public self-registration of a student account shared by every province
  async registerStudent(data: RegisterStudentRequest): Promise<RegisterStudentResponse> {
    const response = await apiClient.post<RegisterStudentResponse>('/auth/register', data)
    return response.data
  },

  // Refresh token
  async refreshToken(refreshToken: string): Promise<RefreshTokenResponse> {
    const response = await apiClient.post<RefreshTokenResponse>('/auth/refresh', {
      refresh_token: refreshToken,
    })
    return response.data
  },

  // Logout
  async logout(refreshToken: string): Promise<void> {
    await apiClient.post('/auth/logout', { refresh_token: refreshToken })
  },

  // Get current user
  async me(): Promise<AccountResponse> {
    const response = await apiClient.get<AccountResponse>('/auth/me')
    return response.data
  },

  // Moves the session to another province (a student is enrolled there the
  // first time) and returns new tokens.
  async selectProvince(refreshToken: string, provinceCode: string): Promise<LoginResponse> {
    const response = await apiClient.post<LoginResponse>('/auth/select-province', {
      refresh_token: refreshToken,
      province_code: provinceCode,
    })
    return response.data
  },

  // Menu of the session: items of its active roles, filtered by permission.
  async getMenu(): Promise<MenuItem[]> {
    const response = await apiClient.get<MenuItem[]>('/auth/menu')
    return response.data
  },

  // Personal details of the signed-in student (with or without a province).
  async getStudentDetails(): Promise<StudentDetails> {
    const response = await apiClient.get<StudentDetails>('/auth/student-details')
    return response.data
  },

  // Saves edited personal details; the student records of every province the
  // student applied in are updated too.
  async updateStudentDetails(data: UpdateStudentDetailsRequest): Promise<StudentDetails> {
    const response = await apiClient.put<StudentDetails>('/auth/student-details', data)
    return response.data
  },

  // Provinces the signed-in student may apply in.
  async listStudentProvinces(): Promise<StudentProvince[]> {
    const response = await apiClient.get<StudentProvince[]>('/auth/student-provinces')
    return response.data
  },
}

// Account API
export const accountApi = {
  // Get profile
  async getProfile(): Promise<AccountResponse> {
    const response = await apiClient.get<AccountResponse>('/accounts/profile')
    return response.data
  },

  // Update profile
  async updateProfile(data: UpdateProfileRequest): Promise<AccountResponse> {
    const response = await apiClient.put<AccountResponse>('/accounts/profile', data)
    return response.data
  },

  // Change password
  async changePassword(data: ChangePasswordRequest): Promise<void> {
    await apiClient.post('/accounts/change-password', data)
  },
}

// Student-facing APIs; all records are scoped to the authenticated student.
export const studentApi = {
  async getProfile(): Promise<StudentProfile> {
    const response = await apiClient.get<StudentProfile>('/students/profile')
    return response.data
  },

  async getAdmissionOptions(examId?: string): Promise<StudentAdmissionOptions> {
    const response = await apiClient.get<StudentAdmissionOptions>('/students/admission-options', {
      params: examId ? { exam_id: examId } : undefined,
    })
    return response.data
  },

  async listApplications(): Promise<StudentApplication[]> {
    const response = await apiClient.get<StudentApplication[]>('/students/applications')
    return response.data
  },

  async getApplication(id: string): Promise<StudentApplication> {
    const response = await apiClient.get<StudentApplication>(`/students/applications/${encodeURIComponent(id)}`)
    return response.data
  },

  async createApplication(data: {
    exam_id: string
    choices: Array<{ school_id: string; program_code: string }>
  }): Promise<StudentApplication> {
    const response = await apiClient.post<StudentApplication>('/students/applications', data)
    return response.data
  },

  async listResults(): Promise<StudentAdmissionResult[]> {
    const response = await apiClient.get<StudentAdmissionResult[]>('/students/results')
    return response.data
  },

  async getResult(applicationNo: string): Promise<StudentAdmissionResult> {
    const response = await apiClient.get<StudentAdmissionResult>(
      `/students/results/${encodeURIComponent(applicationNo)}`
    )
    return response.data
  },
}

export const schoolAdminApi = {
  async getDashboard(): Promise<SchoolDashboardStats> {
    const response = await apiClient.get<SchoolDashboardStats>('/school-admin/dashboard')
    return response.data
  },

  async listApplications(params?: { status?: string; wish?: string; class?: string; search?: string }): Promise<SchoolApplication[]> {
    const response = await apiClient.get<SchoolApplication[]>('/school-admin/applications', { params })
    return response.data
  },

  async getApplication(id: string): Promise<SchoolApplication> {
    const response = await apiClient.get<SchoolApplication>(`/school-admin/applications/${encodeURIComponent(id)}`)
    return response.data
  },

  async updateApplicationStatus(id: string, data: { status: 'approved' | 'rejected'; review_note?: string }): Promise<SchoolApplication> {
    const response = await apiClient.put<SchoolApplication>(
      `/school-admin/applications/${encodeURIComponent(id)}/status`, data
    )
    return response.data
  },

  async bulkUpdateApplicationStatus(data: { application_ids: string[]; status: string; review_note?: string }): Promise<{ updated: number }> {
    const response = await apiClient.post<{ updated: number }>('/school-admin/applications/bulk-status', data)
    return response.data
  },

  async listQuotas(): Promise<SchoolQuota[]> {
    const response = await apiClient.get<SchoolQuota[]>('/school-admin/quotas')
    return response.data
  },

  async updateQuota(examId: string, programCode: string, allocatedSeats: number): Promise<void> {
    await apiClient.put(
      `/school-admin/quotas/${encodeURIComponent(examId)}/${encodeURIComponent(programCode)}`,
      { allocated_seats: allocatedSeats }
    )
  },

  async listClasses(): Promise<SchoolClass[]> {
    const response = await apiClient.get<SchoolClass[]>('/school-admin/classes')
    return response.data
  },

  async listClassStudents(): Promise<SchoolClassStudent[]> {
    const response = await apiClient.get<SchoolClassStudent[]>('/school-admin/classes/students')
    return response.data
  },

  async assignStudentToClass(studentId: string, classId: string): Promise<void> {
    await apiClient.post('/school-admin/classes/assign', { student_id: studentId, class_id: classId })
  },

  async listEntranceExams(): Promise<SchoolEntranceExam[]> {
    const response = await apiClient.get<SchoolEntranceExam[]>('/school-admin/entrance-exams')
    return response.data
  },

  async listAnnouncements(): Promise<SchoolAnnouncement[]> {
    const response = await apiClient.get<SchoolAnnouncement[]>('/school-admin/announcements')
    return response.data
  },

  async createAnnouncement(data: { title: string; body: string; published_at?: string; expires_at?: string }): Promise<SchoolAnnouncement> {
    const response = await apiClient.post<SchoolAnnouncement>('/school-admin/announcements', data)
    return response.data
  },

  async updateAnnouncement(id: string, data: Partial<Pick<SchoolAnnouncement, 'title' | 'body' | 'published_at' | 'expires_at'>>): Promise<SchoolAnnouncement> {
    const response = await apiClient.put<SchoolAnnouncement>(`/school-admin/announcements/${encodeURIComponent(id)}`, data)
    return response.data
  },

  async deleteAnnouncement(id: string): Promise<void> {
    await apiClient.delete(`/school-admin/announcements/${encodeURIComponent(id)}`)
  },

  async listReports(): Promise<SchoolReport[]> {
    const response = await apiClient.get<SchoolReport[]>('/school-admin/reports')
    return response.data
  },

  async getSettings(): Promise<SchoolSettings> {
    const response = await apiClient.get<SchoolSettings>('/school-admin/settings')
    return response.data
  },

  async updateSettings(data: Omit<SchoolSettings, 'id' | 'updated_at'>): Promise<SchoolSettings> {
    const response = await apiClient.put<SchoolSettings>('/school-admin/settings', data)
    return response.data
  },
}

// School-scoped operations shared by the school administrator and teachers:
// both review the applications of their own school and view its statistics.
export type SchoolStaffApi = Pick<typeof schoolAdminApi,
  'getDashboard' | 'listApplications' | 'getApplication' | 'updateApplicationStatus' |
  'bulkUpdateApplicationStatus' | 'listClasses' | 'listReports' | 'getSettings'>

// A teacher works in the school of their assignment. The API exposes only the
// operations a teacher may use; getSettings reads the school's details.
export const teacherApi: SchoolStaffApi = {
  async getDashboard() {
    const response = await apiClient.get<SchoolDashboardStats>('/teacher/dashboard')
    return response.data
  },

  async listApplications(params) {
    const response = await apiClient.get<SchoolApplication[]>('/teacher/applications', { params })
    return response.data
  },

  async getApplication(id) {
    const response = await apiClient.get<SchoolApplication>(`/teacher/applications/${encodeURIComponent(id)}`)
    return response.data
  },

  async updateApplicationStatus(id, data) {
    const response = await apiClient.put<SchoolApplication>(
      `/teacher/applications/${encodeURIComponent(id)}/status`, data
    )
    return response.data
  },

  async bulkUpdateApplicationStatus(data) {
    const response = await apiClient.post<{ updated: number }>('/teacher/applications/bulk-status', data)
    return response.data
  },

  async listClasses() {
    const response = await apiClient.get<SchoolClass[]>('/teacher/classes')
    return response.data
  },

  async listReports() {
    const response = await apiClient.get<SchoolReport[]>('/teacher/reports')
    return response.data
  },

  async getSettings() {
    const response = await apiClient.get<SchoolSettings>('/teacher/school')
    return response.data
  },
}

export const districtAdminApi = {
  async reviewApplications(data: ApplicationReviewRequest): Promise<{ updated: number }> {
    const response = await apiClient.post<{ updated: number }>('/district-admin/applications/bulk-status', data)
    return response.data
  },

  async getDashboard(): Promise<DistrictDashboardStats> {
    const response = await apiClient.get<DistrictDashboardStats>('/district-admin/dashboard')
    return response.data
  },

  async listSchools(): Promise<DistrictSchool[]> {
    const response = await apiClient.get<DistrictSchool[]>('/district-admin/schools')
    return response.data
  },

  async listExams(): Promise<DistrictExam[]> {
    const response = await apiClient.get<DistrictExam[]>('/district-admin/exams')
    return response.data
  },

  async listApplications(): Promise<DistrictApplication[]> {
    const response = await apiClient.get<DistrictApplication[]>('/district-admin/applications')
    return response.data
  },

  async listAccounts(): Promise<DistrictAccount[]> {
    const response = await apiClient.get<DistrictAccount[]>('/district-admin/accounts')
    return response.data
  },

  async listReports(): Promise<DistrictReport[]> {
    const response = await apiClient.get<DistrictReport[]>('/district-admin/reports')
    return response.data
  },
}

export const provinceAdminApi = {
  async reviewApplications(data: ApplicationReviewRequest): Promise<{ updated: number }> {
    const response = await apiClient.post<{ updated: number }>('/province-admin/applications/bulk-status', data)
    return response.data
  },
  async getSettings(): Promise<AdmissionSettingsResponse> {
    const response = await apiClient.get<AdmissionSettingsResponse>('/province-admin/settings')
    return response.data
  },
  async updateSettings(data: Omit<AdmissionSettings, 'updated_at'>): Promise<AdmissionSettingsResponse> {
    const response = await apiClient.put<AdmissionSettingsResponse>('/province-admin/settings', data)
    return response.data
  },
  async getDashboard(): Promise<ProvinceAdminStats> {
    const response = await apiClient.get<ProvinceAdminStats>('/province-admin/dashboard')
    return response.data
  },
  async listUnits(): Promise<AdminUnit[]> {
    const response = await apiClient.get<AdminUnit[]>('/province-admin/units')
    return response.data
  },
  async listSchools(): Promise<AdminSchool[]> {
    const response = await apiClient.get<AdminSchool[]>('/province-admin/schools')
    return response.data
  },
  async listExams(): Promise<AdminExam[]> {
    const response = await apiClient.get<AdminExam[]>('/province-admin/exams')
    return response.data
  },
  async listApplications(): Promise<AdminApplication[]> {
    const response = await apiClient.get<AdminApplication[]>('/province-admin/applications')
    return response.data
  },
  async listQuotas(): Promise<ProvinceAdminQuota[]> {
    const response = await apiClient.get<ProvinceAdminQuota[]>('/province-admin/quotas')
    return response.data
  },
  async listAccounts(): Promise<DistrictAccount[]> {
    const response = await apiClient.get<DistrictAccount[]>('/province-admin/accounts')
    return response.data
  },
  async listReports(): Promise<AdminReport[]> {
    const response = await apiClient.get<AdminReport[]>('/province-admin/reports')
    return response.data
  },
}

export const departmentAdminApi = {
  async reviewApplications(data: ApplicationReviewRequest): Promise<{ updated: number }> {
    const response = await apiClient.post<{ updated: number }>('/department-admin/applications/bulk-status', data)
    return response.data
  },
  // Exams the department has quotas in (read-only).
  async listExams(): Promise<AdminExam[]> {
    const response = await apiClient.get<AdminExam[]>('/department-admin/exams')
    return response.data
  },
  // The department and, read-only, the province's admission settings.
  async getSettings(): Promise<AdmissionSettingsResponse> {
    const response = await apiClient.get<AdmissionSettingsResponse>('/department-admin/settings')
    return response.data
  },
  async getDashboard(): Promise<DepartmentAdminStats> {
    const response = await apiClient.get<DepartmentAdminStats>('/department-admin/dashboard')
    return response.data
  },
  async listSchools(): Promise<AdminSchool[]> {
    const response = await apiClient.get<AdminSchool[]>('/department-admin/schools')
    return response.data
  },
  async listApplications(): Promise<AdminApplication[]> {
    const response = await apiClient.get<AdminApplication[]>('/department-admin/applications')
    return response.data
  },
  async listQuotas(): Promise<DepartmentAdminQuota[]> {
    const response = await apiClient.get<DepartmentAdminQuota[]>('/department-admin/quotas')
    return response.data
  },
  async listInspections(): Promise<AdminInspection[]> {
    const response = await apiClient.get<AdminInspection[]>('/department-admin/inspections')
    return response.data
  },
  async listAccounts(): Promise<DistrictAccount[]> {
    const response = await apiClient.get<DistrictAccount[]>('/department-admin/accounts')
    return response.data
  },
  async listReports(): Promise<AdminReport[]> {
    const response = await apiClient.get<AdminReport[]>('/department-admin/reports')
    return response.data
  },
}

// Health check
export const systemAdminApi = {
  async getOverview(): Promise<SystemOverview> {
    const response = await apiClient.get<SystemOverview>('/system-admin/overview')
    return response.data
  },
  async listProvinces(): Promise<ManagedProvince[]> {
    const response = await apiClient.get<ManagedProvince[]>('/system-admin/provinces')
    return response.data
  },
  async createProvince(data: { code: string; name: string; is_active: boolean }): Promise<void> {
    await apiClient.post('/system-admin/provinces', data)
  },
  async updateProvince(code: string, data: { name: string; is_active: boolean }): Promise<void> {
    await apiClient.put(`/system-admin/provinces/${encodeURIComponent(code)}`, data)
  },
  async listNodes(): Promise<DatabaseNode[]> {
    const response = await apiClient.get<DatabaseNode[]>('/system-admin/nodes')
    return response.data
  },
  async createNode(data: { code: string; name: string; connection_env: string; status: DatabaseNodeStatus; description: string }): Promise<void> {
    await apiClient.post('/system-admin/nodes', data)
  },
  async updateNode(code: string, data: { name: string; connection_env: string; status: DatabaseNodeStatus; description: string }): Promise<void> {
    await apiClient.put(`/system-admin/nodes/${encodeURIComponent(code)}`, data)
  },
  async deleteNode(code: string): Promise<void> {
    await apiClient.delete(`/system-admin/nodes/${encodeURIComponent(code)}`)
  },
  async checkNode(code: string): Promise<NodeHealth> {
    const response = await apiClient.post<NodeHealth>(`/system-admin/nodes/${encodeURIComponent(code)}/check`)
    return response.data
  },
  async listAcademicYears(): Promise<ManagedAcademicYear[]> {
    const response = await apiClient.get<ManagedAcademicYear[]>('/system-admin/academic-years')
    return response.data
  },
  async createAcademicYear(data: { code: string; display_name: string; starts_on: string; ends_on: string }): Promise<void> {
    await apiClient.post('/system-admin/academic-years', data)
  },
  async setCurrentAcademicYear(code: string): Promise<void> {
    await apiClient.put(`/system-admin/academic-years/${encodeURIComponent(code)}/current`)
  },
  async listRoutes(): Promise<ProvinceYearRoute[]> {
    const response = await apiClient.get<ProvinceYearRoute[]>('/system-admin/routes')
    return response.data
  },
  async saveRoute(data: { province_code: string; year_code: string; node_code: string; is_active: boolean }): Promise<void> {
    await apiClient.put('/system-admin/routes', data)
  },
  async deleteRoute(provinceCode: string, yearCode: string): Promise<void> {
    await apiClient.delete(`/system-admin/routes/${encodeURIComponent(provinceCode)}/${encodeURIComponent(yearCode)}`)
  },
}

export const provinceManagementApi = {
  async listAcademicYears(): Promise<ProvinceAcademicYear[]> {
    const response = await apiClient.get<ProvinceAcademicYear[]>('/province-admin/academic-years')
    return response.data
  },
  async getExam(id: string): Promise<ExamDetail> {
    const response = await apiClient.get<ExamDetail>(`/province-admin/exams/${encodeURIComponent(id)}`)
    return response.data
  },
  async createExam(data: ExamRequest): Promise<ExamDetail> {
    const response = await apiClient.post<ExamDetail>('/province-admin/exams', data)
    return response.data
  },
  async updateExam(id: string, data: ExamRequest): Promise<ExamDetail> {
    const response = await apiClient.put<ExamDetail>(`/province-admin/exams/${encodeURIComponent(id)}`, data)
    return response.data
  },
  async setExamStatus(id: string, status: ExamStatus): Promise<void> {
    await apiClient.put(`/province-admin/exams/${encodeURIComponent(id)}/status`, { status })
  },
  async publishResults(id: string): Promise<ResultPublication> {
    const response = await apiClient.post<ResultPublication>(`/province-admin/exams/${encodeURIComponent(id)}/publish-results`)
    return response.data
  },
  async getSchool(id: string): Promise<SchoolDetail> {
    const response = await apiClient.get<SchoolDetail>(`/province-admin/schools/${encodeURIComponent(id)}`)
    return response.data
  },
  async createSchool(data: SchoolRequest): Promise<SchoolDetail> {
    const response = await apiClient.post<SchoolDetail>('/province-admin/schools', data)
    return response.data
  },
  async updateSchool(id: string, data: SchoolRequest): Promise<SchoolDetail> {
    const response = await apiClient.put<SchoolDetail>(`/province-admin/schools/${encodeURIComponent(id)}`, data)
    return response.data
  },
}

export const userManagementApi = {
  async getOptions(): Promise<UserManagementOptions> {
    const response = await apiClient.get<UserManagementOptions>('/users/options')
    return response.data
  },
  async listUsers(params?: { province_code?: string }): Promise<ManagedUser[]> {
    const response = await apiClient.get<ManagedUser[]>('/users', { params })
    return response.data
  },
  async createUser(data: CreateUserRequest): Promise<ManagedUser> {
    const response = await apiClient.post<ManagedUser>('/users', data)
    return response.data
  },
  async setStatus(id: string, status: 'active' | 'locked'): Promise<void> {
    await apiClient.put(`/users/${encodeURIComponent(id)}/status`, { status })
  },
}

export const healthApi = {
  async check(): Promise<{ status: string }> {
    const response = await apiClient.get<{ status: string }>('/health')
    return response.data
  },
}

export default apiClient