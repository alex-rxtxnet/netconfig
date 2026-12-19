import { useEffect, useState } from 'react'
import { CircleAlert, Network, Plus, Save, Trash2, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import { useTranslation } from 'react-i18next'
import i18n from '@/lib/i18n'

export type JumpHost = {
  id: string; name: string; address: string; port: number; username: string
  auth_method: 'password' | 'key'; host_key_policy: string; timeout_seconds: number
  password_set: boolean; private_key_set: boolean; passphrase_set: boolean
}
export type JumpHostForm = JumpHost & { password: string; private_key: string; passphrase: string }

const blank: JumpHostForm = { id: '', name: '', address: '', port: 22, username: '', auth_method: 'password', host_key_policy: 'insecure', timeout_seconds: 20, password_set: false, private_key_set: false, passphrase_set: false, password: '', private_key: '', passphrase: '' }
const input = 'mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100'
const select = 'mt-1.5 h-10 w-full appearance-none rounded-md border bg-white bg-[linear-gradient(45deg,transparent_50%,#64748b_50%),linear-gradient(135deg,#64748b_50%,transparent_50%)] bg-[position:calc(100%-18px)_16px,calc(100%-13px)_16px] bg-[size:5px_5px,5px_5px] bg-no-repeat px-3 pr-10 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100'

export function jumpHostPayload(form: JumpHostForm) {
  const payload: Record<string, unknown> = { id: form.id, name: form.name, address: form.address, port: form.port, username: form.username, auth_method: form.auth_method, host_key_policy: form.host_key_policy, timeout_seconds: form.timeout_seconds }
  if (form.auth_method === 'password' && form.password) payload.password = form.password
  if (form.auth_method === 'key' && form.private_key) payload.private_key = form.private_key
  if (form.auth_method === 'key' && form.passphrase) payload.passphrase = form.passphrase
  return payload
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, options)
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(body.error || i18n.t('jumpHosts.serverError', { status: response.status }))
  return body as T
}

