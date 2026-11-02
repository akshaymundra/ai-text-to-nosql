import { Link } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { ROUTES } from '@/constants/routes'
import { useSchemas } from '@/features/schemas/hooks'
import { QueryComposer } from './components/QueryComposer'
import { QueryHistory } from './components/QueryHistory'

export function QueriesPage() {
  const schemas = useSchemas()

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-xl font-semibold">Queries</h1>
        <p className="text-sm text-fg-muted">
          Ask in plain English; you get a checked DynamoDB query, or the reason it cannot run.
        </p>
      </div>
      {schemas.data?.length === 0 && (
        <Alert
          tone="warning"
          title="No schemas yet"
          action={
            <Link to={ROUTES.schemas} className="font-medium whitespace-nowrap underline">
              Add a schema
            </Link>
          }
        >
          Questions are matched to your table schemas, so add at least one first.
        </Alert>
      )}
      <QueryComposer />
      <QueryHistory />
    </div>
  )
}
