import type { ComponentType } from 'react'
import { MonitorIcon, MoonIcon, SunIcon } from '@/components/ui/icons'
import type { Theme } from '@/constants/theme'
import { useTheme } from '@/features/theme/ThemeContext'
import { cn } from '@/lib/cn'

const OPTIONS: { value: Theme; label: string; Icon: ComponentType }[] = [
  { value: 'light', label: 'Light theme', Icon: SunIcon },
  { value: 'dark', label: 'Dark theme', Icon: MoonIcon },
  { value: 'system', label: 'System theme', Icon: MonitorIcon },
]

export function ThemeToggle() {
  const { theme, setTheme } = useTheme()

  return (
    <div role="radiogroup" aria-label="Theme" className="flex rounded-md border p-0.5">
      {OPTIONS.map(({ value, label, Icon }) => (
        <button
          key={value}
          type="button"
          role="radio"
          aria-checked={theme === value}
          aria-label={label}
          title={label}
          onClick={() => setTheme(value)}
          className={cn(
            'rounded px-2 py-1 text-fg-muted transition-colors hover:text-fg focus-visible:outline-2 focus-visible:outline-primary',
            theme === value && 'bg-primary-soft text-primary',
          )}
        >
          <Icon />
        </button>
      ))}
    </div>
  )
}
