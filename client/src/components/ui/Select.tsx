import type { SelectHTMLAttributes } from 'react'
import { cn } from '@/lib/cn'
import { FIELD_CLASSES } from './fieldStyles'

type SelectProps = SelectHTMLAttributes<HTMLSelectElement> & {
  options: readonly { value: string; label: string }[]
}

export function Select({ options, className, ...props }: SelectProps) {
  return (
    <select className={cn(FIELD_CLASSES, 'h-10', className)} {...props}>
      {options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  )
}
