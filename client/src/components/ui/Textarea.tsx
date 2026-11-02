import type { TextareaHTMLAttributes } from 'react'
import { cn } from '@/lib/cn'
import { FIELD_CLASSES } from './fieldStyles'

type TextareaProps = TextareaHTMLAttributes<HTMLTextAreaElement> & { invalid?: boolean }

export function Textarea({ invalid, className, ...props }: TextareaProps) {
  return (
    <textarea
      aria-invalid={invalid || undefined}
      className={cn(FIELD_CLASSES, 'py-2', className)}
      {...props}
    />
  )
}
