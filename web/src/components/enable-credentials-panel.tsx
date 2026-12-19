import { useEffect, useState } from 'react'
import { CircleAlert, Plus, Save, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import { deleteBulk } from '@/lib/bulk-delete'
import { useTranslation } from 'react-i18next'
import i18n from '@/lib/i18n'

type EnableCredential = { id: string; name: string; secret_set: boolean; secret_count: number }
type EnableForm = EnableCredential & { removed: number[]; added: string[] }
const blank: EnableForm = { id: '', name: '', secret_set: false, secret_count: 0, removed: [], added: [] }
const input = 'mt-1.5 h-10 w-full rounded-md border bg-white px-3 text-sm outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100'

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, options)
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(body.error || i18n.t('enable.serverError', { status: response.status }))
  return body as T
}

function secretCount(count: number) {
  return i18n.t('enable.secretCount', { count })
}
export function EnableCredentialsPanel({ onShowGroups }: { onShowGroups: () => void }) {
  const { t } = useTranslation()
  const [items, setItems] = useState<EnableCredential[]>([])
  const [form, setForm] = useState<EnableForm | null>(null)
  const [initial, setInitial] = useState<EnableForm | null>(null)
  const [selected, setSelected] = useState(new Set<string>())
  const [confirming, setConfirming] = useState(false)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const load = async () => {
    try {
      const loaded = await request<EnableCredential[]>('/api/v1/admin/enable-credentials')
      setItems(loaded || [])
      setSelected(current => new Set([...current].filter(id => (loaded || []).some(item => item.id === id))))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('enable.loadFailed')) }
  }
  useEffect(() => { void load() }, [])

  const open = (item: EnableCredential) => {
    const next = { ...item, removed: [], added: [] }
    setForm(next); setInitial(structuredClone(next)); setConfirming(false); setError('')
  }
  const close = () => { setForm(null); setInitial(null); setConfirming(false); setError('') }
  const requestClose = () => {
    if (JSON.stringify(form) !== JSON.stringify(initial)) setConfirming(true)
    else close()
  }
  const save = async () => {
    if (!form) return
    if (form.secret_count - form.removed.length + form.added.length < 1 || form.added.some(value => !value.trim())) {
      setError(t('enable.passwordRequired'))
      return
    }
    setBusy(true); setError('')
    try {
      const exists = items.some(item => item.id === form.id)
      const body: Record<string, unknown> = { id: form.id, name: form.name }
      if (exists) {
        if (form.removed.length) body.remove_secret_indexes = form.removed
        if (form.added.length) body.add_secrets = form.added
      } else body.secrets = form.added
      await request(exists ? `/api/v1/admin/enable-credentials/${form.id}` : '/api/v1/admin/enable-credentials', {
        method: exists ? 'PUT' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
      })
      close(); await load()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('enable.saveFailed')) }
    finally { setBusy(false) }
  }
  const remove = async () => {
    const chosen = items.filter(item => selected.has(item.id))
    if (!chosen.length || !window.confirm(`${t('common.deleteSelectedConfirm', { count: chosen.length })}\n${chosen.map(item => item.name).join('\n')}`)) return
    setBusy(true); setError('')
    const result = await deleteBulk(chosen.map(item => ({ id: item.id, label: item.name || item.id })), '/api/v1/admin/enable-credentials')
    setSelected(current => new Set([...current].filter(id => !result.deleted.has(id))))
    if (result.failures.length) setError(result.failures.join('; '))
    await load(); setBusy(false)
  }

  return <section>
    {!form && <div className="mb-4 flex border-b" role="tablist"><button role="tab" aria-selected={false} className="h-11 border-b-2 border-transparent px-4 text-sm font-medium text-slate-500" onClick={onShowGroups}>{t('enable.groups')}</button><button role="tab" aria-selected={true} className="h-11 border-b-2 border-blue-600 px-4 text-sm font-medium text-blue-700">{t('enable.passwords')}</button></div>}
    {error && !form && <div role="alert" className="mb-4 flex items-center gap-2 rounded-md bg-red-50 p-3 text-sm text-red-700"><CircleAlert className="size-4" />{error}</div>}
    {form ? <Card className="shadow-none" role="region" aria-label={form.name || t('enable.new')}>
      <div className="flex items-center justify-between gap-4 border-b px-5 py-4"><div><h2 className="font-medium">{form.name || t('enable.new')}</h2><p className="mt-1 text-xs text-slate-500">{form.id || t('enable.idOnce')}</p></div><Button variant="ghost" size="sm" onClick={requestClose} aria-label={t('common.close')}><X /></Button></div>
      <CardContent className="grid gap-3 p-4 sm:grid-cols-2">
        <label className="text-xs font-medium">ID<input className={input} value={form.id} onChange={e => setForm({ ...form, id: e.target.value })} /></label>
        <label className="text-xs font-medium">{t('enable.displayName')}<input className={input} value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} /></label>
        <div className="sm:col-span-2">
          <div className="mb-2 flex items-center justify-between"><div><div className="text-xs font-medium">{t('enable.passwordList')}</div><p className="mt-1 text-xs text-slate-500">{t('enable.passwordListHelp')}</p></div><Button type="button" size="sm" variant="outline" onClick={() => setForm({ ...form, added: [...form.added, ''] })}><Plus />{t('enable.addPassword')}</Button></div>
          <div className="space-y-2">
            {Array.from({ length: form.secret_count }, (_, index) => index).filter(index => !form.removed.includes(index)).map(index => <div key={index} className="flex items-center gap-2 rounded-md border bg-slate-50 px-3 py-2 text-sm"><span className="flex-1">{t('enable.passwordSet', { number: index + 1 })}</span><Button type="button" variant="ghost" size="sm" aria-label={t('enable.deletePassword', { number: index + 1 })} onClick={() => setForm({ ...form, removed: [...form.removed, index] })}><X /></Button></div>)}
            {form.added.map((value, index) => <div key={index} className="flex items-end gap-2"><label className="flex-1 text-xs font-medium">{t('enable.newPassword', { number: index + 1 })}<input aria-label={t('enable.newPassword', { number: index + 1 })} className={input} type="password" autoComplete="new-password" value={value} onChange={e => setForm({ ...form, added: form.added.map((item, i) => i === index ? e.target.value : item) })} /></label><Button type="button" variant="ghost" size="sm" aria-label={t('enable.deleteNewPassword', { number: index + 1 })} onClick={() => setForm({ ...form, added: form.added.filter((_, i) => i !== index) })}><X /></Button></div>)}
          </div>
        </div>
        <div className="sm:col-span-2">{confirming ? <div role="alertdialog" aria-label={t('modal.unsaved')} className="flex flex-wrap items-center justify-between gap-3 rounded-md bg-red-50 p-3"><div><div className="text-sm font-medium">{t('modal.closeWithoutSaving')}</div><div className="flex gap-2"><Button variant="outline" onClick={() => setConfirming(false)}>{t('modal.continueEditing')}</Button><Button className="bg-red-600" onClick={close}>{t('common.closeWithoutSavingAction')}</Button></div></div></div> : <Button size="sm" disabled={busy} onClick={() => void save()}><Save />{t('common.save')}</Button>}</div>
        {error && <div role="alert" className="rounded-md bg-red-50 p-3 text-sm text-red-700 sm:col-span-2">{error}</div>}
      </CardContent>
    </Card> : <DataTable rows={items} rowKey={item => item.id} selection={{ selected, onChange: setSelected, label: item => item.name || item.id }} searchLabel={t('enable.search')} searchPlaceholder={t('enable.searchPlaceholder')} searchText={item => `${item.name} ${item.id}`} emptyMessage={t('enable.empty')} onRowClick={open} actions={<div className="flex flex-wrap gap-2">{selected.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={busy} onClick={() => void remove()}>{t('common.deleteSelected', { count: selected.size })}</Button>}<Button onClick={() => open(blank)}><Plus />{t('common.add')}</Button></div>} className="mt-0" minWidth={600} columns={[
      { key: 'name', label: t('enable.name'), sortValue: item => item.name, render: item => <><div className="font-medium">{item.name}</div><div className="mt-1 font-mono text-[10px] text-slate-500">{item.id}</div></> },
      { key: 'password', label: t('enable.passwordsColumn'), sortValue: item => item.secret_count, render: item => <Badge className="bg-slate-100 text-slate-600">{secretCount(item.secret_count)}</Badge> },
    ]} />}
  </section>
}
