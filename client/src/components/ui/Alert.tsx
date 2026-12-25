import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'
import { TONES, type Tone } from './tones'

type AlertProps = {
  tone?: Exclude<Tone, 'neutral'>
  title?: string
  action?: ReactNode
  children?: ReactNode
}

export function Alert({ tone = 'primary', title, action, children }: AlertProps) {
  return (
    <div
      role={tone === 'danger' ? 'alert' : 'status'}
      className={cn(
        'flex items-start justify-between gap-4 rounded-md px-4 py-3 text-sm',
        TONES[tone],
      )}
    >
      <div className="flex flex-col gap-1">
        {title && <p className="font-semibold">{title}</p>}
        {children && <div>{children}</div>}
      </div>
      {action}
    </div>
  )
}
