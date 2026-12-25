import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'
import { TONES, type Tone } from './tones'

type BadgeProps = {
  tone?: Tone
  children: ReactNode
}

export function Badge({ tone = 'neutral', children }: BadgeProps) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
        TONES[tone],
      )}
    >
      {children}
    </span>
  )
}
