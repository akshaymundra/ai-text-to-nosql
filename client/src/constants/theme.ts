export const THEMES = ['light', 'dark', 'system'] as const

export type Theme = (typeof THEMES)[number]

export const DEFAULT_THEME: Theme = 'system'

export const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)'
