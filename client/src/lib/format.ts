const dateTimeFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export function formatDateTime(iso: string) {
  return dateTimeFormat.format(new Date(iso))
}

export function prettyJson(value: unknown) {
  return JSON.stringify(value, null, 2)
}
