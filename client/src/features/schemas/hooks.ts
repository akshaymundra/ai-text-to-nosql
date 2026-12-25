import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { QUERY_KEYS } from '@/constants/api'
import { deleteSchema, getSchema, listSchemas, saveSchema } from './api'

export function useSchemas() {
  return useQuery({ queryKey: QUERY_KEYS.schemas, queryFn: listSchemas })
}

export function useSchema(tableName: string) {
  return useQuery({ queryKey: QUERY_KEYS.schema(tableName), queryFn: () => getSchema(tableName) })
}

export function useSaveSchema() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: saveSchema,
    onSuccess: (schema) => {
      queryClient.setQueryData(QUERY_KEYS.schema(schema.table_name), schema)
      return queryClient.invalidateQueries({ queryKey: QUERY_KEYS.schemas, exact: true })
    },
  })
}

export function useDeleteSchema() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deleteSchema,
    onSuccess: (_, tableName) => {
      queryClient.removeQueries({ queryKey: QUERY_KEYS.schema(tableName) })
      return queryClient.invalidateQueries({ queryKey: QUERY_KEYS.schemas, exact: true })
    },
  })
}
