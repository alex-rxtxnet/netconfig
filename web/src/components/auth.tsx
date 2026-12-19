import { useState } from 'react'
import type { FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { LoaderCircle, LockKeyhole, Network } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'

export type User = { id: string; username: string; role: 'viewer' | 'operator' | 'admin'; active: boolean; source?: 'local' | 'ldap' | 'radius' }
type Challenge = { challenge_token: string; enrollment_required: boolean; secret?: string; provisioning_uri?: string; qr_code?: string }

export function Login({ onLogin }: { onLogin: (user: User) => void }) {
  const { t } = useTranslation()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  const [challenge, setChallenge] = useState<Challenge | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const submit = async (event: FormEvent) => {
    event.preventDefault(); setLoading(true); setError('')
    try {
      const response = await fetch('/api/v1/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password }) })
      if (!response.ok) throw new Error(response.status === 401 ? t('auth.invalidCredentials') : t('auth.loginFailed'))
      const result = await response.json()
      if (result.totp_required) { setChallenge(result); setPassword('') } else onLogin(result)
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('auth.loginFailed')) }
    finally { setLoading(false) }
  }
  const verify = async (event: FormEvent) => {
    event.preventDefault(); if (!challenge) return; setLoading(true); setError('')
    try {
      const response = await fetch('/api/v1/auth/totp/verify', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ challenge_token: challenge.challenge_token, code }) })
      if (!response.ok) throw new Error(t('auth.invalidCode'))
      onLogin(await response.json())
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('auth.codeFailed')); setCode('') }
    finally { setLoading(false) }
  }
  const inputClass = 'mt-1.5 h-10 w-full rounded-md border bg-white px-3 font-normal outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100'
  return <main className="grid min-h-screen place-items-center bg-[#f6f8fb] p-5">
    <Card className="w-full max-w-sm shadow-lg shadow-slate-200/60"><CardContent className="p-8">
      <div className="mb-7 text-center"><div className="mx-auto grid size-12 place-items-center rounded-xl bg-blue-600 text-white"><Network /></div><h1 className="mt-4 text-xl font-semibold">NetConfig</h1><p className="mt-1 text-sm text-slate-500">{challenge ? t('auth.twoFactor') : t('auth.signInTitle')}</p></div>
      {challenge ? <form onSubmit={verify} className="space-y-4">
        {challenge.enrollment_required && <div className="rounded-lg border bg-slate-50 p-4 text-center"><p className="text-sm text-slate-600">{t('auth.enrollmentHelp')}</p>{challenge.qr_code && <img className="mx-auto mt-3 size-48" src={challenge.qr_code} alt={t('auth.qrCode')} />}<p className="mt-3 break-all font-mono text-xs font-semibold">{challenge.secret}</p></div>}
        <label className="block text-sm font-medium">{t('auth.appCode')}<input autoFocus required inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}" maxLength={6} value={code} onChange={e => setCode(e.target.value.replace(/\D/g, ''))} className={`${inputClass} text-center text-lg tracking-[0.4em]`} /></label>
        {error && <p role="alert" className="rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</p>}
        <Button className="w-full" disabled={loading || code.length !== 6}>{loading ? <LoaderCircle className="animate-spin" /> : <LockKeyhole />}{t('auth.confirm')}</Button>
        <Button type="button" variant="ghost" className="w-full" onClick={() => { setChallenge(null); setCode(''); setError('') }}>{t('auth.backToLogin')}</Button>
      </form> : <form onSubmit={submit} className="space-y-4">
        <label className="block text-sm font-medium">{t('auth.username')}<input autoFocus autoComplete="username" required value={username} onChange={e => setUsername(e.target.value)} className={inputClass} /></label>
        <label className="block text-sm font-medium">{t('auth.password')}<input type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} className={inputClass} /></label>
        {error && <p role="alert" className="rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</p>}
        <Button className="w-full" disabled={loading}>{loading ? <LoaderCircle className="animate-spin" /> : <LockKeyhole />}{t('auth.signIn')}</Button>
      </form>}
    </CardContent></Card>
  </main>
}


export function Unlock({ onUnlocked }: { onUnlocked: () => void }) {
  const { t } = useTranslation()
  const [masterKey, setMasterKey] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const submit = async (event: FormEvent) => {
    event.preventDefault(); setLoading(true); setError('')
    try {
      const response = await fetch('/api/v1/security/unlock', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ master_key: masterKey }) })
      if (!response.ok) throw new Error(t('auth.unlockFailed'))
      setMasterKey('')
      onUnlocked()
    } catch { setError(t('auth.unlockFailed')) }
    finally { setLoading(false) }
  }
  return <main className="grid min-h-screen place-items-center bg-[#f6f8fb] p-5">
    <Card className="w-full max-w-sm shadow-lg shadow-slate-200/60"><CardContent className="p-8">
      <div className="mb-7 text-center"><div className="mx-auto grid size-12 place-items-center rounded-xl bg-blue-600 text-white"><LockKeyhole /></div><h1 className="mt-4 text-xl font-semibold">{t('auth.unlockTitle')}</h1><p className="mt-2 text-sm text-slate-500">{t('auth.unlockHelp')}</p></div>
      <form onSubmit={submit} className="space-y-4">
        <label className="block text-sm font-medium">{t('auth.masterKey')}<input type="password" autoFocus required minLength={64} maxLength={64} pattern="[0-9A-Fa-f]{64}" autoComplete="off" value={masterKey} onChange={event => setMasterKey(event.target.value)} className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 font-mono text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100" /></label>
        {error && <p role="alert" className="rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</p>}
        <Button className="w-full" disabled={loading || masterKey.length !== 64}>{loading ? <LoaderCircle className="animate-spin" /> : <LockKeyhole />}{t('auth.unlock')}</Button>
      </form>
    </CardContent></Card>
  </main>
}
