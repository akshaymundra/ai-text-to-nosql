import { Link } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Card } from '@/components/ui/Card'
import { DataTable, type Column } from '@/components/ui/DataTable'
import { EmptyState } from '@/components/ui/EmptyState'
import { Spinner } from '@/components/ui/Spinner'
import { queryPath } from '@/constants/routes'
import { formatDateTime } from '@/lib/format'
import type { SavedQuery } from '@/types/api'
import { useQueryList } from '../hooks'
import { QueryStatusBadge } from './QueryStatusBadge'

const COLUMNS: Column<SavedQuery>[] = [
  { key: 'status', header: 'Status', render: (q) => <QueryStatusBadge status={q.status} /> },
  {
    key: 'text',
    header: 'Question',
    render: (q) => (
      <Link to={queryPath(q.id)} className="font-medium text-primary hover:underline">
        {q.user_text}
      </Link>
    ),
  },
  {
    key: 'table',
    header: 'Table',
    render: (q) => <span className="font-mono">{q.table_name ?? ''}</span>,
  },
  {
    key: 'created',
    header: 'Asked',
    render: (q) => (
      <span className="whitespace-nowrap text-fg-muted">{formatDateTime(q.created_at)}</span>
    ),
  },
]

export function QueryHistory() {
  const queries = useQueryList()

  return (
    <Card title="Recent questions">
      {queries.isPending && <Spinner className="mx-auto size-6" />}
      {queries.error && <Alert tone="danger">{queries.error.message}</Alert>}
      {queries.data?.length === 0 && <EmptyState title="No questions yet" />}
      {queries.data && queries.data.length > 0 && (
        <DataTable columns={COLUMNS} rows={queries.data} rowKey={(q) => q.id} />
      )}
    </Card>
  )
}
