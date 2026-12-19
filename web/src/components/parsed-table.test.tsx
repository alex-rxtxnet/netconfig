// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { ParsedTable } from './parsed-table'

afterEach(cleanup)

it('renders columns and rows', () => {
  render(<ParsedTable result={{ status: 'success', columns: ['port', 'status'], rows: [{ port: 'eth1', status: 'up' }], row_count: 1 }} />)
  expect(screen.getByText('eth1')).toBeTruthy()
  expect(screen.getByText('up')).toBeTruthy()
  expect(screen.getByText('Строк: 1')).toBeTruthy()
})

it('renders empty and error states', () => {
  const { rerender } = render(<ParsedTable result={{ status: 'success', columns: ['port'], rows: [], row_count: 0 }} />)
  expect(screen.getByText('Парсер не нашёл строк для таблицы')).toBeTruthy()
  rerender(<ParsedTable result={{ status: 'error', row_count: 0, error: { code: 'row_shape', message: 'row mismatch', operation: 1, line: 3 } }} />)
  expect(screen.getByText(/Ошибка парсера: операция 2, строка 3/)).toBeTruthy()
  expect(screen.getByText(/row_shape/)).toBeTruthy()
})

it('paginates rows and reports limited preview', async () => {
  const rows = Array.from({ length: 51 }, (_, index) => ({ port: `eth${index}` }))
  render(<ParsedTable result={{ status: 'success', columns: ['port'], rows, row_count: 250 }} previewLimited />)
  expect(screen.queryByText('eth50')).toBeNull()
  expect(screen.getByText('Показаны первые 200 строк; всего разобрано: 250.')).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Вперёд' }))
  expect(screen.getByText('eth50')).toBeTruthy()
})
