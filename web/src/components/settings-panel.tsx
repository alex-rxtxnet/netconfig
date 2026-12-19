import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import i18next from 'i18next'
import type { FormEvent, ReactNode } from 'react'
import { Cloud, Database, Download, GitBranch, LoaderCircle, RefreshCw, Save, Upload } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Modal } from '@/components/ui/modal'

type Settings = { version: number; language: 'en' | 'ru' | 'de' | 'es' | 'zh-CN'; max_concurrent: number; schedule_enabled: boolean; schedule_time: string; timezone: string; connect_timeout: number; run_timeout: number; retries: number; updated_by: string; updated_at: string }
type Security = { mode: 'file' | 'manual'; active_mode: 'file' | 'manual'; state: 'locked' | 'unlocked'; master_key_file: string; restart_required: boolean; file_source_present: boolean }
type Storage = { database_path: string; data_root: string; connected: boolean; database_status: string; snapshot_status: string; database_error?: string; snapshot_error?: string; restart_required: boolean; remote_enabled: boolean; remote_url: string; remote_branch: string; remote_auth: 'ssh_key' | 'ssh_password' | 'http'; remote_username: string; remote_secret_set: boolean; remote_insecure_skip_tls: boolean; remote_status: string; remote_error?: string; remote_synced_at?: string }
type NumberKey = 'max_concurrent' | 'connect_timeout' | 'run_timeout' | 'retries'
type BackupKind = 'sqlite' | 'git'
type StorageMismatchReport = { devices_without_git: string[]; git_without_devices: string[] }

function savedRestoreReport(): StorageMismatchReport | null {
  try {
    const value = sessionStorage.getItem('netconfig.restoreReport')
    return value ? JSON.parse(value) as StorageMismatchReport : null
  } catch {
    return null
  }
}

function Field({ label, description, children }: { label: string; description: string; children: ReactNode }) {
  return <label className="flex flex-col text-sm font-medium text-slate-700">
    {label}
    <span className="mt-1 block flex-1 text-xs font-normal leading-4 text-slate-500">{description}</span>
    {children}
  </label>
}

const input = 'mt-2 h-10 w-full rounded-md border bg-white px-3 font-normal outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100 disabled:bg-slate-50 disabled:text-slate-500'

async function responseJSON<T>(response: Response, fallback: string): Promise<T> {
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(body.error || fallback)
  return body as T
}

const restartTimeoutMessage = () => i18next.t('settings.restartTimeout')

function checkRestartDeadline(controller: AbortController, deadline: number) {
  if (controller.signal.aborted || Date.now() >= deadline) throw new Error(restartTimeoutMessage())
}

async function restartDelay(signal: AbortSignal) {
  await new Promise<void>((resolve, reject) => {
    if (signal.aborted) {
      reject(new DOMException('Aborted', 'AbortError'))
      return
    }
    const abort = () => {
      clearTimeout(timer)
      reject(new DOMException('Aborted', 'AbortError'))
    }
    const timer = setTimeout(() => {
      signal.removeEventListener('abort', abort)
      resolve()
    }, 1500)
    signal.addEventListener('abort', abort, { once: true })
  })
}

async function waitForStorage(controller: AbortController, deadline: number) {
  while (Date.now() < deadline) {
    await restartDelay(controller.signal)
    checkRestartDeadline(controller, deadline)
    try {
      const health = await fetch('/healthz', { cache: 'no-store', signal: controller.signal })
      checkRestartDeadline(controller, deadline)
      if (!health.ok) continue
      const response = await fetch('/api/v1/admin/storage', { cache: 'no-store', signal: controller.signal })
      checkRestartDeadline(controller, deadline)
      const current = await responseJSON<Storage>(response, i18next.t('settings.storageCheckFailed'))
      checkRestartDeadline(controller, deadline)
      if (!current.restart_required && current.connected) return current
    } catch {
      checkRestartDeadline(controller, deadline)
    }
  }
  throw new Error(restartTimeoutMessage())
}

