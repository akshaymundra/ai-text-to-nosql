import { Alert } from '@/components/ui/Alert'
import type { SavedQuery } from '@/types/api'

type Coded = { code: string; field?: string }

function codeList(items: Coded[]) {
  return items.map((item) => (item.field ? `${item.code} (${item.field})` : item.code)).join(' · ')
}

export function ExplanationAlert({ query }: { query: SavedQuery }) {
  const rejections = query.rejections ?? []
  const warnings = query.warnings ?? []
  const rejected = query.status === 'rejected'
  const tone = rejected ? 'danger' : warnings.length > 0 ? 'warning' : 'success'
  const codes = codeList(rejected ? rejections : warnings)

  return (
    <Alert tone={tone} title={rejected ? 'Why this was rejected' : 'How this query runs'}>
      <p className="whitespace-pre-line">{query.explanation}</p>
      {codes && <p className="mt-2 font-mono text-xs opacity-80">{codes}</p>}
    </Alert>
  )
}
