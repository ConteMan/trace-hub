import i18n from '@/i18n'

export function formatDateTime(iso: string, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(i18n.global.locale.value, options).format(new Date(iso))
}
