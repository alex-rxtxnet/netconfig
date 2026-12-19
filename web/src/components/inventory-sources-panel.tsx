import { useCallback, useEffect, useRef, useState } from 'react'
import { ArrowDown, ArrowUp, Check, ChevronDown, ChevronRight, CircleAlert, Database, FileSpreadsheet, LoaderCircle, Plus, RefreshCw, Save, Trash2, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import { deleteBulk } from '@/lib/bulk-delete'
import { EnableCredentialsPanel } from '@/components/enable-credentials-panel'
import type { JumpHost } from '@/components/jump-hosts-panel'
import { useTranslation } from 'react-i18next'
import i18n from '@/lib/i18n'
import { localeDateTime } from '@/lib/format'

type Mapping = { external_id: string; hostname: string; address: string; vendor: string; model: string }
type Source = {
  id: string; name: string; type: 'csv' | 'postgresql' | 'mysql' | 'sqlite' | 'netbox'; active: boolean
  settings: Record<string, unknown>; mapping: Mapping; schedule_enabled: boolean
  schedule_time: string; timezone: string; timeout_seconds: number; max_records: number
  missing_policy: 'disable' | 'mark_missing'; enable_new: boolean; enable_returning: boolean; secret_set: boolean
}
type SourceForm = Source & { secret: string }
type DeviceDuplicate = { device_id: string; other_device_id: string; hostname: boolean; address: boolean }
type Summary = { added: number; updated: number; disabled: number; missing: number; skipped: number; errors: number; duplicates?: DeviceDuplicate[] }
type Run = { id: string; status: string; started_at: string; finished_at: string; summary: Summary }
type SyncError = { id: number; external_id: string; code: string; message: string }
type Group = { id: string; name: string; username: string; secret_set: boolean }
type GroupForm = Group & { secret: string }
type ConnectionMethod = { transport: 'ssh' | 'telnet' | 'ssh-jump'; port: number; jump_host_id?: string }
type Rule = { id: string; source_id: string; priority: number; vendor: string; models: string[]; profile_name: string; transport: string; port: number; methods: ConnectionMethod[]; credential_group_id: string; enable_credential_id: string; host_key_policy: string }
type Profile = { id: string }
type EditorTab = 'connection' | 'mapping' | 'schedule'

const input = 'mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100 disabled:bg-slate-50'
const select = `${input} select-arrow appearance-none pr-9`
const blankMapping: Mapping = { external_id: 'id', hostname: 'name', address: 'ip_address', vendor: 'vendor', model: 'model' }
const blank: SourceForm = {
  id: '', name: '', type: 'csv', active: true, settings: { path: '', delimiter: ',' }, mapping: { ...blankMapping },
  schedule_enabled: false, schedule_time: '03:17', timezone: 'Europe/Moscow', timeout_seconds: 30, max_records: 10000,
  missing_policy: 'disable', enable_new: true, enable_returning: true, secret_set: false, secret: '',
}
const blankGroup: GroupForm = { id: '', name: '', username: '', secret_set: false, secret: '' }
const emptySummary: Summary = { added: 0, updated: 0, disabled: 0, missing: 0, skipped: 0, errors: 0 }

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, options)
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(body.error || i18n.t('sources.serverError', { status: response.status }))
  return body as T
}
const json = (method: string, value: unknown): RequestInit => ({ method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(value) })
const dateTime = (value: string) => localeDateTime(value, i18n.resolvedLanguage || 'en', { dateStyle: 'short', timeStyle: 'medium' })

function SummaryView({ summary }: { summary: Summary }) {
  const { t } = useTranslation()
  const labels: [keyof Omit<Summary, 'duplicates'>, string][] = [['added', t('sources.added')], ['updated', t('sources.updated')], ['disabled', t('sources.disabled')], ['missing', t('sources.missing')], ['skipped', t('sources.skipped')], ['errors', t('sources.errors')]]
  return <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">{labels.map(([key, label]) => <div key={key} className="rounded-lg border bg-slate-50 p-3"><div className="text-xl font-semibold">{summary[key]}</div><div className="mt-1 text-xs text-slate-500">{label}</div></div>)}</div>
}

