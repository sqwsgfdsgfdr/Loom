import type {
  ApiFailure,
  ApiSuccess,
  CreateWorkspacePayload,
  DeleteResult,
  HealthStatus,
  ImportProjectPayload,
  Project,
  Workspace,
} from '../types/api'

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
      // 响应体不是 JSON 时（例如后端停机时 Vite Proxy 返回纯文本）保留默认错误信息
    }
    throw new ApiClientError(code, message, response.status)
  }

  const body = (await response.json()) as ApiSuccess<T>
  return body.data
}

export function fetchHealth(): Promise<HealthStatus> {
  return request<HealthStatus>('/api/health')
}

export function listProjects(): Promise<Project[]> {
  return request<Project[]>('/api/projects')
}

export function importProject(payload: ImportProjectPayload): Promise<Project> {
  return request<Project>('/api/projects', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function deleteProject(projectId: string): Promise<DeleteResult> {
  return request<DeleteResult>(`/api/projects/${encodeURIComponent(projectId)}`, {
    method: 'DELETE',
  })
}

export function listWorkspaces(projectId: string): Promise<Workspace[]> {
  return request<Workspace[]>(`/api/projects/${encodeURIComponent(projectId)}/workspaces`)
}

export function createWorkspace(
  projectId: string,
  payload: CreateWorkspacePayload,
): Promise<Workspace> {
  return request<Workspace>(`/api/projects/${encodeURIComponent(projectId)}/workspaces`, {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function deleteWorkspace(workspaceId: string, force = false): Promise<DeleteResult> {
  const suffix = force ? '?force=true' : ''
  return request<DeleteResult>(`/api/workspaces/${encodeURIComponent(workspaceId)}${suffix}`, {
    method: 'DELETE',
  })
}
