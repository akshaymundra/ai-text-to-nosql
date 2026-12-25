import { useState } from 'react'
import { useNavigate } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { EmptyState } from '@/components/ui/EmptyState'
import { ERROR_CODES } from '@/constants/codes'
import { queryPath } from '@/constants/routes'
import { ApiError } from '@/lib/api-client'
import { formatMs } from '@/lib/format'
import type { ExecuteQueryResponse, QueryInput, SavedQuery } from '@/types/api'
import { useCreateQuery, useExecuteQuery } from '../hooks'
import { ResultsTable } from './ResultsTable'

type ExecutePanelProps = {
  query: SavedQuery
  queryInput: QueryInput
}

export function ExecutePanel({ query, queryInput }: ExecutePanelProps) {
  const navigate = useNavigate()
  const execute = useExecuteQuery(query.id)
  const rebuild = useCreateQuery()
  const [pages, setPages] = useState<ExecuteQueryResponse[]>([])

  // The server stops at the requested count per call, but "Load more" after a short call can add items beyond it.
  const limit = query.ir?.limit ?? 0
  const allItems = pages.flatMap((page) => page.items)
  const items = limit > 0 ? allItems.slice(0, limit) : allItems
  const limitReached = limit > 0 && allItems.length >= limit
  const lastPage = pages.at(-1)
  const nextKey = limitReached ? null : lastPage?.execution.last_evaluated_key
  const scanned = pages.reduce((sum, page) => sum + page.execution.scanned_count, 0)
  const loadingFirstPage = execute.isPending && !execute.variables
  const loadingNextPage = execute.isPending && Boolean(execute.variables)
  const schemaChanged =
    execute.error instanceof ApiError && execute.error.code === ERROR_CODES.schemaChanged

  const runFirstPage = () => execute.mutate(undefined, { onSuccess: (page) => setPages([page]) })
  const loadMore = () => {
    if (nextKey) {
      execute.mutate(nextKey, { onSuccess: (page) => setPages((current) => [...current, page]) })
    }
  }
  const buildAgain = () =>
    rebuild.mutate(query.user_text, {
      onSuccess: ({ id, timings }) => navigate(queryPath(id), { state: { timings } }),
    })

  return (
    <Card
      title="Results"
      actions={
        <Button onClick={runFirstPage} loading={loadingFirstPage} disabled={loadingNextPage}>
          {pages.length > 0 ? 'Run again' : 'Run on DynamoDB'}
        </Button>
      }
    >
      <div className="flex flex-col gap-4">
        {schemaChanged ? (
          <Alert
            tone="warning"
            title="The table schema changed since this query was built"
            action={
              <Button size="sm" onClick={buildAgain} loading={rebuild.isPending}>
                Build again
              </Button>
            }
          >
            Build the query again from the same question to run it on the current schema.
          </Alert>
        ) : (
          execute.error && <Alert tone="danger">{execute.error.message}</Alert>
        )}
        {rebuild.error && <Alert tone="danger">{rebuild.error.message}</Alert>}
        {lastPage && (
          <p className="text-sm text-fg-muted">
            {items.length} items from {pages.length} {pages.length === 1 ? 'page' : 'pages'},{' '}
            {scanned} scanned · last page {formatMs(lastPage.execution.duration_ms)}
            {lastPage.execution.consumed_capacity !== null &&
              `, ${lastPage.execution.consumed_capacity} capacity units`}
          </p>
        )}
        {lastPage && items.length === 0 && <EmptyState title="No items matched" />}
        {items.length > 0 && <ResultsTable items={items} queryInput={queryInput} />}
        {nextKey && (
          <Button
            variant="secondary"
            className="self-center"
            onClick={loadMore}
            loading={loadingNextPage}
            disabled={loadingFirstPage}
          >
            Load more
          </Button>
        )}
        {pages.length === 0 && !execute.error && (
          <p className="text-sm text-fg-muted">
            {limit > 0
              ? `Runs this query on the workspace's DynamoDB and returns the first ${limit} matching items.`
              : `Runs this query on the workspace's DynamoDB, one page of up to ${queryInput.Limit} items at a time.`}
          </p>
        )}
      </div>
    </Card>
  )
}
