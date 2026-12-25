import { ENDPOINTS } from '@/constants/api'
import { apiRequest } from '@/lib/api-client'
import type {
  CreateQueryResponse,
  ExecuteQueryResponse,
  QueryExecution,
  SavedQuery,
  StartKey,
} from '@/types/api'

export function listQueries() {
  return apiRequest<SavedQuery[]>(ENDPOINTS.queries)
}

export function getQuery(queryId: string) {
  return apiRequest<SavedQuery>(ENDPOINTS.query(queryId))
}

export function createQuery(text: string) {
  return apiRequest<CreateQueryResponse>(ENDPOINTS.queries, {
    method: 'POST',
    body: { query: text },
  })
}

export function executeQuery(queryId: string, startKey?: StartKey) {
  return apiRequest<ExecuteQueryResponse>(ENDPOINTS.executeQuery(queryId), {
    method: 'POST',
    body: startKey ? { start_key: startKey } : {},
  })
}

export function listExecutions(queryId: string) {
  return apiRequest<QueryExecution[]>(ENDPOINTS.queryExecutions(queryId))
}
