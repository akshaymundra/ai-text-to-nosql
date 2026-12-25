export const ERROR_CODES = {
  unauthorized: 'UNAUTHORIZED',
  network: 'NETWORK_ERROR',
  unknown: 'UNKNOWN_ERROR',
  schemaChanged: 'SCHEMA_CHANGED',
} as const

// Short labels for server/internal/constants codes. Full explanations come from the server (queries.explanation).
export const REJECTION_LABELS: Record<string, string> = {
  NO_SCHEMAS: 'No schemas registered',
  EXTRACTION_FAILED: 'Could not read the request',
  UNKNOWN_TABLE: 'Unknown table',
  UNKNOWN_FIELD: 'Unknown field',
  UNKNOWN_OPERATOR: 'Unsupported operator',
  OPERATOR_TYPE_MISMATCH: 'Operator does not fit the field type',
  INVALID_VALUE: 'Invalid value',
  TOO_MANY_VALUES: 'Too many values',
  VALUE_TYPE_MISMATCH: 'Value does not match the field type',
  INVALID_RANGE: 'Invalid range',
  INVALID_DATE_FORMAT: 'Invalid date format',
  INVALID_LIMIT: 'Invalid limit',
  SORT_NOT_SUPPORTED: 'Cannot sort by that field',
  SCAN_REQUIRED: 'Needs a full table scan',
  INVALID_KEY_CONDITION: 'Invalid key condition',
  MULTIPLE_KEY_CONDITIONS: 'More than one condition on a key',
  EMPTY_KEY_VALUE: 'Empty key value',
}

export const WARNING_LABELS: Record<string, string> = {
  FILTER_EXPRESSION: 'Filtered after reading: costs capacity for every item read',
  EVENTUALLY_CONSISTENT: 'Index reads are eventually consistent',
}

export function labelFor(labels: Record<string, string>, code: string) {
  return labels[code] ?? code
}
