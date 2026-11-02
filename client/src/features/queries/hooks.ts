import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { QUERY_KEYS } from '@/constants/api'
import type { StartKey } from '@/types/api'
import { createQuery, executeQuery, getQuery, listExecutions, listQueries } from './api'

export function useQueryList() {
  return useQuery({ queryKey: QUERY_KEYS.queries, queryFn: listQueries })
}

export function useQueryDetail(queryId: string) {
  return useQuery({ queryKey: QUERY_KEYS.query(queryId), queryFn: () => getQuery(queryId) })
}

export function useCreateQuery() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createQuery,
    onSuccess: (query) => {
      queryClient.setQueryData(QUERY_KEYS.query(query.id), query)
      return queryClient.invalidateQueries({ queryKey: QUERY_KEYS.queries, exact: true })
    },
  })
}

export function useExecutions(queryId: string) {
  return useQuery({
    queryKey: QUERY_KEYS.executions(queryId),
    queryFn: () => listExecutions(queryId),
  })
}

// Every attempt is recorded server side, failed ones too, so the run history refreshes either way.
export function useExecuteQuery(queryId: string) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (startKey?: StartKey) => executeQuery(queryId, startKey),
    onSettled: () => queryClient.invalidateQueries({ queryKey: QUERY_KEYS.executions(queryId) }),
  })
}
