import { useCallback, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import i18next from 'i18next'
import {
  BarChart3, ChevronDown, ChevronRight, CircleAlert, Clock3,
  Database, GitBranch, KeyRound, LoaderCircle, Network, Waypoints,
  Play, Router, Search as SearchIcon, Settings, ShieldCheck, Terminal, X, LogOut, UserRound,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { StatisticsPanel } from '@/components/statistics-panel'
import { cn } from '@/lib/utils'
import { SnapshotViewer } from '@/components/snapshot-viewer'
import { DeviceTable, type DevicePage } from '@/components/device-table'
import { TablePagination, useAutoPageSize } from '@/components/data-table'
import { Login, Unlock, type User } from '@/components/auth'
import { AccessPanel } from '@/components/access-panel'
import { LogsPanel } from '@/components/logs-panel'
import { SettingsPanel } from '@/components/settings-panel'
import { ProfilesPanel } from '@/components/profiles-panel'
import { InventoryPanel } from '@/components/inventory-panel'
import { InventorySourcesPanel } from '@/components/inventory-sources-panel'
import { JumpHostsPanel } from '@/components/jump-hosts-panel'
import { SearchPanel } from '@/components/search-panel'
import { RunResultBadges } from '@/components/run-status-badges'
import { version as packageVersion } from '../package.json'

import type { Run } from '@/lib/run-status'

export type Device = { id: string; hostname: string; address: string; vendor: string; model: string; profile_name: string }

const transportLabel = (value: string) => value === 'ssh-jump' ? i18next.t('devices.sshJump') : value.toUpperCase()

const statusClasses: Record<string, string> = {
  success: 'bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-600/20', changed: 'bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-600/20',
  unchanged: 'bg-slate-100 text-slate-600 ring-1 ring-inset ring-slate-500/10', partial: 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-600/20',
  failed: 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-600/10', skipped: 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-600/20',
  queued: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-700/10', running: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-700/10', cancelled: 'bg-slate-100 text-slate-600',
}

export function StatusBadge({ status }: { status: string }) {
  const { t } = useTranslation()
  const className = statusClasses[status] || 'bg-slate-100 text-slate-600'
  return <Badge className={cn('whitespace-nowrap shadow-none', className)}>
    {['queued', 'running'].includes(status) && <LoaderCircle className="mr-1 size-3 animate-spin" />}
    {statusClasses[status] ? t(`status.${status}`) : status}
  </Badge>
}

export const dateTime = (value: string) => {
  if (!value || value.startsWith('0001-')) return '—'
  return new Intl.DateTimeFormat(i18next.resolvedLanguage || 'en', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit', second: '2-digit' }).format(new Date(value))
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, options)
  if (!response.ok) {
    if (response.status === 401) window.dispatchEvent(new Event('netconfig:unauthorized'))
    const body = await response.json().catch(() => ({})) as { error?: string }
    throw new Error(body.error || i18next.t('devices.serverError', { status: response.status }))
  }
  return response.json()
}

type Section = 'devices' | 'search' | 'statistics' | 'access' | 'logs' | 'settings' | 'profiles' | 'inventory' | 'sources' | 'credentials' | 'jump-hosts' | 'rules'

function App() {
  const { t } = useTranslation()
  const [user, setUser] = useState<User | null | undefined>(undefined)
  const [securityState, setSecurityState] = useState<'loading' | 'locked' | 'unlocked'>('loading')
  const [securityError, setSecurityError] = useState('')
  const [appVersion, setAppVersion] = useState(packageVersion)
  const [section, setSection] = useState<Section>('devices')
  const [device, setDevice] = useState<Device | null>(null)
  const [openTabs, setOpenTabs] = useState<Device[]>([])
  const [activeTab, setActiveTab] = useState('devices')
  const [selected, setSelected] = useState('')
  const [runs, setRuns] = useState<Run[]>([])
  const [historyPage, setHistoryPage] = useState(1)
  const historyPageSize = useAutoPageSize()
  const [expanded, setExpanded] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [collecting, setCollecting] = useState(false)
  const [error, setError] = useState('')

  const loadRuns = useCallback(async (deviceId: string) => {
    const data = await request<Run[]>(`/api/v1/devices/${deviceId}/runs`)
    setRuns(data || [])
    setCollecting((data || []).some((run) => ['queued', 'running'].includes(run.status)))
    return data || []
  }, [])

  const activateDevice = (item: Device) => {
    setOpenTabs((tabs) => tabs.some((tab) => tab.id === item.id) ? tabs : [...tabs, item])
    setDevice(item); setSelected(item.id); setActiveTab(item.id)
    setRuns([]); setExpanded(null); setError(''); setCollecting(false)
    loadRuns(item.id).catch((reason: Error) => setError(reason.message))
  }

  const openStatisticsDevice = async (id: string) => {
    setSection('devices')
    try {
      const page = await request<DevicePage>(`/api/v1/devices?q=${encodeURIComponent(id)}&page_size=100`)
      const item = page.items.find(candidate => candidate.id === id)
      if (!item) { setError(t('statistics.deviceNotFound')); return }
      activateDevice(item)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : t('statistics.deviceNotFound'))
    }
  }

  const closeDevice = (id: string) => {
    setOpenTabs((tabs) => tabs.filter((tab) => tab.id !== id))
    if (activeTab === id) { setActiveTab('devices'); setDevice(null); setSelected(''); setRuns([]); setCollecting(false) }
  }

  useEffect(() => {
    if (!collecting || !selected) return
    const timer = window.setInterval(() => {
      loadRuns(selected).then((data) => {
        if (!data.some((run) => ['queued', 'running'].includes(run.status))) window.clearInterval(timer)
      }).catch((reason: Error) => setError(reason.message))
    }, 1500)
    return () => window.clearInterval(timer)
  }, [collecting, selected, loadRuns])

  const collect = async () => {
    if (!selected || collecting) return
    setError(''); setCollecting(true)
    try { await request<Run>(`/api/v1/devices/${selected}/collect`, { method: 'POST' }); await loadRuns(selected) }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('devices.collectFailed')); setCollecting(false) }
  }

  useEffect(() => {
    fetch('/api/v1/security/status').then(async response => {
      if (!response.ok) throw new Error('status failed')
      const status = await response.json() as { state: 'locked' | 'unlocked' }
      setSecurityState(status.state)
      if (status.state === 'unlocked') fetch('/api/v1/auth/me').then(response => response.ok ? response.json() : null).then(setUser).catch(() => setUser(null))
    }).catch(() => { setSecurityState('locked'); setSecurityError(t('auth.statusFailed')) })
    fetch('/version.txt', { cache: 'no-store' }).then(async response => {
      if (!response.ok) return
      const version = (await response.text()).trim()
      if (version) setAppVersion(version)
    }).catch(() => undefined)
    const unauthorized = () => setUser(null)
    window.addEventListener('netconfig:unauthorized', unauthorized)
    return () => window.removeEventListener('netconfig:unauthorized', unauthorized)
  }, [])

  useEffect(() => { setHistoryPage(1) }, [selected, historyPageSize])

  if (securityState === 'loading') return <main className="grid min-h-screen place-items-center bg-[#f6f8fb]"><LoaderCircle className="size-7 animate-spin text-blue-600" /></main>
  if (securityState === 'locked') return securityError ? <main role="alert" className="grid min-h-screen place-items-center bg-[#f6f8fb] p-5 text-red-700">{securityError}</main> : <Unlock onUnlocked={() => { setSecurityState('unlocked'); setUser(null) }} />
  if (user === undefined) return <main className="grid min-h-screen place-items-center bg-[#f6f8fb]"><LoaderCircle className="size-7 animate-spin text-blue-600" /></main>
  if (!user) return <Login onLogin={(nextUser) => { setSection('devices'); setUser(nextUser) }} />

  const lastRun = runs[0]
  const lastRunActive = lastRun && ['queued', 'running'].includes(lastRun.status) && dateTime(lastRun.finished_at) === '—'
  const currentHistoryPage = Math.min(historyPage, Math.max(1, Math.ceil(runs.length / historyPageSize)))
  const visibleRuns = runs.slice((currentHistoryPage - 1) * historyPageSize, currentHistoryPage * historyPageSize)

  return <div className="min-h-screen bg-[#f6f8fb] text-slate-900">
    <aside className="fixed inset-y-0 left-0 z-20 hidden w-64 flex-col border-r border-slate-800 bg-[#101828] text-slate-300 lg:flex">
      <div className="flex h-20 items-center gap-3 border-b border-white/10 px-6">
        <img src="/favicon.svg" alt="" className="size-10 shadow-lg shadow-blue-950/30" />
        <div className="font-semibold text-white">NetConfig</div>
      </div>
      <nav className="flex-1 space-y-1 px-3 py-6 text-sm">
        <button onClick={() => setSection('devices')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'devices' ? 'bg-blue-600 font-medium text-white' : 'text-slate-400 hover:bg-white/5')}><Router className="size-4" />{t('navigation.devices')}</button>
        <button onClick={() => setSection('search')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'search' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><SearchIcon className="size-4" />{t('navigation.search')}</button>
        <button onClick={() => setSection('logs')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'logs' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><GitBranch className="size-4" />{t('navigation.logs')}</button>
        <div className="mt-7 px-3 pb-2 text-[11px] font-semibold uppercase tracking-widest text-slate-600">{t('navigation.management')}</div>
        {user.role === 'admin' && <button onClick={() => setSection('settings')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'settings' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><Settings className="size-4" />{t('navigation.settings')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('sources')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'sources' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><Database className="size-4" />{t('navigation.sources')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('credentials')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'credentials' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><KeyRound className="size-4" />{t('navigation.credentials')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('jump-hosts')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'jump-hosts' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><Network className="size-4" />{t('navigation.jumpHosts')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('profiles')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'profiles' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><Terminal className="size-4" />{t('navigation.profiles')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('rules')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'rules' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><Waypoints className="size-4" />{t('navigation.rules')}</button>}
        {user.role === 'admin' && <button onClick={() => setSection('access')} className={cn('flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'access' ? 'bg-blue-600 text-white' : 'text-slate-400 hover:bg-white/5')}><ShieldCheck className="size-4" />{t('navigation.access')}</button>}
        <button onClick={() => setSection('statistics')} className={cn('mt-6 flex w-full items-center gap-3 rounded-lg px-3 py-2.5', section === 'statistics' ? 'bg-blue-600 font-medium text-white' : 'text-slate-400 hover:bg-white/5')}><BarChart3 className="size-4" />{t('navigation.statistics')}</button>
      </nav>
      <div className="m-4 rounded-xl border border-white/10 bg-white/5 px-4 py-3 text-sm font-medium text-slate-200">{t('navigation.version', { version: appVersion })}</div>
    </aside>

    <main className="lg:pl-64">
      <header className="flex h-20 items-center justify-between border-b bg-white px-5 sm:px-8">
        <div className="flex min-w-0 items-center gap-3"><Network className="size-6 shrink-0 text-blue-600 lg:hidden" /><div className="min-w-0"><h1 className="truncate text-base font-semibold sm:text-lg">{t(`sections.${section === 'jump-hosts' ? 'jumpHosts' : section}Title`)}</h1><p className="mt-0.5 hidden truncate text-xs text-slate-500 sm:block">{t(`sections.${section === 'jump-hosts' ? 'jumpHosts' : section}Description`)}</p></div></div>
        <div className="flex shrink-0 items-center gap-3"><div className="flex items-center gap-2 text-xs text-slate-600"><UserRound className="size-4" /><span>{user.username}</span></div><Button variant="ghost" size="sm" aria-label={t('navigation.signOut')} onClick={async () => { await fetch('/api/v1/auth/logout', { method: 'POST' }); setUser(null) }}><LogOut /></Button></div>
      </header>

      <div className="mx-auto max-w-[1440px] p-5 sm:p-8">
        {section === 'search' ? <SearchPanel devices={[]} /> : section === 'statistics' ? <StatisticsPanel onOpenDevice={(id) => { void openStatisticsDevice(id) }} /> : section === 'access' ? <AccessPanel /> : section === 'logs' ? <LogsPanel /> : section === 'settings' ? <SettingsPanel /> : section === 'profiles' ? <ProfilesPanel /> : section === 'inventory' ? <InventoryPanel onBack={() => setSection('sources')} /> : section === 'sources' ? <InventorySourcesPanel onSynced={() => setSection('inventory')} /> : section === 'credentials' ? <InventorySourcesPanel view="credentials" /> : section === 'jump-hosts' ? <JumpHostsPanel /> : section === 'rules' ? <InventorySourcesPanel view="rules" /> : <>
        {error && <div role="alert" className="mt-5 flex items-center gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"><CircleAlert className="size-4 shrink-0" /><span>{error}</span><button className="ml-auto text-xs font-medium" onClick={() => setError('')}>{t('common.close')}</button></div>}

        <div className="mt-7 flex items-end gap-1 overflow-x-auto border-b" role="tablist" aria-label={t('devices.openDevices')}>
          <button role="tab" aria-selected={activeTab === 'devices'} onClick={() => setActiveTab('devices')} className={cn('flex h-10 shrink-0 items-center gap-2 rounded-t-lg border-x border-t px-4 text-sm font-medium', activeTab === 'devices' ? 'border-slate-200 bg-white text-blue-700' : 'border-transparent bg-slate-100 text-slate-500 hover:bg-slate-200')}><Router className="size-4" />{t('navigation.devices')}</button>
          {openTabs.map((tab) => <div key={tab.id} role="tab" aria-selected={activeTab === tab.id} className={cn('flex h-10 shrink-0 items-center rounded-t-lg border-x border-t text-sm font-medium', activeTab === tab.id ? 'border-slate-200 bg-white text-blue-700' : 'border-transparent bg-slate-100 text-slate-500')}><button className="flex h-full items-center gap-2 pl-4" onClick={() => activateDevice(tab)}><Router className="size-3.5" />{tab.hostname}</button><button className="grid h-full w-8 place-items-center rounded-tr-lg hover:bg-slate-200" onClick={() => closeDevice(tab.id)} aria-label={t('devices.closeDevice', { hostname: tab.hostname })}><X className="size-3.5" /></button></div>)}
        </div>

        {activeTab === 'devices' && <DeviceTable selected={selected} onSelect={activateDevice} />}

        {activeTab !== 'devices' && (loading ? <Card className="mt-7 grid h-56 place-items-center shadow-none"><LoaderCircle className="size-6 animate-spin text-blue-600" /></Card> : device && <>
          <Card className="mt-7 overflow-hidden shadow-none">
            <div className="flex flex-col gap-5 p-5 sm:flex-row sm:items-center sm:justify-between sm:p-6">
              <div className="flex items-center gap-4"><div className="grid size-12 place-items-center rounded-xl bg-slate-100 text-slate-600"><Router className="size-6" /></div><div><div className="flex flex-wrap items-center gap-2"><h2 className="font-semibold">{device.hostname}</h2><Badge className="bg-blue-50 font-medium text-blue-700">{device.vendor} {device.model}</Badge></div><div className="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-xs text-slate-500"><span>{device.address}</span><span>{t('devices.profile', { name: device.profile_name })}</span></div></div></div>
              <div className="flex flex-wrap items-center gap-4 sm:justify-end">
                <div className="sm:text-right"><div className="text-xs text-slate-500">{t('devices.lastRun')}</div><div className="mt-1 text-sm font-medium">{lastRun ? lastRunActive ? t('devices.collecting') : dateTime(lastRun.finished_at) : t('devices.neverRun')}</div></div>
                {user.role !== 'viewer' && <Button onClick={collect} disabled={collecting || loading} className="shadow-sm">
                  {collecting ? <LoaderCircle className="size-4 animate-spin" /> : <Play className="size-4" />}{collecting ? t('devices.collecting') : t('devices.collectNow')}
                </Button>}
              </div>
            </div>
            {lastRun && ['failed', 'partial'].includes(lastRun.status) && <div className="flex flex-wrap items-center gap-3 border-t bg-slate-50/70 px-5 py-3 text-xs sm:px-6">
              <button className="text-left text-slate-500 underline decoration-slate-300 underline-offset-2 hover:text-slate-800" onClick={() => setExpanded(lastRun.id)}>{lastRun.results?.find(result => result.error_message)?.error_message || lastRun.attempts?.find(attempt => attempt.error_message)?.error_message || t(lastRun.status === 'partial' ? 'devices.partialDetail' : 'devices.defaultDetail')}</button>
            </div>}
          </Card>

          <section className="mt-8">
            <div className="mb-4"><h2 className="text-lg font-semibold">{t('devices.history')}</h2><p className="mt-1 text-xs text-slate-500">{t('devices.historyHelp')}</p>
              <div role="region" aria-label={t('devices.resultLegend')} className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-xs text-slate-600">
                {(['received', 'partial', 'failed'] as const).map(result => <span key={result} className="inline-flex items-center gap-2"><span className={cn('size-2 rounded-full', result === 'received' ? 'bg-emerald-500' : result === 'partial' ? 'bg-amber-500' : 'bg-red-500')} />{t(`devices.legend.${result}`)}</span>)}
              </div>
            </div>
            <Card className="overflow-hidden shadow-none">
              {runs.length === 0 ? <div className="grid h-48 place-items-center text-center"><div><Clock3 className="mx-auto size-7 text-slate-300" /><p className="mt-3 text-sm font-medium">{t('devices.emptyHistory')}</p><p className="mt-1 text-xs text-slate-500">{t('devices.firstRun')}</p></div></div> : <div className="divide-y">
                {visibleRuns.map((run) => <div key={run.id}>
                  <button data-run-id={run.id} className="flex w-full items-center gap-3 px-4 py-2 text-left transition-colors hover:bg-slate-50 sm:px-6" onClick={() => setExpanded(expanded === run.id ? null : run.id)}>
                    {expanded === run.id ? <ChevronDown className="size-4 shrink-0 text-slate-400" /> : <ChevronRight className="size-4 shrink-0 text-slate-400" />}
                    <div className="min-w-0 flex-1 text-sm font-medium">{dateTime(run.started_at)}</div>
                    <div className="hidden text-xs text-slate-500 sm:block">{t('devices.commands', { count: run.results?.length || 0 })}</div><RunResultBadges run={run} />
                  </button>
                  {expanded === run.id && <div className="border-t bg-slate-50/60 px-4 py-4 sm:px-6">
                    {!!run.attempts?.length && <div className="mb-4 rounded-lg border bg-white p-4">
                      <div className="flex flex-wrap items-center justify-between gap-2"><div className="text-xs font-medium text-slate-700">{t('devices.connection')}</div>{run.transport && <Badge className="bg-emerald-50 text-emerald-700">{t('devices.selected', { transport: transportLabel(run.transport), port: run.port })}</Badge>}</div>
                      <div className="mt-3 space-y-2">{run.attempts.map((attempt, index) => <div key={`${attempt.transport}-${attempt.port}-${index}`} className="flex flex-wrap items-start gap-2 text-xs"><span className="font-medium text-slate-700">{transportLabel(attempt.transport)} · {device?.address}:{attempt.port}</span><span className={attempt.status === 'success' ? 'text-emerald-700' : 'text-red-700'}>{attempt.status === 'success' ? t('devices.successful') : attempt.error_code || t('status.failed')}</span>{attempt.stage && <span className="text-slate-500">{t(`stages.${attempt.stage}`, { defaultValue: attempt.stage })}</span>}{attempt.jump_host_name && <span className="w-full pl-3 text-slate-500">Jump host: {attempt.jump_host_name} · {attempt.jump_host_address}:{attempt.jump_host_port}</span>}{index < run.attempts!.length - 1 && <span className="text-slate-400">{t('devices.nextMethod')}</span>}{attempt.error_message && <div className="w-full pl-3 text-[11px] break-words text-slate-500">{attempt.error_message}</div>}</div>)}</div>
                    </div>}
                    <div className="mb-3 flex items-center gap-2 text-xs font-medium text-slate-500"><Terminal className="size-3.5" />{t('devices.commandResults')}</div>
                    <div className="overflow-hidden rounded-lg border bg-white"><div className="divide-y">
                      {(run.results || []).map((result) => <div key={result.command_id} className="p-4">
                        <div className="flex flex-col gap-3 sm:flex-row sm:items-center"><div className="min-w-0 flex-1"><div className="font-mono text-xs font-medium text-slate-800">{result.command_id}</div><div className="mt-1 text-[11px] text-slate-500">{t('devices.session', { session: result.session })} · {dateTime(result.finished_at)}</div></div><div className="flex items-center gap-2">{!['failed', 'skipped'].includes(result.status) && <SnapshotViewer device={selected} command={result.command_id} />}<StatusBadge status={result.status} /></div></div>
                        {result.error_message && <div className="mt-3 flex gap-2 rounded-md bg-red-50 p-3 text-xs text-red-700"><CircleAlert className="mt-0.5 size-3.5 shrink-0" /><span><strong>{result.error_code || t('common.error')}:</strong> {result.error_message}</span></div>}
                      </div>)}
                      {!run.results?.length && <div className="p-5 text-center text-xs text-slate-500">{t('devices.resultsLater')}</div>}
                    </div></div>
                  </div>}
                </div>)}
              </div>}
              {runs.length > 0 && <TablePagination total={runs.length} page={currentHistoryPage} pageSize={historyPageSize} onPage={setHistoryPage} />}
            </Card>
          </section>
        </>)}
        </>}
      </div>
    </main>
  </div>
}

export default App
