import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ReactNode } from 'react'
import { ArrowDown, ArrowUp, ArrowUpDown, ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { cn } from '@/lib/utils'

export type SortDirection = 'asc' | 'desc'
export type SortState = { key: string; direction: SortDirection }

export const pageSizeForViewport = () => Math.max(2, Math.min(100, Math.floor((window.innerHeight - 345) / 57)))

export function useAutoPageSize() {
  const [pageSize, setPageSize] = useState(pageSizeForViewport)
  useEffect(() => {
    const resize = () => setPageSize(pageSizeForViewport())
    window.addEventListener('resize', resize)
    return () => window.removeEventListener('resize', resize)
  }, [])
  return pageSize
}

export function SearchField({ label, placeholder, value, onChange }: { label: string; placeholder: string; value: string; onChange: (value: string) => void }) {
  return <label className="relative block w-full max-w-md"><Search className="pointer-events-none absolute left-3 top-3 size-4 text-slate-400" /><input aria-label={label} className="h-10 w-full rounded-md border bg-white pl-9 pr-3 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100" placeholder={placeholder} value={value} onChange={event => onChange(event.target.value)} /></label>
}

export function SortHeader({ column, label, sort, onSort, ariaLabel }: { column: string; label: string; sort: SortState; onSort: (column: string) => void; ariaLabel?: string }) {
  const { t } = useTranslation()
  const active = sort.key === column
  const Icon = !active ? ArrowUpDown : sort.direction === 'asc' ? ArrowUp : ArrowDown
  return <th className="px-4 py-2 font-medium"><button type="button" aria-label={ariaLabel || t('table.sortBy', { column: label })} aria-sort={active ? sort.direction === 'asc' ? 'ascending' : 'descending' : 'none'} onClick={() => onSort(column)} className={cn('inline-flex items-center gap-1.5 uppercase tracking-wide hover:text-slate-800', active && 'text-blue-700')}>{label}<Icon className="size-3.5" /></button></th>
}

export function TablePagination({ total, page, pageSize, onPage }: { total: number; page: number; pageSize: number; onPage: (page: number) => void }) {
  const { t } = useTranslation()
  const pages = Math.max(1, Math.ceil(total / pageSize))
  return <div className="flex flex-col gap-3 border-t bg-slate-50/60 px-4 py-3 text-xs text-slate-500 sm:flex-row sm:items-center sm:justify-between"><div>{t('table.total', { count: total })} · {t('table.rowsOnPage', { count: pageSize })} · {t('table.page', { current: page, total: pages })}</div><div className="flex items-center gap-2"><Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onPage(page - 1)} aria-label={t('table.previous')}><ChevronLeft className="size-4" /></Button><Button variant="outline" size="sm" disabled={page >= pages} onClick={() => onPage(page + 1)} aria-label={t('table.next')}><ChevronRight className="size-4" /></Button></div></div>
}

export type DataColumn<T> = {
  key: string
  label: string
  sortValue: (row: T) => string | number | boolean
  render: (row: T) => ReactNode
  className?: string
  headerClassName?: string
}

