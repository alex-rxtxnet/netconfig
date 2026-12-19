import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { LoaderCircle, Router } from 'lucide-react'
import { Card } from '@/components/ui/card'
import { cn } from '@/lib/utils'
import { dateTime } from '@/App'
import type { Device } from '@/App'
import { SearchField, SortHeader, TablePagination, useAutoPageSize } from '@/components/data-table'
import type { SortDirection } from '@/components/data-table'
import { RunResultBadges } from '@/components/run-status-badges'
import type { Run } from '@/lib/run-status'

type DeviceView = Device & { last_run?: string; last_status?: string; last_attempts?: Run['attempts']; last_results?: Run['results'] }

function latestRun(device: DeviceView): Run {
  return { id: '', device_id: device.id, status: device.last_status || '', results: device.last_results || [], started_at: '', finished_at: device.last_run || '', attempts: device.last_attempts }
}
export type DevicePage = { items: DeviceView[]; total: number; page: number; page_size: number; vendors: string[] }
type SortKey = 'hostname' | 'address' | 'vendor' | 'model' | 'profile_name' | 'last_run' | 'last_status'

export function DeviceTable({ selected, onSelect }: { selected: string; onSelect: (device: Device) => void }) {
  const { t } = useTranslation()
  const pageSize = useAutoPageSize()
  const [data, setData] = useState<DevicePage>({ items: [], total: 0, page: 1, page_size: pageSize, vendors: [] })
  const [page, setPage] = useState(1)
  const [query, setQuery] = useState('')
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState<{ key: SortKey; direction: SortDirection }>({ key: 'hostname', direction: 'asc' })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    const timer = window.setTimeout(() => { setSearch(query); setPage(1) }, 300)
    return () => window.clearTimeout(timer)
  }, [query])
  useEffect(() => { setPage(1) }, [pageSize])

  const load = useCallback(async () => {
    setLoading(true); setError('')
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize), sort: sort.key, direction: sort.direction })
    if (search) params.set('q', search)
    try {
      const response = await fetch(`/api/v1/devices?${params}`)
      if (!response.ok) throw new Error(t('deviceTable.loadFailed'))
      const result = await response.json() as DevicePage
      setData({ ...result, items: result.items || [] })
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('deviceTable.loadError')) }
    finally { setLoading(false) }
  }, [page, pageSize, search, sort, t])
  useEffect(() => { load() }, [load])

  const changeSort = (key: string) => {
    const column = key as SortKey
    setSort(current => ({ key: column, direction: current.key === column && current.direction === 'asc' ? 'desc' : 'asc' }))
    setPage(1)
  }
  const header = (key: SortKey, label: string, aria: string) => <SortHeader column={key} label={label} ariaLabel={aria} sort={sort} onSort={changeSort} />

  return <Card className="mt-4 overflow-hidden shadow-none">
    <div className="border-b bg-slate-50/40 p-4"><SearchField label={t('deviceTable.search')} placeholder={t('deviceTable.searchPlaceholder')} value={query} onChange={setQuery} /></div>
    {error && <div className="bg-red-50 px-4 py-3 text-xs text-red-700">{error}</div>}
    <div className="overflow-x-auto"><table className="w-full min-w-[1180px] text-left text-xs"><thead className="bg-slate-50 text-[11px] uppercase tracking-wide text-slate-500"><tr>{header('hostname', t('deviceTable.device'), t('deviceTable.sortDevice'))}{header('address', t('deviceTable.address'), t('deviceTable.sortAddress'))}{header('vendor', t('deviceTable.vendor'), t('deviceTable.sortVendor'))}{header('model', t('deviceTable.model'), t('deviceTable.sortModel'))}{header('profile_name', t('deviceTable.profile'), t('deviceTable.sortProfile'))}{header('last_run', t('deviceTable.lastRun'), t('deviceTable.sortLastRun'))}{header('last_status', t('deviceTable.result'), t('deviceTable.sortStatus'))}</tr></thead>
      <tbody className="divide-y">{data.items.map((device) => <tr key={device.id} tabIndex={0} onClick={() => onSelect(device)} onKeyDown={(event) => { if (event.key === 'Enter') onSelect(device) }} className={cn('cursor-pointer bg-white transition-colors hover:bg-blue-50/50 focus:outline-none focus:bg-blue-50', selected === device.id && 'bg-blue-50/70')}><td className="px-4 py-2.5"><div className="flex items-center gap-3"><div className="grid size-8 place-items-center rounded-lg bg-slate-100 text-slate-500"><Router className="size-4" /></div><div><div className="font-medium text-slate-800">{device.hostname}</div><div className="mt-0.5 font-mono text-[10px] text-slate-400">{device.id}</div></div></div></td><td className="px-4 py-2.5 font-mono text-slate-600">{device.address}</td><td className="px-4 py-2.5">{device.vendor}</td><td className="px-4 py-2.5 text-slate-600">{device.model}</td><td className="px-4 py-2.5 font-mono text-slate-600">{device.profile_name}</td><td className="px-4 py-2.5 text-slate-500">{device.last_run ? dateTime(device.last_run) : t('deviceTable.neverRun')}</td><td className="px-4 py-2.5"><RunResultBadges run={device.last_status ? latestRun(device) : undefined} /></td></tr>)}</tbody></table></div>
    {loading && <div className="flex justify-center border-t py-5"><LoaderCircle className="size-5 animate-spin text-blue-600" /></div>}
    {!loading && !data.items.length && <div className="border-t py-10 text-center text-sm text-slate-500">{t('deviceTable.empty')}</div>}
    <TablePagination total={data.total} page={page} pageSize={pageSize} onPage={setPage} />
  </Card>
}
