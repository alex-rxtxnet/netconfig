import { useCallback, useEffect, useState } from 'react'
import { LoaderCircle, Play, Plus, Save, Trash2, X } from 'lucide-react'
import { load, dump } from 'js-yaml'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import { deleteBulk } from '@/lib/bulk-delete'
import { useTranslation } from 'react-i18next'
import i18n from '@/lib/i18n'
import { ParserEditor, type ParserConfig } from './parser-editor'
import { ParsedTable, type ParsedResult } from './parsed-table'

type Profile = { id: string; yaml: string; version: number; updated_by: string }
type Device = { id: string; hostname: string; address: string; vendor: string; model: string }
type Command = { id: string; command: string; output: string; required?: boolean; timeout?: string; parser?: ParserConfig }
type Replacement = { pattern: string; replacement: string }
type EnableConfig = { enabled: boolean; command: string; password_prompt?: string; credential_id?: string }
type EnableCredential = { id: string; name: string; secret_set: boolean }
type ProfileDoc = { name: string; prompt?: string; login_prompt?: string; password_prompt?: string; continue_prompt?: string; enable?: EnableConfig; setup_commands?: string[]; commands_per_session: number; inter_session_delay: string; max_batches: number; commands: Command[]; replacements?: Replacement[] }
type Result = { command_id: string; session: number; status: string; error_code?: string; error_message?: string; data?: string; parsed?: ParsedResult; parser_status?: string; parsed_preview_limited?: boolean }
type TestRun = { status: string; results: Result[] }
type Tab = 'commands' | 'replacements'

const blank: ProfileDoc = { name: '', prompt: String.raw`[>#]\s*$`, commands_per_session: 0, inter_session_delay: '0', max_batches: 10, commands: [{ id: 'config', command: 'show running-config', output: 'config.txt', required: true, timeout: '60s' }], replacements: [] }
const input = 'mt-1 h-9 w-full rounded-md border bg-white px-2 text-sm outline-none focus:border-blue-500'
const select = `${input} select-arrow appearance-none pr-9`
const hint = 'mt-1 block text-xs font-normal leading-4 text-slate-500'
const yamlFor = (doc: ProfileDoc) => dump(doc, { noRefs: true, lineWidth: 120 })
const decode = (value: string) => { try { return new TextDecoder().decode(Uint8Array.from(atob(value), c => c.charCodeAt(0))) } catch { return '' } }
async function request<T>(url: string, options?: RequestInit): Promise<T> { const response = await fetch(url, options); const body = await response.json().catch(() => ({})); if (!response.ok) throw new Error(body.error || i18n.t('profiles.serverError', { status: response.status })); return body }

