// Mirrors the server's request and response types (server/internal/types, server/internal/model).

export type ApiErrorBody = {
  code: string
  message: string
}

export type ConnectionType = 'local' | 'temporary_credentials'

export type RegisterRequest = {
  name: string
  password: string
  connection_type: ConnectionType
  aws_region: string
  endpoint_url?: string
}

export type LoginRequest = {
  name: string
  password: string
}

export type TokenResponse = {
  token: string
  expires_at: string
}
