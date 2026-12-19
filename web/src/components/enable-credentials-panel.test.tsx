// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { EnableCredentialsPanel } from './enable-credentials-panel'

const existing = { id: 'cisco-enable', name: 'Cisco', secret_set: true, secret_count: 2 }
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function stubRequests(items = [existing]) {
  const calls: { url: string; method: string; body?: Record<string, unknown> }[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method || 'GET'
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ url, method, body })
    if (method === 'GET') return json(items)
    if (method === 'POST') return json({ id: body?.id, name: body?.name, secret_set: true, secret_count: (body?.secrets as string[])?.length }, 201)
    if (method === 'PUT') return json({ ...existing, name: body?.name, secret_count: 2 })
    throw new Error(`Unexpected request: ${method} ${url}`)
  }))
  return calls
}

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

describe('EnableCredentialsPanel', () => {
  it('creates an ordered secret list', async () => {
    const user = userEvent.setup()
    const calls = stubRequests([])
    render(<EnableCredentialsPanel onShowGroups={() => {}} />)
    await user.click(await screen.findByRole('button', { name: 'Добавить' }))
    await user.type(screen.getByLabelText('ID'), 'cisco-enable')
    await user.type(screen.getByLabelText('Понятное название'), 'Cisco')
    await user.click(screen.getByRole('button', { name: 'Добавить пароль' }))
    await user.type(screen.getByLabelText('Новый пароль 1'), 'bad')
    await user.click(screen.getByRole('button', { name: 'Добавить пароль' }))
    await user.type(screen.getByLabelText('Новый пароль 2'), 'good')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await screen.findByText('Enable-пароли не найдены')
    expect(calls.find(call => call.method === 'POST')?.body).toMatchObject({ secrets: ['bad', 'good'] })
  })

  it('removes an unseen secret and appends a new one', async () => {
    const user = userEvent.setup()
    const calls = stubRequests()
    render(<EnableCredentialsPanel onShowGroups={() => {}} />)
    expect(await screen.findByText('2 пароля')).toBeTruthy()
    await user.click(screen.getByText('Cisco'))
    expect(screen.getByText('Пароль 1 — задан')).toBeTruthy()
    expect(screen.queryByDisplayValue('bad')).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Удалить пароль 1' }))
    await user.click(screen.getByRole('button', { name: 'Добавить пароль' }))
    await user.type(screen.getByLabelText('Новый пароль 1'), 'new')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    expect(calls.find(call => call.method === 'PUT')?.body).toMatchObject({ remove_secret_indexes: [0], add_secrets: ['new'] })
  })

  it('preserves secrets on a name-only update', async () => {
    const user = userEvent.setup()
    const calls = stubRequests()
    render(<EnableCredentialsPanel onShowGroups={() => {}} />)
    await user.click(await screen.findByText('Cisco'))
    const name = screen.getByLabelText('Понятное название')
    await user.clear(name)
    await user.type(name, 'Renamed')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    const body = calls.find(call => call.method === 'PUT')?.body
    expect(body).toMatchObject({ name: 'Renamed' })
    expect(body).not.toHaveProperty('secret')
    expect(body).not.toHaveProperty('secrets')
    expect(body).not.toHaveProperty('add_secrets')
    expect(body).not.toHaveProperty('remove_secret_indexes')
  })
})
