import { Alert } from '@/components/ui/Alert'
import { Card } from '@/components/ui/Card'
import { DataTable, type Column } from '@/components/ui/DataTable'
import { formatDateTime, formatMs } from '@/lib/format'
import type { QueryExecution } from '@/types/api'
import { useExecutions } from '../hooks'

const COLUMNS: Column<QueryExecution>[] = [
  {
    key: 'time',
    header: 'Ran',
    render: (e) => <span className="whitespace-nowrap">{formatDateTime(e.created_at)}</span>,
  },
  { key: 'page', header: 'Page', render: (e) => (e.start_key ? 'next' : 'first') },
  { key: 'items', header: 'Items', render: (e) => e.item_count },
  { key: 'scanned', header: 'Scanned', render: (e) => e.scanned_count },
  { key: 'capacity', header: 'Capacity', render: (e) => e.consumed_capacity ?? '' },
  { key: 'duration', header: 'Duration', render: (e) => formatMs(e.duration_ms) },
  {
    key: 'error',
    header: 'Error',
    render: (e) => <span className="text-danger">{e.error ?? ''}</span>,
  },
]

export function ExecutionHistory({ queryId }: { queryId: string }) {
  const executions = useExecutions(queryId)

  if (!executions.data?.length && !executions.error) {
    return null
  }
  return (
    <Card title="Run history">
      {executions.error ? (
        <Alert tone="danger">{executions.error.message}</Alert>
      ) : (
        <DataTable columns={COLUMNS} rows={executions.data ?? []} rowKey={(e) => e.id} />
      )}
    </Card>
  )
}
