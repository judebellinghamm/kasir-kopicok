import type { AuthUser, LoginResponse, UserRole } from '~/types/api'
import { getApiErrorMessage } from '~/utils/api-error'

export const useAuthStore = defineStore('auth', () => {
  const token = useCookie<string | null>('kopicok_session', {
    default: () => null,
    maxAge: 60 * 60 * 8,
    path: '/',
    sameSite: 'strict',
    secure: import.meta.env.PROD,
  })
  const user = ref<AuthUser | null>(null)
  const isSubmitting = ref(false)
  let restorePromise: Promise<boolean> | null = null

  const isAuthenticated = computed(() => Boolean(token.value && user.value))
  const isPrivileged = computed(() => user.value?.role === 'admin' || user.value?.role === 'owner')
  const destination = computed(() => isPrivileged.value ? '/dashboard' : '/pos')

  async function login(username: string, password: string): Promise<AuthUser> {
    isSubmitting.value = true
    try {
      const response = await $fetch<LoginResponse>('/api/v1/auth/login', {
        method: 'POST',
        body: {
          username: username.trim(),
          password,
        },
      })
      token.value = response.token
      user.value = response.user
      return response.user
    }
    catch (error) {
      clearSession()
      throw new Error(getApiErrorMessage(error, 'Login gagal. Periksa akun dan kata sandi.'))
    }
    finally {
      isSubmitting.value = false
    }
  }

  async function restore(): Promise<boolean> {
    if (!token.value) {
      user.value = null
      return false
    }
    if (user.value) {
      return true
    }
    if (restorePromise) {
      return restorePromise
    }

    restorePromise = $fetch<AuthUser>('/api/v1/auth/me', {
      headers: { Authorization: `Bearer ${token.value}` },
    })
      .then((currentUser) => {
        user.value = currentUser
        return true
      })
      .catch(() => {
        clearSession()
        return false
      })
      .finally(() => {
        restorePromise = null
      })
    return restorePromise
  }

  function hasRole(role: UserRole): boolean {
    return user.value?.role === role
  }

  function hasAnyRole(...roles: UserRole[]): boolean {
    return user.value !== null && roles.includes(user.value.role)
  }

  function clearSession(): void {
    token.value = null
    user.value = null
  }

  async function logout(): Promise<void> {
    clearSession()
    await navigateTo('/login')
  }

  return {
    token,
    user,
    isSubmitting,
    isAuthenticated,
    isPrivileged,
    destination,
    login,
    restore,
    hasRole,
    hasAnyRole,
    clearSession,
    logout,
  }
})
