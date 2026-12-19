import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { LoaderCircle, Plus, UserRound, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { DataTable } from '@/components/data-table'
import type { User } from './auth'
import { AuthPolicySettings, LDAPSettings, RADIUSSettings } from './external-auth-settings'
import { useTranslation } from 'react-i18next'

const roleKeys = { viewer: 'viewer', operator: 'operator', admin: 'admin' } as const

function AccountsPanel() {
  const { t } = useTranslation()
  const roles = { viewer: t('access.viewer'), operator: t('access.operator'), admin: t('access.admin') }
  const [users, setUsers] = useState<User[]>([])
  const [selected, setSelected] = useState(new Set<string>())
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState<User['role']>('viewer')
  const [creating, setCreating] = useState(false)
  const [editorOpen, setEditorOpen] = useState(false)
  const [editing, setEditing] = useState<User | null>(null)
  const [newPassword, setNewPassword] = useState('')
  const [saving, setSaving] = useState(false)
  const [removing, setRemoving] = useState(false)
  const load = useCallback(async () => {
    const response = await fetch('/api/v1/admin/users')
    if (!response.ok) { setError(t('access.loadUsersFailed')); return }
    const data: User[] = await response.json()
    setUsers(data)
    const ids = new Set(data.map(user => user.id))
    setSelected(current => new Set([...current].filter(id => ids.has(id))))
  }, [t])
  useEffect(() => { void load() }, [load])
  const update = async (id: string, values: object) => {
    const response = await fetch(`/api/v1/admin/users/${id}`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(values) })
    if (!response.ok) { const body = await response.json(); setError(body.error || t('access.updateUserFailed')); return false }
    await load()
    return true
  }
  const create = async (event: FormEvent) => {
    event.preventDefault(); setCreating(true); setError(''); setMessage('')
    const response = await fetch('/api/v1/admin/users', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password, role }) })
    if (!response.ok) { const body = await response.json(); setError(body.error || t('access.createUserFailed')) }
    else { setUsername(''); setPassword(''); setEditorOpen(false); await load() }
    setCreating(false)
  }
  const open = (user: User) => { setEditing({ ...user }); setNewPassword(''); setError(''); setMessage('') }
  const save = async (event: FormEvent) => {
    event.preventDefault()
    if (!editing) return
    setSaving(true); setError(''); setMessage('')
    const values: { role: User['role']; active: boolean; password?: string } = { role: editing.role, active: editing.active }
    if (newPassword) values.password = newPassword
    if (await update(editing.id, values)) { setEditing(null); setMessage(t('access.userSaved')) }
    setSaving(false)
  }
  const removeSelected = async () => {
    const chosen = users.filter(user => selected.has(user.id))
    if (chosen.length === 0) return
    if (!window.confirm(`${t('access.deleteUsersConfirm', { count: chosen.length })}\n${chosen.map(user => user.username).join('\n')}`)) return
    setRemoving(true); setError(''); setMessage('')
    const deleted = new Set<string>()
    const failures: string[] = []
    for (const user of chosen) {
      try {
        const response = await fetch(`/api/v1/admin/users/${user.id}`, { method: 'DELETE' })
        if (response.ok) deleted.add(user.id)
        else { const body = await response.json().catch(() => ({})); failures.push(`${user.username}: ${body.error || t('access.deleteUserFailed')}`) }
      } catch (cause) {
        failures.push(`${user.username}: ${cause instanceof Error ? cause.message : t('access.networkError')}`)
      }
    }
    setSelected(current => new Set([...current].filter(id => !deleted.has(id))))
    await load()
    if (failures.length > 0) setError(t('common.deleteFailed', { details: failures.join('; ') }))
    if (deleted.size > 0) setMessage(t('access.usersDeleted', { count: deleted.size }))
    setRemoving(false)
  }
  return <div>
    {error && <div role="alert" className="mt-5 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>}
    {message && <p role="status" className="mt-5 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700">{message}</p>}
    {editing ? <Card className="mt-5 shadow-none"><CardContent className="p-5">
      <div className="flex items-center gap-2"><h2 className="font-medium">{t('access.editUser')}</h2><Button className="ml-auto" variant="ghost" size="sm" aria-label={t('common.close')} onClick={() => setEditing(null)}><X /></Button></div>
      <form onSubmit={save} className="mt-4 space-y-4">
        <div className="grid gap-4 md:grid-cols-2">
          <label className="text-sm font-medium">{t('access.username')}<input value={editing.username} readOnly className="mt-1 h-10 w-full rounded-md border bg-slate-50 px-3 text-sm text-slate-500" /></label>
          <label className="text-sm font-medium">{t('access.role')}<select aria-label={t('access.userRole')} value={editing.role} onChange={e => setEditing({ ...editing, role: e.target.value as User['role'] })} className="mt-1 h-10 w-full rounded-md border bg-white px-3 text-sm">{Object.entries(roles).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>
        </div>
        <label className="block text-sm font-medium">{t('access.newPassword')} <span className="font-normal text-slate-500">{t('access.keepPassword')}</span><input aria-label={t('access.newUserPassword')} type="password" autoComplete="new-password" minLength={12} value={newPassword} onChange={e => setNewPassword(e.target.value)} className="mt-1 h-10 w-full rounded-md border bg-white px-3 text-sm" /></label>
        <label className="flex items-center gap-2 text-sm"><input type="checkbox" className="size-4 accent-blue-600" checked={editing.active} onChange={e => setEditing({ ...editing, active: e.target.checked })} />{t('access.accountActive')}</label>
        <div className="flex items-center justify-end gap-3"><Button disabled={saving}>{saving && <LoaderCircle className="animate-spin" />}{t('access.saveUser')}</Button></div>
      </form>
    </CardContent></Card> : editorOpen ? <Card className="mt-6 shadow-none"><CardContent className="p-5">
      <div className="flex items-center gap-2"><h2 className="flex items-center gap-2 font-medium"><Plus className="size-4" />{t('access.newUser')}</h2><Button className="ml-auto" variant="ghost" size="sm" aria-label={t('common.close')} onClick={() => setEditorOpen(false)}><X /></Button></div>
      <form onSubmit={create} className="mt-4 grid gap-3 md:grid-cols-[1fr_1fr_180px_auto]">
        <input aria-label={t('access.newUsername')} placeholder={t('access.username')} autoComplete="off" required minLength={2} value={username} onChange={e => setUsername(e.target.value)} className="h-10 rounded-md border px-3 text-sm" />
        <input aria-label={t('access.newPasswordLabel')} placeholder={t('access.passwordPlaceholder')} type="password" autoComplete="new-password" required minLength={12} value={password} onChange={e => setPassword(e.target.value)} className="h-10 rounded-md border px-3 text-sm" />
        <select aria-label={t('access.newUserRole')} value={role} onChange={e => setRole(e.target.value as User['role'])} className="h-10 rounded-md border bg-white px-3 text-sm">{Object.entries(roles).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select>
        <Button disabled={creating}>{creating ? <LoaderCircle className="animate-spin" /> : <Plus />}{t('access.create')}</Button>
      </form>
    </CardContent></Card> : <DataTable className="mt-5" rows={users} rowKey={user => user.id} selection={{ selected, onChange: setSelected, label: user => user.username }} searchLabel={t('access.searchUsers')} searchPlaceholder={t('access.searchUsersPlaceholder')} searchText={user => `${user.username} ${roles[user.role]} ${user.active ? t('access.active') : t('access.blocked')}`} emptyMessage={t('access.usersEmpty')} onRowClick={open} actions={<div className="flex flex-wrap gap-2">{selected.size > 0 && <Button variant="outline" className="border-red-200 text-red-600 hover:bg-red-50" disabled={removing} onClick={() => void removeSelected()}>{t('access.deleteUsersSelected', { count: selected.size })}</Button>}<Button disabled={removing} onClick={() => { setEditorOpen(true); setError(''); setMessage('') }}><Plus />{t('access.newUser')}</Button></div>} minWidth={650} columns={[
      { key: 'username', label: t('access.user'), sortValue: user => user.username, render: user => <div className="flex items-center gap-2 font-medium"><UserRound className="size-4 text-slate-400" />{user.username}</div> },
      { key: 'role', label: t('access.role'), sortValue: user => roles[user.role], render: user => roles[user.role] },
      { key: 'active', label: t('access.state'), sortValue: user => user.active, render: user => <Badge className={user.active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'}>{user.active ? t('access.active') : t('access.blocked')}</Badge> },
    ]} />}
  </div>
}


type AccessTab = 'accounts' | 'ldap' | 'radius' | 'policy'
export function AccessPanel() {
  const { t } = useTranslation()
  const [tab, setTab] = useState<AccessTab>('accounts')
  const tabs: { id: AccessTab; label: string }[] = [{ id: 'accounts', label: t('access.accounts') }, { id: 'ldap', label: 'LDAP' }, { id: 'radius', label: 'RADIUS' }, { id: 'policy', label: t('access.policyTab') }]
  return <div><div className="mt-5 flex gap-1 overflow-x-auto border-b" role="tablist" aria-label={t('access.accessSettings')}>{tabs.map(item => <button key={item.id} role="tab" aria-selected={tab === item.id} onClick={() => setTab(item.id)} className={`shrink-0 border-b-2 px-4 py-2.5 text-sm font-medium ${tab === item.id ? 'border-blue-600 text-blue-700' : 'border-transparent text-slate-500 hover:text-slate-800'}`}>{item.label}</button>)}</div>{tab === 'accounts' ? <AccountsPanel /> : tab === 'ldap' ? <LDAPSettings /> : tab === 'radius' ? <RADIUSSettings /> : <AuthPolicySettings />}</div>
}
