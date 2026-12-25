import { ENDPOINTS } from '@/constants/api'
import { apiRequest } from '@/lib/api-client'
import type { TableDefinition, TableSchema } from '@/types/api'

export function listSchemas() {
  return apiRequest<TableSchema[]>(ENDPOINTS.schemas)
}

export function getSchema(tableName: string) {
  return apiRequest<TableSchema>(ENDPOINTS.schema(tableName))
}

export function saveSchema(definition: TableDefinition) {
  return apiRequest<TableSchema>(ENDPOINTS.schema(definition.table), {
    method: 'PUT',
    body: { definition },
  })
}

export function deleteSchema(tableName: string) {
  return apiRequest<void>(ENDPOINTS.schema(tableName), { method: 'DELETE' })
}
