// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import App from './App'
import { initI18n } from './lib/i18n'
import { readFileSync } from 'node:fs'

beforeEach(async () => { await initI18n('ru') })
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function mockDeviceRuns(runs: object[]) {
  const device = { id: 'sw1', hostname: 'Switch 1', address: '192.0.2.1', vendor: 'MikroTik', model: 'CHR', profile_name: 'mikrotik' }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    if (url === '/version.txt') return new Response('', { status: 404 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : url.startsWith('/api/v1/devices?') ? { items: [device], total: 1, page: 1, page_size: 9, vendors: ['MikroTik'] }
      : url === '/api/v1/devices/sw1/runs' ? runs
      : []
    return new Response(JSON.stringify(body), { status: 200 })
  }))
}

it('paginates compact device run history without exposing run IDs', async () => {
  const runs = Array.from({ length: 8 }, (_, index) => ({ id: `run-${index + 1}`, device_id: 'sw1', status: 'unchanged', results: [], started_at: `2026-11-${String(index + 1).padStart(2, '0')}T12:00:00Z`, finished_at: `2026-11-${String(index + 1).padStart(2, '0')}T12:00:01Z` }))
  mockDeviceRuns(runs)
  const { container } = render(<App />)
  await userEvent.click(await screen.findByText('Switch 1'))
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-1"]')).not.toBeNull())
  expect(screen.queryByText('run-1')).toBeNull()
  expect(screen.getAllByText('Данные получены')).toHaveLength(7)
  expect(screen.queryByText('Не изменилась')).toBeNull()
  expect(screen.queryByText('Без изменений')).toBeNull()
  expect(screen.getByRole('region', { name: 'Легенда результатов опроса' })).toBeTruthy()
  expect(screen.queryByText('Данные получены, есть изменения — сохранены новые данные')).toBeNull()
  expect(screen.getByText('Данные получены не полностью — не все команды выполнены')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Что означают статусы?' })).toBeNull()
  expect(screen.queryByRole('button', { name: 'Обновить' })).toBeNull()
  expect(container.querySelector('button[data-run-id="run-8"]')).toBeNull()
  await userEvent.click(screen.getByRole('button', { name: 'Следующая страница' }))
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-8"]')).not.toBeNull())
  expect(container.querySelector('button[data-run-id="run-1"]')).toBeNull()
  await userEvent.click(screen.getByRole('button', { name: 'Предыдущая страница' }))
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-1"]')).not.toBeNull())
})

it('shows polling progress instead of an empty finish date', async () => {
  mockDeviceRuns([{ id: 'run-active', device_id: 'sw1', status: 'running', results: [], started_at: '2026-11-22T12:00:00Z', finished_at: '0001-01-01T00:00:00Z' }])
  const { container } = render(<App />)
  await userEvent.click(await screen.findByText('Switch 1'))
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-active"]')).not.toBeNull())
  expect(screen.queryByText('run-active')).toBeNull()
  const label = screen.getByText('Последний опрос')
  expect(label.parentElement?.textContent).toContain('Опрос выполняется')
  expect(label.parentElement?.textContent).not.toContain('—')
})

it('opens global statistics from a separate navigation item', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    if (url === '/version.txt') return new Response('', { status: 404 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : url.startsWith('/api/v1/statistics') ? { devices: 102, runs: 17, changed: 4, healthy: 100, problems: 1, never_polled: 1, daily: [], errors: [], problem_devices: [], updated_at: '2026-11-17T12:00:00Z' }
      : { items: [], total: 0, page: 1, page_size: 9, vendors: [] }
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  render(<App />)
  const statistics = await screen.findByRole('button', { name: 'Статистика' })
  expect(screen.getByText('Версия 0.1.0')).toBeTruthy()
  expect(screen.getAllByText('NetConfig')).toHaveLength(1)
  expect(screen.queryByText('Хранилище подключено')).toBeNull()
  expect(screen.queryByText('SQLite · Git')).toBeNull()
  const navigation = statistics.closest('nav')!
  const labels = Array.from(navigation.querySelectorAll('button')).map(button => button.textContent)
  expect(labels.indexOf('Профили')).toBeLessThan(labels.indexOf('Правила назначения'))
  expect(navigation.lastElementChild).toBe(statistics)
  await userEvent.click(statistics)
  expect(await screen.findByText('102')).toBeTruthy()
  expect(screen.getByRole('heading', { name: 'Статистика' })).toBeTruthy()
})

it('shows the deployed version from the version file', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    if (url === '/version.txt') return new Response('0.1.0+20261122.145500\n', { status: 200 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : { items: [], total: 0, page: 1, page_size: 9, vendors: [] }
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  render(<App />)
  expect(await screen.findByText('Версия 0.1.0+20261122.145500')).toBeTruthy()
})

it('opens devices when a viewer signs in after an administrator', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : url === '/api/v1/auth/login' && init?.method === 'POST' ? { username: 'a.ivanov', role: 'viewer' }
      : url === '/api/v1/devices' ? { items: [], total: 0, page: 1, page_size: 9, vendors: [] }
      : []
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  render(<App />)
  await userEvent.click(await screen.findByRole('button', { name: 'Доступ' }))
  expect(screen.getByRole('heading', { name: 'Управление доступом' })).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Выйти' }))
  await userEvent.type(await screen.findByLabelText('Имя пользователя'), 'a.ivanov')
  await userEvent.type(screen.getByLabelText('Пароль'), '123')
  await userEvent.click(screen.getByRole('button', { name: 'Войти' }))
  expect(await screen.findByRole('heading', { name: 'Сетевые устройства' })).toBeTruthy()
  expect(screen.queryByRole('heading', { name: 'Управление доступом' })).toBeNull()
})


it('shows the failed jump host stage in run history', async () => {
  const device = { id: 'sw1', hostname: 'Switch 1', address: '192.0.2.1', vendor: 'Cisco', model: 'Lab', profile_name: 'cisco' }
  const run = { id: 'run-jump', device_id: 'sw1', status: 'failed', results: [], started_at: '2026-11-16T12:00:00Z', finished_at: '2026-11-16T12:00:01Z', attempts: [{ transport: 'ssh-jump', port: 22, status: 'failed', stage: 'jump_auth', jump_host_id: 'lab-jump', jump_host_name: 'Lab jump', jump_host_address: '192.0.2.20', jump_host_port: 2222, error_code: 'jump_authentication', started_at: '2026-11-16T12:00:00Z', finished_at: '2026-11-16T12:00:01Z' }] }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : url.startsWith('/api/v1/devices?') ? { items: [device], total: 1, page: 1, page_size: 9, vendors: ['Cisco'] }
      : url === '/api/v1/devices/sw1/runs' ? [run]
      : []
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  const { container } = render(<App />)
  await userEvent.click(await screen.findByText('Switch 1'))
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-jump"]')).not.toBeNull())
  expect(screen.queryByText('run-jump')).toBeNull()
  expect(screen.getAllByText('Не удалось получить данные').length).toBeGreaterThan(1)
  expect(screen.queryByText('Неизвестно')).toBeNull()
  await userEvent.click(container.querySelector('button[data-run-id="run-jump"]')!)
  expect(await screen.findByText('Аутентификация jump host')).toBeTruthy()
  expect(screen.getByText(/Lab jump · 192\.0\.2\.20:2222/)).toBeTruthy()
  expect(screen.getAllByText(/SSH через jump host/).length).toBeGreaterThan(0)
})

it('renders English navigation and sign out', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const body = String(input) === '/api/v1/security/status' ? { state: 'unlocked' } : String(input) === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' } : { items: [], total: 0, page: 1, page_size: 9, vendors: [] }
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  render(<App />)
  expect(await screen.findByRole('button', { name: 'Devices' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Logs' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Settings' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Sign out' })).toBeTruthy()
})


it('declares the SVG, ICO and Apple touch favicons', () => {
  const html = readFileSync('index.html', 'utf8')
  expect(html).toContain('<link rel="icon" type="image/svg+xml" href="/favicon.svg" />')
  expect(html).toContain('<link rel="alternate icon" href="/favicon.ico" sizes="16x16 32x32 48x48" />')
  expect(html).toContain('<link rel="apple-touch-icon" href="/apple-touch-icon.png" />')
})


it('opens a problem device from statistics', async () => {
  const device = { id: 'sw1', hostname: 'edge-sw1', address: '192.0.2.1', vendor: 'Cisco', model: 'Lab', profile_name: 'cisco' }
  const run = { id: 'run-failed', device_id: 'sw1', status: 'failed', results: [], started_at: '2026-11-17T10:00:00Z', finished_at: '2026-11-17T10:00:01Z' }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return new Response(JSON.stringify({ state: 'unlocked' }), { status: 200 })
    const body = url === '/api/v1/auth/me' ? { username: 'admin', role: 'admin' }
      : url.startsWith('/api/v1/statistics') ? { devices: 1, runs: 1, changed: 0, healthy: 0, problems: 1, never_polled: 0, daily: [], errors: [{ category: 'connection', count: 1 }], problem_devices: [{ id: 'sw1', hostname: 'edge-sw1', address: '192.0.2.1', status: 'failed', finished_at: '2026-11-17T10:00:01Z' }], updated_at: '2026-11-17T12:00:00Z' }
      : url.startsWith('/api/v1/devices?') ? { items: [device], total: 1, page: 1, page_size: 100, vendors: ['Cisco'] }
      : url === '/api/v1/devices/sw1/runs' ? [run]
      : []
    return new Response(JSON.stringify(body), { status: 200 })
  }))
  const { container } = render(<App />)
  await userEvent.click(await screen.findByRole('button', { name: 'Статистика' }))
  await userEvent.click(await screen.findByRole('button', { name: /edge-sw1/ }))
  expect(await screen.findByRole('heading', { name: 'edge-sw1' })).toBeTruthy()
  await waitFor(() => expect(container.querySelector('button[data-run-id="run-failed"]')).not.toBeNull())
  expect(screen.queryByText('run-failed')).toBeNull()
})


it('shows unlock before requesting user authentication', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/security/status') return jsonResponse({ mode: 'manual', state: 'locked' })
    if (url === '/api/v1/security/unlock' && init?.method === 'POST') return jsonResponse({ state: 'unlocked' })
    if (url === '/api/v1/auth/me') return new Response(null, { status: 401 })
    if (url === '/version.txt') return new Response('', { status: 404 })
    throw new Error(`unexpected request: ${url}`)
  }))
  render(<App />)
  expect(await screen.findByLabelText('Основной ключ')).toBeTruthy()
  expect(fetch).not.toHaveBeenCalledWith('/api/v1/auth/me')
  expect(screen.queryByLabelText('Имя пользователя')).toBeNull()
  await userEvent.type(screen.getByLabelText('Основной ключ'), 'ab'.repeat(32))
  await userEvent.click(screen.getByRole('button', { name: 'Разблокировать' }))
  expect(await screen.findByLabelText('Имя пользователя')).toBeTruthy()
})

function jsonResponse(body: unknown) {
  return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
}
