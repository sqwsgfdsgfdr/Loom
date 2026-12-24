export interface ApiErrorBody {
  code: string
  message: string
}

export interface ApiSuccess<T> {
  data: T
}

export interface ApiFailure {
  error: ApiErrorBody
}

export interface HealthStatus {
  status: string
  version: string
  os: string
  arch: string
  goVersion: string
}

export interface Project {
  id: string
  name: string
  repoPath: string
  defaultBranch: string
  createdAt: string
}

export type WorkspaceStatus = 'active' | 'merged' | 'archived'

export interface Workspace {
  id: string
  projectId: string
  name: string
  branch: string
  worktreePath: string
  goal: string
  status: WorkspaceStatus
  createdAt: string
}

export interface ImportProjectPayload {
  repoPath: string
}

export interface CreateWorkspacePayload {
  name: string
  baseBranch?: string
  goal?: string
}

export interface DeleteResult {
  deleted: boolean
}
