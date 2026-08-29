import { getApiErrorMessage, getApiStatus } from '~/utils/api-error'

type ApiMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

interface ApiRequestOptions {
  method?: ApiMethod
  body?: Record<string, unknown> | FormData
  headers?: Record<string, string>
}

export class ApiRequestError extends Error {
  constructor(message: string, readonly status?: number) {
    super(message)
    this.name = 'ApiRequestError'
  }
}

export function useApi() {
  const auth = useAuthStore()

  async function request<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
    const headers: Record<string, string> = {
      Accept: 'application/json',
      ...options.headers,
    }
    if (auth.token) {
      headers.Authorization = `Bearer ${auth.token}`
    }

    try {
      return await $fetch<T>(`/api/v1${path}`, {
        method: options.method ?? 'GET',
        body: options.body,
        headers,
      })
    }
    catch (error) {
      const status = getApiStatus(error)
      if (status === 401) {
        auth.clearSession()
        if (import.meta.client) {
          await navigateTo('/login')
        }
      }
      throw new ApiRequestError(
        getApiErrorMessage(error, 'Tidak dapat terhubung ke server. Coba lagi.'),
        status,
      )
    }
  }

  return { request }
}
