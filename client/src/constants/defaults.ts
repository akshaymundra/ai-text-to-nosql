import type { ConnectionType } from '@/types/api'

export const CONNECTION_TYPE_OPTIONS: { value: ConnectionType; label: string }[] = [
  { value: 'local', label: 'DynamoDB Local' },
  { value: 'temporary_credentials', label: 'AWS temporary credentials (execution not built yet)' },
]

export const DEFAULT_CONNECTION_TYPE: ConnectionType = 'local'
export const DEFAULT_AWS_REGION = 'ap-south-1'
export const DEFAULT_LOCAL_ENDPOINT = 'http://localhost:8081'
