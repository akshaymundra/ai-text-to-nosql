import { Badge } from '@/components/ui/Badge'
import { Card } from '@/components/ui/Card'
import { DataTable, type Column } from '@/components/ui/DataTable'
import type { Attribute, Index, TableDefinition } from '@/types/api'

const ATTRIBUTE_COLUMNS: Column<Attribute>[] = [
  { key: 'name', header: 'Name', render: (a) => <span className="font-mono">{a.name}</span> },
  { key: 'type', header: 'Type', render: (a) => a.type },
  { key: 'format', header: 'Format', render: (a) => a.format ?? '' },
  { key: 'description', header: 'Description', render: (a) => a.description },
]

const INDEX_COLUMNS: Column<Index>[] = [
  { key: 'name', header: 'Name', render: (i) => <span className="font-mono">{i.name}</span> },
  {
    key: 'pk',
    header: 'Partition key',
    render: (i) => <span className="font-mono">{i.partitionKey}</span>,
  },
  {
    key: 'sk',
    header: 'Sort key',
    render: (i) => <span className="font-mono">{i.sortKey ?? ''}</span>,
  },
]

export function SchemaDefinitionView({ definition }: { definition: TableDefinition }) {
  return (
    <div className="flex flex-col gap-6">
      <Card title="Keys">
        <dl className="grid gap-4 font-mono text-sm sm:grid-cols-3">
          <div>
            <dt className="font-sans text-xs text-fg-muted">Partition key</dt>
            <dd>{definition.partitionKey}</dd>
          </div>
          <div>
            <dt className="font-sans text-xs text-fg-muted">Sort key</dt>
            <dd>{definition.sortKey ?? 'none'}</dd>
          </div>
          <div>
            <dt className="font-sans text-xs text-fg-muted">Example records</dt>
            <dd>{definition.exampleRecords.length}</dd>
          </div>
        </dl>
      </Card>
      <Card title="Attributes">
        <DataTable
          columns={ATTRIBUTE_COLUMNS}
          rows={definition.attributes}
          rowKey={(a) => a.name}
        />
      </Card>
      <Card title="Indexes">
        {definition.indexes.length > 0 ? (
          <DataTable columns={INDEX_COLUMNS} rows={definition.indexes} rowKey={(i) => i.name} />
        ) : (
          <p className="text-sm text-fg-muted">No secondary indexes.</p>
        )}
      </Card>
      <Card title="Access patterns">
        <ul className="flex flex-col gap-2 text-sm">
          {definition.accessPatterns.map((pattern) => (
            <li key={pattern.description} className="flex items-start justify-between gap-4">
              <span>{pattern.description}</span>
              <Badge tone="primary">{pattern.index ?? 'table'}</Badge>
            </li>
          ))}
        </ul>
      </Card>
    </div>
  )
}
