import type { InputHTMLAttributes } from 'react'
import { cn } from '@/lib/cn'
import { FIELD_CLASSES } from './fieldStyles'

type InputProps = InputHTMLAttributes<HTMLInputElement> & { invalid?: boolean }

export function Input({ invalid, className, ...props }: InputProps) {
  return (
    <input
      aria-invalid={invalid || undefined}
      className={cn(FIELD_CLASSES, 'h-10', className)}
      {...props}
    />
  )
}
