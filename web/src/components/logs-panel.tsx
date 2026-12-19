import { useCallback, useEffect, useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Card } from '@/components/ui/card'
import { SearchField, SortHeader, TablePagination, useAutoPageSize } from '@/components/data-table'
import type { SortState } from '@/components/data-table'
import { useTranslation } from 'react-i18next'
import { localeDateTime } from '@/lib/format'

type LogEvent = { id: string; time: string; category: string; action: string; result: string; username?: string; subject?: string; run_id?: string; details?: string }
type Page = { items: LogEvent[]; total: number; page: number; page_size: number }
const actions: Record<string, string> = { 'auth.login': 'authLogin', 'auth.logout': 'authLogout', 'user.create': 'userCreate', 'user.update': 'userUpdate', 'collection.start': 'collectionStart', 'settings.update': 'settingsUpdate', 'scheduler.start': 'schedulerStart', 'inventory-source.sync': 'inventorySync' }

export function LogsPanel() {
  const { t, i18n } = useTranslation()
  const [data, setData] = useState<Page>({ items: [], total: 0, page: 1, page_size: 50 })
  const [query, setQuery] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [sort, setSort] = useState<SortState>({ key: 'time', direction: 'desc' })
  const [error, setError] = useState('')
  const pageSize = useAutoPageSize()

  useEffect(() => {
    const timer = window.setTimeout(() => { setSearch(query); setPage(1) }, 300)
    return () => window.clearTimeout(timer)
  }, [query])
  useEffect(() => { setPage(1) }, [pageSize])

  const load = useCallback(async () => {
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize), q: search, sort: sort.key, direction: sort.direction })
    try {
      const response = await fetch(`/api/v1/logs?${params}`)
      if (!response.ok) throw new Error(t('logs.loadFailed'))
      setData(await response.json())
      setError('')
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('logs.loadFailed')) }
  }, [page, pageSize, search, sort, t])
  useEffect(() => { void load() }, [load])

  const changeSort = (key: string) => {
    setSort(current => ({ key, direction: current.key === key && current.direction === 'asc' ? 'desc' : 'asc' }))
    setPage(1)
  }
  const header = (key: string, label: string) => <SortHeader column={key} label={label} sort={sort} onSort={changeSort} />

  return <Card className="mt-6 overflow-hidden shadow-none">
    <div className="border-b bg-slate-50/40 p-4"><SearchField label={t('logs.search')} placeholder={t('logs.searchPlaceholder')} value={query} onChange={setQuery} /></div>
    {error && <div role="alert" className="bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}
    <div className="overflow-x-auto"><table className="w-full min-w-[1000px] text-left text-xs"><thead className="bg-slate-50 text-[11px] uppercase tracking-wide text-slate-500"><tr>{header('time', t('logs.time'))}{header('action', t('logs.event'))}{header('username', t('logs.user'))}{header('subject', t('logs.subject'))}{header('result', t('logs.result'))}{header('details', t('logs.details'))}</tr></thead><tbody className="divide-y">{data.items.map(item => <tr key={item.id} className="bg-white"><td className="whitespace-nowrap px-4 py-2.5 text-slate-500">{localeDateTime(item.time, i18n.resolvedLanguage || 'en')}</td><td className="px-4 py-2.5 font-medium">{actions[item.action] ? t(`logs.${actions[item.action]}`) : item.action}<div className="text-[10px] font-normal text-slate-400">{item.category}</div></td><td className="px-4 py-2.5">{item.username || '—'}</td><td className="max-w-40 truncate px-4 py-2.5 font-mono">{item.subject || '—'}</td><td className="px-4 py-2.5"><Badge className={item.result === 'success' ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}>{item.result === 'success' ? t('logs.success') : t('logs.failure')}</Badge></td><td className="px-4 py-2.5 text-slate-500">{item.details || '—'}</td></tr>)}</tbody></table>{!data.items.length && <div className="border-t py-10 text-center text-sm text-slate-500">{t('logs.empty')}</div>}</div>
    <TablePagination total={data.total} page={page} pageSize={pageSize} onPage={setPage} />
  </Card>
}
