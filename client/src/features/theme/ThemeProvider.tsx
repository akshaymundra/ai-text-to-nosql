import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { STORAGE_KEYS } from '@/constants/storage'
import { DARK_MEDIA_QUERY, DEFAULT_THEME, THEMES, type Theme } from '@/constants/theme'
import { readStorage, writeStorage } from '@/lib/storage'
import { ThemeContext } from './ThemeContext'

function storedTheme(): Theme {
  const value = readStorage(STORAGE_KEYS.theme)
  return THEMES.find((theme) => theme === value) ?? DEFAULT_THEME
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>(storedTheme)

  useEffect(() => {
    const media = window.matchMedia(DARK_MEDIA_QUERY)
    const apply = () => {
      const dark = theme === 'dark' || (theme === 'system' && media.matches)
      document.documentElement.classList.toggle('dark', dark)
    }
    apply()
    if (theme !== 'system') {
      return
    }
    media.addEventListener('change', apply)
    return () => media.removeEventListener('change', apply)
  }, [theme])

  const setTheme = useCallback((next: Theme) => {
    writeStorage(STORAGE_KEYS.theme, next)
    setThemeState(next)
  }, [])

  const value = useMemo(() => ({ theme, setTheme }), [theme, setTheme])
  return <ThemeContext value={value}>{children}</ThemeContext>
}
