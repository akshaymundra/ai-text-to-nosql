import { Alert } from '@/components/ui/Alert'
import { labelFor, WARNING_LABELS } from '@/constants/codes'
import type { Warning } from '@/types/api'

export function WarningList({ warnings }: { warnings: Warning[] }) {
  return (
    <div className="flex flex-col gap-2">
      {warnings.map((warning) => (
        <Alert key={`${warning.code}-${warning.field ?? ''}`} tone="warning">
          {labelFor(WARNING_LABELS, warning.code)}
          {warning.field && <span className="font-mono"> ({warning.field})</span>}
        </Alert>
      ))}
    </div>
  )
}
