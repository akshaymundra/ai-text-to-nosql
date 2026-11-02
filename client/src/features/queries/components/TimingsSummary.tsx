import { formatMs } from '@/lib/format'
import type { QueryTimings } from '@/types/api'

export function TimingsSummary({ timings }: { timings: QueryTimings }) {
  const steps = [
    { label: 'Retrieval', ms: timings.retrieval_embed_ms + timings.retrieval_search_ms },
    { label: 'Extraction', ms: timings.extraction_ms },
    { label: 'Pipeline', ms: timings.pipeline_ms },
    { label: 'Suggestions', ms: timings.suggestion_ms },
    { label: 'Save', ms: timings.save_ms },
    { label: 'Total', ms: timings.total_ms },
  ]

  return (
    <dl className="grid grid-cols-3 gap-3 sm:grid-cols-6">
      {steps.map((step) => (
        <div key={step.label} className="rounded-md bg-surface-muted px-3 py-2">
          <dt className="text-xs text-fg-muted">{step.label}</dt>
          <dd className="font-mono text-sm">{formatMs(step.ms)}</dd>
        </div>
      ))}
    </dl>
  )
}
