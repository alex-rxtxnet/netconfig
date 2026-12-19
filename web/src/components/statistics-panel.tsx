import { useCallback, useEffect, useRef, useState } from 'react'
import { Activity, CheckCircle2, CircleAlert, Clock3, GitBranch, LoaderCircle, RefreshCw, Server } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { localeDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

type Period = '24h' | '7d' | '30d'
type ProblemDevice = { id: string; hostname: string; address: string; status: string; finished_at: string; category?: string; message?: string }
type Daily = { day: string; success: number; unchanged: number; partial: number; failed: number; cancelled: number }
type Statistics = {
  devices: number; runs: number; changed: number; healthy: number; problems: number; never_polled: number
  updated_at: string
  daily: Daily[]
  errors: { category: string; count: number }[]
  problem_devices: ProblemDevice[]
}

const dailyStatuses = [
  { key: 'success', color: 'bg-emerald-500', label: 'received' },
  { key: 'unchanged', color: 'bg-emerald-500', label: 'received' },
  { key: 'partial', color: 'bg-amber-400', label: 'partial' },
  { key: 'failed', color: 'bg-red-500', label: 'failed' },
  { key: 'cancelled', color: 'bg-slate-500', label: 'cancelled' },
] as const

export function StatisticsPanel({ onOpenDevice }: { onOpenDevice?: (id: string) => void }) {
  const { t, i18n } = useTranslation()
  const [period, setPeriod] = useState<Period>('7d')
  const [data, setData] = useState<Statistics | null>(null)
  const [error, setError] = useState('')
  const [refreshing, setRefreshing] = useState(false)
  const inFlight = useRef(false)
  const requestID = useRef(0)
  const controller = useRef<AbortController | null>(null)

  const load = useCallback(async (replace = false) => {
    if (inFlight.current && !replace) return
    if (replace) controller.current?.abort()
    const id = ++requestID.current
    inFlight.current = true
    setRefreshing(true)
    const abort = new AbortController()
    controller.current = abort
    const query = new URLSearchParams({ period, timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' })
    try {
      const response = await fetch(`/api/v1/statistics?${query}`, { signal: abort.signal })
      if (!response.ok) throw new Error(t('statistics.loadFailed'))
      const next = await response.json() as Statistics
      if (id === requestID.current) {
        setData({ ...next, daily: next.daily || [], errors: next.errors || [], problem_devices: next.problem_devices || [] })
        setError('')
      }
    } catch (reason) {
      if (id === requestID.current && !(reason instanceof DOMException && reason.name === 'AbortError')) {
        setError(t('statistics.loadFailed'))
      }
    } finally {
      if (id === requestID.current) {
        inFlight.current = false
        setRefreshing(false)
      }
    }
  }, [period, t])

  useEffect(() => {
    void load(true)
    const timer = window.setInterval(() => { void load() }, 30000)
    return () => {
      window.clearInterval(timer)
      controller.current?.abort()
      requestID.current++
      inFlight.current = false
    }
  }, [load])

  const cards = data ? [
    { label: t('statistics.devices'), value: data.devices, icon: Server, color: 'bg-blue-50 text-blue-600' },
    { label: t('statistics.healthy'), value: data.healthy, icon: CheckCircle2, color: 'bg-emerald-50 text-emerald-600' },
    { label: t('statistics.problems'), value: data.problems, icon: CircleAlert, color: 'bg-red-50 text-red-600' },
    { label: t('statistics.neverPolled'), value: data.never_polled, icon: Clock3, color: 'bg-slate-100 text-slate-600' },
  ] : []

  return <div className="space-y-6">
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex w-fit rounded-lg border bg-white p-1 shadow-sm" aria-label={t('statistics.period')}>
        {(['24h', '7d', '30d'] as Period[]).map(value => <button key={value} type="button" aria-pressed={period === value} onClick={() => setPeriod(value)} className={cn('rounded-md px-3 py-1.5 text-xs font-medium transition-colors', period === value ? 'bg-blue-600 text-white' : 'text-slate-600 hover:bg-slate-100')}>{t(`statistics.periods.${value}`)}</button>)}
      </div>
      <div className="flex items-center gap-3 text-xs text-slate-500">
        {data?.updated_at && <span>{t('statistics.lastUpdated', { time: localeDateTime(data.updated_at, i18n.resolvedLanguage || 'en') })}</span>}
        <Button variant="outline" size="sm" disabled={refreshing} onClick={() => { void load() }}>{refreshing ? <LoaderCircle className="animate-spin" /> : <RefreshCw />}{t('common.refresh')}</Button>
      </div>
    </div>

    {error && <div role="alert" className="flex items-center gap-3 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"><CircleAlert className="size-4 shrink-0" /><span>{error}</span>{!data && <Button variant="outline" size="sm" className="ml-auto" onClick={() => { void load(true) }}>{t('statistics.retry')}</Button>}</div>}
    {!data && !error && <Card className="grid h-56 place-items-center shadow-none"><LoaderCircle className="size-7 animate-spin text-blue-600" /></Card>}

    {data && <>
      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {cards.map(card => <Card key={card.label} className="shadow-none"><CardContent className="flex items-center gap-4 p-5"><div className={`grid size-11 shrink-0 place-items-center rounded-lg ${card.color}`}><card.icon className="size-5" /></div><div><div className="text-2xl font-semibold">{card.value}</div><div className="text-xs text-slate-500">{card.label}</div></div></CardContent></Card>)}
      </section>

      <section className="flex flex-wrap gap-x-6 gap-y-2 rounded-xl border bg-white px-5 py-3 text-sm shadow-none">
        <span className="flex items-center gap-2 text-slate-600"><Activity className="size-4 text-violet-600" />{t('statistics.runs')}: <strong>{data.runs}</strong></span>
        <span className="flex items-center gap-2 text-slate-600"><GitBranch className="size-4 text-emerald-600" />{t('statistics.changed')}: <strong>{data.changed}</strong></span>
      </section>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,2fr)_minmax(280px,1fr)]">
        <Card className="shadow-none"><CardContent className="p-5">
          <h2 className="text-sm font-semibold">{t('statistics.runsDynamics')}</h2>
          <div className="mt-4 flex flex-wrap gap-3 text-[11px] text-slate-500">{dailyStatuses.filter((status, index, all) => all.findIndex(item => item.label === status.label) === index).map(status => <span key={status.label} className="flex items-center gap-1.5"><span className={`size-2 rounded-full ${status.color}`} />{t(`result.${status.label}`)}</span>)}</div>
          <div className="mt-5 max-h-72 space-y-2 overflow-y-auto pr-1">
            {data.daily.map(day => {
              const total = dailyStatuses.reduce((sum, status) => sum + day[status.key], 0)
              return <div key={day.day} className="flex items-center gap-3">
                <time className="w-20 shrink-0 text-[11px] text-slate-500">{new Intl.DateTimeFormat(i18n.resolvedLanguage || 'en', { day: '2-digit', month: 'short' }).format(new Date(`${day.day}T12:00:00Z`))}</time>
                <div className="flex h-5 min-w-0 flex-1 overflow-hidden rounded-md bg-slate-100" title={t('statistics.totalRuns', { count: total })}>
                  {total === 0 ? <span className="m-auto text-[10px] text-slate-400">0</span> : dailyStatuses.map(status => day[status.key] > 0 && <span key={status.key} className={status.color} style={{ width: `${day[status.key] / total * 100}%` }} title={`${t(`result.${status.label}`)}: ${day[status.key]}`} />)}
                </div>
                <span className="w-6 text-right text-xs font-medium">{total}</span>
              </div>
            })}
          </div>
          <ul className="sr-only">{data.daily.map(day => <li key={day.day}>{day.day}: {dailyStatuses.map(status => `${t(`result.${status.label}`)} ${day[status.key]}`).join(', ')}</li>)}</ul>
        </CardContent></Card>

        <Card className="shadow-none"><CardContent className="p-5">
          <h2 className="text-sm font-semibold">{t('statistics.errorsByReason')}</h2>
          {data.errors.length === 0 ? <p className="mt-5 text-sm text-slate-500">{t('statistics.noErrors')}</p> : <div className="mt-4 divide-y">{data.errors.map(item => <div key={item.category} className="flex items-center justify-between py-3 text-sm"><span className="text-slate-600">{t(`statistics.categories.${item.category}`)}</span><Badge className="bg-slate-100 text-slate-700 shadow-none">{item.count}</Badge></div>)}</div>}
        </CardContent></Card>
      </div>

      <Card className="overflow-hidden shadow-none">
        <div className="border-b px-5 py-4"><h2 className="text-sm font-semibold">{t('statistics.problemDevices')}</h2></div>
        {data.problem_devices.length === 0 ? <p className="p-6 text-sm text-slate-500">{t('statistics.noProblems')}</p> : <div className="overflow-x-auto"><table className="w-full min-w-[760px] text-left text-sm"><thead className="bg-slate-50 text-xs text-slate-500"><tr><th className="px-5 py-3 font-medium">{t('statistics.device')}</th><th className="px-5 py-3 font-medium">{t('statistics.status')}</th><th className="px-5 py-3 font-medium">{t('statistics.lastAttempt')}</th><th className="px-5 py-3 font-medium">{t('statistics.reason')}</th></tr></thead><tbody className="divide-y">{data.problem_devices.map(device => <tr key={device.id} className="hover:bg-slate-50"><td className="px-5 py-3"><button className="text-left" onClick={() => onOpenDevice?.(device.id)}><span className="block font-medium text-blue-700">{device.hostname}</span><span className="mt-0.5 block font-mono text-[11px] text-slate-400">{device.address || device.id}</span></button></td><td className="px-5 py-3"><Badge className={cn('shadow-none', device.status === 'failed' ? 'bg-red-50 text-red-700' : 'bg-amber-50 text-amber-700')}>{t(device.status === 'partial' && !['connection', 'authentication'].includes(device.category || '') ? 'result.partial' : 'result.failed')}</Badge></td><td className="px-5 py-3 text-xs text-slate-500">{localeDateTime(device.finished_at, i18n.resolvedLanguage || 'en')}</td><td className="max-w-md px-5 py-3 text-xs text-slate-600"><span className="mr-2 font-medium">{device.category && t(`statistics.categories.${device.category}`)}</span>{device.message || t(`status.${device.status}`)}</td></tr>)}</tbody></table></div>}
      </Card>
    </>}
  </div>
}
