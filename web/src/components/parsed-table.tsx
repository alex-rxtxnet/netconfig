import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

export type ParsedResult = {
  status: string
  columns?: string[]
  rows?: Record<string, string>[]
  row_count: number
  error?: { code: string; message: string; operation: number; line?: number }
}

export function ParsedTable({ result, previewLimited = false }: { result: ParsedResult; previewLimited?: boolean }) {
  const { t } = useTranslation()
  const [page, setPage] = useState(1)
  useEffect(() => setPage(1), [result])
  if (result.status === 'error') return <div role="status" className="mt-3 rounded-md bg-amber-50 p-3 text-xs text-amber-800">{t('parser.error', { operation: (result.error?.operation ?? 0) + 1, line: result.error?.line || 0, message: `${result.error?.code || 'parse_error'}: ${result.error?.message || ''}` })}</div>
  const rows = result.rows || []
  const pages = Math.max(1, Math.ceil(rows.length / 50))
  const current = Math.min(page, pages)
  const visible = rows.slice((current - 1) * 50, current * 50)
  return <div className="mt-3 overflow-hidden rounded-md border bg-white">
    <div className="flex flex-wrap gap-3 border-b bg-slate-50 px-3 py-2 text-xs text-slate-600"><span>{t('parser.rows', { count: result.row_count })}</span>{previewLimited && <span className="text-amber-700">{t('parser.previewLimited', { count: result.row_count })}</span>}</div>
    {rows.length === 0 ? <p className="p-4 text-sm text-slate-500">{t('parser.empty')}</p> : <div className="overflow-x-auto"><table className="w-full text-left text-xs"><thead className="bg-slate-50 text-slate-500"><tr>{(result.columns || []).map(column => <th key={column} className="border-b px-3 py-2 font-medium">{column}</th>)}</tr></thead><tbody className="divide-y">{visible.map((row, index) => <tr key={(current - 1) * 50 + index}>{(result.columns || []).map(column => <td key={column} className="px-3 py-2 font-mono whitespace-pre-wrap">{row[column] ?? ''}</td>)}</tr>)}</tbody></table></div>}
    {pages > 1 && <div className="flex items-center justify-end gap-2 border-t p-2"><Button variant="outline" size="sm" disabled={current <= 1} onClick={() => setPage(current - 1)}>{t('parser.previous')}</Button><span className="text-xs text-slate-500">{current} / {pages}</span><Button variant="outline" size="sm" disabled={current >= pages} onClick={() => setPage(current + 1)}>{t('parser.next')}</Button></div>}
  </div>
}
