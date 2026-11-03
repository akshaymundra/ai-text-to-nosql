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

export type QueryStatus = 'valid' | 'rejected'

export type Condition = {
  field: string
  operator: string
  value: unknown
}

export type Sort = {
  field: string
  direction: 'asc' | 'desc'
}

export type IntermediateQuery = {
  entity: string
  conditions: Condition[]
  sort?: Sort
  limit?: number
}

export type Rejection = {
  code: string
  field?: string
  suggestion?: string
}

export type Warning = {
  code: string
  field?: string
}

// DynamoDB JSON, e.g. {"S": "acme"} or {"N": "42"}.
export type AttributeValue = Record<string, string>

export type QueryInput = {
  TableName: string
  IndexName?: string
  KeyConditionExpression: string
  FilterExpression?: string
  ExpressionAttributeNames: Record<string, string>
  ExpressionAttributeValues: Record<string, AttributeValue>
  Limit: number
  ScanIndexForward?: boolean
}

export type SavedQuery = {
  id: string
  workspace_id: string
  table_schema_id: string | null
  user_text: string
  ir: IntermediateQuery | null
  status: QueryStatus
  rejections: Rejection[] | null
  table_name: string | null
  index_name: string | null
  query_input: QueryInput | null
  warnings: Warning[] | null
  explanation: string
  llm_model: string
  prompt_version: string
  latency_ms: number
  created_at: string
}

export type QueryTimings = {
  retrieval_embed_ms: number
  retrieval_search_ms: number
  extraction_ms: number
  extraction_model_load_ms: number
  extraction_prompt_ms: number
  extraction_prompt_tokens: number
  extraction_answer_ms: number
  extraction_answer_tokens: number
  pipeline_ms: number
  suggestion_ms: number
  save_ms: number
  total_ms: number
}

export type CreateQueryResponse = SavedQuery & { timings: QueryTimings }

// A cursor in DynamoDB JSON; sent back unchanged as start_key to read the next page.
export type StartKey = Record<string, AttributeValue>

export type Item = Record<string, unknown>

export type QueryExecution = {
  id: string
  query_id: string
  start_key: StartKey | null
  last_evaluated_key: StartKey | null
  item_count: number
  scanned_count: number
  consumed_capacity: number | null
  error: string | null
  duration_ms: number
  created_at: string
}

export type ExecuteQueryResponse = {
  execution: QueryExecution
  items: Item[]
}
