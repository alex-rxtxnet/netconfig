// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DeviceTable } from './device-table'
import { initI18n } from '../lib/i18n'

const items = [{ id: 'lab-sw-004', hostname: 'lab-sw-004', address: '192.0.2.4', vendor: 'Cisco', model: 'C9300', profile_name: 'cisco' }]
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

describe('DeviceTable', () => {
  it('requests a page size that fits the viewport and server-side sorting', async () => {
    window.innerHeight = 900
    const requests: string[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      requests.push(url)
      return json({ items, total: 1, page: 1, page_size: 9, vendors: ['Cisco'] })
    }))
    render(<DeviceTable selected="" onSelect={vi.fn()} />)
    await screen.findAllByText('lab-sw-004')
    expect(requests[0]).toContain('page_size=9')
    await userEvent.click(screen.getByRole('button', { name: 'Сортировать по устройству' }))
    await waitFor(() => expect(requests.some(url => url.includes('sort=hostname&direction=asc'))).toBe(true))
  })

  it('updates the automatic page size when the viewport height changes', async () => {
    window.innerHeight = 900
    const requests: string[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      requests.push(url)
      const size = Number(new URL(url, 'http://localhost').searchParams.get('page_size'))
      return json({ items, total: 1, page: 1, page_size: size, vendors: [] })
    }))
    render(<DeviceTable selected="" onSelect={vi.fn()} />)
    await screen.findAllByText('lab-sw-004')
    window.innerHeight = 1200
    window.dispatchEvent(new Event('resize'))
    await waitFor(() => expect(requests.some(url => url.includes('page_size=15'))).toBe(true))
  })

  it('shows one polling result without a configuration column', async () => {
    const requests: string[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      requests.push(String(input))
      return json({ items: [{ ...items[0], last_status: 'partial', last_run: '2026-11-23T10:00:00Z', last_attempts: [{ transport: 'ssh', status: 'success' }], last_results: [{ command_id: 'config', status: 'unchanged' }, { command_id: 'version', status: 'failed' }] }], total: 1, page: 1, page_size: 9, vendors: [] })
    }))
    render(<DeviceTable selected="" onSelect={vi.fn()} />)
    expect(await screen.findByRole('button', { name: 'Сортировать по опросу' })).toBeTruthy()
    expect(screen.getByRole('columnheader', { name: 'Результат' })).toBeTruthy()
    expect(screen.queryByRole('columnheader', { name: 'Конфигурация' })).toBeNull()
    expect(screen.getByText('Данные получены не полностью')).toBeTruthy()
    expect(screen.queryByText('Не изменилась')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Сортировать по опросу' }))
    await waitFor(() => expect(requests.some(url => url.includes('sort=last_status&direction=asc'))).toBe(true))
  })

  it('uses the shared fixed-width search field with an icon', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json({ items: [], total: 0, page: 1, page_size: 9, vendors: [] })))
    render(<DeviceTable selected="" onSelect={vi.fn()} />)
    const search = screen.getByRole('textbox', { name: 'Поиск устройств' })
    const label = search.closest('label')
    expect(label?.className).toContain('max-w-md')
    expect(label?.className).not.toContain('flex-1')
    expect(search.className).toContain('rounded-md')
    expect(label?.querySelector('svg')?.classList.contains('pointer-events-none')).toBe(true)
    expect(screen.queryByRole('combobox', { name: 'Производитель' })).toBeNull()
    expect(screen.queryByRole('combobox', { name: 'Состояние' })).toBeNull()
  })
})

it('shows English device labels and statuses', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async () => json({ items: [{ ...items[0], last_status: 'unchanged' }], total: 1, page: 1, page_size: 9, vendors: [] })))
  render(<DeviceTable selected="" onSelect={vi.fn()} />)
  expect(await screen.findByRole('button', { name: 'Sort by device' })).toBeTruthy()
  expect(screen.getByText('Data received')).toBeTruthy()
  expect(screen.queryByText('Unchanged')).toBeNull()
  expect(screen.getByRole('textbox', { name: 'Search devices' })).toBeTruthy()
})
