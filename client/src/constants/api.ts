export const API_BASE = '/api/v1'

export const ENDPOINTS = {
  register: '/auth/register',
  login: '/auth/login',
  schemas: '/schemas',
  schema: (tableName: string) => `/schemas/${encodeURIComponent(tableName)}`,
  queries: '/queries',
  query: (queryId: string) => `/queries/${encodeURIComponent(queryId)}`,
} as const

export const QUERY_KEYS = {
  schemas: ['schemas'] as const,
  schema: (tableName: string) => ['schemas', tableName] as const,
  queries: ['queries'] as const,
  query: (queryId: string) => ['queries', queryId] as const,
}
