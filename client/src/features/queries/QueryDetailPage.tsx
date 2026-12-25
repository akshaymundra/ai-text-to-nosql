import { Link, useLocation, useParams } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Card } from '@/components/ui/Card'
import { CodeBlock } from '@/components/ui/CodeBlock'
import { EmptyState } from '@/components/ui/EmptyState'
import { Spinner } from '@/components/ui/Spinner'
import { ROUTES } from '@/constants/routes'
import { ApiError } from '@/lib/api-client'
import { formatDateTime, formatMs, prettyJson } from '@/lib/format'
import type { QueryTimings } from '@/types/api'
import { ExecutePanel } from './components/ExecutePanel'
import { ExplanationAlert } from './components/ExplanationAlert'
import { ExecutionHistory } from './components/ExecutionHistory'
import { QueryStatusBadge } from './components/QueryStatusBadge'
import { RejectionList } from './components/RejectionList'
import { TimingsSummary } from './components/TimingsSummary'
import { WarningList } from './components/WarningList'
import { useQueryDetail } from './hooks'

const HTTP_NOT_FOUND = 404

export function QueryDetailPage() {
  const { queryId = '' } = useParams()
  // Timings come only with the create response, passed here through navigation state.
  const timings = (useLocation().state as { timings?: QueryTimings } | null)?.timings
  const query = useQueryDetail(queryId)

  if (query.isPending) {
    return <Spinner className="mx-auto size-6" />
  }
  if (query.error instanceof ApiError && query.error.status === HTTP_NOT_FOUND) {
    return (
      <EmptyState
        title="Query not found"
        action={
          <Link to={ROUTES.queries} className="font-medium text-primary hover:underline">
            Back to queries
          </Link>
        }
      />
    )
  }
  if (query.error) {
    return <Alert tone="danger">{query.error.message}</Alert>
  }

  const q = query.data
  const meta = [
    q.table_name && `table ${q.table_name}`,
    q.index_name && `index ${q.index_name}`,
    q.ir?.sort && `sorted by ${q.ir.sort.field} ${q.ir.sort.direction}`,
    q.ir?.limit && `limit ${q.ir.limit}`,
    q.llm_model,
    q.prompt_version,
    formatMs(q.latency_ms),
    formatDateTime(q.created_at),
  ].filter(Boolean)

  return (
    <div className="flex flex-col gap-6">
      <div>
        <Link to={ROUTES.queries} className="text-sm text-fg-muted hover:text-fg">
          ← Queries
        </Link>
        <div className="mt-1 flex flex-wrap items-center gap-3">
          <h1 className="text-xl font-semibold">{q.user_text}</h1>
          <QueryStatusBadge status={q.status} />
        </div>
        <p className="mt-1 font-mono text-xs text-fg-muted">{meta.join(' · ')}</p>
      </div>
      {q.explanation ? (
        <ExplanationAlert query={q} />
      ) : (
        // Queries saved before explanations existed show their codes as labels instead.
        <>
          {q.rejections && q.rejections.length > 0 && <RejectionList rejections={q.rejections} />}
          {q.warnings && q.warnings.length > 0 && <WarningList warnings={q.warnings} />}
        </>
      )}
      {q.query_input && (
        <>
          <CodeBlock label="QueryInput" code={prettyJson(q.query_input)} />
          <ExecutePanel key={q.id} query={q} queryInput={q.query_input} />
          <ExecutionHistory queryId={q.id} />
        </>
      )}
      {timings && (
        <Card title="Timings">
          <TimingsSummary timings={timings} />
        </Card>
      )}
      {q.ir && (
        <details className="rounded-lg border bg-surface">
          <summary className="cursor-pointer px-5 py-3 text-sm font-medium">
            Extracted intent (IR)
          </summary>
          <div className="px-5 pb-5">
            <CodeBlock label="IR" code={prettyJson(q.ir)} />
          </div>
        </details>
      )}
    </div>
  )
}
