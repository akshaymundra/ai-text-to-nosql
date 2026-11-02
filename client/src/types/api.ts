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

export type Attribute = {
  name: string
  type: string
  format?: string
  description: string
}

export type Index = {
  name: string
  partitionKey: string
  sortKey?: string
}

export type AccessPattern = {
  description: string
  index?: string
}

// A table definition, shaped like the files in server/schemas-local.
export type TableDefinition = {
  table: string
  description: string
  partitionKey: string
  sortKey?: string
  attributes: Attribute[]
  indexes: Index[]
  accessPatterns: AccessPattern[]
  exampleRecords: Record<string, unknown>[]
}

export type TableSchema = {
  id: string
  workspace_id: string
  table_name: string
  definition: TableDefinition
  content_hash: string
  created_at: string
  updated_at: string
}
