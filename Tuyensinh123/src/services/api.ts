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
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  account: AccountResponse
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
      const isPublicAuthRequest = ['/auth/login', '/auth/refresh', '/auth/logout']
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
  // Login
  async login(credentials: LoginRequest): Promise<LoginResponse> {
    const response = await apiClient.post<LoginResponse>('/auth/login', credentials)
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

// Parent-facing APIs; all records are scoped to the authenticated parent's children.
export const parentApi = {
  async getChildren(): Promise<StudentProfile[]> {
    const response = await apiClient.get<StudentProfile[]>('/parents/children')
    return response.data
  },

  async getChildProfile(studentId: string): Promise<StudentProfile> {
    const response = await apiClient.get<StudentProfile>(`/parents/children/${encodeURIComponent(studentId)}`)
    return response.data
  },

  async listChildApplications(studentId: string): Promise<StudentApplication[]> {
    const response = await apiClient.get<StudentApplication[]>(`/parents/children/${encodeURIComponent(studentId)}/applications`)
    return response.data
  },

  async getChildApplication(studentId: string, id: string): Promise<StudentApplication> {
    const response = await apiClient.get<StudentApplication>(`/parents/children/${encodeURIComponent(studentId)}/applications/${encodeURIComponent(id)}`)
    return response.data
  },

  async createChildApplication(studentId: string, data: {
    exam_id: string
    choices: Array<{ school_id: string; program_code: string }>
  }): Promise<StudentApplication> {
    const response = await apiClient.post<StudentApplication>(`/parents/children/${encodeURIComponent(studentId)}/applications`, data)
    return response.data
  },

  async listChildResults(studentId: string): Promise<StudentAdmissionResult[]> {
    const response = await apiClient.get<StudentAdmissionResult[]>(`/parents/children/${encodeURIComponent(studentId)}/results`)
    return response.data
  },

  async getChildResult(studentId: string, applicationNo: string): Promise<StudentAdmissionResult> {
    const response = await apiClient.get<StudentAdmissionResult>(
      `/parents/children/${encodeURIComponent(studentId)}/results/${encodeURIComponent(applicationNo)}`
    )
    return response.data
  },

  async getAdmissionOptions(examId?: string): Promise<StudentAdmissionOptions> {
    const response = await apiClient.get<StudentAdmissionOptions>('/parents/admission-options', {
      params: examId ? { exam_id: examId } : undefined,
    })
    return response.data
  },
}

// Health check
export const healthApi = {
  async check(): Promise<{ status: string }> {
    const response = await apiClient.get<{ status: string }>('/health')
    return response.data
  },
}

export default apiClient