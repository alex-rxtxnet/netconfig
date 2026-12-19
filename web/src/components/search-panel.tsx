import { useEffect, useRef, useState } from 'react'
import type { FormEvent, KeyboardEvent, MouseEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { ChevronLeft, ChevronRight, FileSearch, LoaderCircle, Search } from 'lucide-react'
import type { Device } from '@/App'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { SnapshotViewer } from '@/components/snapshot-viewer'
import { DeviceCombobox } from '@/components/device-combobox'
import { HighlightedText } from '@/components/highlighted-text'
import { localeDateTime } from '@/lib/format'

type Match = { line: number; before: string; text: string; after: string; ranges: [number, number][] }
type SearchResult = { device_id: string; command_id: string; version: string; date: string; match: Match }
type SearchResponse = { matches: SearchResult[]; next_cursor?: string; partial: boolean }

export function SearchPanel({ devices }: { devices: Device[] }) {
  const { t, i18n } = useTranslation()
  const [query, setQuery] = useState('')
  const [scope, setScope] = useState<'current' | 'history'>('current')
  const [device, setDevice] = useState<Device | null>(null)
  const [command, setCommand] = useState('')
  const [commands, setCommands] = useState<string[]>([])
  const [commandsLoaded, setCommandsLoaded] = useState(false)
  const [commandsError, setCommandsError] = useState(false)
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [results, setResults] = useState<SearchResult[]>([])
  const [nextCursor, setNextCursor] = useState('')
  const [partial, setPartial] = useState(false)
  const [searched, setSearched] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<SearchResult | null>(null)
  const [cursorHistory, setCursorHistory] = useState<string[]>([''])
  const [page, setPage] = useState(0)
  const selectedRow = useRef<HTMLTableRowElement | null>(null)
  const abort = useRef<AbortController | null>(null)
  useEffect(() => () => abort.current?.abort(), [])
  useEffect(() => {
    setCommand(''); setCommands([]); setCommandsLoaded(false); setCommandsError(false)
    if (!device) return
    const controller = new AbortController()
    fetch(`/api/v1/devices/${encodeURIComponent(device.id)}/commands`, { signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error('cannot load commands'); return response.json() })
      .then(body => { setCommands(Array.isArray(body) ? body : []); setCommandsLoaded(true) })
      .catch(reason => {
        if (reason instanceof DOMException && reason.name === 'AbortError') return
        setCommandsError(true); setCommandsLoaded(true)
      })
    return () => controller.abort()
  }, [device])

  const run = async (cursor: string, pageIndex: number, newSearch = false) => {
    if (!query.trim()) { setError(t('search.queryRequired')); return }
    if (from && to && from > to) { setError(t('search.invalidPeriod')); return }
    abort.current?.abort()
    const controller = new AbortController()
    abort.current = controller
    setLoading(true); setError(''); setSearched(true)
    if (newSearch) { setResults([]); setNextCursor(''); setPartial(false) }
    const params = new URLSearchParams({ q: query.trim(), scope, limit: '50' })
    if (device) params.set('device', device.id)
    if (command) params.set('command', command)
    if (scope === 'history' && from) params.set('from', new Date(`${from}T00:00:00`).toISOString())
    if (scope === 'history' && to) params.set('to', new Date(`${to}T23:59:59.999`).toISOString())
    if (cursor) params.set('cursor', cursor)
    try {
      const response = await fetch(`/api/v1/config-search?${params}`, { signal: controller.signal })
      const body = await response.json().catch(() => ({})) as SearchResponse & { error?: string }
      if (!response.ok) throw new Error(body.error || t('search.failed'))
      setResults(body.matches || [])
      setNextCursor(body.next_cursor || '')
      setPartial(body.partial)
      setPage(pageIndex)
    } catch (reason) {
      if (reason instanceof DOMException && reason.name === 'AbortError') return
      setError(reason instanceof Error ? reason.message : t('search.failed'))
    } finally { if (abort.current === controller) setLoading(false) }
  }
  const submit = (event: FormEvent) => {
    event.preventDefault()
    setCursorHistory([''])
    void run('', 0, true)
  }
  const nextPage = () => {
    if (!nextCursor) return
    setCursorHistory(current => current[page + 1] === nextCursor ? current : [...current.slice(0, page + 1), nextCursor])
    void run(nextCursor, page + 1)
  }
  const previousPage = () => {
    if (page === 0) return
    void run(cursorHistory[page - 1], page - 1)
  }
  const openResult = (result: SearchResult, row: HTMLTableRowElement) => {
    selectedRow.current = row
    setSelected(result)
  }
  const hostname = (id: string) => devices.find(item => item.id === id)?.hostname || (device?.id === id ? device.hostname : id)

  return <div className="space-y-5">
    <Card className="p-5">
      <form onSubmit={submit} className="space-y-4">
        <div className="flex flex-wrap gap-5 text-sm">
          <label className="flex items-center gap-2"><input type="radio" name="search-scope" aria-label={t('search.current')} checked={scope === 'current'} onChange={() => setScope('current')} />{t('search.current')}</label>
          <label className="flex items-center gap-2"><input type="radio" name="search-scope" aria-label={t('search.history')} checked={scope === 'history'} onChange={() => setScope('history')} />{t('search.history')}</label>
        </div>
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <label className="text-xs font-medium text-slate-600 xl:col-span-2">{t('search.query')}<input autoFocus className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm" value={query} onChange={event => setQuery(event.target.value)} placeholder={t('search.queryHint')} /></label>
          <div className="text-xs font-medium text-slate-600">{t('search.device')}<DeviceCombobox value={device} onChange={setDevice} /></div>
          {device && <label className="text-xs font-medium text-slate-600">{t('search.command')}<select aria-label={t('search.command')} className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm" value={command} onChange={event => setCommand(event.target.value)}><option value="">{t('search.allFiles')}</option>{commands.map(id => <option key={id} value={id}>{id}</option>)}</select>{commandsLoaded && !commandsError && commands.length === 0 && <span className="mt-1 block font-normal text-slate-500">{t('search.noFiles')}</span>}{commandsError && <span className="mt-1 block font-normal text-amber-700">{t('search.filesLoadFailed')}</span>}</label>}
          {scope === 'history' && <><label className="text-xs font-medium text-slate-600">{t('search.from')}<input type="date" className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm" value={from} onChange={event => setFrom(event.target.value)} /></label><label className="text-xs font-medium text-slate-600">{t('search.to')}<input type="date" className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm" value={to} onChange={event => setTo(event.target.value)} /></label></>}
        </div>
        <Button type="submit" disabled={loading}>{loading ? <LoaderCircle className="animate-spin" /> : <Search />}{t('search.submit')}</Button>
      </form>
    </Card>
    {error && <div role="alert" className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>}
    {searched && !loading && !error && results.length === 0 && <Card className="grid place-items-center gap-2 p-10 text-center text-sm text-slate-500"><FileSearch className="size-7" />{t('search.empty')}</Card>}
    {results.length > 0 && <Card className="overflow-hidden shadow-none">
      <div className="overflow-x-auto"><table className="w-full min-w-[900px] text-left text-xs"><thead className="bg-slate-50 text-[11px] uppercase tracking-wide text-slate-500"><tr><th className="px-4 py-3 font-medium">{t('search.device')}</th><th className="px-4 py-3 font-medium">{t('search.file')}</th><th className="px-4 py-3 font-medium">{t('search.lineNumber')}</th><th className="px-4 py-3 font-medium">{t('search.fragment')}</th><th className="px-4 py-3 font-medium">{t('search.date')}</th></tr></thead>
        <tbody className="divide-y">{results.map((result, index) => <tr key={`${result.device_id}/${result.command_id}/${result.version}/${result.match.line}/${index}`} tabIndex={0} className="cursor-pointer bg-white transition-colors hover:bg-blue-50/50 focus:bg-blue-50 focus:outline-none" onClick={(event: MouseEvent<HTMLTableRowElement>) => openResult(result, event.currentTarget)} onKeyDown={(event: KeyboardEvent<HTMLTableRowElement>) => { if (event.key === 'Enter') openResult(result, event.currentTarget) }}>
          <td className="px-4 py-3"><div className="font-medium text-slate-800">{hostname(result.device_id)}</div><div className="mt-1 font-mono text-[11px] text-slate-400">{result.device_id}</div></td>
          <td className="px-4 py-3 font-mono text-slate-700">{result.command_id}</td>
          <td className="px-4 py-3 font-mono text-blue-700">{result.match.line}</td>
          <td className="max-w-xl px-4 py-3 font-mono"><span className="sr-only">{result.match.text}</span><span aria-hidden="true" className="block truncate"><HighlightedText text={result.match.text} ranges={result.match.ranges} /></span></td>
          <td className="px-4 py-3 whitespace-nowrap text-slate-500"><div>{localeDateTime(result.date, i18n.resolvedLanguage || 'en')}</div><code className="mt-1 block text-[11px] text-slate-400">{result.version.slice(0, 10)}</code></td>
        </tr>)}</tbody></table></div>
      <div className="flex items-center justify-between border-t bg-slate-50/60 px-4 py-3 text-xs text-slate-500"><span>{t('search.page', { number: page + 1 })}</span><div className="flex gap-2"><Button variant="outline" size="sm" disabled={loading || page === 0} onClick={previousPage}><ChevronLeft />{t('search.previous')}</Button><Button variant="outline" size="sm" disabled={loading || !nextCursor} onClick={nextPage}>{t('search.nextPage')}<ChevronRight /></Button></div></div>
    </Card>}
    {partial && <div className="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800">{t('search.partial')}</div>}
    {selected && <SnapshotViewer key={`${selected.device_id}/${selected.command_id}/${selected.version}`} device={selected.device_id} command={selected.command_id} initialOpen initialVersion={selected.version} initialLine={selected.match.line} highlightRanges={selected.match.ranges} backLabel={t('search.backToResults')} onClose={() => { setSelected(null); requestAnimationFrame(() => selectedRow.current?.focus()) }} />}
  </div>
}
