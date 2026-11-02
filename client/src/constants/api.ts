export const API_BASE = '/api/v1'

export const ENDPOINTS = {
  register: '/auth/register',
  login: '/auth/login',
  schemas: '/schemas',
  schema: (tableName: string) => `/schemas/${encodeURIComponent(tableName)}`,
  queries: '/queries',
  query: (queryId: string) => `/queries/${encodeURIComponent(queryId)}`,
  executeQuery: (queryId: string) => `/queries/${encodeURIComponent(queryId)}/execute`,
  queryExecutions: (queryId: string) => `/queries/${encodeURIComponent(queryId)}/executions`,
} as const

export const QUERY_KEYS = {
  schemas: ['schemas'] as const,
  schema: (tableName: string) => ['schemas', tableName] as const,
  queries: ['queries'] as const,
  query: (queryId: string) => ['queries', queryId] as const,
  executions: (queryId: string) => ['queries', queryId, 'executions'] as const,
}