export function InventorySourcesPanel({ view = 'sources', onSynced }: { view?: 'sources' | 'credentials' | 'rules'; onSynced?: () => void }) {
  const { t } = useTranslation()
  const [sources, setSources] = useState<Source[]>([])
  const [groups, setGroups] = useState<Group[]>([])
  const [rules, setRules] = useState<Rule[]>([])
  const [profiles, setProfiles] = useState<Profile[]>([])
  const [jumpHosts, setJumpHosts] = useState<JumpHost[]>([])
  const [credentialTab, setCredentialTab] = useState<'groups' | 'enable'>('groups')
  const [form, setForm] = useState<SourceForm | null>(null)
  const [initialForm, setInitialForm] = useState<SourceForm | null>(null)
  const [creating, setCreating] = useState(false)
  const [tab, setTab] = useState<EditorTab>('connection')
  const [groupForm, setGroupForm] = useState<GroupForm | null>(null)
  const [initialGroupForm, setInitialGroupForm] = useState<GroupForm | null>(null)
  const [ruleForm, setRuleForm] = useState<Rule | null>(null)
  const [initialRuleForm, setInitialRuleForm] = useState<Rule | null>(null)
  const [models, setModels] = useState('')
  const [initialModels, setInitialModels] = useState('')
  const [runs, setRuns] = useState<Run[]>([])
  const [errors, setErrors] = useState<SyncError[]>([])
  const [expandedRun, setExpandedRun] = useState('')
  const [busy, setBusy] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [confirmingClose, setConfirmingClose] = useState(false)
  const [selectedSources, setSelectedSources] = useState(new Set<string>())
  const [selectedGroups, setSelectedGroups] = useState(new Set<string>())
  const [selectedRules, setSelectedRules] = useState(new Set<string>())
  const editorGeneration = useRef(0)

  const load = useCallback(async () => {
    setError('')
    try {
      const [sourceItems, groupItems, ruleItems, profileItems, jumpHostItems] = await Promise.all([
        request<Source[]>('/api/v1/admin/inventory-sources'), request<Group[]>('/api/v1/admin/credential-groups'),
        request<Rule[]>('/api/v1/admin/assignment-rules'), request<Profile[]>('/api/v1/admin/profiles'),
        request<JumpHost[]>('/api/v1/admin/jump-hosts'),
      ])
      const nextSources = sourceItems || []
      const nextGroups = groupItems || []
      const nextRules = ruleItems || []
      setSources(nextSources); setGroups(nextGroups); setRules(nextRules); setProfiles(profileItems || []); setJumpHosts(jumpHostItems || [])
      const prune = (current: Set<string>, ids: Set<string>) => new Set([...current].filter(id => ids.has(id)))
      setSelectedSources(current => prune(current, new Set(nextSources.map(item => item.id))))
      setSelectedGroups(current => prune(current, new Set(nextGroups.map(item => item.id))))
      setSelectedRules(current => prune(current, new Set(nextRules.map(item => item.id))))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('sources.loadFailed')) }
    finally { setLoading(false) }
  }, [view])
  useEffect(() => { void load() }, [load])

  const removeSelected = async (
    kind: 'sources' | 'groups' | 'rules',
    items: { id: string; label: string }[],
    selected: Set<string>,
    setSelected: (updater: (current: Set<string>) => Set<string>) => void,
    endpoint: string,
  ) => {
    const chosen = items.filter(item => selected.has(item.id))
    if (!chosen.length || !window.confirm(`${t('common.deleteSelectedConfirm', { count: chosen.length })}\n${chosen.map(item => item.label).join('\n')}`)) return
    setBusy(`delete-${kind}`); setError(''); setMessage('')
    const result = await deleteBulk(chosen, endpoint)
    setSelected(current => new Set([...current].filter(id => !result.deleted.has(id))))
    await load()
    if (result.failures.length) setError(t('common.deleteFailed', { details: result.failures.join('; ') }))
    if (result.deleted.size) setMessage(t('common.deleted', { count: result.deleted.size }))
    setBusy('')
  }

  const closeEditor = () => {
    editorGeneration.current += 1
    setBusy('')
    setForm(null)
    setInitialForm(null)
    setConfirmingClose(false)
  }
  const requestCloseEditor = () => {
    if (!form) return
    const dirty = Boolean(form.secret) || JSON.stringify({ ...form, secret: '' }) !== JSON.stringify(initialForm ? { ...initialForm, secret: '' } : null)
    if (dirty) setConfirmingClose(true)
    else closeEditor()
  }
  const closeGroupEditor = () => {
    setGroupForm(null)
    setInitialGroupForm(null)
    setConfirmingClose(false)
  }
  const requestCloseGroup = () => {
    if (!groupForm) return
    if (JSON.stringify(groupForm) !== JSON.stringify(initialGroupForm)) setConfirmingClose(true)
    else closeGroupEditor()
  }
  const closeRuleEditor = () => {
    setRuleForm(null)
    setInitialRuleForm(null)
    setConfirmingClose(false)
  }
  const requestCloseRule = () => {
    if (!ruleForm) return
    if (JSON.stringify(ruleForm) !== JSON.stringify(initialRuleForm) || models !== initialModels) setConfirmingClose(true)
    else closeRuleEditor()
  }
  const edit = (source: Source) => {
    editorGeneration.current += 1
    setBusy('')
    const nextForm = structuredClone({ ...source, secret: '' })
    setCreating(false); setForm(nextForm); setInitialForm(structuredClone(nextForm))
    setTab('connection'); setRuns([]); setErrors([]); setError(''); setMessage('')
  }
  const update = <K extends keyof SourceForm>(key: K, value: SourceForm[K]) => setForm(current => current ? { ...current, [key]: value } : current)
  const setting = (key: string, value: unknown) => setForm(current => current ? { ...current, settings: { ...current.settings, [key]: value } } : current)
  const mapField = (key: keyof Mapping, value: string) => setForm(current => current ? { ...current, mapping: { ...current.mapping, [key]: value } } : current)
  const changeType = (type: Source['type']) => {
    if (!form) return
    const sqlQuery = 'SELECT id, name, ip_address, vendor, model FROM devices'
    const settings = type === 'csv' ? { path: '', delimiter: ',' }
      : type === 'postgresql' ? { host: '', port: 5432, database: '', username: '', sslmode: 'require', query: sqlQuery }
      : type === 'mysql' ? { host: '', port: 3306, database: '', username: '', tls: 'preferred', query: sqlQuery }
      : type === 'sqlite' ? { path: '', query: sqlQuery }
      : { url: '', page_size: 100, allow_insecure_http: false, filters: {} }
    setForm({ ...form, type, settings, mapping: type === 'netbox' ? { external_id: 'id', hostname: 'name', address: 'primary_ip', vendor: 'manufacturer', model: 'device_type' } : { ...blankMapping } })
  }

  const saveSource = async (preview = false) => {
    if (!form) return
    const generation = ++editorGeneration.current
    setBusy(preview ? 'preview' : 'save'); setError(''); setMessage('')
    let saved: SourceForm | null = null
    try {
      saved = await request<SourceForm>(creating ? '/api/v1/admin/inventory-sources' : `/api/v1/admin/inventory-sources/${form.id}`, json(creating ? 'POST' : 'PUT', form))
      if (generation !== editorGeneration.current) return
      const savedForm = structuredClone({ ...saved, secret: '' })
      setForm(savedForm); setInitialForm(structuredClone(savedForm)); setCreating(false)
      if (preview) {
        await request<Summary>(`/api/v1/admin/inventory-sources/${saved.id}/sync`, { method: 'POST' })
        if (generation !== editorGeneration.current) return
      }
      await load()
      if (generation !== editorGeneration.current) return
      if (preview) onSynced?.()
      else setMessage(t('sources.saved'))
    } catch (reason) {
      if (generation !== editorGeneration.current) return
      const detail = reason instanceof Error ? reason.message : t('sources.operationFailed')
      if (saved) await load()
      if (generation !== editorGeneration.current) return
      setError(saved && preview ? t('sources.savedSyncFailed', { details: detail }) : detail)
    } finally {
      if (generation === editorGeneration.current) setBusy('')
    }
  }

  const saveGroup = async () => {
    if (!groupForm) return
    setBusy('group'); setError('')
    try {
      const exists = groups.some(group => group.id === groupForm.id)
      await request(exists ? `/api/v1/admin/credential-groups/${groupForm.id}` : '/api/v1/admin/credential-groups', json(exists ? 'PUT' : 'POST', groupForm))
      closeGroupEditor(); setMessage(t('sources.groupSaved')); await load()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('sources.groupSaveFailed')) }
    finally { setBusy('') }
  }
  const saveRule = async () => {
    if (!ruleForm) return
    if (ruleForm.methods.some(method => method.transport === 'ssh-jump' && !method.jump_host_id)) {
      setError(t('sources.jumpRequired'))
      return
    }
    setBusy('rule'); setError('')
    try {
      const exists = rules.some(rule => rule.id === ruleForm.id)
      await request(exists ? `/api/v1/admin/assignment-rules/${ruleForm.id}` : '/api/v1/admin/assignment-rules', json(exists ? 'PUT' : 'POST', { ...ruleForm, models: models.split(',').map(value => value.trim()).filter(Boolean) }))
      closeRuleEditor(); setMessage(t('sources.ruleSaved')); await load()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('sources.ruleSaveFailed')) }
    finally { setBusy('') }
  }

  const addSource = <Button onClick={() => {
    editorGeneration.current += 1
    setBusy('')
    const nextForm = structuredClone(blank)
    setCreating(true); setForm(nextForm); setInitialForm(structuredClone(nextForm))
    setTab('connection'); setRuns([]); setErrors([]); setExpandedRun(''); setError(''); setMessage('')
  }}><Plus />{t('sources.addSource')}</Button>
  const addGroup = <Button onClick={() => { const nextForm = structuredClone(blankGroup); setGroupForm(nextForm); setInitialGroupForm(structuredClone(nextForm)); setConfirmingClose(false) }}><Plus />{t('common.add')}</Button>
  const addRule = <Button onClick={() => {
    const nextRule: Rule = { id: '', source_id: '', priority: 100, vendor: '', models: [], profile_name: profiles[0]?.id || 'mikrotik', transport: 'ssh', port: 22, methods: [{ transport: 'ssh', port: 22 }], credential_group_id: groups[0]?.id || '', enable_credential_id: '', host_key_policy: 'insecure' }
    setModels(''); setInitialModels(''); setRuleForm(nextRule); setInitialRuleForm(structuredClone(nextRule)); setConfirmingClose(false)
  }}><Plus />{t('common.add')}</Button>

  return <div>
    {!form && message && <div className="mt-4 flex items-center gap-2 rounded-md bg-emerald-50 p-3 text-sm text-emerald-700"><Check className="size-4" />{message}</div>}
    {!form && error && <div role="alert" className="mt-4 flex items-center gap-2 rounded-md bg-red-50 p-3 text-sm text-red-700"><CircleAlert className="size-4 shrink-0" />{error}</div>}

    {view === 'sources' && form && <Card className="mt-6 overflow-hidden shadow-none" role="region" aria-label={creating ? t('sources.newSource') : form.name}>
      <div className="flex items-center justify-between gap-4 border-b px-5 py-4">
        <div><h2 className="font-medium">{creating ? t('sources.newSource') : form.name}</h2><p className="mt-1 text-xs text-slate-500">{form.id || t('sources.idOnce')}</p></div>
        <Button variant="ghost" size="sm" aria-label={t('common.close')} onClick={requestCloseEditor}><X /></Button>
      </div>
      <div className="flex flex-col">
      {message && <div className="mx-5 mt-4 flex shrink-0 items-center gap-2 rounded-md bg-emerald-50 p-3 text-sm text-emerald-700"><Check className="size-4" />{message}</div>}
      {error && <div role="alert" className="mx-5 mt-4 flex shrink-0 items-center gap-2 rounded-md bg-red-50 p-3 text-sm text-red-700"><CircleAlert className="size-4 shrink-0" />{error}</div>}
      <div className="flex shrink-0 overflow-x-auto border-b px-3" role="tablist">{([['connection', t('sources.connection')], ['mapping', t('sources.mapping')], ['schedule', t('sources.schedule')]] as [EditorTab, string][]).map(([id, label]) => <button key={id} role="tab" aria-selected={tab === id} onClick={() => setTab(id)} className={`h-11 shrink-0 border-b-2 px-4 text-sm font-medium ${tab === id ? 'border-blue-600 text-blue-700' : 'border-transparent text-slate-500 hover:text-slate-800'}`}>{label}</button>)}</div>
      <div className="min-h-0 flex-1 overflow-y-auto p-5">
        {tab === 'connection' && <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <label className="text-xs font-medium">ID<input aria-label="ID" className={input} disabled={!creating} pattern="[a-z0-9][a-z0-9_-]{1,63}" value={form.id} onChange={e => update('id', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.idHelp')}</span></label>
          <label className="text-xs font-medium">{t('sources.name')}<input aria-label={t('sources.name')} className={input} value={form.name} onChange={e => update('name', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.nameHelp')}</span></label>
          <label className="text-xs font-medium">{t('sources.type')}<select aria-label={t('sources.type')} className={select} disabled={!creating} value={form.type} onChange={e => changeType(e.target.value as Source['type'])}><option value="csv">{t('sources.csvFile')}</option><optgroup label={t('sources.sqlDatabase')}><option value="postgresql">PostgreSQL</option><option value="mysql">MySQL</option><option value="sqlite">SQLite</option></optgroup><option value="netbox">NetBox</option></select><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.typeHelp')}</span></label>
          {form.type === 'csv' && <><label className="text-xs font-medium sm:col-span-2">{t('sources.csvPath')}<input aria-label={t('sources.csvPath')} className={input} value={String(form.settings.path || '')} onChange={e => setting('path', e.target.value)} placeholder="/var/lib/netconfig/inventory/devices.csv" /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.csvPathHelp')}</span></label><label className="text-xs font-medium">{t('sources.delimiter')}<input aria-label={t('sources.delimiter')} className={input} maxLength={1} value={String(form.settings.delimiter || ',')} onChange={e => setting('delimiter', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.delimiterHelp')}</span></label></>}
          {(form.type === 'postgresql' || form.type === 'mysql') && <><label className="text-xs font-medium">{t('sources.server')}<input aria-label={t('sources.server')} className={input} value={String(form.settings.host || '')} onChange={e => setting('host', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.serverHelp')}</span></label><label className="text-xs font-medium">{t('sources.port')}<input aria-label={t('sources.port')} className={input} type="number" min="1" max="65535" value={Number(form.settings.port || (form.type === 'mysql' ? 3306 : 5432))} onChange={e => setting('port', Number(e.target.value))} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.portHelp')}</span></label><label className="text-xs font-medium">{t('sources.database')}<input aria-label={t('sources.database')} className={input} value={String(form.settings.database || '')} onChange={e => setting('database', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.databaseHelp')}</span></label><label className="text-xs font-medium">{t('sources.readonlyUser')}<input aria-label={t('sources.readonlyUser')} className={input} autoComplete="off" value={String(form.settings.username || '')} onChange={e => setting('username', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.readonlyUserHelp')}</span></label><label className="text-xs font-medium">{t('sources.password')}<input aria-label={t('sources.password')} className={input} type="password" autoComplete="new-password" placeholder={form.secret_set ? t('common.keepSecret') : ''} value={form.secret} onChange={e => update('secret', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.passwordHelp')}</span></label>{form.type === 'postgresql' ? <label className="text-xs font-medium">SSL<select aria-label="SSL" className={select} value={String(form.settings.sslmode || 'require')} onChange={e => setting('sslmode', e.target.value)}><option value="require">require</option><option value="verify-full">verify-full</option><option value="disable">{t('sources.disableLab')}</option></select><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.sslHelp')}</span></label> : <label className="text-xs font-medium">TLS<select aria-label="TLS" className={select} value={String(form.settings.tls || 'preferred')} onChange={e => setting('tls', e.target.value)}><option value="preferred">{t('sources.preferredTLS')}</option><option value="true">{t('sources.requiredTLS')}</option><option value="skip-verify">{t('sources.skipVerifyTLS')}</option><option value="false">{t('sources.disabledTLS')}</option></select><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.tlsHelp')}</span></label>}</>}
          {form.type === 'sqlite' && <label className="text-xs font-medium sm:col-span-2 xl:col-span-3">{t('sources.sqlitePath')}<input aria-label={t('sources.sqlitePath')} className={input} value={String(form.settings.path || '')} onChange={e => setting('path', e.target.value)} placeholder="/var/lib/netconfig/inventory/devices.db" /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.sqliteHelp')}</span></label>}
          {['postgresql', 'mysql', 'sqlite'].includes(form.type) && <label className="text-xs font-medium sm:col-span-2 xl:col-span-3">{t('sources.query')}<textarea aria-label={t('sources.query')} className="mt-1.5 min-h-28 w-full rounded-md border bg-white p-3 font-mono text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100" value={String(form.settings.query || '')} onChange={e => setting('query', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.queryHelp')}</span></label>}
          {form.type === 'netbox' && <><label className="text-xs font-medium sm:col-span-2">URL NetBox<input aria-label="URL NetBox" className={input} type="url" value={String(form.settings.url || '')} onChange={e => setting('url', e.target.value)} placeholder="https://netbox.example.local" /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.netboxURLHelp')}</span></label><label className="text-xs font-medium">API token<input aria-label="API token" className={input} type="password" autoComplete="new-password" placeholder={form.secret_set ? t('common.keepSecret') : ''} value={form.secret} onChange={e => update('secret', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.netboxTokenHelp')}</span></label><label className="text-xs font-medium">{t('sources.pageSize')}<input aria-label={t('sources.pageSize')} className={input} type="number" min="1" max="1000" value={Number(form.settings.page_size || 100)} onChange={e => setting('page_size', Number(e.target.value))} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.pageSizeHelp')}</span></label><div className="self-end"><label className="flex h-10 items-center gap-2 self-end text-sm"><input type="checkbox" checked={form.settings.allow_insecure_http === true} onChange={e => setting('allow_insecure_http', e.target.checked)} />{t('sources.allowHTTP')}</label><span className="mt-1 block text-xs leading-5 text-slate-500">{t('sources.allowHTTPHelp')}</span></div></>}
          <label className="text-xs font-medium">{t('sources.timeout')}<input aria-label={t('sources.timeout')} className={input} type="number" min="1" value={form.timeout_seconds} onChange={e => update('timeout_seconds', Number(e.target.value))} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.timeoutHelp')}</span></label><label className="text-xs font-medium">{t('sources.maxRecords')}<input aria-label={t('sources.maxRecords')} className={input} type="number" min="1" value={form.max_records} onChange={e => update('max_records', Number(e.target.value))} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.maxRecordsHelp')}</span></label>
          <div className="self-end"><label className="flex h-10 items-center gap-2 self-end text-sm"><input type="checkbox" checked={form.active} onChange={e => update('active', e.target.checked)} />{t('sources.sourceActive')}</label><span className="mt-1 block text-xs leading-5 text-slate-500">{t('sources.sourceActiveHelp')}</span></div>
        </div>}
        {tab === 'mapping' && <div><p className="mb-4 max-w-3xl text-sm text-slate-500">{t('sources.mappingHelp')}</p><div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">{([['external_id', t('sources.externalID')], ['hostname', t('sources.hostname')], ['address', t('sources.ipAddress')], ['vendor', t('sources.vendor')], ['model', t('sources.model')]] as [keyof Mapping, string][]).map(([key, label]) => <label key={key} className="text-xs font-medium">{label}<input aria-label={label} className={input} disabled={form.type === 'netbox'} value={form.mapping[key]} onChange={e => mapField(key, e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t(`sources.${key}MappingHelp`)}</span></label>)}</div></div>}
        {tab === 'schedule' && <div><p className="mb-4 max-w-3xl text-sm text-slate-500">{t('sources.scheduleHelp')}</p><div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3"><div className="self-end"><label className="flex h-10 items-center gap-2 self-end text-sm"><input type="checkbox" checked={form.schedule_enabled} onChange={e => update('schedule_enabled', e.target.checked)} />{t('sources.automaticSync')}</label><span className="mt-1 block text-xs leading-5 text-slate-500">{t('sources.automaticSyncHelp')}</span></div><label className="text-xs font-medium">{t('sources.time')}<input aria-label={t('sources.time')} className={input} type="time" disabled={!form.schedule_enabled} value={form.schedule_time} onChange={e => update('schedule_time', e.target.value)} /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.timeHelp')}</span></label><label className="text-xs font-medium">{t('sources.timezone')}<input aria-label={t('sources.timezone')} className={input} disabled={!form.schedule_enabled} value={form.timezone} onChange={e => update('timezone', e.target.value)} placeholder="Europe/Moscow" /><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.timezoneHelp')}</span></label><label className="text-xs font-medium">{t('sources.missingPolicy')}<select aria-label={t('sources.missingPolicy')} className={select} value={form.missing_policy} onChange={e => update('missing_policy', e.target.value as Source['missing_policy'])}><option value="disable">{t('sources.disablePolling')}</option><option value="mark_missing">{t('sources.markMissing')}</option></select><span className="mt-1 block text-xs font-normal leading-5 text-slate-500">{t('sources.missingPolicyHelp')}</span></label><div className="self-end"><label className="flex h-10 items-center gap-2 self-end text-sm"><input type="checkbox" checked={form.enable_new} onChange={e => update('enable_new', e.target.checked)} />{t('sources.enableNew')}</label><span className="mt-1 block text-xs leading-5 text-slate-500">{t('sources.enableNewHelp')}</span></div><div className="self-end"><label className="flex h-10 items-center gap-2 self-end text-sm"><input type="checkbox" checked={form.enable_returning} onChange={e => update('enable_returning', e.target.checked)} />{t('sources.enableReturning')}</label><span className="mt-1 block text-xs leading-5 text-slate-500">{t('sources.enableReturningHelp')}</span></div></div></div>}
      </div>
      </div>
      <div className="border-t bg-slate-50 px-5 py-4">
        {confirmingClose ? <div role="alertdialog" aria-label={t('modal.unsaved')} className="flex flex-wrap items-center justify-between gap-3">
          <div><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><p className="mt-1 text-xs text-slate-600">{t('modal.changesLost')}</p></div>
          <div className="flex flex-wrap gap-2"><Button variant="outline" onClick={() => setConfirmingClose(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={closeEditor}>{t('common.closeWithoutSavingAction')}</Button></div>
        </div> : <div className="flex flex-wrap gap-2"><Button disabled={!!busy} onClick={() => void saveSource()}>{busy === 'save' ? <LoaderCircle className="animate-spin" /> : <Save />}{t('common.save')}</Button><Button variant="outline" disabled={!!busy} onClick={() => void saveSource(true)}>{busy === 'preview' ? <LoaderCircle className="animate-spin" /> : <RefreshCw />}{t('sources.preview')}</Button></div>}
      </div>
    </Card>}

    {view === 'sources' && !form && (loading ? <Card className="mt-6 grid h-32 place-items-center shadow-none"><LoaderCircle className="animate-spin text-blue-600" /></Card> : <DataTable rows={sources} rowKey={source => source.id} selection={{ selected: selectedSources, onChange: setSelectedSources, label: source => source.name || source.id }} searchLabel={t('sources.search')} searchPlaceholder={t('sources.searchPlaceholder')} searchText={source => `${source.name} ${source.id} ${source.type}`} emptyMessage={t('sources.empty')} onRowClick={edit} actions={<div className="flex flex-wrap gap-2">{selectedSources.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={!!busy} onClick={() => void removeSelected('sources', sources.map(item => ({ id: item.id, label: item.name || item.id })), selectedSources, setSelectedSources, '/api/v1/admin/inventory-sources')}>{t('common.deleteSelected', { count: selectedSources.size })}</Button>}{addSource}</div>} columns={[
      { key: 'name', label: t('sources.source'), sortValue: source => source.name, render: source => <><div className="font-medium">{source.name}</div><div className="mt-1 font-mono text-[10px] text-slate-500">{source.id}</div></> },
      { key: 'type', label: t('sources.type'), sortValue: source => source.type, render: source => <span className="inline-flex items-center gap-2">{source.type === 'csv' ? <FileSpreadsheet className="size-4 text-slate-400" /> : <Database className="size-4 text-slate-400" />}{source.type}</span> },
      { key: 'schedule', label: t('sources.schedule'), sortValue: source => source.schedule_enabled ? source.schedule_time : '', render: source => source.schedule_enabled ? `${source.schedule_time} · ${source.timezone}` : t('sources.manual') },
      { key: 'policy', label: t('sources.policy'), sortValue: source => source.missing_policy, render: source => source.missing_policy === 'disable' ? t('sources.disableMissing') : t('sources.markMissingShort') },
      { key: 'active', label: t('sources.state'), sortValue: source => source.active, render: source => <Badge className={source.active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-500'}>{source.active ? t('sources.active') : t('sources.inactive')}</Badge> },
    ]} />)}

    <div className="mt-6">{view === 'credentials' && (credentialTab === 'enable' ? <EnableCredentialsPanel onShowGroups={() => setCredentialTab('groups')} /> : <section>
      {!groupForm && <div className="mb-4 flex border-b" role="tablist"><button role="tab" aria-selected={true} className="h-11 border-b-2 border-blue-600 px-4 text-sm font-medium text-blue-700">{t('sources.loginGroups')}</button><button role="tab" aria-selected={false} className="h-11 border-b-2 border-transparent px-4 text-sm font-medium text-slate-500" onClick={() => setCredentialTab('enable')}>{t('sources.enablePasswords')}</button></div>}
      {groupForm ? <Card className="shadow-none" role="region" aria-label={groupForm.name || t('sources.newGroup')}><div className="flex items-center justify-between gap-4 border-b px-5 py-4"><div><h2 className="font-medium">{groupForm.name || t('sources.newGroup')}</h2><p className="mt-1 text-xs text-slate-500">{groupForm.id || t('sources.idOnce')}</p></div><Button variant="ghost" size="sm" onClick={requestCloseGroup} aria-label={t('common.close')}><X /></Button></div><CardContent className="grid gap-3 p-4 sm:grid-cols-2"><label className="text-xs font-medium">{t('sources.groupID')}<input className={input} placeholder={t('sources.groupIDPlaceholder')} value={groupForm.id} onChange={e => setGroupForm({ ...groupForm, id: e.target.value })} /></label><label className="text-xs font-medium">{t('sources.displayName')}<input className={input} placeholder={t('sources.groupNamePlaceholder')} value={groupForm.name} onChange={e => setGroupForm({ ...groupForm, name: e.target.value })} /></label><label className="text-xs font-medium">{t('sources.deviceUsername')}<input className={input} placeholder="admin" autoComplete="off" value={groupForm.username} onChange={e => setGroupForm({ ...groupForm, username: e.target.value })} /></label><label className="text-xs font-medium">{t('sources.devicePassword')}<input className={input} type="password" placeholder={groupForm.secret_set ? t('common.keepSecret') : t('sources.password')} autoComplete="new-password" value={groupForm.secret} onChange={e => setGroupForm({ ...groupForm, secret: e.target.value })} /></label><div className="sm:col-span-2">{confirmingClose ? <div role="alertdialog" aria-label={t('modal.unsaved')} className="flex flex-wrap items-center justify-between gap-3 rounded-md bg-red-50 p-3"><div><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><p className="mt-1 text-xs text-slate-600">{t('modal.changesLost')}</p></div><div className="flex flex-wrap gap-2"><Button variant="outline" onClick={() => setConfirmingClose(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={closeGroupEditor}>{t('common.closeWithoutSavingAction')}</Button></div></div> : <Button size="sm" disabled={busy === 'group'} onClick={() => void saveGroup()}><Save />{t('common.save')}</Button>}</div></CardContent></Card> : <DataTable rows={groups} rowKey={group => group.id} selection={{ selected: selectedGroups, onChange: setSelectedGroups, label: group => group.name || group.id }} searchLabel={t('sources.groupSearch')} searchPlaceholder={t('sources.groupSearchPlaceholder')} searchText={group => `${group.name} ${group.id} ${group.username}`} emptyMessage={t('sources.groupsEmpty')} onRowClick={group => { const nextForm = { ...group, secret: '' }; setGroupForm(nextForm); setInitialGroupForm(structuredClone(nextForm)); setConfirmingClose(false) }} actions={<div className="flex flex-wrap gap-2">{selectedGroups.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={!!busy} onClick={() => void removeSelected('groups', groups.map(item => ({ id: item.id, label: item.name || item.id })), selectedGroups, setSelectedGroups, '/api/v1/admin/credential-groups')}>{t('common.deleteSelected', { count: selectedGroups.size })}</Button>}{addGroup}</div>} className="mt-0" minWidth={600} columns={[
        { key: 'name', label: t('sources.group'), sortValue: group => group.name, render: group => <><div className="font-medium">{group.name}</div><div className="mt-1 font-mono text-[10px] text-slate-500">{group.id}</div></> },
        { key: 'username', label: t('sources.username'), sortValue: group => group.username, render: group => group.username },
        { key: 'password', label: t('sources.password'), sortValue: group => group.secret_set, render: group => <Badge className="bg-slate-100 text-slate-600">{group.secret_set ? t('sources.passwordSet') : t('sources.noPassword')}</Badge> },
      ]} />}
    </section>)}
      {view === 'rules' && <section>{ruleForm ? <Card className="shadow-none" role="region" aria-label={ruleForm.id || t('sources.newRule')}><div className="flex items-center justify-between gap-4 border-b px-5 py-4"><div><h2 className="font-medium">{ruleForm.id || t('sources.newRule')}</h2><p className="mt-1 text-xs text-slate-500">{ruleForm.vendor || t('sources.ruleDescription')}</p></div><Button variant="ghost" size="sm" onClick={requestCloseRule} aria-label={t('common.close')}><X /></Button></div><CardContent className="grid gap-3 p-4 sm:grid-cols-2"><label className="text-xs font-medium">{t('sources.ruleID')}<input aria-label={t('sources.ruleID')} className={input} placeholder={t('sources.ruleIDPlaceholder')} value={ruleForm.id} onChange={e => setRuleForm({ ...ruleForm, id: e.target.value })} /><span className="mt-1 block font-normal text-slate-500">{t('sources.ruleIDHelp')}</span></label><label className="text-xs font-medium">{t('sources.scope')}<select aria-label={t('sources.scope')} className={select} value={ruleForm.source_id} onChange={e => setRuleForm({ ...ruleForm, source_id: e.target.value })}><option value="">{t('sources.allSources')}</option>{sources.map(source => <option key={source.id} value={source.id}>{source.name}</option>)}</select><span className="mt-1 block font-normal text-slate-500">{t('sources.scopeHelp')}</span></label><label className="text-xs font-medium">{t('sources.ruleVendor')}<input aria-label={t('sources.ruleVendor')} className={input} placeholder="MikroTik" value={ruleForm.vendor} onChange={e => setRuleForm({ ...ruleForm, vendor: e.target.value })} /><span className="mt-1 block font-normal text-slate-500">{t('sources.vendorHelp')}</span></label><label className="text-xs font-medium">{t('sources.modelsComma')}<input aria-label={t('sources.modelsComma')} className={input} placeholder={t('sources.modelsPlaceholder')} value={models} onChange={e => setModels(e.target.value)} /><span className="mt-1 block font-normal text-slate-500">{t('sources.modelsHelp')}</span></label><label className="text-xs font-medium">{t('sources.profile')}<select aria-label={t('sources.profile')} className={select} value={ruleForm.profile_name} onChange={e => setRuleForm({ ...ruleForm, profile_name: e.target.value })}>{profiles.map(profile => <option key={profile.id}>{profile.id}</option>)}</select><span className="mt-1 block font-normal text-slate-500">{t('sources.profileHelp')}</span></label><label className="text-xs font-medium">{t('sources.credentialGroup')}<select aria-label={t('sources.credentialGroup')} className={select} value={ruleForm.credential_group_id} onChange={e => setRuleForm({ ...ruleForm, credential_group_id: e.target.value })}><option value="">{t('sources.notSet')}</option>{groups.map(group => <option key={group.id} value={group.id}>{group.name}</option>)}</select><span className="mt-1 block font-normal text-slate-500">{t('sources.credentialHelp')}</span></label><label className="text-xs font-medium">{t('sources.priority')}<input className={input} type="number" min="0" value={ruleForm.priority} onChange={e => setRuleForm({ ...ruleForm, priority: Number(e.target.value) })} /><span className="text-xs font-normal text-slate-500">{t('sources.priorityHelp')}</span></label><div className="sm:col-span-2"><div className="mb-2 flex items-center justify-between"><div><div className="text-xs font-medium">{t('sources.methods')}</div><p className="text-xs text-slate-500">{t('sources.methodsHelp')}</p></div><Button type="button" size="sm" variant="outline" onClick={() => setRuleForm({ ...ruleForm, methods: [...ruleForm.methods, { transport: 'telnet', port: 23 }] })}><Plus />{t('sources.addMethod')}</Button></div><div className="space-y-2">{ruleForm.methods.map((method, index) => <div key={index} className="rounded-md border p-2"><div className={method.transport === 'ssh-jump' ? 'grid grid-cols-[1fr_36px_36px_36px] items-end gap-2' : 'grid grid-cols-[1fr_100px_36px_36px_36px] items-end gap-2'}><label className="text-xs">{t('sources.protocol')}<select className={select} value={method.transport} onChange={e => { const transport = e.target.value as ConnectionMethod['transport']; setRuleForm({ ...ruleForm, methods: ruleForm.methods.map((item, i) => i === index ? { transport, port: transport === 'telnet' ? 23 : 22, ...(transport === 'ssh-jump' ? { jump_host_id: jumpHosts[0]?.id || '' } : {}) } : item) }) }}><option value="ssh">SSH</option><option value="ssh-jump">{t('sources.sshJump')}</option><option value="telnet">Telnet</option></select></label>{method.transport !== 'ssh-jump' && <label className="text-xs">{t('sources.port')}<input className={input} type="number" min="1" max="65535" value={method.port} onChange={e => setRuleForm({ ...ruleForm, methods: ruleForm.methods.map((item, i) => i === index ? { ...item, port: Number(e.target.value) } : item) }) } /></label>}<Button type="button" variant="ghost" size="sm" aria-label={t('sources.moveUp')} disabled={index === 0} onClick={() => { const methods = [...ruleForm.methods]; [methods[index - 1], methods[index]] = [methods[index], methods[index - 1]]; setRuleForm({ ...ruleForm, methods }) }}><ArrowUp /></Button><Button type="button" variant="ghost" size="sm" aria-label={t('sources.moveDown')} disabled={index === ruleForm.methods.length - 1} onClick={() => { const methods = [...ruleForm.methods]; [methods[index], methods[index + 1]] = [methods[index + 1], methods[index]]; setRuleForm({ ...ruleForm, methods }) }}><ArrowDown /></Button><Button type="button" variant="ghost" size="sm" aria-label={t('sources.removeMethod')} disabled={ruleForm.methods.length === 1} onClick={() => setRuleForm({ ...ruleForm, methods: ruleForm.methods.filter((_, i) => i !== index) })}><Trash2 /></Button></div>{method.transport === 'ssh-jump' && <label className="mt-2 block text-xs">Jump host<select aria-label="Jump host" className={select} value={method.jump_host_id || ''} onChange={e => setRuleForm({ ...ruleForm, methods: ruleForm.methods.map((item, i) => i === index ? { ...item, jump_host_id: e.target.value } : item) })}><option value="">{t('sources.selectServer')}</option>{jumpHosts.map(host => <option key={host.id} value={host.id}>{host.name} · {host.address}:{host.port}</option>)}</select><span className="mt-1 block font-normal text-slate-500">{t('sources.jumpHelp')}</span></label>}</div>)}</div></div><div className="sm:col-span-2">{confirmingClose ? <div role="alertdialog" aria-label={t('modal.unsaved')} className="flex flex-wrap items-center justify-between gap-3 rounded-md bg-red-50 p-3"><div><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><p className="mt-1 text-xs text-slate-600">{t('modal.changesLost')}</p></div><div className="flex flex-wrap gap-2"><Button variant="outline" onClick={() => setConfirmingClose(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={closeRuleEditor}>{t('common.closeWithoutSavingAction')}</Button></div></div> : <Button size="sm" disabled={busy === 'rule'} onClick={() => void saveRule()}><Save />{t('common.save')}</Button>}</div></CardContent></Card> : <DataTable rows={rules} rowKey={rule => rule.id} selection={{ selected: selectedRules, onChange: setSelectedRules, label: rule => rule.id }} searchLabel={t('sources.ruleSearch')} searchPlaceholder={t('sources.ruleSearchPlaceholder')} searchText={rule => `${rule.id} ${rule.vendor} ${rule.models.join(' ')} ${rule.profile_name} ${rule.source_id} ${rule.methods.map(method => `${method.transport}:${method.port}`).join(' ')}`} emptyMessage={t('sources.rulesEmpty')} onRowClick={rule => {
  const nextModels = rule.models.join(', ')
  setModels(nextModels)
  setInitialModels(nextModels)
  setRuleForm(structuredClone(rule))
  setInitialRuleForm(structuredClone(rule))
  setConfirmingClose(false)
}} actions={<div className="flex flex-wrap gap-2">{selectedRules.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={!!busy} onClick={() => void removeSelected('rules', rules.map(item => ({ id: item.id, label: item.id })), selectedRules, setSelectedRules, '/api/v1/admin/assignment-rules')}>{t('common.deleteSelected', { count: selectedRules.size })}</Button>}{addRule}</div>} className="mt-0" minWidth={1000} columns={[
        { key: 'vendor', label: t('sources.vendor'), sortValue: rule => rule.vendor, render: rule => <span className="font-medium">{rule.vendor}</span> },
        { key: 'profile', label: t('deviceTable.profile'), sortValue: rule => rule.profile_name, render: rule => <span className="font-mono">{rule.profile_name}</span> },
        { key: 'models', label: t('sources.models'), sortValue: rule => rule.models.join(', '), render: rule => <span className="block max-w-80 truncate" title={rule.models.join(', ')}>{rule.models.length ? rule.models.join(', ') : t('sources.allModels')}</span> },
        { key: 'source', label: t('sources.source'), sortValue: rule => rule.source_id, render: rule => rule.source_id || t('sources.allSources') },
        { key: 'methods', label: t('sources.connectionColumn'), sortValue: rule => rule.methods.map(method => `${method.transport}:${method.port}`).join(' '), render: rule => rule.methods.map(method => `${method.transport}:${method.port}`).join(' → ') },
        { key: 'priority', label: t('sources.priority'), sortValue: rule => rule.priority, render: rule => rule.priority },
      ]} />}</section>}</div>
  </div>
}
