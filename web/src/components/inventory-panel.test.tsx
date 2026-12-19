// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { InventoryPanel } from './inventory-panel'
import { initI18n } from '@/lib/i18n'

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

it('uses the shared searchable and sortable inventory table', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([{ id: 'chr-1', hostname: 'chr-lab', address: '203.0.113.11', vendor: 'MikroTik', model: 'CHR', profile_name: 'mikrotik', transport: 'ssh', port: 22, active: true, source_id: 'lab-csv', external_id: 'chr-1', missing: false, sync_protected: false, overrides: [], disabled_reason: '' }]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<InventoryPanel />)
  expect(await screen.findByRole('textbox', { name: 'Поиск инвентаря' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Сортировать по столбцу Устройство' })).toBeTruthy()
  expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
})


it('renders inventory labels in English', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<InventoryPanel />)
  expect(await screen.findByRole('textbox', { name: 'Search inventory' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Sort by Device' })).toBeTruthy()
  expect(screen.getByText('No devices found')).toBeTruthy()
})
