import { useState } from 'react'
import { useNavigate } from 'react-router'
import { Alert } from '@/components/ui/Alert'
import { Button } from '@/components/ui/Button'
import { EmptyState } from '@/components/ui/EmptyState'
import { Spinner } from '@/components/ui/Spinner'
import { schemaPath } from '@/constants/routes'
import { SchemaCard } from './components/SchemaCard'
import { SchemaEditor } from './components/SchemaEditor'
import { useSchemas } from './hooks'

export function SchemasPage() {
  const navigate = useNavigate()
  const schemas = useSchemas()
  const [adding, setAdding] = useState(false)

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Schemas</h1>
          <p className="text-sm text-fg-muted">Tables your questions are answered from.</p>
        </div>
        {!adding && <Button onClick={() => setAdding(true)}>Add schema</Button>}
      </div>
      {adding && (
        <SchemaEditor
          onSaved={(schema) => navigate(schemaPath(schema.table_name))}
          onCancel={() => setAdding(false)}
        />
      )}
      {schemas.isPending && <Spinner className="mx-auto size-6" />}
      {schemas.error && <Alert tone="danger">{schemas.error.message}</Alert>}
      {schemas.data?.length === 0 && !adding && (
        <EmptyState
          title="No schemas yet"
          description="Add a table definition so questions can be matched to your tables."
          action={<Button onClick={() => setAdding(true)}>Add schema</Button>}
        />
      )}
      {schemas.data && schemas.data.length > 0 && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {schemas.data.map((schema) => (
            <SchemaCard key={schema.id} schema={schema} />
          ))}
        </div>
      )}
    </div>
  )
}
