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

// Health check
export const healthApi = {
  async check(): Promise<{ status: string }> {
    const response = await apiClient.get<{ status: string }>('/health')
    return response.data
  },
}

export default apiClient