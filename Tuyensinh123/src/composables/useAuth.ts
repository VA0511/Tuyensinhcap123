import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import {
  authApi,
  accountApi,
  type AccountResponse,
  type RoleResponse,
  type ProvinceResponse,
  type MenuItem,
} from '@/services/api'
import { setTokens, clearTokens, getAccessToken, getRefreshToken } from '@/services/api'
import router from '@/router'

export const useAuthStore = defineStore('auth', () => {
  // State
  const account = ref<AccountResponse | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  // Filled when the account belongs to several provinces: the sign-in must
  // be repeated with one of them. Single-province accounts never need it, and
  // a student account is shared by every province (it chooses one when
  // applying, see selectProvince).
  const provinceChoices = ref<ProvinceResponse[]>([])
  // Menu of the session from the gateway; null until loaded (or when it could
  // not be loaded: the layout then uses its built-in menu).
  const menu = ref<MenuItem[] | null>(null)

  // Computed
  const isAuthenticated = computed(() => !!account.value && !!getAccessToken())
  const roles = computed(() => account.value?.roles || [])
  const primaryRole = computed(() => roles.value[0] || null)
  const hasRole = (roleCode: string) => roles.value.some(r => r.role_code === roleCode)
  const hasAnyRole = (roleCodes: string[]) => roles.value.some(r => roleCodes.includes(r.role_code))
  const hasScope = (scope: string) => roles.value.some(r => r.scope === scope)
  // Permissions granted for the signed-in province (from the access token).
  const permissions = computed(() => account.value?.permissions || [])
  const hasPermission = (permission: string) => permissions.value.includes(permission)
  // The province the session uses ('' when a student has not chosen one yet).
  const provinceCode = computed(() => (account.value?.province_code || '').toUpperCase())

  // Actions
  const LOGIN_ERRORS: Record<string, string> = {
    invalid_credentials: 'Tên đăng nhập hoặc mật khẩu không đúng',
    account_disabled: 'Tài khoản đã bị vô hiệu hóa',
    account_locked: 'Tài khoản đang bị khóa',
    province_unavailable: 'Tỉnh/thành phố của tài khoản hiện chưa sẵn sàng. Vui lòng thử lại sau.',
    province_access_denied: 'Tài khoản không có quyền truy cập tỉnh/thành phố đã chọn',
    province_required: 'Tài khoản chưa được gán tỉnh/thành phố nào',
    province_selection_required: 'Tài khoản thuộc nhiều tỉnh/thành phố. Vui lòng chọn tỉnh/thành phố để tiếp tục.',
  }

  // provinceCode is optional: the backend uses the account's own province.
  const login = async (username: string, password: string, provinceCode = ''): Promise<boolean> => {
    loading.value = true
    error.value = null

    try {
      const response = await authApi.login({
        username,
        password,
        ...(provinceCode ? { province_code: provinceCode } : {}),
      })
      provinceChoices.value = []

      // Store tokens
      setTokens(response.access_token, response.refresh_token)

      // Store account info
      account.value = response.account
      await loadMenu()

      // Redirect by a role of the signed-in province; a sign-in without a
      // province is the system admin console.
      const signedInProvince = (response.province_code || '').toUpperCase()
      const role = signedInProvince
        ? roles.value.find(r => (r.province_code || '').toUpperCase() === signedInProvince) || primaryRole.value
        : roles.value.find(r => r.role_code === 'system_admin') || primaryRole.value
      if (role) {
        await redirectByRole(role)
      } else {
        router.push('/')
      }

      return true
    } catch (err: unknown) {
      const apiError = err as {
        response?: { data?: { message?: string; error?: string; provinces?: ProvinceResponse[] } }
      }
      const data = apiError.response?.data
      if (data?.error === 'province_selection_required' && data.provinces?.length) {
        provinceChoices.value = data.provinces
      }
      error.value = (data?.error && LOGIN_ERRORS[data.error]) || data?.message || 'Đăng nhập thất bại'
      return false
    } finally {
      loading.value = false
    }
  }

  const loadMenu = async (): Promise<void> => {
    try {
      menu.value = await authApi.getMenu()
    } catch {
      menu.value = null
    }
  }

  // Moves the session to another province. A student account is enrolled in
  // the province the first time it chooses it. API errors are thrown.
  const selectProvince = async (code: string): Promise<void> => {
    const refreshToken = getRefreshToken()
    if (!refreshToken) throw new Error('No refresh token available')
    const response = await authApi.selectProvince(refreshToken, code)
    setTokens(response.access_token, response.refresh_token)
    account.value = { ...response.account, province_code: response.province_code }
    await loadMenu()
  }

  const resetProvinceChoices = (): void => {
    provinceChoices.value = []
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
      menu.value = null
      loading.value = false
      router.push('/')
    }
  }

  const fetchProfile = async (): Promise<void> => {
    try {
      const profile = await authApi.me()
      account.value = profile
      await loadMenu()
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
    provinceChoices,
    // Computed
    isAuthenticated,
    roles,
    primaryRole,
    hasRole,
    hasAnyRole,
    hasScope,
    permissions,
    hasPermission,
    provinceCode,
    menu,
    // Actions
    login,
    selectProvince,
    resetProvinceChoices,
    logout,
    fetchProfile,
    updateProfile,
    changePassword,
    initializeAuth,
  }
})