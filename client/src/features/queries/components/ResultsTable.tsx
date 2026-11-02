import { DataTable, type Column } from '@/components/ui/DataTable'
import { formatCell } from '@/lib/format'
import type { Item, QueryInput } from '@/types/api'

// Attributes named in the key condition (the keys of the table or index read) go first.
function keyAttributes(input: QueryInput) {
  const placeholders = input.KeyConditionExpression.match(/#n\d+/g) ?? []
  return placeholders.map((placeholder) => input.ExpressionAttributeNames[placeholder])
}

function columnNames(items: Item[], input: QueryInput) {
  const names = new Set(keyAttributes(input))
  for (const item of items) {
    Object.keys(item).forEach((name) => names.add(name))
  }
  return [...names]
}

type ResultsTableProps = {
  items: Item[]
  queryInput: QueryInput
}

export function ResultsTable({ items, queryInput }: ResultsTableProps) {
  const columns: Column<Item>[] = columnNames(items, queryInput).map((name) => ({
    key: name,
    header: name,
    render: (item) => (
      <span className="font-mono text-xs whitespace-nowrap">{formatCell(item[name])}</span>
    ),
  }))

  return <DataTable columns={columns} rows={items} rowKey={(_, index) => String(index)} />
}
