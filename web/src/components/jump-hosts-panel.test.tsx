// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { JumpHostsPanel } from './jump-hosts-panel'
import { initI18n } from '@/lib/i18n'

const existing = { id: 'lab-jump', name: 'Lab', address: '127.0.0.1', port: 22, username: 'jump', auth_method: 'password', host_key_policy: 'insecure', timeout_seconds: 20, password_set: true, private_key_set: false, passphrase_set: false }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function stubRequests(items = [existing]) {
  const calls: { url: string; method: string; body?: Record<string, unknown> }[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method || 'GET'
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ url, method, body })
    if (method === 'GET') return json(items)
    if (url.endsWith('/test')) return json({ status: 'success' })
    if (method === 'POST') return json({ ...existing, id: body?.id, name: body?.name }, 201)
    if (method === 'PUT') return json({ ...existing, name: body?.name })
    if (method === 'DELETE') return new Response(null, { status: 204 })
    throw new Error(`Unexpected request: ${method} ${url}`)
  }))
  return calls
}

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

describe('JumpHostsPanel', () => {
  it('tests and creates a password jump host', async () => {
    const user = userEvent.setup()
    const calls = stubRequests([])
    render(<JumpHostsPanel />)
    await user.click(await screen.findByRole('button', { name: 'Добавить' }))
    await user.type(screen.getByLabelText('ID'), 'lab-jump')
    await user.type(screen.getByLabelText('Название'), 'Lab')
    await user.type(screen.getByLabelText('Адрес'), '127.0.0.1')
    await user.type(screen.getByLabelText('Имя пользователя'), 'jump')
    await user.type(screen.getByLabelText('Пароль jump host'), 'jump-secret')
    await user.click(screen.getByRole('button', { name: 'Проверить подключение' }))
    await screen.findByText('Подключение успешно')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    expect(calls.find(call => call.url.endsWith('/test'))?.body).toMatchObject({ password: 'jump-secret' })
    expect(calls.find(call => call.method === 'POST' && !call.url.endsWith('/test'))?.body).toMatchObject({ id: 'lab-jump', password: 'jump-secret' })
    expect(JSON.stringify(calls)).not.toContain('ciphertext')
  })

  it('preserves an old secret on a name-only update', async () => {
    const user = userEvent.setup()
    const calls = stubRequests()
    render(<JumpHostsPanel />)
    await user.click(await screen.findByText('Lab'))
    expect(screen.getByText(/Сохранённый секрет задан/)).toBeTruthy()
    const name = screen.getByLabelText('Название')
    await user.clear(name)
    await user.type(name, 'Renamed')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    expect(calls.find(call => call.method === 'PUT')?.body).not.toHaveProperty('password')
  })

  it('shows private key and passphrase fields for key authentication', async () => {
    const user = userEvent.setup()
    stubRequests([])
    render(<JumpHostsPanel />)
    await user.click(await screen.findByRole('button', { name: 'Добавить' }))
    await user.selectOptions(screen.getByLabelText('Аутентификация'), 'key')
    expect(screen.getByLabelText('Закрытый SSH-ключ')).toBeTruthy()
    expect(screen.getByLabelText('Passphrase ключа')).toBeTruthy()
  })
})


it('renders jump host controls in English', async () => {
  await initI18n('en')
  stubRequests([])
  render(<JumpHostsPanel />)
  await userEvent.click(await screen.findByRole('button', { name: 'Add' }))
  expect(screen.getByRole('region', { name: 'New SSH jump host' })).toBeTruthy()
  expect(screen.getByLabelText('Address')).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Test connection' })).toBeTruthy()
})