export function JumpHostsPanel() {
  const { t } = useTranslation()
  const [items, setItems] = useState<JumpHost[]>([])
  const [form, setForm] = useState<JumpHostForm | null>(null)
  const [initial, setInitial] = useState<JumpHostForm | null>(null)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)

  const load = async () => {
    try { setItems(await request<JumpHost[]>('/api/v1/admin/jump-hosts') || []) }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('jumpHosts.loadFailed')) }
  }
  useEffect(() => { void load() }, [])
  const open = (item: JumpHost) => {
    const next = { ...blank, ...item, password: '', private_key: '', passphrase: '' }
    setForm(next); setInitial(structuredClone(next)); setError(''); setMessage(''); setConfirmingClose(false)
  }
  const close = () => { setForm(null); setInitial(null); setError(''); setMessage(''); setConfirmingClose(false) }
  const requestClose = () => { if (JSON.stringify(form) !== JSON.stringify(initial)) setConfirmingClose(true); else close() }
  const options = (method?: string): RequestInit => ({ method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(jumpHostPayload(form!)) })
  const test = async () => {
    if (!form) return
    setBusy(true); setError(''); setMessage('')
    try { await request('/api/v1/admin/jump-hosts/test', options('POST')); setMessage(t('jumpHosts.testSuccess')) }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('jumpHosts.testFailed')) }
    finally { setBusy(false) }
  }
  const save = async () => {
    if (!form) return
    setBusy(true); setError(''); setMessage('')
    try {
      const exists = items.some(item => item.id === form.id)
      await request(exists ? `/api/v1/admin/jump-hosts/${form.id}` : '/api/v1/admin/jump-hosts', options(exists ? 'PUT' : 'POST'))
      close(); await load()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('jumpHosts.saveFailed')) }
    finally { setBusy(false) }
  }
  const remove = async () => {
    if (!form || !window.confirm(t('jumpHosts.deleteConfirm', { name: form.name }))) return
    setBusy(true); setError('')
    try { await request(`/api/v1/admin/jump-hosts/${form.id}`, { method: 'DELETE' }); close(); await load() }
    catch (reason) { setError(reason instanceof Error ? reason.message : t('jumpHosts.deleteFailed')); setBusy(false) }
  }
  const update = <K extends keyof JumpHostForm>(key: K, value: JumpHostForm[K]) => { if (form) { setForm({ ...form, [key]: value }); setMessage('') } }

  return <section>
    {error && !form && <div role="alert" className="mb-4 flex items-center gap-2 rounded-md bg-red-50 p-3 text-sm text-red-700"><CircleAlert className="size-4" />{error}</div>}
    {form ? <Card className="shadow-none" role="region" aria-label={form.name || t('jumpHosts.new')}>
      <div className="flex items-center justify-between gap-4 border-b px-5 py-4"><div><h2 className="font-medium">{form.name || t('jumpHosts.new')}</h2><p className="mt-1 text-xs text-slate-500">{t('jumpHosts.description')}</p></div><Button variant="ghost" size="sm" onClick={requestClose} aria-label={t('common.close')}><X /></Button></div>
      <CardContent className="grid gap-4 p-5 sm:grid-cols-2">
        <label className="text-xs font-medium">ID<input aria-label="ID" className={input} value={form.id} disabled={items.some(item => item.id === form.id)} onChange={e => update('id', e.target.value)} /><span className="mt-1 block text-xs font-normal text-slate-500">{t('jumpHosts.idHelp')}</span></label>
        <label className="text-xs font-medium">{t('jumpHosts.name')}<input className={input} value={form.name} onChange={e => update('name', e.target.value)} /></label>
        <label className="text-xs font-medium">{t('jumpHosts.address')}<input className={input} value={form.address} onChange={e => update('address', e.target.value)} /></label>
        <label className="text-xs font-medium">{t('jumpHosts.port')}<input className={input} type="number" min={1} max={65535} value={form.port} onChange={e => update('port', Number(e.target.value))} /></label>
        <label className="text-xs font-medium">{t('jumpHosts.username')}<input className={input} value={form.username} onChange={e => update('username', e.target.value)} /></label>
        <label className="text-xs font-medium">{t('jumpHosts.authentication')}<select className={select} value={form.auth_method} onChange={e => update('auth_method', e.target.value as 'password' | 'key')}><option value="password">{t('jumpHosts.password')}</option><option value="key">{t('jumpHosts.sshKey')}</option></select></label>
        {form.auth_method === 'password' ? <label className="text-xs font-medium sm:col-span-2">{t('jumpHosts.passwordJump')}<input className={input} type="password" autoComplete="new-password" value={form.password} onChange={e => update('password', e.target.value)} />{form.password_set && <span className="mt-1 block text-xs font-normal text-slate-500">{t('jumpHosts.secretSet')}</span>}</label> : <>
          <label className="text-xs font-medium sm:col-span-2">{t('jumpHosts.privateKey')}<textarea className="mt-1.5 min-h-36 w-full rounded-md border bg-white px-3 py-2 font-mono text-xs outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100" value={form.private_key} onChange={e => update('private_key', e.target.value)} />{form.private_key_set && <span className="mt-1 block text-xs font-normal text-slate-500">{t('jumpHosts.secretSet')}</span>}</label>
          <label className="text-xs font-medium sm:col-span-2">{t('jumpHosts.passphrase')}<input className={input} type="password" autoComplete="new-password" value={form.passphrase} onChange={e => update('passphrase', e.target.value)} />{form.passphrase_set && <span className="mt-1 block text-xs font-normal text-slate-500">{t('jumpHosts.secretSetShort')}</span>}</label>
        </>}
        <label className="text-xs font-medium">{t('jumpHosts.hostKey')}<select className={select} value={form.host_key_policy} onChange={e => update('host_key_policy', e.target.value)}><option value="insecure">{t('jumpHosts.insecure')}</option></select></label>
        <label className="text-xs font-medium">{t('jumpHosts.timeout')}<input className={input} type="number" min={1} max={300} value={form.timeout_seconds} onChange={e => update('timeout_seconds', Number(e.target.value))} /></label>
        <p className="text-xs text-slate-500 sm:col-span-2">{t('jumpHosts.testHelp')}</p>
        {message && <div role="status" className="rounded-md bg-emerald-50 p-3 text-sm text-emerald-700 sm:col-span-2">{message}</div>}
        {error && <div role="alert" className="rounded-md bg-red-50 p-3 text-sm text-red-700 sm:col-span-2">{error}</div>}
        {confirmingClose ? <div role="alertdialog" aria-label={t('modal.unsaved')} className="rounded-md bg-red-50 p-3 sm:col-span-2"><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><div className="mt-3 flex gap-2"><Button variant="outline" onClick={() => setConfirmingClose(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={close}>{t('common.closeWithoutSavingAction')}</Button></div></div> : <div className="flex flex-wrap gap-2 sm:col-span-2"><Button size="sm" disabled={busy} onClick={() => void save()}><Save />{t('common.save')}</Button><Button size="sm" variant="outline" disabled={busy} onClick={() => void test()}><Network />{t('jumpHosts.test')}</Button>{items.some(item => item.id === form.id) && <Button size="sm" variant="outline" className="border-red-200 text-red-600" disabled={busy} onClick={() => void remove()}><Trash2 />{t('common.delete')}</Button>}</div>}
      </CardContent>
    </Card> : <DataTable rows={items} rowKey={item => item.id} searchLabel={t('jumpHosts.search')} searchPlaceholder={t('jumpHosts.searchPlaceholder')} searchText={item => `${item.name} ${item.id} ${item.address}`} emptyMessage={t('jumpHosts.empty')} onRowClick={open} actions={<Button onClick={() => open(blank)}><Plus />{t('common.add')}</Button>} className="mt-0" minWidth={760} columns={[
      { key: 'name', label: t('jumpHosts.name'), sortValue: item => item.name, render: item => <><div className="font-medium">{item.name}</div><div className="mt-1 font-mono text-[10px] text-slate-500">{item.id}</div></> },
      { key: 'address', label: t('jumpHosts.address'), sortValue: item => item.address, render: item => <span className="font-mono text-xs">{item.address}:{item.port}</span> },
      { key: 'username', label: t('jumpHosts.userColumn'), sortValue: item => item.username, render: item => item.username },
      { key: 'auth', label: t('jumpHosts.authentication'), sortValue: item => item.auth_method, render: item => <Badge className="bg-slate-100 text-slate-600">{item.auth_method === 'key' ? t('jumpHosts.sshKey') : t('jumpHosts.password')}</Badge> },
    ]} />}
  </section>
}
