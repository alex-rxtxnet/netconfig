import { useCallback, useEffect, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { ArrowDown, ArrowUp, LoaderCircle, Plus, RefreshCw, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import { useTranslation } from 'react-i18next'

type Role = 'viewer' | 'operator' | 'admin'
type LDAP = { id: string; name: string; enabled: boolean; priority: number; url: string; base_dn: string; bind_dn: string; bind_password?: string; bind_password_set?: boolean; user_filter: string; username_attribute: string; group_role_map: Record<string, Role>; default_role: Role; sync_interval_seconds: number; timeout_seconds: number; insecure_skip_verify: boolean }
type Radius = { id: string; name: string; enabled: boolean; address: string; priority: number; secret?: string; secret_set?: boolean; timeout_seconds: number; role_map: Record<string, Role>; default_role: Role }
type AuthMethod = 'local' | 'ldap' | 'radius'
type Policy = { local_enabled: boolean; ldap_enabled: boolean; radius_enabled: boolean; local_totp: boolean; ldap_totp: boolean; radius_totp: boolean; order: AuthMethod[] }
const methodLabels: Record<AuthMethod, string> = { local: 'Local', ldap: 'LDAP', radius: 'RADIUS' }
const emptyLDAP = (): LDAP => ({ id: '', name: '', enabled: true, priority: 10, url: 'ldap://', base_dn: '', bind_dn: '', user_filter: '(objectClass=inetOrgPerson)', username_attribute: 'uid', group_role_map: {}, default_role: 'viewer', sync_interval_seconds: 300, timeout_seconds: 10, insecure_skip_verify: false })
const emptyRadius = (): Radius => ({ id: '', name: '', enabled: true, address: '', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' })
const field = 'mt-1 h-10 w-full rounded-md border bg-white px-3 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100'
const mapToText = (value: Record<string, Role>) => Object.entries(value || {}).map(([key, role]) => `${key}=${role}`).join('\n')
const textToMap = (value: string) => Object.fromEntries(value.split('\n').map(line => line.trim()).filter(Boolean).map(line => { const separator = line.lastIndexOf('='); return separator === -1 ? [line.trim(), 'viewer'] : [line.slice(0, separator).trim(), line.slice(separator + 1).trim()] })) as Record<string, Role>
async function responseError(response: Response, fallback: string) { if (response.ok) return ''; const body = await response.json().catch(() => ({})); return body.error || fallback }
function Check({ checked, onChange, children }: { checked: boolean; onChange: (value: boolean) => void; children: ReactNode }) { return <label className="flex items-center gap-2 text-sm"><input type="checkbox" className="size-4 accent-blue-600" checked={checked} onChange={e => onChange(e.target.checked)} />{children}</label> }
function Status({ message, error }: { message: string; error: string }) { return <>{error && <p role="alert" className="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</p>}{message && <p role="status" className="mt-4 rounded-md bg-emerald-50 p-3 text-sm text-emerald-700">{message}</p>}</> }

export function LDAPSettings() {
  const { t } = useTranslation()
  const [servers, setServers] = useState<LDAP[]>([])
  const [selected, setSelected] = useState(new Set<string>())
  const [editor, setEditor] = useState<LDAP | null>(null)
  const [map, setMap] = useState('')
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const load = useCallback(async () => {
    const response = await fetch('/api/v1/admin/auth/ldap')
    if (!response.ok) { setError(t('access.ldapLoadFailed')); return }
    const data: LDAP[] = (await response.json()).map((server: LDAP) => ({ ...server, name: server.name || 'LDAP' }))
    setServers(data)
    const ids = new Set(data.map(server => server.id))
    setSelected(current => new Set([...current].filter(id => ids.has(id))))
  }, [t])
  useEffect(() => { void load() }, [load])
  const open = (server: LDAP) => { setEditor({ ...emptyLDAP(), ...server, bind_password: '' }); setMap(mapToText(server.group_role_map)); setError(''); setMessage('') }
  const save = async (event: FormEvent) => {
    event.preventDefault(); if (!editor) return
    setBusy(true); setError(''); setMessage('')
    const response = await fetch(editor.id ? `/api/v1/admin/auth/ldap/${editor.id}` : '/api/v1/admin/auth/ldap', { method: editor.id ? 'PUT' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...editor, group_role_map: textToMap(map) }) })
    if (response.ok) { setEditor(null); setMessage(t('access.ldapSaved')); await load() } else setError(await responseError(response, t('access.ldapSaveFailed')))
    setBusy(false)
  }
  const check = async () => {
    if (!editor) return
    setBusy(true); setError(''); setMessage('')
    const response = await fetch('/api/v1/admin/auth/ldap/check', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...editor, group_role_map: textToMap(map) }) })
    const body = await response.json()
    if (response.ok) setMessage(t('access.checkSuccess', { count: body.users })); else setError(body.error || t('access.ldapCheckFailed'))
    setBusy(false)
  }
  const sync = async () => {
    setBusy(true); setError(''); setMessage('')
    const response = await fetch('/api/v1/admin/auth/ldap/sync', { method: 'POST' })
    const body = await response.json()
    if (response.ok) setMessage(t('access.syncResult', { created: body.Created || 0, updated: body.Updated || 0, deleted: body.Deleted || 0 })); else setError(body.error || t('access.syncFailed'))
    setBusy(false)
  }
  const removeSelected = async () => {
    const chosen = servers.filter(server => selected.has(server.id))
    if (!chosen.length || !window.confirm(`${t('access.deleteLDAPConfirm', { count: chosen.length })}\n${chosen.map(server => server.name).join('\n')}`)) return
    setBusy(true); setError(''); setMessage('')
    const deleted = new Set<string>(); const failures: string[] = []
    for (const server of chosen) {
      try { const response = await fetch(`/api/v1/admin/auth/ldap/${server.id}`, { method: 'DELETE' }); if (response.ok) deleted.add(server.id); else failures.push(`${server.name}: ${await responseError(response, t('access.deleteServerFailed'))}`) } catch (cause) { failures.push(`${server.name}: ${cause instanceof Error ? cause.message : t('access.networkError')}`) }
    }
    setSelected(current => new Set([...current].filter(id => !deleted.has(id)))); await load()
    if (failures.length) setError(t('common.deleteFailed', { details: failures.join('; ') }))
    if (deleted.size) setMessage(t('access.ldapDeleted', { count: deleted.size }))
    setBusy(false)
  }
  const set = <K extends keyof LDAP>(key: K, item: LDAP[K]) => setEditor(old => old ? { ...old, [key]: item } : old)
  if (editor) return <Card className="mt-5 shadow-none"><CardContent className="p-5">
    <div className="flex items-center"><h2 className="font-medium">{editor.id ? t('access.editLDAP') : t('access.newLDAP')}</h2><Button variant="ghost" size="sm" className="ml-auto" aria-label={t('common.close')} onClick={() => setEditor(null)}><X /></Button></div>
    <form onSubmit={save} className="mt-4 space-y-4">
      <div className="grid gap-4 md:grid-cols-2">
        <label className="text-sm font-medium">{t('access.name')}<input aria-label={t('access.name')} required value={editor.name} onChange={e => set('name', e.target.value)} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.serverNameHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.priority')}<input aria-label={t('access.priority')} type="number" value={editor.priority} onChange={e => set('priority', Number(e.target.value))} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.priorityHelp')}</span></label>
        <label className="text-sm font-medium">URL<input aria-label="URL" required value={editor.url} onChange={e => set('url', e.target.value)} className={field} placeholder={t('access.ldapURLPlaceholder')} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.ldapURLHelp')}</span></label>
        <label className="text-sm font-medium">Base DN<input aria-label="Base DN" required value={editor.base_dn} onChange={e => set('base_dn', e.target.value)} className={field} placeholder="dc=example,dc=local" /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.baseDNHelp')}</span></label>
        <label className="text-sm font-medium">Bind DN<input aria-label="Bind DN" value={editor.bind_dn} onChange={e => set('bind_dn', e.target.value)} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.bindDNHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.bindPassword')}<input aria-label={t('access.bindPassword')} type="password" autoComplete="new-password" value={editor.bind_password || ''} onChange={e => set('bind_password', e.target.value)} placeholder={editor.bind_password_set ? t('access.savedKeep') : ''} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.bindPasswordHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.userFilter')}<input aria-label={t('access.userFilter')} value={editor.user_filter} onChange={e => set('user_filter', e.target.value)} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.userFilterHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.usernameAttribute')}<input aria-label={t('access.usernameAttribute')} value={editor.username_attribute} onChange={e => set('username_attribute', e.target.value)} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.usernameAttributeHelp')}</span></label>
      </div>
      <label className="block text-sm font-medium">{t('access.groupsRoles')} <span className="font-normal text-slate-500">{t('access.groupsRolesHint')}</span><textarea value={map} onChange={e => setMap(e.target.value)} className="mt-1 min-h-24 w-full rounded-md border p-3 font-mono text-sm" placeholder="cn=netconfig-admins,ou=groups,dc=example,dc=local=admin&#10;cn=netconfig-viewers,ou=groups,dc=example,dc=local=viewer" /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.groupsRolesHelp')}</span></label>
      <div className="grid gap-4 md:grid-cols-3">
        <label className="text-sm font-medium">{t('access.defaultRole')}<select aria-label={t('access.defaultRole')} value={editor.default_role} onChange={e => set('default_role', e.target.value as Role)} className={field}><option value="viewer">{t('access.viewer')}</option><option value="operator">{t('access.operator')}</option><option value="admin">{t('access.admin')}</option></select><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.defaultRoleHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.syncInterval')}<input aria-label={t('access.syncInterval')} type="number" min={0} value={editor.sync_interval_seconds} onChange={e => set('sync_interval_seconds', Number(e.target.value))} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.syncIntervalHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.timeoutSeconds')}<input aria-label={t('access.timeoutSeconds')} type="number" min={1} max={120} value={editor.timeout_seconds} onChange={e => set('timeout_seconds', Number(e.target.value))} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.timeoutHelp')}</span></label>
      </div>
      <div className="grid items-start gap-4 md:grid-cols-2"><div className="self-start"><Check checked={editor.enabled} onChange={item => set('enabled', item)}>{t('access.serverInChain')}</Check><p className="mt-1 text-xs text-slate-500">{t('access.serverInChainHelp')}</p></div><div className="self-start"><Check checked={editor.insecure_skip_verify} onChange={item => set('insecure_skip_verify', item)}>{t('access.insecureTLS')}</Check><p className="mt-1 text-xs text-slate-500">{t('access.insecureTLSHelp')}</p></div></div>
      <Status message={message} error={error} />
      <div className="flex flex-wrap items-center justify-end gap-2"><Button type="button" variant="outline" disabled={busy || servers.length === 0} onClick={() => void sync()}><RefreshCw />{t('access.syncNow')}</Button><Button type="button" variant="outline" disabled={busy} onClick={() => void check()}>{t('access.testConnection')}</Button><Button disabled={busy}>{busy ? <LoaderCircle className="animate-spin" /> : null}{t('access.saveServer')}</Button></div>
    </form>
  </CardContent></Card>
  return <><Status message={message} error={error} /><DataTable className="mt-5" rows={servers} rowKey={server => server.id} selection={{ selected, onChange: setSelected, label: server => server.name }} searchLabel={t('access.searchLDAP')} searchPlaceholder={t('access.searchLDAPPlaceholder')} searchText={server => `${server.name} ${server.url} ${server.enabled ? t('access.enabled') : t('access.disabled')}`} emptyMessage={t('access.ldapEmpty')} onRowClick={open} actions={<div className="flex flex-wrap gap-2">{selected.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={busy} onClick={() => void removeSelected()}>{t('common.deleteSelected', { count: selected.size })}</Button>}<Button disabled={busy} onClick={() => open(emptyLDAP())}><Plus />{t('common.add')}</Button></div>} minWidth={850} columns={[
    { key: 'name', label: t('access.name'), sortValue: server => server.name, render: server => <span className="font-medium">{server.name || 'LDAP'}</span> },
    { key: 'url', label: 'URL', sortValue: server => server.url, render: server => <span className="font-mono">{server.url}</span> },
    { key: 'priority', label: t('access.priority'), sortValue: server => server.priority, render: server => server.priority },
    { key: 'tls', label: 'TLS', sortValue: server => server.insecure_skip_verify, render: server => server.url.startsWith('ldaps://') ? <Badge className={server.insecure_skip_verify ? 'bg-amber-50 text-amber-700' : 'bg-emerald-50 text-emerald-700'}>{server.insecure_skip_verify ? t('access.noVerification') : t('access.verified')}</Badge> : <span className="text-slate-400">—</span> },
    { key: 'enabled', label: t('access.state'), sortValue: server => server.enabled, render: server => <Badge className={server.enabled ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'}>{server.enabled ? t('access.enabled') : t('access.disabled')}</Badge> },
  ]} /></>
}

export function AuthPolicySettings() {
  const { t } = useTranslation()
  const [value, setValue] = useState<Policy>({ local_enabled: true, ldap_enabled: false, radius_enabled: false, local_totp: false, ldap_totp: false, radius_totp: false, order: ['local', 'ldap', 'radius'] }); const [error, setError] = useState(''); const [message, setMessage] = useState('')
  useEffect(() => { fetch('/api/v1/admin/auth/policy').then(async response => { if (response.ok) { const policy: Policy = await response.json(); setValue({ ...policy, order: policy.order?.length ? policy.order : ['local', 'ldap', 'radius'] }) } }) }, [t])
  const save = async (event: FormEvent) => { event.preventDefault(); setError(''); setMessage(''); const response = await fetch('/api/v1/admin/auth/policy', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(value) }); if (response.ok) setMessage(t('access.policySaved')); else setError(await responseError(response, t('access.policySaveFailed'))) }
  const set = (key: keyof Omit<Policy, 'order'>, item: boolean) => setValue(old => ({ ...old, [key]: item }))
  const move = (index: number, direction: -1 | 1) => setValue(old => { const order = [...old.order]; [order[index], order[index + direction]] = [order[index + direction], order[index]]; return { ...old, order } })
  const labels: Record<AuthMethod, string> = { local: t('access.localDatabase'), ldap: 'LDAP', radius: 'RADIUS' }
  return <Card className="mt-5 shadow-none"><CardContent className="p-5"><form onSubmit={save}><h2 className="font-medium">{t('access.checkOrder', { order: value.order.map(key => methodLabels[key]).join(' → ') })}</h2><p className="mt-1 text-sm text-slate-500">{t('access.policyHelp')}</p><div className="mt-5 overflow-hidden rounded-lg border"><div className="grid grid-cols-[1fr_1fr_1fr_auto] items-center bg-slate-50 px-4 py-3 text-sm font-medium"><span>{t('access.method')}</span><span>{t('access.requireTOTP')}</span><span>{t('access.enabled')}</span><span>{t('access.order')}</span></div>{value.order.map((key, index) => <div className="grid grid-cols-[1fr_1fr_1fr_auto] items-center border-t px-4 py-3" key={key}><span className="text-sm font-medium">{labels[key]}</span><Check checked={value[`${key}_totp`]} onChange={item => set(`${key}_totp`, item)}>{t('access.sixDigit')}</Check><Check checked={value[`${key}_enabled`]} onChange={item => set(`${key}_enabled`, item)}>{t('access.allowLogin')}</Check><div className="flex gap-1"><button type="button" aria-label={t('access.moveUp', { method: methodLabels[key] })} title={t('access.moveUpShort')} disabled={index === 0} onClick={() => move(index, -1)} className="inline-flex size-8 items-center justify-center rounded-md text-slate-500 hover:bg-slate-100 disabled:opacity-30"><ArrowUp className="size-4" /></button><button type="button" aria-label={t('access.moveDown', { method: methodLabels[key] })} title={t('access.moveDownShort')} disabled={index === value.order.length - 1} onClick={() => move(index, 1)} className="inline-flex size-8 items-center justify-center rounded-md text-slate-500 hover:bg-slate-100 disabled:opacity-30"><ArrowDown className="size-4" /></button></div></div>)}</div><Status message={message} error={error} /><Button className="mt-5">{t('access.savePolicy')}</Button></form></CardContent></Card>
}

