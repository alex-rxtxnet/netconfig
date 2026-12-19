import { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ArrowLeft, FileCode2, GitCompareArrows, LoaderCircle, Search, X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import ReactDiffViewer, { DiffMethod } from 'react-diff-viewer-continued'
import { localeDateTime } from '@/lib/format'
import { ParsedTable, type ParsedResult } from './parsed-table'
import { HighlightedText } from './highlighted-text'

type Version = { id: string; date: string; message: string }
type Snapshot = { content: string; parsed_state?: string; parsed?: ParsedResult | null }
type SnapshotViewerProps = { device: string; command: string; initialOpen?: boolean; initialVersion?: string; initialLine?: number; highlightRanges?: [number, number][]; backLabel?: string; onClose?: () => void }

type Range = [number, number]

function searchRanges(text: string, query: string, language: string): Range[] {
  if (!query) return []
  const normalizedText = text.toLocaleLowerCase(language)
  const normalizedQuery = query.toLocaleLowerCase(language)
  const ranges: Range[] = []
  let offset = 0
  while (offset <= normalizedText.length - normalizedQuery.length) {
    const start = normalizedText.indexOf(normalizedQuery, offset)
    if (start < 0) break
    ranges.push([start, start + normalizedQuery.length])
    offset = start + normalizedQuery.length
  }
  return ranges
}

function mergedRanges(ranges: Range[]): Range[] {
  const sorted = [...ranges].sort((left, right) => left[0] - right[0] || left[1] - right[1])
  return sorted.reduce<Range[]>((result, range) => {
    const previous = result.at(-1)
    if (previous && range[0] <= previous[1]) previous[1] = Math.max(previous[1], range[1])
    else result.push([...range])
    return result
  }, [])
}

async function getJSON<T>(url: string): Promise<T> {
  const response = await fetch(url)
  if (!response.ok) throw new Error('snapshot-load-failed')
  return response.json()
}

export function SnapshotViewer({ device, command, initialOpen = false, initialVersion = '', initialLine, highlightRanges, backLabel, onClose }: SnapshotViewerProps) {
  const { t, i18n } = useTranslation()
  const [open, setOpen] = useState(initialOpen)
  const [versions, setVersions] = useState<Version[]>([])
  const [version, setVersion] = useState('')
  const [compare, setCompare] = useState('')
  const [content, setContent] = useState('')
  const [oldContent, setOldContent] = useState('')
  const [parsed, setParsed] = useState<ParsedResult | null>(null)
  const [parsedState, setParsedState] = useState('not_configured')
  const [view, setView] = useState<'raw' | 'table'>('raw')
  const [comparing, setComparing] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [query, setQuery] = useState('')
  const [targetActive, setTargetActive] = useState(Boolean(initialLine))
  const lineRefs = useRef<Record<number, HTMLDivElement | null>>({})
  const base = `/api/v1/devices/${device}/commands/${command}`
  const load = useCallback(async (url: string) => {
    try { return await getJSON<never>(url) } catch (reason) { throw new Error(reason instanceof Error && reason.message === 'snapshot-load-failed' ? t('snapshot.loadFailed') : t('snapshot.loadError')) }
  }, [t])
  const applySnapshot = (snapshot: Snapshot) => {
    setContent(snapshot.content)
    setParsed(snapshot.parsed || null)
    setParsedState(snapshot.parsed_state || 'not_configured')
    setView('raw')
  }
  const show = useCallback(async (preferredVersion = '') => {
    setOpen(true); setLoading(true); setError(''); setComparing(false); setParsed(null); setParsedState('not_configured'); setView('raw'); setTargetActive(Boolean(initialLine)); setQuery('')
    try {
      const items = await load(`${base}/versions`) as Version[]
      setVersions(items || [])
      const latest = items?.find(item => item.id === preferredVersion)?.id || items?.[0]?.id || ''
      setVersion(latest); setCompare(items?.find(item => item.id !== latest)?.id || '')
      if (latest) applySnapshot(await load(`${base}/snapshot?version=${encodeURIComponent(latest)}`) as Snapshot)
      else setContent(t('snapshot.empty'))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('snapshot.loadError')) }
    finally { setLoading(false) }
  }, [base, load, t, initialLine])
  useEffect(() => { if (initialOpen) void show(initialVersion) }, [initialOpen, initialVersion, show])
  useEffect(() => {
    if (!open) return
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => { document.body.style.overflow = previous }
  }, [open])
  useEffect(() => {
    if (loading || !targetActive || !initialLine) return
    const frame = requestAnimationFrame(() => lineRefs.current[initialLine]?.scrollIntoView({ block: 'center' }))
    return () => cancelAnimationFrame(frame)
  }, [loading, content, targetActive, initialLine])
  const close = () => { setOpen(false); onClose?.() }
  const selectVersion = async (id: string) => {
    setVersion(id); setComparing(false); setLoading(true); setError(''); setParsed(null); setParsedState('not_configured'); setView('raw'); setTargetActive(false)
    try { applySnapshot(await load(`${base}/snapshot?version=${encodeURIComponent(id)}`) as Snapshot) }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('snapshot.loadError')) }
    finally { setLoading(false) }
  }
  const showDiff = async () => {
    if (!compare || !version || compare === version) return
    setLoading(true); setError(''); setView('raw'); setTargetActive(false)
    try {
      const [previous, current] = await Promise.all([
        load(`${base}/snapshot?version=${encodeURIComponent(compare)}`) as Promise<Snapshot>,
        load(`${base}/snapshot?version=${encodeURIComponent(version)}`) as Promise<Snapshot>,
      ])
      setOldContent(previous.content); setContent(current.content); setComparing(true)
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('snapshot.compareError')) }
    finally { setLoading(false) }
  }
  const date = (value: string) => localeDateTime(value, i18n.resolvedLanguage || 'en')
  const language = i18n.resolvedLanguage || 'en'
  const rawContent = <div className="min-h-64 rounded-lg bg-[#101828] p-4 font-mono text-xs leading-5 text-slate-200">
    {content.split('\n').map((line, index) => {
      const number = index + 1
      const selected = targetActive && number === initialLine
      const ranges = mergedRanges([...searchRanges(line, query, language), ...(selected ? highlightRanges || [] : [])])
      return <div key={number} data-testid={`snapshot-line-${number}`} data-selected={selected ? 'true' : undefined} ref={node => { lineRefs.current[number] = node }} className={`whitespace-pre-wrap break-words ${selected ? 'bg-blue-950 ring-1 ring-blue-500' : ''}`}>
        {ranges.length ? <HighlightedText text={line} ranges={ranges} /> : line || ' '}
      </div>
    })}
  </div>
  return <>
    {!initialOpen && <Button variant="ghost" size="sm" onClick={() => void show()}><FileCode2 className="size-3.5" />{t('snapshot.open')}</Button>}
    {open && <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4 text-left" role="dialog" aria-modal="true" aria-label={t('snapshot.title', { command })} onMouseDown={(event) => { if (event.target === event.currentTarget) close() }}>
      <div className="flex max-h-[92vh] w-full max-w-7xl flex-col overflow-hidden rounded-xl bg-white shadow-2xl">
        <div className="flex items-center justify-between border-b px-5 py-4"><div><h3 className="font-semibold">{t('snapshot.title', { command })}</h3><p className="mt-1 text-xs text-slate-500">{t('snapshot.versions', { device })}</p></div><div className="flex items-center gap-2">{backLabel ? <Button variant="outline" size="sm" onClick={close}><ArrowLeft />{backLabel}</Button> : <Button variant="ghost" size="sm" onClick={close} aria-label={t('common.close')}><X className="size-4" /></Button>}</div></div>
        <div className="flex flex-col gap-3 border-b bg-slate-50 p-4 sm:flex-row sm:items-end">
          <label className="flex-1 text-xs font-medium text-slate-600">{t('snapshot.newVersion')}<select className="mt-1.5 h-9 w-full rounded-md border bg-white px-3 font-mono text-xs" value={version} onChange={(event) => selectVersion(event.target.value)}>{versions.map((item) => <option key={item.id} value={item.id}>{date(item.date)}</option>)}</select></label>
          <label className="flex-1 text-xs font-medium text-slate-600">{t('snapshot.oldVersion')}<select className="mt-1.5 h-9 w-full rounded-md border bg-white px-3 font-mono text-xs" value={compare} onChange={(event) => { setCompare(event.target.value); setComparing(false) }}>{versions.filter((item) => item.id !== version).map((item) => <option key={item.id} value={item.id}>{date(item.date)}</option>)}</select></label>
          <Button variant="outline" size="sm" onClick={showDiff} disabled={!compare || !version || compare === version || loading}><GitCompareArrows className="size-3.5" />{t('snapshot.compare')}</Button>
        </div>
        {!comparing && parsedState !== 'not_configured' && <div className="flex border-b px-4" role="tablist">{(['raw', 'table'] as const).map(id => <button key={id} role="tab" aria-selected={view === id} onClick={() => setView(id)} className={`h-11 border-b-2 px-4 text-sm font-medium ${view === id ? 'border-blue-600 text-blue-700' : 'border-transparent text-slate-500'}`}>{t(`snapshot.${id}`)}</button>)}</div>}
        {!comparing && view === 'raw' && <div className="border-b bg-white p-4"><label className="relative block w-full max-w-md"><Search className="pointer-events-none absolute left-3 top-2.5 size-4 text-slate-400" /><input type="search" aria-label={t('snapshot.search')} placeholder={t('snapshot.searchPlaceholder')} className="h-9 w-full rounded-md border bg-white pl-9 pr-3 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100" value={query} onChange={event => setQuery(event.target.value)} /></label></div>}
        {error && <div className="mx-4 mt-4 rounded-md bg-red-50 p-3 text-xs text-red-700">{error}</div>}
        <div className="min-h-0 flex-1 overflow-auto p-4">
          {loading ? <div className="grid h-48 place-items-center"><LoaderCircle className="size-6 animate-spin text-blue-600" /></div> : comparing ? <div className="overflow-hidden rounded-lg border text-xs [&_pre]:!font-mono [&_pre]:!text-xs [&_td]:!align-top"><ReactDiffViewer oldValue={oldContent} newValue={content} splitView compareMethod={DiffMethod.LINES} leftTitle={t('snapshot.previous')} rightTitle={t('snapshot.new')} styles={{ variables: { light: { diffViewerBackground: '#fff', addedBackground: '#e8f8ee', addedColor: '#14532d', removedBackground: '#fff0f0', removedColor: '#7f1d1d', wordAddedBackground: '#b7ebc6', wordRemovedBackground: '#fecaca', emptyLineBackground: '#f8fafc' } } }} /></div> : view === 'table' ? (parsed ? <ParsedTable result={parsed} /> : <p className="rounded-md bg-slate-50 p-4 text-sm text-slate-500">{t('snapshot.notStored')}</p>) : rawContent}
        </div>
      </div>
    </div>}
  </>
}