export function SettingsPanel() {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<Settings | null>(null)
  const [storage, setStorage] = useState<Storage | null>(null)
  const [security, setSecurity] = useState<Security | null>(null)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [restartConfirm, setRestartConfirm] = useState(false)
  const [restarting, setRestarting] = useState(false)
  const [restartError, setRestartError] = useState('')
  const [saving, setSaving] = useState(false)
  const [backingUp, setBackingUp] = useState<BackupKind | null>(null)
  const [remoteSecret, setRemoteSecret] = useState('')
  const [remoteBusy, setRemoteBusy] = useState('')
  const [restoreFiles, setRestoreFiles] = useState<Record<BackupKind, File | null>>({ sqlite: null, git: null })
  const [restoring, setRestoring] = useState<BackupKind | null>(null)
  const [restoreReport, setRestoreReport] = useState<StorageMismatchReport | null>(savedRestoreReport)
  const restartController = useRef<AbortController | null>(null)
  const restartGeneration = useRef(0)
  const restartLock = useRef(false)

  useEffect(() => {
    Promise.all([fetch('/api/v1/admin/settings'), fetch('/api/v1/admin/storage'), fetch('/api/v1/admin/security')])
      .then(async ([settingsResponse, storageResponse, securityResponse]) => {
        const loadedSettings = await responseJSON<Settings>(settingsResponse, t('settings.loadFailed'))
        const loadedStorage = await responseJSON<Storage>(storageResponse, t('settings.storageLoadFailed'))
        const loadedSecurity = await responseJSON<Security>(securityResponse, t('settings.securityLoadFailed'))
        setSettings(loadedSettings)
        setStorage(loadedStorage)
        setSecurity(loadedSecurity)
      })
      .catch(reason => setError(reason instanceof Error ? reason.message : t('settings.loadFailed')))
  }, [])

  useEffect(() => () => {
    restartGeneration.current += 1
    restartController.current?.abort()
    restartController.current = null
    restartLock.current = false
  }, [])

  const save = async (event: FormEvent) => {
    event.preventDefault()
    if (!settings || !storage || !security) return
    setSaving(true); setError(''); setMessage('')
    try {
      const settingsResponse = await fetch('/api/v1/admin/settings', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(settings) })
      const savedSettings = await responseJSON<Settings>(settingsResponse, t('settings.collectionSaveFailed'))
      setSettings(savedSettings)
      const storageResponse = await fetch('/api/v1/admin/storage', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ database_path: storage.database_path, data_root: storage.data_root, remote_enabled: storage.remote_enabled, remote_url: storage.remote_url, remote_branch: storage.remote_branch || 'main', remote_auth: storage.remote_auth || 'ssh_key', remote_username: storage.remote_username, remote_insecure_skip_tls: storage.remote_insecure_skip_tls, remote_secret: remoteSecret }) })
      const savedStorage = await responseJSON<Storage>(storageResponse, t('settings.storageSaveFailed'))
      setStorage(savedStorage)
      const securityResponse = await fetch('/api/v1/admin/security', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ mode: security.mode, master_key_file: security.master_key_file }) })
      const savedSecurity = await responseJSON<Security>(securityResponse, t('settings.securitySaveFailed'))
      setSecurity(savedSecurity)
      await i18next.changeLanguage(savedSettings.language)
      document.documentElement.lang = savedSettings.language
      setRemoteSecret('')
      setMessage(savedSecurity.restart_required ? t('settings.securityRestartRequired') : savedStorage.restart_required ? t('settings.restartRequiredMessage') : t('settings.saved'))
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : t('settings.saveFailed'))
    } finally {
      setSaving(false)
    }
  }

  const restartStorage = async () => {
    if (restartLock.current) return
    restartLock.current = true
    const controller = new AbortController()
    const generation = ++restartGeneration.current
    const deadline = Date.now() + 60_000
    const timeout = setTimeout(() => controller.abort(), 60_000)
    restartController.current = controller
    setRestartConfirm(false); setRestarting(true); setRestartError(''); setMessage('')
    try {
      const response = await fetch('/api/v1/admin/storage/restart', { method: 'POST', signal: controller.signal })
      checkRestartDeadline(controller, deadline)
      await responseJSON<unknown>(response, t('settings.restartFailed'))
      checkRestartDeadline(controller, deadline)
      const current = await waitForStorage(controller, deadline)
      checkRestartDeadline(controller, deadline)
      if (generation === restartGeneration.current) {
        setStorage(current)
        setMessage(t('settings.storageReady'))
      }
    } catch (reason) {
      if (generation === restartGeneration.current) {
        setRestartError(controller.signal.aborted ? restartTimeoutMessage() : reason instanceof Error ? reason.message : t('settings.restartFailed'))
      }
    } finally {
      clearTimeout(timeout)
      if (generation === restartGeneration.current) {
        restartController.current = null
        restartLock.current = false
        setRestarting(false)
      }
    }
  }

  const backup = async (kind: BackupKind) => {
    setBackingUp(kind); setError(''); setMessage('')
    try {
      const response = await fetch(`/api/v1/admin/storage/backup/${kind}`, { method: 'POST' })
      if (!response.ok) {
        const body = await response.json().catch(() => ({}))
        throw new Error(body.error || t('settings.backupFailed'))
      }
      const url = URL.createObjectURL(await response.blob())
      const link = document.createElement('a')
      const disposition = response.headers.get('Content-Disposition') || ''
      link.href = url
      link.download = disposition.match(/filename="([^"]+)"/)?.[1] || `netconfig-${kind}-backup.tar.gz`
      link.click()
      URL.revokeObjectURL(url)
      setMessage(t('settings.backupDone', { kind: kind.toUpperCase() }))
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : t('settings.backupFailed'))
    } finally {
      setBackingUp(null)
    }
  }

  const remoteAction = async (action: 'check' | 'push') => {
    setRemoteBusy(action); setError(''); setMessage('')
    try {
      const response = await fetch(`/api/v1/admin/storage/remote/${action}`, { method: 'POST' })
      const result = await responseJSON<Storage>(response, action === 'check' ? t('settings.remoteCheckFailed') : t('settings.pushFailed'))
      setStorage(result); setMessage(action === 'check' ? t('settings.remoteConnected') : t('settings.pushed'))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('settings.remoteFailed')) } finally { setRemoteBusy('') }
  }

  const restore = async (kind: BackupKind) => {
    const file = restoreFiles[kind]
    const component = kind === 'git' ? 'Git' : 'SQLite'
    if (!file || !window.confirm(t('settings.restoreConfirm', { kind: component }))) return
    setRestoring(kind); setError(''); setMessage('')
    try {
      const body = new FormData(); body.append('backup', file)
      const response = await fetch(`/api/v1/admin/storage/restore/${kind}`, { method: 'POST', body })
      const result = await responseJSON<{ report: StorageMismatchReport }>(response, t('settings.restoreFailed'))
      setRestoreReport(result.report)
      sessionStorage.setItem('netconfig.restoreReport', JSON.stringify(result.report))
      setMessage(t('settings.restored', { kind: component }))
      setRestoreFiles(current => ({ ...current, [kind]: null }))
    } catch (reason) { setError(reason instanceof Error ? reason.message : t('settings.restoreFailed')) } finally { setRestoring(null) }
  }

  if (!settings || !storage || !security) return error ? <div role="alert" className="mt-5 rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</div> : <div className="p-12 text-center"><LoaderCircle className="mx-auto animate-spin text-blue-600" /></div>

  const number = (key: NumberKey, label: string, description: string, min: number, max: number) => <Field label={label} description={description}>
    <input type="number" required min={min} max={max} value={settings[key]} onChange={event => setSettings({ ...settings, [key]: Number(event.target.value) })} className={input} />
  </Field>

  return <div>
    {message && <div className="mt-5 rounded-md bg-emerald-50 p-3 text-sm text-emerald-700">{message}</div>}
    {error && <div role="alert" className="mt-5 rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</div>}

    <form onSubmit={save}>
      <Card className="mt-6 shadow-none"><CardContent className="p-6">
        <h2 className="font-medium">{t('settings.execution')}</h2>
        <p className="mt-1 text-sm text-slate-500">{t('settings.executionDescription')}</p>
          <Field label={t('settings.language')} description={t('settings.languageHelp')}><select value={settings.language} onChange={event => setSettings({ ...settings, language: event.target.value as Settings['language'] })} className={input}><option value="en">English</option><option value="ru">Русский</option><option value="de">Deutsch</option><option value="es">Español</option><option value="zh-CN">简体中文</option></select></Field>
        <div className="mt-5 grid gap-x-5 gap-y-4 sm:grid-cols-2 xl:grid-cols-4">
          {number('max_concurrent', t('settings.concurrency'), t('settings.concurrencyHelp'), 1, 100)}
          {number('connect_timeout', t('settings.connectTimeout'), t('settings.connectTimeoutHelp'), 1, 300)}
          {number('run_timeout', t('settings.runTimeout'), t('settings.runTimeoutHelp'), 30, 3600)}
          {number('retries', t('settings.retries'), t('settings.retriesHelp'), 0, 5)}
        </div>
      </CardContent></Card>

      <Card className="mt-5 shadow-none"><CardContent className="p-6">
        <h2 className="font-medium">{t('settings.schedule')}</h2>
        <p className="mt-1 text-sm text-slate-500">{t('settings.scheduleDescription')}</p>
        <div className="mt-5 grid gap-x-5 gap-y-4 sm:grid-cols-2 xl:grid-cols-3">
          <div className="flex flex-col text-sm font-medium text-slate-700">{t('settings.automatic')}
            <p className="mt-1 flex-1 text-xs font-normal leading-4 text-slate-500">{t('settings.automaticHelp')}</p>
            <label className="mt-2 flex h-10 items-center gap-2 rounded-md border bg-white px-3 font-normal"><input type="checkbox" checked={settings.schedule_enabled} onChange={event => setSettings({ ...settings, schedule_enabled: event.target.checked })} className="size-4 accent-blue-600" />{t('settings.scheduleEnabled')}</label>
          </div>
          <Field label={t('settings.time')} description={t('settings.timeHelp')}>
            <input type="time" required disabled={!settings.schedule_enabled} value={settings.schedule_time} onChange={event => setSettings({ ...settings, schedule_time: event.target.value })} className={input} />
          </Field>
          <Field label={t('settings.timezone')} description={t('settings.timezoneHelp')}>
            <input required disabled={!settings.schedule_enabled} value={settings.timezone} onChange={event => setSettings({ ...settings, timezone: event.target.value })} placeholder="Europe/Moscow" className={input} />
          </Field>
        </div>
      </CardContent></Card>

      <Card className="mt-5 shadow-none"><CardContent className="p-6">
        <h2 className="font-medium">{t('settings.security')}</h2>
        <p className="mt-1 text-sm text-slate-500">{t('settings.securityDescription')}</p>
        <p className="mt-3 text-xs text-slate-500">{t('settings.activeSecurityMode', { mode: security.active_mode, state: security.state })}</p>
        <div className="mt-5 grid gap-5 xl:grid-cols-2">
          <Field label={t('settings.masterKeyMode')} description={t('settings.masterKeyModeHelp')}><select value={security.mode} onChange={event => setSecurity({ ...security, mode: event.target.value as Security['mode'] })} className={input}><option value="file">{t('settings.keyModeFile')}</option><option value="manual">{t('settings.keyModeManual')}</option></select></Field>
          {security.mode === 'file' && <Field label={t('settings.masterKeyFile')} description={t('settings.masterKeyFileHelp')}><input required value={security.master_key_file} onChange={event => setSecurity({ ...security, master_key_file: event.target.value })} placeholder="/run/secrets/netconfig_master_key" className={`${input} font-mono text-xs`} /></Field>}
        </div>
        {security.active_mode === 'manual' && security.file_source_present && <p className="mt-4 rounded-md bg-amber-50 p-3 text-sm text-amber-800">{t('settings.manualFileWarning')}</p>}
        {security.restart_required && <p className="mt-4 rounded-md bg-amber-50 p-3 text-sm text-amber-800">{t('settings.securityRestartRequired')}</p>}
      </CardContent></Card>

      <Card className="mt-5 shadow-none"><CardContent className="p-6">
        <h2 className="font-medium">{t('settings.storage')}</h2>
        <p className="mt-1 text-sm text-slate-500">{t('settings.storageDescription')}</p>
        <div className="mt-5 grid gap-5 xl:grid-cols-2">
          <Field label={t('settings.databasePath')} description={t('settings.databasePathHelp')}>
            <div className="relative"><Database className="pointer-events-none absolute left-3 top-5 size-4 text-slate-400" /><input required value={storage.database_path} onChange={event => setStorage({ ...storage, database_path: event.target.value })} className={`${input} pl-9 font-mono text-xs`} /></div>
          </Field>
          <Field label={t('settings.dataRoot')} description={t('settings.dataRootHelp')}>
            <div className="relative"><GitBranch className="pointer-events-none absolute left-3 top-5 size-4 text-slate-400" /><input required value={storage.data_root} onChange={event => setStorage({ ...storage, data_root: event.target.value })} className={`${input} pl-9 font-mono text-xs`} /></div>
          </Field>
        </div>
        <div className="mt-6 border-t pt-5">
          <label className="flex items-center gap-2 text-sm font-medium"><input type="checkbox" checked={storage.remote_enabled} onChange={event => setStorage({ ...storage, remote_enabled: event.target.checked })} className="size-4 accent-blue-600" />{t('settings.remoteEnabled')}</label>
          <p className="mt-1 text-xs text-slate-500">{t('settings.remoteHelp')}</p>
          <div className="mt-4 grid gap-4 sm:grid-cols-2">
            <Field label={t('settings.repositoryURL')} description={t('settings.repositoryURLHelp')}><input disabled={!storage.remote_enabled} value={storage.remote_url} onChange={event => setStorage({ ...storage, remote_url: event.target.value })} placeholder="ssh://git@example.com/netconfig/snapshots.git" className={`${input} font-mono text-xs`} /></Field>
            <Field label={t('settings.branch')} description={t('settings.branchHelp')}><input disabled={!storage.remote_enabled} value={storage.remote_branch || 'main'} onChange={event => setStorage({ ...storage, remote_branch: event.target.value })} className={input} /></Field>
            <Field label={t('settings.authentication')} description={t('settings.authenticationHelp')}><select disabled={!storage.remote_enabled} value={storage.remote_auth || 'ssh_key'} onChange={event => setStorage({ ...storage, remote_auth: event.target.value as Storage['remote_auth'] })} className={input}><option value="ssh_key">{t('settings.sshKey')}</option><option value="ssh_password">{t('settings.sshPassword')}</option><option value="http">HTTP / token</option></select></Field>
            <Field label={t('settings.username')} description={t('settings.usernameHelp')}><input disabled={!storage.remote_enabled} value={storage.remote_username} onChange={event => setStorage({ ...storage, remote_username: event.target.value })} className={input} /></Field>
          </div>
          {storage.remote_url.startsWith('https://') && <label className="mt-4 flex items-start gap-2 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm font-medium text-amber-900"><input type="checkbox" disabled={!storage.remote_enabled} checked={storage.remote_insecure_skip_tls} onChange={event => setStorage({ ...storage, remote_insecure_skip_tls: event.target.checked })} className="mt-0.5 size-4 accent-blue-600" /><span>{t('settings.insecureTLS')}<span className="mt-1 block text-xs font-normal text-amber-800">{t('settings.insecureTLSHelp')}</span></span></label>}
          <Field label={storage.remote_auth === 'ssh_key' || !storage.remote_auth ? t('settings.privateKey') : t('settings.passwordToken')} description={storage.remote_secret_set ? t('settings.secretSet') : t('settings.secretHelp')}><textarea disabled={!storage.remote_enabled} value={remoteSecret} onChange={event => setRemoteSecret(event.target.value)} rows={storage.remote_auth === 'ssh_key' || !storage.remote_auth ? 4 : 1} className="mt-2 w-full rounded-md border bg-white px-3 py-2 font-mono text-xs font-normal outline-none focus:border-blue-500" /></Field>
          <div className="mt-4 flex flex-wrap items-center gap-3">
            <Button type="button" variant="outline" disabled={!storage.remote_enabled || !!remoteBusy} onClick={() => remoteAction('check')}>{remoteBusy === 'check' ? <LoaderCircle className="animate-spin" /> : <Cloud />}{t('settings.checkConnection')}</Button>
            <Button type="button" variant="outline" disabled={!storage.remote_enabled || !!remoteBusy} onClick={() => remoteAction('push')}>{remoteBusy === 'push' ? <LoaderCircle className="animate-spin" /> : <RefreshCw />}{t('settings.pushNow')}</Button>
            {storage.remote_status && <span className={`text-xs ${storage.remote_error ? 'text-red-700' : 'text-slate-500'}`}>{storage.remote_error || (storage.remote_status === 'success' ? t('settings.lastSyncSuccess') : storage.remote_status)}</span>}
          </div>
        </div>
        <div className="mt-6 grid gap-4 border-t pt-5 lg:grid-cols-2">
          {(['sqlite', 'git'] as BackupKind[]).map(kind => <section key={kind} data-backup-card className="rounded-lg border bg-slate-50/60 p-4">
            <h3 className="text-sm font-medium">{t(`settings.${kind}BackupTitle`)}</h3>
            <p className="mt-1 min-h-10 text-xs leading-5 text-slate-500">{t(`settings.${kind}BackupHelp`)}</p>
            <Button type="button" variant="outline" className="mt-3" onClick={() => backup(kind)} disabled={!!backingUp || !!restoring || !storage.connected}>
              {backingUp === kind ? <LoaderCircle className="animate-spin" /> : <Download />}{backingUp === kind ? t('settings.creatingBackup') : t(`settings.download${kind === 'git' ? 'Git' : 'SQLite'}`)}
            </Button>
            <div className="mt-4 flex flex-wrap items-center gap-2 border-t pt-4">
              <label className="flex h-9 min-w-0 cursor-pointer items-center rounded-md border bg-white px-3 text-sm hover:bg-slate-50"><Upload className="mr-2 size-4 shrink-0" /><span className="max-w-48 truncate">{restoreFiles[kind]?.name || t('settings.chooseBackup')}</span><input type="file" accept=".tar.gz,.tgz" className="hidden" onChange={event => setRestoreFiles(current => ({ ...current, [kind]: event.target.files?.[0] || null }))} /></label>
              <Button type="button" variant="outline" className="border-red-200 text-red-700 hover:bg-red-50" disabled={!restoreFiles[kind] || !!restoring || !!backingUp} onClick={() => restore(kind)}>{restoring === kind && <LoaderCircle className="animate-spin" />}{t(`settings.restore${kind === 'git' ? 'Git' : 'SQLite'}`)}</Button>
            </div>
            <p className="mt-2 text-xs leading-5 text-slate-500">{t('settings.restoreHelp')}</p>
          </section>)}
        </div>
        {restoreReport && <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
          <h3 className="font-medium">{t('settings.restoreReportTitle')}</h3>
          <p className="mt-1 text-xs">{t('settings.restoreReportHelp')}</p>
          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            <div><span className="text-xs font-medium">{t('settings.devicesWithoutGit')}</span><p className="mt-1 break-all font-mono text-xs">{restoreReport.devices_without_git.length ? restoreReport.devices_without_git.join(', ') : t('settings.noMismatches')}</p></div>
            <div><span className="text-xs font-medium">{t('settings.gitWithoutDevices')}</span><p className="mt-1 break-all font-mono text-xs">{restoreReport.git_without_devices.length ? restoreReport.git_without_devices.join(', ') : t('settings.noMismatches')}</p></div>
          </div>
        </div>}
        {storage.restart_required && <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 p-4">
          <p className="text-sm font-medium text-amber-800">{t('settings.pathsPending')}</p>
          <p className="mt-1 text-sm text-amber-700">{t('settings.pathsPendingHelp')}</p>
          <Button type="button" className="mt-3" disabled={restarting} onClick={() => setRestartConfirm(true)}>
            {restarting && <LoaderCircle className="animate-spin" />}{t('settings.restartApply')}
          </Button>
        </div>}
        {restartError && <p role="alert" className="mt-3 rounded-md bg-red-50 p-3 text-sm text-red-700">{restartError}</p>}
      </CardContent></Card>

      <div className="mt-5 flex justify-end rounded-xl border bg-white px-6 py-4">
        <Button disabled={saving}>{saving ? <LoaderCircle className="animate-spin" /> : <Save />}{t('common.save')}</Button>
      </div>
    </form>
    {restartConfirm && <Modal
      title={t('settings.restartTitle')}
      description={t('settings.restartDescription')}
      onClose={() => setRestartConfirm(false)}
      footer={<div className="flex justify-end gap-2">
        <Button type="button" variant="outline" onClick={() => setRestartConfirm(false)}>{t('settings.cancel')}</Button>
        <Button type="button" disabled={restarting} onClick={restartStorage}>{t('settings.confirmRestart')}</Button>
      </div>}
    >
      <p className="p-5 text-sm text-slate-600">{t('settings.restartWarning')}</p>
    </Modal>}
  </div>
}
