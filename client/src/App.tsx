import { useState } from 'react'
import { ThemeToggle } from '@/components/layout/ThemeToggle'
import { Alert } from '@/components/ui/Alert'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { CodeBlock } from '@/components/ui/CodeBlock'
import { ConfirmDialog } from '@/components/ui/ConfirmDialog'
import { DataTable, type Column } from '@/components/ui/DataTable'
import { EmptyState } from '@/components/ui/EmptyState'
import { Field } from '@/components/ui/Field'
import { Input } from '@/components/ui/Input'
import { Select } from '@/components/ui/Select'

const SAMPLE_ROWS = [
  { user_id: 'u_001', name: 'Alice', status: 'active' },
  { user_id: 'u_002', name: 'Bob', status: 'invited' },
]

type SampleRow = (typeof SAMPLE_ROWS)[number]

const SAMPLE_COLUMNS: Column<SampleRow>[] = (['user_id', 'name', 'status'] as const).map((key) => ({
  key,
  header: key,
  render: (row) => row[key],
}))

// Temporary UI kit preview; the router replaces it in the next sub step.
export default function App() {
  const [dialogOpen, setDialogOpen] = useState(false)

  return (
    <main className="mx-auto flex max-w-4xl flex-col gap-6 p-6">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Text to NoSQL</h1>
        <ThemeToggle />
      </header>
      <Card title="Buttons and badges" actions={<Badge tone="primary">preview</Badge>}>
        <div className="flex flex-wrap items-center gap-2">
          <Button>Run query</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
          <Button variant="danger" onClick={() => setDialogOpen(true)}>
            Delete
          </Button>
          <Button loading>Running</Button>
          <Badge tone="success">valid</Badge>
          <Badge tone="warning">FILTER_EXPRESSION</Badge>
          <Badge tone="danger">rejected</Badge>
          <Badge>neutral</Badge>
        </div>
      </Card>
      <Alert tone="warning" title="Filter expression">
        Status is filtered after reading.
      </Alert>
      <Alert tone="danger" title="Scan required">
        No index covers this request.
      </Alert>
      <Card title="Form">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Workspace" htmlFor="name" hint="3-63 letters, digits or hyphens">
            <Input id="name" placeholder="demo-local" />
          </Field>
          <Field label="Password" htmlFor="password" error="Password must be at least 8 characters">
            <Input id="password" type="password" invalid />
          </Field>
          <Field label="Connection" htmlFor="connection">
            <Select id="connection" options={[{ value: 'local', label: 'DynamoDB Local' }]} />
          </Field>
        </div>
      </Card>
      <CodeBlock
        label="QueryInput"
        code={JSON.stringify({ TableName: 'users', Limit: 25 }, null, 2)}
      />
      <DataTable rows={SAMPLE_ROWS} rowKey={(row) => row.user_id} columns={SAMPLE_COLUMNS} />
      <EmptyState
        title="No schemas yet"
        description="Add a table schema to start asking questions."
      />
      <ConfirmDialog
        open={dialogOpen}
        title="Delete schema?"
        message="Queries made against it can no longer run."
        confirmLabel="Delete"
        onConfirm={() => setDialogOpen(false)}
        onCancel={() => setDialogOpen(false)}
      />
    </main>
  )
}