export function ProfilesPanel() {
  const { t, i18n } = useTranslation()
  const [profiles, setProfiles] = useState<Profile[]>([])
  const [enableCredentials, setEnableCredentials] = useState<EnableCredential[]>([])
  const [selected, setSelected] = useState('')
  const [creating, setCreating] = useState(false)
  const [newID, setNewID] = useState('')
  const [initialNewID, setInitialNewID] = useState('')
  const [yaml, setYaml] = useState('')
  const [initialYaml, setInitialYaml] = useState('')
  const [confirmingClose, setConfirmingClose] = useState(false)
  const [doc, setDoc] = useState<ProfileDoc>(blank)
  const [tab, setTab] = useState<Tab>('commands')
  const [testOpen, setTestOpen] = useState(false)
  const [deviceQuery, setDeviceQuery] = useState('')
  const [devices, setDevices] = useState<Device[]>([])
  const [device, setDevice] = useState<Device | null>(null)
  const [testing, setTesting] = useState(false)
  const [result, setResult] = useState<TestRun | null>(null)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [checkedProfiles, setCheckedProfiles] = useState(new Set<string>())
  const [removing, setRemoving] = useState(false)

  const parse = useCallback((value: string) => {
    const parsed = load(value) as ProfileDoc
    if (!parsed || !Array.isArray(parsed.commands)) throw new Error(t('profiles.yamlCommands'))
    setDoc({ ...parsed, replacements: parsed.replacements || [] })
    setError('')
  }, [t])
  const edit = (profile: Profile) => { setSelected(profile.id); setCreating(false); setNewID(''); setInitialNewID(''); setYaml(profile.yaml); setInitialYaml(profile.yaml); setConfirmingClose(false); setResult(null); setMessage(''); try { parse(profile.yaml) } catch { setDoc({ ...blank, name: t('profiles.newDefault') }) } }
  const loadProfiles = useCallback(async () => {
    try {
      const [items, credentials] = await Promise.all([
        request<Profile[]>('/api/v1/admin/profiles'),
        request<EnableCredential[]>('/api/v1/admin/enable-credentials'),
      ])
      const profileItems = items || []
      setProfiles(profileItems)
      setEnableCredentials(credentials || [])
      setCheckedProfiles(current => new Set([...current].filter(id => profileItems.some(item => item.id === id))))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('profiles.loadFailed')) }
  }, [t])
  useEffect(() => { void loadProfiles() }, [loadProfiles])
  useEffect(() => {
    if (!testOpen) return
    const timer = window.setTimeout(() => { void request<{ items: Device[] }>(`/api/v1/devices?page_size=20&q=${encodeURIComponent(deviceQuery)}`).then(page => setDevices(page.items || [])).catch(() => setDevices([])) }, 200)
    return () => window.clearTimeout(timer)
  }, [testOpen, deviceQuery])
  const parsed = (profile: Profile): ProfileDoc => { try { return load(profile.yaml) as ProfileDoc } catch { return blank } }
  const removeProfiles = async () => {
    const chosen = profiles.filter(profile => checkedProfiles.has(profile.id)).map(profile => ({ id: profile.id, label: parsed(profile).name || profile.id }))
    if (!chosen.length || !window.confirm(`${t('profiles.deleteConfirm', { count: chosen.length })}\n${chosen.map(item => item.label).join('\n')}`)) return
    setRemoving(true); setError(''); setMessage('')
    const result = await deleteBulk(chosen, '/api/v1/admin/profiles')
    setCheckedProfiles(current => new Set([...current].filter(id => !result.deleted.has(id))))
    await loadProfiles()
    if (result.failures.length) setError(t('common.deleteFailed', { details: result.failures.join('; ') }))
    if (result.deleted.size) setMessage(t('profiles.deleted', { count: result.deleted.size }))
    setRemoving(false)
  }
  const updateDoc = (next: ProfileDoc) => { setDoc(next); setYaml(yamlFor(next)); setError('') }
  const updateCommand = (index: number, key: keyof Command, value: string | boolean | ParserConfig | undefined) => updateDoc({ ...doc, commands: doc.commands.map((item, i) => i === index ? { ...item, [key]: value } : item) })
  const updateReplacement = (index: number, key: keyof Replacement, value: string) => updateDoc({ ...doc, replacements: (doc.replacements || []).map((item, i) => i === index ? { ...item, [key]: value } : item) })
  const startNew = () => { const initial = yamlFor(blank); setCreating(true); setSelected(''); setNewID(''); setInitialNewID(''); setDoc({ ...structuredClone(blank), name: t('profiles.newDefault') }); setYaml(initial); setInitialYaml(initial); setConfirmingClose(false); setResult(null); setError(''); setMessage('') }
  const closeEditor = () => { setSelected(''); setCreating(false); setConfirmingClose(false) }
  const requestClose = () => { if (yaml !== initialYaml || newID !== initialNewID) setConfirmingClose(true); else closeEditor() }
  const save = async () => {
    setError(''); setMessage('')
    const id = creating ? newID : selected
    try {
      const saved = await request<Profile>(creating ? '/api/v1/admin/profiles' : `/api/v1/admin/profiles/${id}`, { method: creating ? 'POST' : 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(creating ? { id, yaml } : { yaml }) })
      setMessage(t('profiles.saved', { id, version: saved.version })); setCreating(false); setNewID(''); setInitialNewID(''); setInitialYaml(saved.yaml); setYaml(saved.yaml); setConfirmingClose(false); await loadProfiles(); setSelected(id)
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('profiles.saveFailed')) }
  }
  const test = async () => {
    if (!device) return
    setTesting(true); setError(''); setResult(null)
    try { setResult(await request<TestRun>('/api/v1/admin/profiles/test', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ device_id: device.id, yaml }) })); setTestOpen(false) }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('profiles.testFailed')) }
    finally { setTesting(false) }
  }
  const editing = creating || !!selected

  return <div>
    {message && <div className="mt-4 rounded-md bg-emerald-50 p-3 text-sm text-emerald-700">{message}</div>}
    {error && <div role="alert" className="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</div>}
    {!editing && <DataTable rows={profiles} rowKey={profile => profile.id} selection={{ selected: checkedProfiles, onChange: setCheckedProfiles, label: profile => profile.id }} searchLabel={t('profiles.search')} searchPlaceholder={t('profiles.searchPlaceholder')} searchText={profile => `${profile.id} ${profile.yaml}`} emptyMessage={t('profiles.empty')} onRowClick={edit} actions={<div className="flex flex-wrap gap-2">{checkedProfiles.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={removing} onClick={() => void removeProfiles()}>{t('common.deleteSelected', { count: checkedProfiles.size })}</Button>}<Button disabled={removing} onClick={startNew}><Plus />{t('profiles.new')}</Button></div>} rowClassName={profile => selected === profile.id ? 'bg-blue-50' : ''} minWidth={720} columns={[
      { key: 'profile', label: t('profiles.profile'), sortValue: profile => parsed(profile).name || profile.id, render: profile => { const name = parsed(profile).name?.trim(); const duplicate = !name || name.toLocaleLowerCase(i18n.resolvedLanguage) === profile.id.trim().toLocaleLowerCase(i18n.resolvedLanguage); return <><div className="font-medium">{name || profile.id}</div>{!duplicate && <div className="mt-1 font-mono text-xs text-slate-500">{profile.id}</div>}</> } },
      { key: 'version', label: t('profiles.version'), sortValue: profile => profile.version, render: profile => `v${profile.version}` },
      { key: 'commands', label: t('profiles.commands'), sortValue: profile => parsed(profile).commands?.length || 0, render: profile => parsed(profile).commands?.length || 0 },
      { key: 'replacements', label: t('profiles.replacements'), sortValue: profile => parsed(profile).replacements?.length || 0, render: profile => parsed(profile).replacements?.length || 0 },
      { key: 'updated_by', label: t('profiles.updatedBy'), sortValue: profile => profile.updated_by, render: profile => <span className="text-xs text-slate-500">{profile.updated_by}</span> },
    ]} />}

    {editing && <Card className="mt-6 shadow-none"><CardContent className="p-0"><div className="flex flex-wrap items-center gap-3 border-b p-5"><div className="mr-auto"><h2 className="font-medium">{creating ? t('profiles.new') : selected}</h2><p className="mt-1 text-xs text-slate-500">{t('profiles.editorHelp')}</p></div><Button variant="outline" onClick={() => { setTestOpen(true); setDeviceQuery(''); setResult(null) }}><Play />{t('profiles.test')}</Button><Button onClick={() => void save()} disabled={creating && !newID}><Save />{t('common.save')}</Button><Button variant="ghost" size="sm" aria-label={t('common.close')} onClick={requestClose}><X /></Button></div>
      {confirmingClose && <div role="alertdialog" aria-label={t('modal.unsaved')} className="flex flex-wrap items-center justify-between gap-3 border-b bg-red-50 p-4"><div><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><p className="mt-1 text-xs text-slate-600">{t('modal.changesLost')}</p></div><div className="flex flex-wrap gap-2"><Button variant="outline" onClick={() => setConfirmingClose(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={closeEditor}>{t('common.closeWithoutSavingAction')}</Button></div></div>}
      {creating && <div className="border-b bg-slate-50 p-4"><label className="text-xs font-medium">{t('profiles.newID')}<input className={`${input} max-w-sm font-mono`} value={newID} onChange={e => setNewID(e.target.value)} pattern="[a-z0-9][a-z0-9_-]{1,63}" placeholder="cisco-ios" /><span className={`${hint} max-w-sm`}>{t('profiles.idHelp')}</span></label></div>}
      <div className="grid gap-4 border-b p-5 sm:grid-cols-2 lg:grid-cols-4">
        <label className="text-xs font-medium">{t('profiles.name')}<input aria-label={t('profiles.name')} className={input} value={doc.name || ''} onChange={e => updateDoc({ ...doc, name: e.target.value })} /><span className={hint}>{t('profiles.nameHelp')}</span></label>
        <label className="text-xs font-medium">{t('profiles.commandsPerSession')}<input className={input} type="number" min="0" value={doc.commands_per_session || 0} onChange={e => updateDoc({ ...doc, commands_per_session: Number(e.target.value) })} /><span className={hint}>{t('profiles.commandsPerSessionHelp')}</span></label>
        <label className="text-xs font-medium">{t('profiles.sessionDelay')}<input className={input} value={doc.inter_session_delay || '0'} onChange={e => updateDoc({ ...doc, inter_session_delay: e.target.value })} /><span className={hint}>{t('profiles.sessionDelayHelp')}</span></label>
        <label className="text-xs font-medium">{t('profiles.maxSessions')}<input className={input} type="number" min="1" value={doc.max_batches || 1} onChange={e => updateDoc({ ...doc, max_batches: Number(e.target.value) })} /><span className={hint}>{t('profiles.maxSessionsHelp')}</span></label>
      </div>
      <div className="border-b p-5">
        <h3 className="text-sm font-medium">{t('profiles.interactiveCLI')}</h3>
        <p className="mt-1 text-xs text-slate-500">{t('profiles.interactiveHelp')}</p>
        <label className="mt-4 block text-xs font-medium">{t('profiles.setupCommands')}<textarea className="mt-1.5 min-h-20 w-full rounded-md border bg-white p-3 font-mono text-sm outline-none focus:border-blue-500" placeholder="terminal length 0" value={(doc.setup_commands || []).join('\n')} onChange={e => updateDoc({ ...doc, setup_commands: e.target.value.split('\n').map(value => value.trim()).filter(Boolean) })} /><span className={hint}>{t('profiles.setupHelp')}</span></label>
        <div className="mt-4 grid gap-4 sm:grid-cols-2">
          <label className="text-xs font-medium">{t('profiles.cliPrompt')}<input aria-label={t('profiles.cliPrompt')} className={`${input} font-mono`} value={doc.prompt || ''} onChange={e => updateDoc({ ...doc, prompt: e.target.value })} placeholder={String.raw`[>#]\s*$`} /><span className={hint}>{t('profiles.cliPromptHelp')} <code>{String.raw`[>#]\s*$`}</code>.</span></label>
          <label className="text-xs font-medium">{t('profiles.loginPrompt')}<input className={`${input} font-mono`} value={doc.login_prompt || ''} onChange={e => updateDoc({ ...doc, login_prompt: e.target.value })} placeholder={String.raw`(?i)(login|username):\s*$`} /><span className={hint}>{t('profiles.loginPromptHelp')}</span></label>
          <label className="text-xs font-medium">{t('profiles.passwordPrompt')}<input className={`${input} font-mono`} value={doc.password_prompt || ''} onChange={e => updateDoc({ ...doc, password_prompt: e.target.value })} placeholder={String.raw`(?i)password:\s*$`} /><span className={hint}>{t('profiles.passwordPromptHelp')}</span></label>
          <label className="text-xs font-medium">{t('profiles.continuePrompt')}<input className={`${input} font-mono`} value={doc.continue_prompt || ''} onChange={e => updateDoc({ ...doc, continue_prompt: e.target.value })} placeholder={String.raw`(?i)press.*enter.*continue`} /><span className={hint}>{t('profiles.continuePromptHelp')}</span></label>
        </div>
        <div className="mt-4 rounded-lg border p-4">
          <label className="flex items-center gap-2 text-sm font-medium"><input type="checkbox" checked={!!doc.enable?.enabled} onChange={e => updateDoc({ ...doc, enable: { enabled: e.target.checked, command: doc.enable?.command || 'enable', password_prompt: doc.enable?.password_prompt || String.raw`(?i)password:\s*$`, credential_id: doc.enable?.credential_id || '' } })} />{t('profiles.enable')}</label>
          <p className="mt-1 text-xs text-slate-500">{t('profiles.enableHelp')}</p>
          {doc.enable?.enabled && <div className="mt-3 grid gap-4 sm:grid-cols-2">
            <label className="text-xs font-medium sm:col-span-2">{t('profiles.enableGroup')}<select aria-label={t('profiles.enableGroup')} className={select} value={doc.enable.credential_id || ''} onChange={e => updateDoc({ ...doc, enable: { ...doc.enable!, credential_id: e.target.value } })}><option value="">{t('profiles.notSelected')}</option>{enableCredentials.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}</select><span className={hint}>{t('profiles.enableGroupHelp')}</span></label>
            <label className="text-xs font-medium">{t('profiles.enableCommand')}<input className={`${input} font-mono`} value={doc.enable.command} onChange={e => updateDoc({ ...doc, enable: { ...doc.enable!, command: e.target.value } })} /><span className={hint}>{t('profiles.enableCommandHelp')}</span></label>
            <label className="text-xs font-medium">{t('profiles.enablePrompt')}<input className={`${input} font-mono`} value={doc.enable.password_prompt || ''} onChange={e => updateDoc({ ...doc, enable: { ...doc.enable!, password_prompt: e.target.value } })} /><span className={hint}>{t('profiles.enablePromptHelp')}</span></label>
            <p className="text-xs text-slate-500 sm:col-span-2">{t('profiles.enableSecretsHelp')}</p>
          </div>}
        </div>
      </div>
      <div className="flex border-b px-3" role="tablist">{([['commands', t('profiles.commands')], ['replacements', t('profiles.replacements')]] as [Tab, string][]).map(([id, label]) => <button key={id} role="tab" aria-selected={tab === id} onClick={() => setTab(id)} className={`h-11 border-b-2 px-4 text-sm font-medium ${tab === id ? 'border-blue-600 text-blue-700' : 'border-transparent text-slate-500'}`}>{label}</button>)}</div>
      {tab === 'commands' && <div className="p-5"><div className="mb-4 space-y-1 text-xs leading-5 text-slate-500"><p>{t('profiles.commandsHelp')}</p><p>{t('parser.help')}</p></div><div className="space-y-3">{doc.commands.map((command, index) => <div key={index} className="rounded-lg border p-3"><div className="grid gap-3 lg:grid-cols-[1fr_2fr_1fr_100px_130px_40px]">
        <label className="text-xs">ID<input className={input} value={command.id} onChange={e => updateCommand(index, 'id', e.target.value)} /></label>
        <label className="text-xs">{t('profiles.command')}<input className={`${input} font-mono`} value={command.command} onChange={e => updateCommand(index, 'command', e.target.value)} /></label>
        <label className="text-xs">{t('profiles.file')}<input className={`${input} font-mono`} value={command.output} onChange={e => updateCommand(index, 'output', e.target.value)} /></label>
        <label className="text-xs">{t('profiles.timeout')}<input className={input} value={command.timeout || ''} onChange={e => updateCommand(index, 'timeout', e.target.value)} /></label>
        <label className="flex items-center gap-2 self-center text-xs"><input type="checkbox" checked={!!command.required} onChange={e => updateCommand(index, 'required', e.target.checked)} />{t('profiles.required')}</label>
        <Button variant="ghost" size="sm" aria-label={t('profiles.deleteCommand')} className="mt-4" onClick={() => updateDoc({ ...doc, commands: doc.commands.filter((_, i) => i !== index) })}><Trash2 /></Button>
      </div><ParserEditor value={command.parser} onChange={value => updateCommand(index, 'parser', value)} /></div>)}</div><Button className="mt-3" variant="outline" size="sm" onClick={() => updateDoc({ ...doc, commands: [...doc.commands, { id: `command-${doc.commands.length + 1}`, command: '', output: `command-${doc.commands.length + 1}.txt`, required: false, timeout: '30s' }] })}><Plus />{t('profiles.addCommand')}</Button></div>}
      {tab === 'replacements' && <div className="p-5"><p className="mb-4 text-sm text-slate-500">{t('profiles.replacementsHelp')} <code>${'{1}'}</code>.</p><div className="space-y-3">{(doc.replacements || []).map((rule, index) => <div key={index} className="grid gap-3 rounded-lg border p-3 lg:grid-cols-[1fr_1fr_40px]"><label className="text-xs">Regex<input className={`${input} font-mono`} value={rule.pattern} onChange={e => updateReplacement(index, 'pattern', e.target.value)} /><span className={hint}>{t('profiles.regexHelp')}</span></label><label className="text-xs">{t('profiles.replacement')}<input className={`${input} font-mono`} value={rule.replacement} onChange={e => updateReplacement(index, 'replacement', e.target.value)} /><span className={hint}>{t('profiles.replacementHelp')}</span></label><Button variant="ghost" size="sm" aria-label={t('profiles.deleteRule')} className="mt-4" onClick={() => updateDoc({ ...doc, replacements: (doc.replacements || []).filter((_, i) => i !== index) })}><Trash2 /></Button></div>)}</div><Button className="mt-3" variant="outline" size="sm" onClick={() => updateDoc({ ...doc, replacements: [...(doc.replacements || []), { pattern: '(password=)[^ \\r\\n]+', replacement: '${1}XXXXX' }] })}><Plus />{t('profiles.addRule')}</Button></div>}
    </CardContent></Card>}

    {testOpen && <div className="fixed inset-0 z-50 grid place-items-center bg-slate-950/40 p-4"><Card className="max-h-[85vh] w-full max-w-2xl overflow-auto shadow-xl"><CardContent className="p-5"><div className="flex items-center"><div><h2 className="font-medium">{t('profiles.testTitle')}</h2><p className="mt-1 text-xs text-slate-500">{t('profiles.testDescription')}</p></div><Button className="ml-auto" variant="ghost" size="sm" aria-label={t('profiles.closeTest')} onClick={() => setTestOpen(false)}><X /></Button></div><input autoFocus aria-label={t('profiles.searchDevice')} value={deviceQuery} onChange={e => setDeviceQuery(e.target.value)} placeholder={t('profiles.devicePlaceholder')} className="mt-4 h-10 w-full rounded-md border px-3 text-sm outline-none focus:border-blue-500" /><div className="mt-3 max-h-72 divide-y overflow-auto rounded-md border">{devices.map(item => <button key={item.id} onClick={() => setDevice(item)} className={`flex w-full items-center gap-3 p-3 text-left text-sm hover:bg-slate-50 ${device?.id === item.id ? 'bg-blue-50' : ''}`}><div className="flex-1"><div className="font-medium">{item.hostname}</div><div className="text-xs text-slate-500">{item.address} · {item.vendor} {item.model}</div></div>{device?.id === item.id && <Badge>{t('profiles.selected')}</Badge>}</button>)}{devices.length === 0 && <p className="p-6 text-center text-sm text-slate-500">{t('profiles.noDevices')}</p>}</div><div className="mt-4 flex justify-end"><Button disabled={!device || testing} onClick={() => void test()}>{testing ? <LoaderCircle className="animate-spin" /> : <Play />}{t('profiles.runTest')}{device ? ` ${t('profiles.onDevice', { hostname: device.hostname })}` : ''}</Button></div></CardContent></Card></div>}
    {result && <Card className="mt-5 shadow-none"><CardContent className="p-5"><div className="flex items-center gap-3"><h2 className="font-medium">{t('profiles.testResult')}{device ? `: ${device.hostname}` : ''}</h2><Badge>{result.status}</Badge></div><div className="mt-4 space-y-3">{result.results?.map(r => <div key={r.command_id} className="rounded-md border p-3"><div className="flex items-center gap-3"><span className="font-mono text-sm font-medium">{r.command_id}</span><span className="text-xs text-slate-500">{t('profiles.session', { number: r.session })}</span><Badge className={r.status === 'success' ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}>{r.status}</Badge>{r.parser_status && <Badge className={r.parser_status === 'success' ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700'}>{t('parser.status', { status: r.parser_status })}</Badge>}</div>{r.error_message && <p className="mt-2 text-xs text-red-700">{r.error_code}: {r.error_message}</p>}{r.data && <pre className="mt-3 max-h-64 overflow-auto rounded bg-slate-50 p-3 text-xs whitespace-pre-wrap">{decode(r.data)}</pre>}{r.parsed && <ParsedTable result={r.parsed} previewLimited={r.parsed_preview_limited} />}</div>)}</div></CardContent></Card>}
  </div>
}