export function DataTable<T>({ rows, rowKey, columns, searchLabel, searchPlaceholder, searchText, emptyMessage, onRowClick, rowClassName, minWidth = 760, className = 'mt-6', actions, selection }: {
  rows: T[]
  rowKey: (row: T) => string
  columns: DataColumn<T>[]
  searchLabel: string
  searchPlaceholder: string
  searchText: (row: T) => string
  emptyMessage: string
  onRowClick?: (row: T) => void
  rowClassName?: (row: T) => string
  minWidth?: number
  className?: string
  actions?: ReactNode
  selection?: {
    selected: ReadonlySet<string>
    onChange: (selected: Set<string>) => void
    label: (row: T) => string
  }
}) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || 'en'
  const [query, setQuery] = useState('')
  const [sort, setSort] = useState<SortState>({ key: '', direction: 'asc' })
  const [page, setPage] = useState(1)
  const pageSize = useAutoPageSize()
  const filtered = useMemo(() => {
    const normalized = query.trim().toLocaleLowerCase(language)
    const result = rows.filter(row => !normalized || searchText(row).toLocaleLowerCase(language).includes(normalized))
    if (!sort.key) return result
    const column = columns.find(item => item.key === sort.key)
    if (!column) return result
    return [...result].sort((a, b) => {
      const left = column.sortValue(a)
      const right = column.sortValue(b)
      const comparison = typeof left === 'number' && typeof right === 'number' ? left - right : String(left).localeCompare(String(right), language, { numeric: true })
      return sort.direction === 'asc' ? comparison : -comparison
    })
  }, [rows, query, sort, columns, searchText, language])
  const pages = Math.max(1, Math.ceil(filtered.length / pageSize))
  const currentPage = Math.min(page, pages)
  const visible = filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize)
  const changeSort = (key: string) => {
    setSort(current => ({ key, direction: current.key === key && current.direction === 'asc' ? 'desc' : 'asc' }))
    setPage(1)
  }
  const selectedOnPage = selection ? visible.filter(row => selection.selected.has(rowKey(row))).length : 0
  const allOnPageSelected = visible.length > 0 && selectedOnPage === visible.length
  const toggleRow = (row: T) => {
    if (!selection) return
    const next = new Set(selection.selected)
    const key = rowKey(row)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    selection.onChange(next)
  }
  const togglePage = () => {
    if (!selection) return
    const next = new Set(selection.selected)
    for (const row of visible) {
      const key = rowKey(row)
      if (allOnPageSelected) next.delete(key)
      else next.add(key)
    }
    selection.onChange(next)
  }
  return <Card className={`${className} overflow-hidden shadow-none`}>
    <div className="flex flex-col gap-3 border-b bg-slate-50/40 p-4 sm:flex-row sm:items-center sm:justify-between"><SearchField label={searchLabel} placeholder={searchPlaceholder} value={query} onChange={value => { setQuery(value); setPage(1) }} />{actions}</div>
    <div className="overflow-x-auto"><table className="w-full text-left text-xs" style={{ minWidth }}><thead className="bg-slate-50 text-[11px] uppercase tracking-wide text-slate-500"><tr>
      {selection && <th className="w-10 px-4 py-2"><input type="checkbox" aria-label={t('table.selectPage')} className="size-3.5 accent-blue-600" disabled={visible.length === 0} checked={allOnPageSelected} ref={input => { if (input) input.indeterminate = selectedOnPage > 0 && !allOnPageSelected }} onChange={togglePage} /></th>}
      {columns.map(column => <SortHeader key={column.key} column={column.key} label={column.label} sort={sort} onSort={changeSort} />)}
    </tr></thead><tbody className="divide-y">{visible.map(row => <tr key={rowKey(row)} tabIndex={onRowClick ? 0 : undefined} onClick={() => onRowClick?.(row)} onKeyDown={event => { if (onRowClick && event.key === 'Enter') onRowClick(row) }} className={cn('bg-white transition-colors', onRowClick && 'cursor-pointer hover:bg-blue-50/50 focus:outline-none focus:bg-blue-50', rowClassName?.(row))}>
      {selection && <td className="w-10 cursor-default px-4 py-2.5" onClick={event => event.stopPropagation()} onKeyDown={event => event.stopPropagation()}><input type="checkbox" aria-label={t('table.selectRow', { name: selection.label(row) })} className="size-3.5 accent-blue-600" checked={selection.selected.has(rowKey(row))} onChange={() => toggleRow(row)} onClick={event => event.stopPropagation()} onKeyDown={event => event.stopPropagation()} /></td>}
      {columns.map(column => <td key={column.key} className={column.className || 'px-4 py-2.5'}>{column.render(row)}</td>)}
    </tr>)}</tbody></table>{visible.length === 0 && <div className="border-t py-10 text-center text-sm text-slate-500">{emptyMessage}</div>}</div>
    <TablePagination total={filtered.length} page={currentPage} pageSize={pageSize} onPage={setPage} />
  </Card>
}
