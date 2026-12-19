import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SearchPanel } from './search-panel'

const devices = [{ id: 'sw-1', hostname: 'Core switch', address: '10.0.0.1', vendor: 'Cisco', model: 'C9300', profile_name: 'cisco' }]
const match = { line: 4, before: '', text: 'interface Vlan1 interface', after: '', ranges: [[0, 9], [16, 25]] }
const firstPage = { matches: [{ device_id: 'sw-1', command_id: 'show-running', version: 'abc123456789', date: '2026-01-01T00:00:00Z', match }], next_cursor: 'next-page', partial: true }
const secondPage = { matches: [{ ...firstPage.matches[0], version: 'def123456789', match: { ...match, line: 8, text: 'interface Vlan2', ranges: [[0, 9]] } }], partial: false }
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200 })

function stubRequests(commands: string[] = ['show-running', 'show-version']) {
  const calls: string[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    calls.push(url)
    if (url.startsWith('/api/v1/devices?')) return json({ items: devices })
    if (url === '/api/v1/devices/sw-1/commands') return json(commands)
    if (url.includes('/versions')) return json([{ id: 'abc123456789', date: '2026-01-01T00:00:00Z', message: 'test' }])
    if (url.includes('/snapshot')) return json({ content: 'one\ntwo\nthree\ninterface Vlan1 interface' })
    if (url.startsWith('/api/v1/config-search?')) return json(url.includes('cursor=next-page') ? secondPage : firstPage)
    return json({})
  }))
  return calls
}

async function selectDevice(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByRole('combobox', { name: 'Устройство' }), 'core')
  await user.click(await screen.findByRole('option', { name: /Core switch/ }))
}

async function runSearch(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Текст поиска'), 'interface')
  await user.click(screen.getByRole('button', { name: 'Найти' }))
  await screen.findByRole('row', { name: /Vlan1/ })
}

describe('SearchPanel', () => {
  afterEach(cleanup)
  beforeEach(() => { vi.restoreAllMocks(); HTMLElement.prototype.scrollIntoView = vi.fn(); stubRequests() })

  it('validates query and sends selected filters', async () => {
    const user = userEvent.setup()
    render(<SearchPanel devices={devices} />)
    await user.click(screen.getByRole('button', { name: 'Найти' }))
    expect(screen.getByText('Введите текст для поиска')).toBeTruthy()
    await user.type(screen.getByLabelText('Текст поиска'), 'interface')
    await selectDevice(user)
    await user.selectOptions(await screen.findByRole('combobox', { name: 'Команда / файл' }), 'show-running')
    await user.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(fetch).toHaveBeenCalled())
    const searchURL = vi.mocked(fetch).mock.calls.map(call => String(call[0])).find(url => url.startsWith('/api/v1/config-search?'))
    expect(searchURL).toContain('device=sw-1')
    expect(searchURL).toContain('command=show-running')
    expect(await screen.findByText('Core switch')).toBeTruthy()
    expect(screen.getAllByText('interface')).toHaveLength(2)
    expect(screen.getByText('Показаны не все результаты. Сузьте фильтры.')).toBeTruthy()
  })

  it('navigates forward and backward by server pages without accumulating rows', async () => {
    const user = userEvent.setup()
    render(<SearchPanel devices={devices} />)
    await runSearch(user)
    await user.click(await screen.findByRole('button', { name: 'Вперёд' }))
    expect(await screen.findByText('interface Vlan2')).toBeTruthy()
    expect(screen.queryByRole('row', { name: /Vlan1/ })).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Назад' }))
    expect(await screen.findByRole('row', { name: /Vlan1/ })).toBeTruthy()
    const searches = vi.mocked(fetch).mock.calls.map(call => String(call[0])).filter(url => url.startsWith('/api/v1/config-search?'))
    expect(searches[1]).toContain('cursor=next-page')
    expect(searches[2]).not.toContain('cursor=')
  })

  it('opens the exact line and returns without repeating search', async () => {
    const user = userEvent.setup()
    render(<SearchPanel devices={devices} />)
    await runSearch(user)
    const row = screen.getByRole('row', { name: /Vlan1/ })
    await user.click(row)
    expect((await screen.findByTestId('snapshot-line-4')).getAttribute('data-selected')).toBe('true')
    const searchesBeforeClose = vi.mocked(fetch).mock.calls.filter(call => String(call[0]).startsWith('/api/v1/config-search?')).length
    await user.click(screen.getByRole('button', { name: 'Назад к результатам' }))
    expect(await screen.findByRole('row', { name: /Vlan1/ })).toBeTruthy()
    expect(vi.mocked(fetch).mock.calls.filter(call => String(call[0]).startsWith('/api/v1/config-search?'))).toHaveLength(searchesBeforeClose)
    await waitFor(() => expect(document.activeElement).toBe(row))
  })

  it('opens a focused result row with Enter', async () => {
    const user = userEvent.setup()
    render(<SearchPanel devices={devices} />)
    await runSearch(user)
    const row = screen.getByRole('row', { name: /Vlan1/ })
    row.focus()
    await user.keyboard('{Enter}')
    expect(await screen.findByTestId('snapshot-line-4')).toBeTruthy()
  })

  it('blocks a reversed history period', async () => {
    const user = userEvent.setup()
    render(<SearchPanel devices={devices} />)
    await user.click(screen.getByLabelText('История'))
    await user.type(screen.getByLabelText('Текст поиска'), 'x')
    fireEvent.change(screen.getByLabelText('С'), { target: { value: '2026-01-03' } })
    fireEvent.change(screen.getByLabelText('По'), { target: { value: '2026-01-02' } })
    await user.click(screen.getByRole('button', { name: 'Найти' }))
    expect(screen.getByText('Дата начала не может быть позже даты окончания')).toBeTruthy()
    expect(fetch).not.toHaveBeenCalled()
  })

  it('loads files only after device selection and resets file when device is cleared', async () => {
    const user = userEvent.setup()
    const calls = stubRequests()
    render(<SearchPanel devices={devices} />)
    expect(screen.queryByRole('combobox', { name: 'Команда / файл' })).toBeNull()
    expect(calls.some(url => url.endsWith('/commands'))).toBe(false)
    await selectDevice(user)
    await user.selectOptions(await screen.findByRole('combobox', { name: 'Команда / файл' }), 'show-running')
    await user.type(screen.getByRole('combobox', { name: 'Устройство' }), 'x')
    expect(screen.queryByRole('combobox', { name: 'Команда / файл' })).toBeNull()
  })

  it('shows an empty-file explanation without blocking all-file search', async () => {
    const user = userEvent.setup()
    stubRequests([])
    render(<SearchPanel devices={devices} />)
    await selectDevice(user)
    expect(await screen.findByText('Для этого устройства пока нет сохранённых файлов')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Найти' })).toHaveProperty('disabled', false)
  })

  it('explains a file-list failure and keeps search available', async () => {
    const user = userEvent.setup()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.startsWith('/api/v1/devices?')) return json({ items: devices })
      if (url.endsWith('/commands')) return new Response(JSON.stringify({ error: 'failed' }), { status: 500 })
      return json(firstPage)
    }))
    render(<SearchPanel devices={devices} />)
    await selectDevice(user)
    expect(await screen.findByText('Не удалось загрузить список файлов; поиск по всем файлам остаётся доступен')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Найти' })).toHaveProperty('disabled', false)
  })
})
