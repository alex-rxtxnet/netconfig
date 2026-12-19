export function localeDateTime(value: string, language: string, options: Intl.DateTimeFormatOptions = { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit', second: '2-digit' }): string {
  if (!value || value.startsWith('0001-')) return '—'
  return new Intl.DateTimeFormat(language, options).format(new Date(value))
}
