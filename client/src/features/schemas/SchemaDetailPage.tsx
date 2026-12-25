import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { EmptyState } from '@/components/ui/EmptyState'
import { Spinner } from '@/components/ui/Spinner'
import { ROUTES } from '@/constants/routes'
import { ApiError } from '@/lib/api-client'
import { formatDateTime } from '@/lib/format'
import { SchemaDefinitionView } from './components/SchemaDefinitionView'
import { SchemaEditor } from './components/SchemaEditor'
import { useDeleteSchema, useSchema } from './hooks'

const HTTP_NOT_FOUND = 404

export function SchemaDetailPage() {
  const { tableName = '' } = useParams()
  const navigate = useNavigate()
  const schema = useSchema(tableName)
  const remove = useDeleteSchema()
  const [replacing, setReplacing] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  if (schema.isPending) {
    return <Spinner className="mx-auto size-6" />
  }
  if (schema.error instanceof ApiError && schema.error.status === HTTP_NOT_FOUND) {
    return (
      <EmptyState
        title={`No schema named ${tableName}`}
        action={
          <Link to={ROUTES.schemas} className="font-medium text-primary hover:underline">
            Back to schemas
          </Link>
        }
      />
    )
  }
  if (schema.error) {
    return <Alert tone="danger">{schema.error.message}</Alert>
  }

  const { definition } = schema.data
  const deleteSchema = () =>
    remove.mutate(tableName, { onSuccess: () => navigate(ROUTES.schemas, { replace: true }) })

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <Link to={ROUTES.schemas} className="text-sm text-fg-muted hover:text-fg">
            ← Schemas
          </Link>
          <h1 className="mt-1 font-mono text-xl font-semibold">{definition.table}</h1>
          <p className="mt-1 max-w-2xl text-sm text-fg-muted">{definition.description}</p>
          <p className="mt-1 text-xs text-fg-muted">
            Updated {formatDateTime(schema.data.updated_at)}
          </p>
        </div>
        {!replacing && (
          <div className="flex gap-2">
            <Button variant="secondary" onClick={() => setReplacing(true)}>
              Replace
            </Button>
            <Button variant="danger" onClick={() => setConfirmingDelete(true)}>
              Delete
            </Button>
          </div>
        )}
      </div>
      {remove.error && <Alert tone="danger">{remove.error.message}</Alert>}
      {replacing && (
        <SchemaEditor
          initial={definition}
          onSaved={() => setReplacing(false)}
          onCancel={() => setReplacing(false)}
        />
      )}
      <SchemaDefinitionView definition={definition} />
      <ConfirmDialog
        open={confirmingDelete}
        title={`Delete ${definition.table}?`}
        message="Questions will no longer be matched to this table, and saved queries on it cannot run."
        confirmLabel="Delete schema"
        pending={remove.isPending}
        onConfirm={deleteSchema}
        onCancel={() => setConfirmingDelete(false)}
      />
    </div>
  )
}
