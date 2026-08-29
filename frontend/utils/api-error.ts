import type { ApiErrorBody } from '~/types/api'

interface FetchErrorLike {
  data?: Partial<ApiErrorBody>
  status?: number
  statusCode?: number
}

function asFetchError(error: unknown): FetchErrorLike {
  if (typeof error === 'object' && error !== null) {
    return error as FetchErrorLike
  }
  return {}
}

export function getApiErrorMessage(error: unknown, fallback: string): string {
  const candidate = asFetchError(error).data?.message
  return typeof candidate === 'string' && candidate.trim() ? candidate : fallback
}

export function getApiStatus(error: unknown): number | undefined {
  const candidate = asFetchError(error)
  return candidate.statusCode ?? candidate.status
}
