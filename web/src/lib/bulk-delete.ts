import i18n from '@/lib/i18n'

export type BulkDeleteItem = { id: string; label: string }
export type BulkDeleteResult = { deleted: Set<string>; failures: string[] }

export async function deleteBulk(items: BulkDeleteItem[], endpoint: string): Promise<BulkDeleteResult> {
  const deleted = new Set<string>()
  const failures: string[] = []
  for (const item of items) {
    try {
      const response = await fetch(`${endpoint}/${encodeURIComponent(item.id)}`, { method: 'DELETE' })
      if (response.ok) {
        deleted.add(item.id)
        continue
      }
      const body = await response.json().catch(() => ({}))
      failures.push(`${item.label}: ${body.error || i18n.t('common.serverError', { status: response.status })}`)
    } catch (cause) {
      failures.push(`${item.label}: ${cause instanceof Error ? cause.message : i18n.t('common.networkError')}`)
    }
  }
  return { deleted, failures }
}
