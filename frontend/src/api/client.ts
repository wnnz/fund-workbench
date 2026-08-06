import type { ApiResponse } from '@/types'

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) { super(message) }
}

export function csrfToken(): string {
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

export interface ServerSentEvent<T = unknown> { event: string; data: T }

export async function streamPost<T = unknown>(path: string, body: unknown, onEvent: (event: ServerSentEvent<T>) => void, signal?: AbortSignal): Promise<void> {
  const response = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken() },
    body: JSON.stringify(body),
    credentials: 'include',
    signal,
  })
  if (!response.ok) {
    const payload = await response.json().catch(() => ({ data: { code: 'request_failed', message: '请求失败' } }))
    throw new ApiError(response.status, payload.data?.code ?? 'request_failed', payload.data?.message ?? '请求失败')
  }
  if (!response.body) throw new ApiError(500, 'stream_unavailable', '浏览器无法读取流式响应')
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { value, done } = await reader.read()
    buffer += decoder.decode(value, { stream: !done }).replace(/\r\n/g, '\n')
    let boundary = buffer.indexOf('\n\n')
    while (boundary >= 0) {
      const block = buffer.slice(0, boundary)
      buffer = buffer.slice(boundary + 2)
      let event = 'message'
      const data: string[] = []
      for (const line of block.split('\n')) {
        if (line.startsWith('event:')) event = line.slice(6).trim()
        if (line.startsWith('data:')) data.push(line.slice(5).trim())
      }
      if (data.length) {
        const raw = data.join('\n')
        let parsed: unknown = raw
        try { parsed = JSON.parse(raw) } catch { /* keep text payload */ }
        onEvent({ event, data: parsed as T })
      }
      boundary = buffer.indexOf('\n\n')
    }
    if (done) break
  }
}
