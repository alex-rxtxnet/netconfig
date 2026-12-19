// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { SettingsPanel } from './settings-panel'

const initial = { version: 3, language: 'ru', max_concurrent: 10, schedule_enabled: false, schedule_time: '04:10', timezone: 'Europe/Moscow', connect_timeout: 20, run_timeout: 600, retries: 1, updated_by: 'admin', updated_at: '' }
const initialSecurity = { mode: 'manual', active_mode: 'manual', state: 'unlocked', master_key_file: '', restart_required: false, file_source_present: false }
const initialStorage = { database_path: '/root/netconfig/netconfig.db', data_root: '/root/netconfig/data', connected: true, database_status: 'connected', snapshot_status: 'connected', restart_required: false, remote_enabled: true, remote_url: 'https://git.example.test/repo.git', remote_branch: 'main', remote_auth: 'http', remote_username: 'netconfig', remote_secret_set: true, remote_insecure_skip_tls: false }
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })

afterEach(() => { vi.useRealTimers(); cleanup(); vi.unstubAllGlobals(); vi.restoreAllMocks(); sessionStorage.clear() })

it('saves collection and storage settings and explains the global schedule', async () => {
  let saved: Record<string, unknown> = {}
  let savedStorage: Record<string, unknown> = {}
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage') {
      if (init?.method === 'PUT') {
        savedStorage = JSON.parse(String(init.body))
        return json({ ...savedStorage, connected: true, database_status: 'connected', snapshot_status: 'connected', restart_required: true })
      }
      return json(initialStorage)
    }
    if (url === '/api/v1/admin/security') {
      if (init?.method === 'PUT') return json({ ...initialSecurity, ...JSON.parse(String(init.body)) })
      return json(initialSecurity)
    }
    if (init?.method === 'PUT') {
      saved = JSON.parse(String(init.body))
      return json({ ...saved, version: 4 })
    }
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))
  render(<SettingsPanel />)
  expect(await screen.findByText(/опрос конфигураций всех активных устройств/i)).toBeTruthy()
  expect(screen.getByRole('heading', { name: 'Хранилище' })).toBeTruthy()
  expect(screen.queryByText('Хранилище подключено')).toBeNull()
  expect(screen.getByText('Отправлять новые снимки в удалённый Git')).toBeTruthy()
  expect(screen.getByDisplayValue(initialStorage.database_path)).toBeTruthy()
  expect(screen.getByDisplayValue(initialStorage.data_root)).toBeTruthy()
  await userEvent.clear(screen.getByRole('spinbutton', { name: /Параллельных устройств/ }))
  await userEvent.type(screen.getByRole('spinbutton', { name: /Параллельных устройств/ }), '12')
  await userEvent.clear(screen.getByRole('spinbutton', { name: /Подключение, секунд/ }))
  await userEvent.type(screen.getByRole('spinbutton', { name: /Подключение, секунд/ }), '25')
  await userEvent.clear(screen.getByRole('spinbutton', { name: /Весь запуск, секунд/ }))
  await userEvent.type(screen.getByRole('spinbutton', { name: /Весь запуск, секунд/ }), '650')
  await userEvent.clear(screen.getByRole('spinbutton', { name: /Повторных попыток/ }))
  await userEvent.type(screen.getByRole('spinbutton', { name: /Повторных попыток/ }), '2')
  await userEvent.click(screen.getByRole('checkbox', { name: /Опрашивать по расписанию/ }))
  const time = screen.getByLabelText(/^Время/)
  await userEvent.clear(time)
  await userEvent.type(time, '05:20')
  const timezone = screen.getByLabelText(/^Часовой пояс/)
  await userEvent.clear(timezone)
  await userEvent.type(timezone, 'UTC')
  const dataRoot = screen.getByLabelText(/^Каталог снимков Git/)
  await userEvent.clear(dataRoot)
  await userEvent.type(dataRoot, '/srv/netconfig/snapshots')
  await userEvent.click(screen.getByRole('checkbox', { name: /Не проверять TLS-сертификат/ }))
  await userEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  expect(await screen.findByText('Настройки сохранены. Перезапустите netconfigd для применения новых параметров хранилища.')).toBeTruthy()
  expect(saved).toMatchObject({ max_concurrent: 12, connect_timeout: 25, run_timeout: 650, retries: 2, schedule_enabled: true, schedule_time: '05:20', timezone: 'UTC' })
  expect(savedStorage).toMatchObject({ database_path: initialStorage.database_path, data_root: '/srv/netconfig/snapshots' })
})

it('shows only the save action without settings metadata', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => json(String(input) === '/api/v1/admin/storage' ? initialStorage : String(input) === '/api/v1/admin/security' ? initialSecurity : initial)))
  render(<SettingsPanel />)
  expect(await screen.findByRole('button', { name: 'Сохранить' })).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Отменить изменения' })).toBeNull()
  expect(screen.queryByText(/Версия настроек:/)).toBeNull()
})

