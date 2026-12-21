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