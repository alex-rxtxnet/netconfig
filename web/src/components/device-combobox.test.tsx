import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Device } from '@/App'
import { DeviceCombobox } from './device-combobox'

const device = { id: 'sw-1', hostname: 'Core switch', address: '10.0.0.1', vendor: 'Cisco', model: 'C9300', profile_name: 'cisco' } as Device
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200 })

describe('DeviceCombobox', () => {
  beforeEach(() => { vi.restoreAllMocks() })
  afterEach(cleanup)

  it('searches on the server and selects a device with the keyboard', async () => {
    const user = userEvent.setup()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('q=core')) return json({ items: [device] })
      return json({ items: [] })
    })
    vi.stubGlobal('fetch', fetchMock)
    const onChange = vi.fn()
    render(<DeviceCombobox value={null} onChange={onChange} />)
    await user.type(screen.getByRole('combobox', { name: 'Устройство' }), 'core')
    expect(await screen.findByRole('option', { name: /Core switch/ })).toBeTruthy()
    expect(String(fetchMock.mock.calls.at(-1)?.[0])).toContain('page_size=20')
    await user.keyboard('{ArrowDown}{Enter}')
    expect(onChange).toHaveBeenCalledWith(device)
  })

  it('clears the selected device when the text is edited', async () => {
    const user = userEvent.setup()
    vi.stubGlobal('fetch', vi.fn(async () => json({ items: [] })))
    const onChange = vi.fn()
    render(<DeviceCombobox value={device} onChange={onChange} />)
    await user.type(screen.getByRole('combobox', { name: 'Устройство' }), 'x')
    expect(onChange).toHaveBeenCalledWith(null)
  })
})
