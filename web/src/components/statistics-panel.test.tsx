// @vitest-environment jsdom
import { act, cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { StatisticsPanel } from './statistics-panel'
import { initI18n } from '@/lib/i18n'

const statisticsFixture = {
  devices: 4, runs: 9, changed: 2, healthy: 2, problems: 1, never_polled: 1,
  updated_at: '2026-11-17T12:00:00Z',
  daily: [{ day: '2026-11-17', success: 2, unchanged: 5, partial: 1, failed: 1, cancelled: 0 }],
  errors: [{ category: 'authentication', count: 1 }, { category: 'parser', count: 1 }],
  problem_devices: [{ id: 'sw1', hostname: 'edge-sw1', address: '192.0.2.1', status: 'partial', finished_at: '2026-11-17T11:00:00Z', category: 'authentication', message: 'authentication failed' }],
}

beforeEach(async () => { await initI18n('ru') })
afterEach(() => { cleanup(); vi.unstubAllGlobals(); vi.useRealTimers() })

it('renders operational summary, errors and problem devices', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(statisticsFixture), { status: 200 })))
  const onOpenDevice = vi.fn()
  render(<StatisticsPanel onOpenDevice={onOpenDevice} />)
  expect(await screen.findByText('edge-sw1')).toBeTruthy()
  expect(screen.getByText('Без проблем')).toBeTruthy()
  expect(screen.getByText('С ошибкой последнего опроса')).toBeTruthy()
  expect(screen.getByText('Без завершённых опросов')).toBeTruthy()
  expect(screen.getAllByText('Аутентификация')).toHaveLength(2)
  expect(screen.getByText('Парсер')).toBeTruthy()
  expect(screen.getAllByText('Данные получены').length).toBeGreaterThan(0)
  expect(screen.queryByText('Конфигурация не изменилась')).toBeNull()
  expect(screen.getAllByText('Данные получены не полностью').length).toBeGreaterThan(0)
  expect(screen.getAllByText('Не удалось получить данные').length).toBeGreaterThan(0)
  expect(screen.queryByText('Недоступно')).toBeNull()
  const problemRow = screen.getByRole('button', { name: /edge-sw1/ }).closest('tr')!
  expect(problemRow.textContent).toContain('Не удалось получить данные')
  expect(problemRow.textContent).not.toContain('Данные получены не полностью')
  await userEvent.click(screen.getByRole('button', { name: /edge-sw1/ }))
  expect(onOpenDevice).toHaveBeenCalledWith('sw1')
})

it('changes period and keeps old data when refresh fails', async () => {
  const fetchMock = vi.fn()
    .mockResolvedValueOnce(new Response(JSON.stringify(statisticsFixture), { status: 200 }))
    .mockResolvedValueOnce(new Response(JSON.stringify({ error: 'unavailable' }), { status: 500 }))
  vi.stubGlobal('fetch', fetchMock)
  render(<StatisticsPanel />)
  await screen.findByText('edge-sw1')
  await userEvent.click(screen.getByRole('button', { name: '24 часа' }))
  expect((await screen.findByRole('alert')).textContent).toContain('Не удалось загрузить статистику')
  expect(screen.getByText('edge-sw1')).toBeTruthy()
  expect(String(fetchMock.mock.calls[1][0])).toContain('period=24h')
  expect(String(fetchMock.mock.calls[1][0])).toContain('timezone=')
})

it('refreshes every 30 seconds without overlapping requests', async () => {
  vi.useFakeTimers()
  let resolvePending!: (response: Response) => void
  const pending = new Promise<Response>(resolve => { resolvePending = resolve })
  const fetchMock = vi.fn()
    .mockResolvedValueOnce(new Response(JSON.stringify(statisticsFixture), { status: 200 }))
    .mockReturnValueOnce(pending)
  vi.stubGlobal('fetch', fetchMock)
  const view = render(<StatisticsPanel />)
  await act(async () => { await Promise.resolve() })
  expect(fetchMock).toHaveBeenCalledTimes(1)
  await act(async () => { await vi.advanceTimersByTimeAsync(30000) })
  expect(fetchMock).toHaveBeenCalledTimes(2)
  await act(async () => { await vi.advanceTimersByTimeAsync(30000) })
  expect(fetchMock).toHaveBeenCalledTimes(2)
  view.unmount()
  resolvePending(new Response(JSON.stringify(statisticsFixture), { status: 200 }))
})

it('retries after the initial load failure', async () => {
  const fetchMock = vi.fn()
    .mockResolvedValueOnce(new Response(JSON.stringify({ error: 'unavailable' }), { status: 500 }))
    .mockResolvedValueOnce(new Response(JSON.stringify(statisticsFixture), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  render(<StatisticsPanel />)
  expect(await screen.findByRole('alert')).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Повторить' }))
  expect(await screen.findByText('edge-sw1')).toBeTruthy()
})

it('renders statistics in English', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(statisticsFixture), { status: 200 })))
  render(<StatisticsPanel />)
  expect(await screen.findByText('Healthy')).toBeTruthy()
  expect(screen.getByText('Last poll failed')).toBeTruthy()
  expect(screen.getByText('No completed polls')).toBeTruthy()
  expect(screen.getByText('Polling trends')).toBeTruthy()
})
