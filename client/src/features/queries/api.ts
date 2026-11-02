import { ENDPOINTS } from '@/constants/api'
import { apiRequest } from '@/lib/api-client'
import type { CreateQueryResponse, SavedQuery } from '@/types/api'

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
