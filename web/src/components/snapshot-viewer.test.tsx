import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SnapshotViewer } from './snapshot-viewer'

afterEach(cleanup)

const versions = [{ id: 'new-commit', date: '2026-01-02T00:00:00Z', message: 'new' }, { id: 'old-commit', date: '2026-01-01T00:00:00Z', message: 'old' }]

describe('SnapshotViewer parsed versions', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: 'interface ether1', parsed_state: 'available', parsed: { status: 'success', columns: ['port'], rows: [{ port: 'ether1' }], row_count: 1 } }) })))
  })
  it('switches between raw and parsed table', async () => {
    render(<SnapshotViewer device="sw-1" command="ports" initialOpen initialVersion="new-commit" />)
    expect(await screen.findByText('interface ether1')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Таблица' }))
    expect(screen.getByText('ether1')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Исходный вывод' }))
    expect(screen.getByText('interface ether1')).toBeTruthy()
  })

  it('shows a neutral not-stored state and keeps raw accessible', async () => {
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: 'historical raw', parsed_state: 'not_stored', parsed: null }) })))
    render(<SnapshotViewer device="sw-1" command="ports" initialOpen initialVersion="old-commit" />)
    expect(await screen.findByText('historical raw')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Таблица' }))
    expect(screen.getByText('В этой версии нет сохранённого результата парсера.')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Исходный вывод' }))
    expect(screen.getByText('historical raw')).toBeTruthy()
  })

  it('shows a saved parser error without hiding raw output', async () => {
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: 'raw despite error', parsed_state: 'available', parsed: { status: 'error', row_count: 0, error: { code: 'row_shape', message: 'unexpected column count', operation: 1, line: 2 } } }) })))
    render(<SnapshotViewer device="sw-1" command="ports" initialOpen initialVersion="new-commit" />)
    expect(await screen.findByText('raw despite error')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Таблица' }))
    expect(screen.getByText(/row_shape/)).toBeTruthy()
    expect(screen.getByText(/unexpected column count/)).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Исходный вывод' }))
    expect(screen.getByText('raw despite error')).toBeTruthy()
  })

  it('keeps raw diff behavior and hides parsed tabs while comparing', async () => {
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: url.includes('old-commit') ? 'same\nold line' : 'same\nnew line', parsed_state: 'available', parsed: { status: 'success', columns: ['port'], rows: [{ port: 'ether1' }], row_count: 1 } }) })))
    render(<SnapshotViewer device="sw-1" command="ports" initialOpen initialVersion="new-commit" />)
    expect(await screen.findByText(/new line/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Сравнить' }))
    await waitFor(() => expect(screen.queryByRole('tablist')).toBeNull())
    expect(screen.queryByRole('tab', { name: 'Таблица' })).toBeNull()
    await waitFor(() => expect(document.body.textContent).toContain('old line'))
    expect(document.body.textContent).toContain('new line')
  })
})

describe('SnapshotViewer requested version', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: url.includes('old-commit') ? 'old content' : 'new content' }) })))
  })
  it('opens the requested historical version and reports close', async () => {
    const close = vi.fn()
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="old-commit" onClose={close} />)
    expect(await screen.findByText('old content')).toBeTruthy()
    expect(screen.getByLabelText('Новая версия (справа)')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    await waitFor(() => expect(close).toHaveBeenCalled())
  })

  it('scrolls to and highlights the requested line and match ranges', async () => {
    const scroll = vi.fn()
    HTMLElement.prototype.scrollIntoView = scroll
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({
      ok: true,
      json: () => Promise.resolve(url.includes('/versions') ? versions : { content: 'one\ntwo\ninterface ether1 interface\nfour' }),
    })))
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="old-commit" initialLine={3} highlightRanges={[[0, 9], [16, 25]]} backLabel="Назад к результатам" />)
    const line = await screen.findByTestId('snapshot-line-3')
    expect(line.getAttribute('data-selected')).toBe('true')
    expect(line.querySelectorAll('mark')).toHaveLength(2)
    await waitFor(() => expect(scroll).toHaveBeenCalledWith({ block: 'center' }))
    expect(screen.getByRole('button', { name: 'Назад к результатам' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Закрыть' })).toBeNull()
  })

  it('locks background scrolling and restores the previous overflow on close', async () => {
    document.body.style.overflow = 'scroll'
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="old-commit" />)
    expect(await screen.findByText('old content')).toBeTruthy()
    expect(document.body.style.overflow).toBe('hidden')
    fireEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(document.body.style.overflow).toBe('scroll')
  })

  it('keeps commit IDs as values without displaying them in version labels', async () => {
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="old-commit" />)
    expect(await screen.findByText('old content')).toBeTruthy()
    const select = screen.getByLabelText('Новая версия (справа)') as HTMLSelectElement
    expect(select.value).toBe('old-commit')
    expect(select.textContent).not.toContain('old-commit')
    expect(select.textContent).not.toContain('new-commit')
  })

  it('searches raw content case-insensitively and highlights every match', async () => {
    vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve({ ok: true, json: () => Promise.resolve(url.includes('/versions') ? versions : { content: 'Interface interface\nother INTERFACE', parsed_state: 'available', parsed: { status: 'success', columns: ['port'], rows: [{ port: 'ether1' }], row_count: 1 } }) })))
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="old-commit" />)
    const search = await screen.findByRole('searchbox', { name: 'Поиск в снимке' })
    expect(document.querySelectorAll('mark')).toHaveLength(0)
    fireEvent.change(search, { target: { value: 'interface' } })
    expect(document.querySelectorAll('mark')).toHaveLength(3)
    fireEvent.change(search, { target: { value: '' } })
    expect(document.querySelectorAll('mark')).toHaveLength(0)
    fireEvent.change(search, { target: { value: 'interface' } })
    fireEvent.click(screen.getByRole('tab', { name: 'Таблица' }))
    expect(screen.queryByRole('searchbox', { name: 'Поиск в снимке' })).toBeNull()
  })

  it('hides raw search and commit IDs in diff mode', async () => {
    render(<SnapshotViewer device="sw-1" command="config" initialOpen initialVersion="new-commit" />)
    const search = await screen.findByRole('searchbox', { name: 'Поиск в снимке' })
    fireEvent.change(search, { target: { value: 'content' } })
    fireEvent.click(screen.getByRole('button', { name: 'Сравнить' }))
    await waitFor(() => expect(screen.queryByRole('searchbox', { name: 'Поиск в снимке' })).toBeNull())
    expect(screen.queryByText(/new-commit|old-commit/)).toBeNull()
  })
})
