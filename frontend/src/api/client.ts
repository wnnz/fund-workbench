import type { ApiResponse } from '@/types'

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) { super(message) }
}

function csrfToken(): string {
  const cookie = document.cookie.split('; ').find((item) => item.startsWith('fund_csrf='))
  return cookie ? decodeURIComponent(cookie.split('=').slice(1).join('=')) : ''
}

export async function api<T>(path: string, options: RequestInit = {}): Promise<ApiResponse<T>> {
  const method = options.method?.toUpperCase() ?? 'GET'
  const headers = new Headers(options.headers)
  if (options.body && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  if (!['GET', 'HEAD', 'OPTIONS'].includes(method)) headers.set('X-CSRF-Token', csrfToken())
  const response = await fetch(path, { ...options, headers, credentials: 'include' })
  const payload = await response.json().catch(() => ({ data: { code: 'invalid_response', message: '服务返回了无法解析的数据' } }))
  if (!response.ok) throw new ApiError(response.status, payload.data?.code ?? 'request_failed', payload.data?.message ?? '请求失败')
  return payload as ApiResponse<T>
}

export const get = <T>(path: string) => api<T>(path)
export const post = <T>(path: string, body?: unknown) => api<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) })
export const put = <T>(path: string, body?: unknown) => api<T>(path, { method: 'PUT', body: body === undefined ? undefined : JSON.stringify(body) })
export const patch = <T>(path: string, body?: unknown) => api<T>(path, { method: 'PATCH', body: body === undefined ? undefined : JSON.stringify(body) })
export const del = <T>(path: string) => api<T>(path, { method: 'DELETE' })