it('creates independent SQLite and Git backups', async () => {
  const calls: string[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url.startsWith('/api/v1/admin/storage/backup/')) {
      calls.push(url)
      expect(init?.method).toBe('POST')
      return new Response('backup', { status: 200, headers: { 'Content-Disposition': 'attachment; filename="netconfig-test.tar.gz"' } })
    }
    if (url === '/api/v1/admin/storage') return json(initialStorage)
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))
  const createObjectURL = vi.fn(() => 'blob:netconfig-backup')
  const revokeObjectURL = vi.fn()
  vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL }))
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  render(<SettingsPanel />)
  await userEvent.click(await screen.findByRole('button', { name: 'Скачать backup SQLite' }))
  await userEvent.click(screen.getByRole('button', { name: 'Скачать backup Git' }))
  expect(calls).toEqual(['/api/v1/admin/storage/backup/sqlite', '/api/v1/admin/storage/backup/git'])
  expect(screen.queryByRole('button', { name: 'Создать и скачать backup' })).toBeNull()
  expect(createObjectURL).toHaveBeenCalledTimes(2)
  expect(revokeObjectURL).toHaveBeenCalledTimes(2)
})

it('confirms the selected restore component and warns about missing safety copy', async () => {
  const calls: string[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    calls.push(url)
    if (url === '/api/v1/admin/storage') return json(initialStorage)
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))
  vi.spyOn(window, 'confirm').mockImplementation(message => {
    expect(message).toContain('Git')
    expect(message).toContain('safety-копия не создаётся')
    return false
  })
  const { container } = render(<SettingsPanel />)
  const input = (await screen.findByText('История снимков (Git)')).closest('[data-backup-card]')?.querySelector('input[type=file]') as HTMLInputElement
  const file = new File(['backup'], 'git.tar.gz')
  fireEvent.change(input, { target: { files: [file] } })
  await userEvent.click(screen.getByRole('button', { name: 'Восстановить Git' }))
  expect(calls.some(url => url.includes('/restore/'))).toBe(false)
  expect(container.textContent).not.toContain('Safety-копия:')
})

it('renders and persists the storage mismatch report after restore', async () => {
  const report = { devices_without_git: ['database-only'], git_without_devices: ['git-only'] }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restore/git') return json({ report })
    if (url === '/api/v1/admin/storage') return json(initialStorage)
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  render(<SettingsPanel />)
  const input = (await screen.findByText('История снимков (Git)')).closest('[data-backup-card]')?.querySelector('input[type=file]') as HTMLInputElement
  fireEvent.change(input, { target: { files: [new File(['backup'], 'git.tar.gz')] } })
  await userEvent.click(screen.getByRole('button', { name: 'Восстановить Git' }))
  expect(await screen.findByText('database-only')).toBeTruthy()
  expect(screen.getByText('git-only')).toBeTruthy()
  expect(JSON.parse(sessionStorage.getItem('netconfig.restoreReport') || 'null')).toEqual(report)
})

it('confirms restart and waits for storage to recover', async () => {
  const restartingStorage = { ...initialStorage, restart_required: true }
  let healthChecks = 0
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restart') return new Response(null, { status: 202 })
    if (url === '/healthz') {
      healthChecks += 1
      if (healthChecks === 1) throw new TypeError('fetch failed')
      return new Response(null, { status: 200 })
    }
    if (url === '/api/v1/admin/storage') return json(healthChecks >= 2 ? initialStorage : restartingStorage)
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))

  render(<SettingsPanel />)
  await screen.findByText(/Пути сохранены, но ещё не применены/i)
  vi.useFakeTimers()
  fireEvent.click(screen.getByRole('button', { name: 'Перезапустить и применить' }))
  expect(screen.getByText(/Активные опросы будут прерваны/i)).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: 'Подтвердить перезапуск' }))

  expect(fetch).toHaveBeenCalledWith('/api/v1/admin/storage/restart', expect.objectContaining({ method: 'POST' }))
  expect(screen.getByRole('button', { name: 'Перезапустить и применить' })).toHaveProperty('disabled', true)
  await act(async () => { await vi.advanceTimersByTimeAsync(3000) })
  expect(screen.getByText(/Хранилище доступно, новые пути применены/i)).toBeTruthy()
  expect(healthChecks).toBe(2)
})

it('shows a timeout error when storage does not recover within 60 seconds', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restart') return new Response(null, { status: 202 })
    if (url === '/healthz') throw new TypeError('fetch failed')
    if (url === '/api/v1/admin/storage') return json({ ...initialStorage, restart_required: true })
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))

  render(<SettingsPanel />)
  await screen.findByText(/Пути сохранены, но ещё не применены/i)
  vi.useFakeTimers()
  fireEvent.click(screen.getByRole('button', { name: 'Перезапустить и применить' }))
  fireEvent.click(screen.getByRole('button', { name: 'Подтвердить перезапуск' }))
  await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })

  expect(screen.getByText(/Служба не ответила после перезапуска/i)).toBeTruthy()
  expect(screen.queryByText(/Хранилище доступно, новые пути применены/i)).toBeNull()
  expect(screen.getByRole('button', { name: 'Перезапустить и применить' })).toHaveProperty('disabled', false)
})

