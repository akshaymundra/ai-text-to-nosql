import { Badge } from '@/components/ui/Badge'
import type { QueryStatus } from '@/types/api'

export function QueryStatusBadge({ status }: { status: QueryStatus }) {
  return <Badge tone={status === 'valid' ? 'success' : 'danger'}>{status}</Badge>
}
