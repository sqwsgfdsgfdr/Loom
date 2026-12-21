import type { ApiFailure, ApiSuccess, HealthStatus } from '../types/api'

export class ApiClientError extends Error {
  readonly code: string
  readonly status: number

  constructor(code: string, message: string, status: number) {
    super(message)
    this.name = 'ApiClientError'
    this.code = code
    this.status = status
  }
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...init?.headers,
    },
  })

  if (!response.ok) {
    let code = 'HTTP_ERROR'
    let message = `请求失败 (${response.status})`
    try {
      const body = (await response.json()) as Partial<ApiFailure>
      if (body.error) {
        code = body.error.code
        message = body.error.message
      }
    } catch {
      // 响应体不是 JSON 时保留默认错误信息
    }
    throw new ApiClientError(code, message, response.status)
  }

  const body = (await response.json()) as ApiSuccess<T>
  return body.data
}

export function fetchHealth(): Promise<HealthStatus> {
  return request<HealthStatus>('/api/health')
}