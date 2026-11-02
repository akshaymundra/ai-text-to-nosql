import { Alert } from '@/components/ui/Alert'
import { labelFor, REJECTION_LABELS } from '@/constants/codes'
import type { Rejection } from '@/types/api'

export function RejectionList({ rejections }: { rejections: Rejection[] }) {
  return (
    <div className="flex flex-col gap-2">
      {rejections.map((rejection) => (
        <Alert
          key={`${rejection.code}-${rejection.field ?? ''}`}
          tone="danger"
          title={labelFor(REJECTION_LABELS, rejection.code)}
        >
          <p className="font-mono text-xs">
            {rejection.code}
            {rejection.field && ` · ${rejection.field}`}
          </p>
          {rejection.suggestion && (
            <p className="mt-1">
              Did you mean <span className="font-mono font-semibold">{rejection.suggestion}</span>?
            </p>
          )}
        </Alert>
      ))}
    </div>
  )
}
