import type { TableDefinition } from '@/types/api'

type ParseResult =
  { definition: TableDefinition; error?: never } | { definition?: never; error: string }

// Catches what the browser can before a round trip; the server checks the rest of the definition.
export function parseDefinition(text: string, expectedTable?: string): ParseResult {
  let value: unknown
  try {
    value = JSON.parse(text)
  } catch (error) {
    return { error: `Invalid JSON: ${(error as Error).message}` }
  }
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    return { error: 'The schema must be a JSON object' }
  }
  const table = (value as { table?: unknown }).table
  if (typeof table !== 'string' || !table.trim()) {
    return { error: 'The schema needs a "table" name' }
  }
  if (expectedTable && table !== expectedTable) {
    return { error: `"table" must stay "${expectedTable}"; add a new schema to use another name` }
  }
  return { definition: value as TableDefinition }
}