it('aborts a hanging health check at the 60 second deadline and clears timers', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restart') return new Response(null, { status: 202 })
    if (url === '/healthz') return new Promise<Response>((_, reject) => {
      init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true })
    })
    if (url === '/api/v1/admin/storage') return json({ ...initialStorage, restart_required: true })
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))

  render(<SettingsPanel />)
  await screen.findByText(/Пути сохранены, но ещё не применены/i)
  vi.useFakeTimers()
  fireEvent.click(screen.getByRole('button', { name: 'Перезапустить и применить' }))
  fireEvent.click(screen.getByRole('button', { name: 'Подтвердить перезапуск' }))
  await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })

  expect(screen.getByText(/Служба не ответила после перезапуска/i)).toBeTruthy()
  expect(vi.getTimerCount()).toBe(0)
})

it('aborts the active request and leaves no timers on unmount', async () => {
  let healthSignal: AbortSignal | null | undefined
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restart') return new Response(null, { status: 202 })
    if (url === '/healthz') {
      healthSignal = init?.signal
      return new Promise<Response>((_, reject) => {
        init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true })
      })
    }
    if (url === '/api/v1/admin/storage') return json({ ...initialStorage, restart_required: true })
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))

  const view = render(<SettingsPanel />)
  await screen.findByText(/Пути сохранены, но ещё не применены/i)
  vi.useFakeTimers()
  fireEvent.click(screen.getByRole('button', { name: 'Перезапустить и применить' }))
  fireEvent.click(screen.getByRole('button', { name: 'Подтвердить перезапуск' }))
  await act(async () => { await vi.advanceTimersByTimeAsync(1500) })
  await act(async () => { view.unmount() })

  expect(healthSignal?.aborted).toBe(true)
  expect(vi.getTimerCount()).toBe(0)
})

it('uses a synchronous lock to prevent duplicate restart POSTs', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/admin/storage/restart') return new Response(null, { status: 202 })
    if (url === '/healthz') throw new TypeError('fetch failed')
    if (url === '/api/v1/admin/storage') return json({ ...initialStorage, restart_required: true })
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))

  render(<SettingsPanel />)
  await screen.findByText(/Пути сохранены, но ещё не применены/i)
  vi.useFakeTimers()
  fireEvent.click(screen.getByRole('button', { name: 'Перезапустить и применить' }))
  const confirm = screen.getByRole('button', { name: 'Подтвердить перезапуск' })
  act(() => {
    fireEvent.click(confirm)
    fireEvent.click(confirm)
  })

  const restartCalls = vi.mocked(fetch).mock.calls.filter(([input]) => String(input) === '/api/v1/admin/storage/restart')
  expect(restartCalls).toHaveLength(1)
  await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })
})

it('saves the system language and applies it immediately', async () => {
  let saved: Record<string, unknown> = {}
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input) === '/api/v1/admin/storage') return json(init?.method === 'PUT' ? { ...initialStorage, ...JSON.parse(String(init.body)) } : initialStorage)
    if (String(input) === '/api/v1/admin/security') return json(init?.method === 'PUT' ? { ...initialSecurity, ...JSON.parse(String(init.body)) } : initialSecurity)
    if (init?.method === 'PUT') { saved = JSON.parse(String(init.body)); return json(saved) }
    return json(String(input) === '/api/v1/admin/security' ? initialSecurity : initial)
  }))
  render(<SettingsPanel />)
  const language = await screen.findByLabelText(/^Язык интерфейса/)
  await userEvent.selectOptions(language, 'en')
  await userEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  expect(saved.language).toBe('en')
  expect((await import('../lib/i18n')).default.language).toBe('en')
})


it('saves the master key mode for the next restart without exposing key material', async () => {
  let savedSecurity: Record<string, unknown> = {}
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/security') {
      if (init?.method === 'PUT') {
        savedSecurity = JSON.parse(String(init.body))
        return json({ ...initialSecurity, ...savedSecurity, restart_required: true })
      }
      return json(initialSecurity)
    }
    if (url === '/api/v1/admin/storage') return json(initialStorage)
    return json(initial)
  }))
  const { container } = render(<SettingsPanel />)
  expect(await screen.findByRole('heading', { name: 'Безопасность' })).toBeTruthy()
  expect(container.textContent).not.toContain('key_check')
  await userEvent.selectOptions(screen.getByLabelText(/^Способ получения основного ключа/), 'file')
  await userEvent.type(screen.getByLabelText(/^Путь к файлу основного ключа/), '/run/secrets/netconfig_master_key')
  await userEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  expect(savedSecurity).toEqual({ mode: 'file', master_key_file: '/run/secrets/netconfig_master_key' })
  expect((await screen.findAllByText(/режим безопасности.*перезапуск/i)).length).toBeGreaterThan(0)
})
