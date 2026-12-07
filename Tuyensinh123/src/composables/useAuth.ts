import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { authApi, accountApi, type AccountResponse, type RoleResponse, type LoginResponse } from '@/services/api'
import { setTokens, clearTokens, getAccessToken } from '@/services/api'
import router from '@/router'

export const useAuthStore = defineStore('auth', () => {
  // State
  const account = ref<AccountResponse | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Computed
  const isAuthenticated = computed(() => !!account.value && !!getAccessToken())
  const roles = computed(() => account.value?.roles || [])
  const primaryRole = computed(() => roles.value[0] || null)
  const hasRole = (roleCode: string) => roles.value.some(r => r.role_code === roleCode)
  const hasAnyRole = (roleCodes: string[]) => roles.value.some(r => roleCodes.includes(r.role_code))
  const hasScope = (scope: string) => roles.value.some(r => r.scope === scope)

  // Actions
  const login = async (username: string, password: string, provinceCode: string): Promise<boolean> => {
    loading.value = true
    error.value = null

    try {
      const response = await authApi.login({ username, password, province_code: provinceCode })

      // Store tokens
      setTokens(response.access_token, response.refresh_token)

      // Store account info
      account.value = response.account

      // Redirect based on role
      const role = primaryRole.value
      if (role) {
        await redirectByRole(role)
      } else {
        router.push('/')
      }

      return true
    } catch (err: unknown) {
      const apiError = err as { response?: { data?: { message?: string; error?: string } } }
      error.value = apiError.response?.data?.message || apiError.response?.data?.error || 'Đăng nhập thất bại'
      return false
    } finally {
      loading.value = false
    }
  }

  const logout = async (): Promise<void> => {
    loading.value = true

    try {
      const refreshToken = localStorage.getItem('refresh_token')
      if (refreshToken) {
        await authApi.logout(refreshToken)
      }
    } catch {
      // Ignore logout errors
    } finally {
      clearTokens()
      account.value = null
      loading.value = false
      router.push('/')
    }
  }

  const fetchProfile = async (): Promise<void> => {
    try {
      const profile = await authApi.me()
      account.value = profile
    } catch {
      // Token might be expired
      clearTokens()
      account.value = null
    }
  }

  const updateProfile = async (data: { display_name?: string; phone?: string; email?: string }): Promise<boolean> => {
    loading.value = true
    error.value = null

    try {
      const updated = await accountApi.updateProfile(data)
      account.value = updated
      return true
    } catch (err: unknown) {
      const apiError = err as { response?: { data?: { message?: string } } }
      error.value = apiError.response?.data?.message || 'Cập nhật thất bại'
      return false
    } finally {
      loading.value = false
    }
  }

  const changePassword = async (currentPassword: string, newPassword: string): Promise<boolean> => {
    loading.value = true
    error.value = null

    try {
      await accountApi.changePassword({ current_password: currentPassword, new_password: newPassword })
      return true
    } catch (err: unknown) {
      const apiError = err as { response?: { data?: { message?: string } } }
      error.value = apiError.response?.data?.message || 'Đổi mật khẩu thất bại'
      return false
    } finally {
      loading.value = false
    }
  }

  const redirectByRole = async (role: RoleResponse): Promise<void> => {
    const routeMap: Record<string, string> = {
      student: '/student/dashboard',
      parent: '/parent/dashboard',
      teacher: '/teacher/dashboard',
      school_admin: '/school-admin/dashboard',
      district_admin: '/district-admin/dashboard',
      department_admin: '/department-admin/dashboard',
      province_admin: '/province-admin/dashboard',
      system_admin: '/admin/dashboard',
    }

    const route = routeMap[role.role_code]
    if (route) {
      await router.push(route)
    } else {
      await router.push('/')
    }
  }

  const initializeAuth = async (): Promise<void> => {
    const token = getAccessToken()
    if (token && !account.value) {
      await fetchProfile()
    }
  }

  return {
    // State
    account,
    loading,
    error,
    // Computed
    isAuthenticated,
    roles,
    primaryRole,
    hasRole,
    hasAnyRole,
    hasScope,
    // Actions
    login,
    logout,
    fetchProfile,
    updateProfile,
    changePassword,
    initializeAuth,
  }
})