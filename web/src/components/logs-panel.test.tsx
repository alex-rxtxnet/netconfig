// @vitest-environment jsdom
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { LogsPanel } from './logs-panel'
import { initI18n } from '@/lib/i18n'

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

it('uses the shared search layout without a separate filter panel', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ items: [], total: 0, page: 1, page_size: 50 }), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })))
  render(<LogsPanel />)
  const search = await screen.findByRole('textbox', { name: 'Поиск журналов' })
  const label = search.closest('label')
  expect(label?.className).toContain('max-w-md')
  expect(label?.querySelector('svg')).toBeTruthy()
  expect(search.getAttribute('placeholder')).toBe('Поиск по пользователю, объекту или событию')
  expect(label?.nextElementSibling).toBeNull()
  expect(screen.queryByRole('combobox', { name: 'Категория журнала' })).toBeNull()
  expect(screen.queryByRole('combobox', { name: 'Результат события' })).toBeNull()
  expect(screen.queryByRole('button', { name: 'Найти' })).toBeNull()
})


it('shows inventory synchronization with a readable event name', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ items: [{ id: '1', time: '2026-11-14T10:00:00Z', category: 'audit', action: 'inventory-source.sync', result: 'success', username: 'inventory-scheduler', subject: 'lab-csv', details: 'Добавлено: 1' }], total: 1, page: 1, page_size: 50 }), { status: 200 })))
  render(<LogsPanel />)
  expect(await screen.findByText('Синхронизация инвентаря')).toBeTruthy()
  expect(screen.getByText('inventory-scheduler')).toBeTruthy()
  expect(screen.getByText('Добавлено: 1')).toBeTruthy()
})


it('uses viewport-sized server pagination and global column sorting', async () => {
  window.innerHeight = 900
  const requests: string[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    requests.push(url)
    return new Response(JSON.stringify({ items: [], total: 0, page: 1, page_size: 9 }), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }))
  render(<LogsPanel />)
  await screen.findByRole('textbox', { name: 'Поиск журналов' })
  expect(requests[0]).toContain('page_size=9')
  await userEvent.click(screen.getByRole('button', { name: 'Сортировать по столбцу Пользователь' }))
  await waitFor(() => expect(requests.some(url => url.includes('sort=username&direction=asc'))).toBe(true))
  expect(screen.getByRole('button', { name: 'Предыдущая страница' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Следующая страница' })).toBeTruthy()
})


it('renders log controls and known events in English', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ items: [{ id: '1', time: '2026-11-14T10:00:00Z', category: 'audit', action: 'inventory-source.sync', result: 'success', username: 'inventory-scheduler', subject: 'lab-csv', details: 'Added: 1' }], total: 1, page: 1, page_size: 50 }), { status: 200 })))
  render(<LogsPanel />)
  expect(await screen.findByRole('textbox', { name: 'Search logs' })).toBeTruthy()
  expect(await screen.findByText('Inventory synchronization')).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Sort by User' })).toBeTruthy()
})
