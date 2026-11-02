import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { QUERY_KEYS } from '@/constants/api'
import { createQuery, getQuery, listQueries } from './api'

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
