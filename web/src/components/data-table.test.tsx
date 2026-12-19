// @vitest-environment jsdom
import { useState } from 'react'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { DataTable } from './data-table'
import { initI18n } from '../lib/i18n'

type Row = { id: string; name: string; value: number }
const rows: Row[] = [
  { id: '1', name: 'Бета', value: 2 },
  { id: '2', name: 'Альфа', value: 1 },
  { id: '3', name: 'Гамма', value: 3 },
]
const columns = [
  { key: 'name', label: 'Имя', sortValue: (row: Row) => row.name, render: (row: Row) => row.name },
  { key: 'value', label: 'Число', sortValue: (row: Row) => row.value, render: (row: Row) => row.value },
]

afterEach(cleanup)

it('provides shared search, column sorting and viewport-sized pagination', async () => {
  window.innerHeight = 459
  render(<DataTable rows={rows} rowKey={row => row.id} columns={columns} searchLabel="Поиск теста" searchPlaceholder="Поиск" searchText={row => row.name} emptyMessage="Пусто" />)
  expect(screen.getByRole('textbox', { name: 'Поиск теста' })).toBeTruthy()
  expect(screen.getAllByRole('row')).toHaveLength(3)
  await userEvent.click(screen.getByRole('button', { name: 'Сортировать по столбцу Имя' }))
  expect(screen.getAllByRole('row')[1].textContent).toContain('Альфа')
  await userEvent.type(screen.getByRole('textbox', { name: 'Поиск теста' }), 'Гамма')
  expect(screen.getAllByRole('row')).toHaveLength(2)
  expect(screen.getByText('Гамма')).toBeTruthy()
})

it('selects rows and the current page without opening the row editor', async () => {
  const onRowClick = vi.fn()
  function SelectableTable() {
    const [selected, setSelected] = useState(new Set<string>())
    return <DataTable rows={rows.slice(0, 2)} rowKey={row => row.id} columns={columns} searchLabel="Поиск теста" searchPlaceholder="Поиск" searchText={row => row.name} emptyMessage="Пусто" onRowClick={onRowClick} selection={{ selected, onChange: setSelected, label: row => row.name }} />
  }
  render(<SelectableTable />)
  const beta = screen.getByRole('checkbox', { name: 'Выбрать Бета' })
  expect(beta.className).toContain('size-3.5')
  expect(screen.getByRole('checkbox', { name: 'Выбрать все строки на странице' }).className).toContain('size-3.5')
  await userEvent.click(beta.closest('td')!)
  expect(beta).toHaveProperty('checked', false)
  expect(onRowClick).not.toHaveBeenCalled()
  await userEvent.click(beta)
  expect(beta).toHaveProperty('checked', true)
  expect(onRowClick).not.toHaveBeenCalled()

  const all = screen.getByRole('checkbox', { name: 'Выбрать все строки на странице' })
  await userEvent.click(all)
  expect(screen.getByRole('checkbox', { name: 'Выбрать Альфа' })).toHaveProperty('checked', true)
  expect(beta).toHaveProperty('checked', true)
  await userEvent.click(all)
  expect(beta).toHaveProperty('checked', false)
  expect(onRowClick).not.toHaveBeenCalled()
})

it('uses English for sorting labels and locale-aware search', async () => {
  await initI18n('en')
  window.innerHeight = 459
  render(<DataTable rows={[{ id: 'i', name: 'ITEM', value: 1 }]} rowKey={row => row.id} columns={columns} searchLabel="Search" searchPlaceholder="Search" searchText={row => row.name} emptyMessage="Empty" />)
  expect(screen.getByRole('button', { name: 'Sort by Имя' })).toBeTruthy()
  await userEvent.type(screen.getByRole('textbox', { name: 'Search' }), 'item')
  expect(screen.getByText('ITEM')).toBeTruthy()
})