export function RADIUSSettings() {
  const { t } = useTranslation()
  const [servers, setServers] = useState<Radius[]>([])
  const [selected, setSelected] = useState(new Set<string>())
  const [editor, setEditor] = useState<Radius | null>(null)
  const [map, setMap] = useState('')
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [checkUser, setCheckUser] = useState('')
  const [checkPassword, setCheckPassword] = useState('')
  const [removing, setRemoving] = useState(false)
  const load = useCallback(async () => {
    const response = await fetch('/api/v1/admin/auth/radius')
    if (response.ok) {
      const data: Radius[] = await response.json()
      setServers(data)
      const ids = new Set(data.map(server => server.id))
      setSelected(current => new Set([...current].filter(id => ids.has(id))))
    }
  }, [t])
  useEffect(() => { void load() }, [load])
  const open = (server: Radius) => { setEditor({ ...server, secret: '' }); setMap(mapToText(server.role_map)); setError(''); setMessage('') }
  const save = async (event: FormEvent) => { event.preventDefault(); if (!editor) return; const response = await fetch(editor.id ? `/api/v1/admin/auth/radius/${editor.id}` : '/api/v1/admin/auth/radius', { method: editor.id ? 'PUT' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...editor, role_map: textToMap(map) }) }); if (response.ok) { setEditor(null); await load() } else setError(await responseError(response, t('access.radiusSaveFailed'))) }
  const removeSelected = async () => {
    const chosen = servers.filter(server => selected.has(server.id))
    if (chosen.length === 0) return
    if (!window.confirm(`${t('access.deleteRadiusConfirm', { count: chosen.length })}\n${chosen.map(server => server.name).join('\n')}`)) return
    setRemoving(true)
    setError('')
    setMessage('')
    const deleted = new Set<string>()
    const failures: string[] = []
    for (const server of chosen) {
      try {
        const response = await fetch(`/api/v1/admin/auth/radius/${server.id}`, { method: 'DELETE' })
        if (response.ok) deleted.add(server.id)
        else failures.push(`${server.name}: ${await responseError(response, t('access.deleteServerFailed'))}`)
      } catch (cause) {
        failures.push(`${server.name}: ${cause instanceof Error ? cause.message : t('access.networkError')}`)
      }
    }
    setSelected(current => new Set([...current].filter(id => !deleted.has(id))))
    await load()
    if (failures.length > 0) setError(t('common.deleteFailed', { details: failures.join('; ') }))
    if (deleted.size > 0) setMessage(t('access.radiusDeleted', { count: deleted.size }))
    setRemoving(false)
  }
  const check = async () => { if (!editor) return; setError(''); setMessage(''); const response = await fetch(`/api/v1/admin/auth/radius/${editor.id}/check`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: checkUser, password: checkPassword }) }); if (response.ok) setMessage(t('access.radiusCheckSuccess')); else setError(await responseError(response, t('access.checkFailed'))); setCheckPassword('') }

  if (editor) return <Card className="mt-5 shadow-none"><CardContent className="p-5">
    <div className="flex items-center"><h2 className="font-medium">{editor.id ? t('access.editRadius') : t('access.newRadius')}</h2><Button variant="ghost" size="sm" className="ml-auto" aria-label={t('common.close')} onClick={() => setEditor(null)}><X /></Button></div>
    <form onSubmit={save} className="mt-4 space-y-4">
      <div className="grid gap-4 md:grid-cols-2">
        <label className="text-sm font-medium">{t('access.name')}<input aria-label={t('access.name')} required value={editor.name} onChange={e => setEditor({ ...editor, name: e.target.value })} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.serverNameHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.udpAddress')}<input aria-label={t('access.udpAddress')} required placeholder="203.0.113.190:1812" value={editor.address} onChange={e => setEditor({ ...editor, address: e.target.value })} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.radiusAddressHelp')}</span></label>
        <label className="text-sm font-medium">Shared secret<input aria-label="Shared secret" type="password" required={!editor.id} placeholder={editor.secret_set ? t('access.savedKeep') : ''} value={editor.secret || ''} onChange={e => setEditor({ ...editor, secret: e.target.value })} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.radiusSecretHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.priority')}<input aria-label={t('access.priority')} type="number" value={editor.priority} onChange={e => setEditor({ ...editor, priority: Number(e.target.value) })} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.priorityHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.timeoutSeconds')}<input aria-label={t('access.timeoutSeconds')} type="number" min={1} value={editor.timeout_seconds} onChange={e => setEditor({ ...editor, timeout_seconds: Number(e.target.value) })} className={field} /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.timeoutHelp')}</span></label>
        <label className="text-sm font-medium">{t('access.defaultRole')}<select aria-label={t('access.defaultRole')} value={editor.default_role} onChange={e => setEditor({ ...editor, default_role: e.target.value as Role })} className={field}><option value="viewer">{t('access.viewer')}</option><option value="operator">{t('access.operator')}</option><option value="admin">{t('access.admin')}</option></select><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.defaultRoleHelp')}</span></label>
      </div>
      <div><Check checked={editor.enabled} onChange={enabled => setEditor({ ...editor, enabled })}>{t('access.serverInChain')}</Check><p className="mt-1 text-xs text-slate-500">{t('access.serverInChainHelp')}</p></div>
      <label className="block text-sm font-medium">{t('access.roleMapping')}<textarea value={map} onChange={e => setMap(e.target.value)} className="mt-1 min-h-24 w-full rounded-md border p-3 font-mono text-sm" placeholder="netconfig-admin=admin&#10;netconfig-viewer=viewer" /><span aria-hidden="true" className="mt-1 block text-xs font-normal text-slate-500">{t('access.radiusRoleMappingHelp')}</span></label>
      {editor.id && <div className="rounded-lg bg-slate-50 p-4"><p className="text-sm font-medium">{t('access.testCredentials')}</p><p className="mt-1 text-xs text-slate-500">{t('access.radiusCheckHelp')}</p><div className="mt-2 grid gap-2 md:grid-cols-[1fr_1fr_auto]"><input aria-label={t('access.radiusTestUser')} value={checkUser} onChange={e => setCheckUser(e.target.value)} className={field} /><input aria-label={t('access.radiusTestPassword')} type="password" value={checkPassword} onChange={e => setCheckPassword(e.target.value)} className={field} /><Button type="button" variant="outline" className="mt-1 self-start" onClick={() => void check()}>{t('access.check')}</Button></div></div>}
      <Status message={message} error={error} />
      <div className="flex items-center justify-end gap-3"><Button>{t('access.saveServer')}</Button></div>
    </form>
  </CardContent></Card>

  return <><Status message={message} error={error} /><DataTable className="mt-5" rows={servers} rowKey={server => server.id} selection={{ selected, onChange: setSelected, label: server => server.name }} searchLabel={t('access.searchRadius')} searchPlaceholder={t('access.searchRadiusPlaceholder')} searchText={server => `${server.name} ${server.address} ${server.enabled ? t('access.enabled') : t('access.disabled')}`} emptyMessage={t('access.radiusEmpty')} onRowClick={open} actions={<div className="flex flex-wrap gap-2">{selected.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={removing} onClick={() => void removeSelected()}>{t('common.deleteSelected', { count: selected.size })}</Button>}<Button disabled={removing} onClick={() => open(emptyRadius())}><Plus />{t('common.add')}</Button></div>} minWidth={740} columns={[
    { key: 'name', label: t('access.name'), sortValue: server => server.name, render: server => <span className="font-medium">{server.name}</span> },
    { key: 'address', label: t('access.address'), sortValue: server => server.address, render: server => <span className="font-mono">{server.address}</span> },
    { key: 'priority', label: t('access.priority'), sortValue: server => server.priority, render: server => server.priority },
    { key: 'enabled', label: t('access.state'), sortValue: server => server.enabled, render: server => <Badge className={server.enabled ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'}>{server.enabled ? t('access.enabled') : t('access.disabled')}</Badge> },
  ]} /></>
}
