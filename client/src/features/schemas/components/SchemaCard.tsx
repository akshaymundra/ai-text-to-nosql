import { Link } from 'react-router'
import { Badge } from '@/components/ui/Badge'
import { schemaPath } from '@/constants/routes'
import { formatDateTime } from '@/lib/format'
import type { TableSchema } from '@/types/api'

export function SchemaCard({ schema }: { schema: TableSchema }) {
  const { definition } = schema

  return (
    <Link
      to={schemaPath(schema.table_name)}
      className="flex flex-col gap-3 rounded-lg border bg-surface p-5 shadow-sm transition-colors hover:border-primary focus-visible:outline-2 focus-visible:outline-primary"
    >
      <div>
        <h2 className="font-mono font-semibold">{schema.table_name}</h2>
        <p className="mt-1 line-clamp-2 text-sm text-fg-muted">{definition.description}</p>
      </div>
      <p className="font-mono text-xs text-fg-muted">
        PK {definition.partitionKey}
        {definition.sortKey && ` · SK ${definition.sortKey}`}
      </p>
      <div className="mt-auto flex flex-wrap items-center gap-2">
        <Badge>{definition.indexes.length} indexes</Badge>
        <Badge>{definition.accessPatterns.length} access patterns</Badge>
        <span className="ml-auto text-xs text-fg-muted">{formatDateTime(schema.updated_at)}</span>
      </div>
    </Link>
  )
}
