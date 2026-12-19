import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

export type ParserColumn = { name: string; start?: number; length?: number }
export type ParserOperation = {
  type: string
  pattern?: string
  mode?: string
  count?: number
  delimiter?: string
  delimiter_regex?: string
  columns?: ParserColumn[]
  strict?: boolean
}
export type ParserConfig = { enabled: boolean; operations: ParserOperation[] }

const input = 'mt-1 h-9 w-full rounded-md border bg-white px-2 text-sm outline-none focus:border-blue-500'
const select = `${input} select-arrow appearance-none pr-9`
const hint = 'mt-1 block text-xs font-normal leading-4 text-slate-500'
const operationTypes = ['filter_lines', 'skip_lines', 'regex_rows', 'delimited_rows', 'fixed_width_rows']

function defaultOperation(type: string, previous?: ParserOperation): ParserOperation {
  if (type === 'filter_lines') return { type, pattern: '', mode: 'keep' }
  if (type === 'skip_lines') return { type, count: 0 }
  if (type === 'regex_rows') return { type, pattern: '', columns: previous?.columns?.length ? previous.columns : [{ name: 'port' }] }
  if (type === 'delimited_rows') return { type, delimiter: ',', columns: previous?.columns?.length ? previous.columns : [{ name: 'port' }] }
  return { type, columns: previous?.columns?.length ? previous.columns : [{ name: 'port', start: 0, length: 20 }] }
}

export function ParserEditor({ value, onChange }: { value?: ParserConfig; onChange: (value: ParserConfig) => void }) {
  const { t } = useTranslation()
  const config = value || { enabled: false, operations: [] }
  const update = (operations: ParserOperation[]) => onChange({ enabled: true, operations })
  const updateOperation = (index: number, operation: ParserOperation) => update(config.operations.map((item, i) => i === index ? operation : item))
  const move = (index: number, direction: -1 | 1) => {
    const operations = [...config.operations]
    const target = index + direction
    ;[operations[index], operations[target]] = [operations[target], operations[index]]
    update(operations)
  }
  const columnsText = (operation: ParserOperation) => (operation.columns || []).map(column => column.name).join(', ')
  const setColumns = (index: number, text: string) => updateOperation(index, { ...config.operations[index], columns: text.split(',').map(name => ({ name: name.trim() })) })
  return <div className="mt-4 rounded-lg border bg-slate-50/50 p-4">
    <label className="flex items-center gap-2 text-sm font-medium"><input type="checkbox" checked={config.enabled} onChange={event => onChange({ enabled: event.target.checked, operations: config.operations || [] })} />{t('parser.enable')}</label>
    {config.enabled && <div className="mt-4 space-y-3">
      {config.operations.map((operation, index) => <div key={index} className="rounded-lg border bg-white p-3">
        <div className="flex flex-wrap items-end gap-2">
          <label className="min-w-56 flex-1 text-xs font-medium">{t('parser.operationType')}<select aria-label={t('parser.operationType')} className={select} value={operation.type} onChange={event => updateOperation(index, defaultOperation(event.target.value, operation))}>{operationTypes.map(type => <option key={type} value={type}>{t(`parser.types.${type}`)}</option>)}</select></label>
          <Button variant="ghost" size="sm" disabled={index === 0} aria-label={t('parser.moveUp', { number: index + 1 })} onClick={() => move(index, -1)}><ArrowUp /></Button>
          <Button variant="ghost" size="sm" disabled={index === config.operations.length - 1} aria-label={t('parser.moveDown', { number: index + 1 })} onClick={() => move(index, 1)}><ArrowDown /></Button>
          <Button variant="ghost" size="sm" aria-label={t('parser.delete', { number: index + 1 })} onClick={() => update(config.operations.filter((_, i) => i !== index))}><Trash2 /></Button>
        </div>
        <div className="mt-3 grid gap-3 sm:grid-cols-2">
          {(operation.type === 'filter_lines' || operation.type === 'regex_rows') && <label className="text-xs font-medium sm:col-span-2">{t('parser.pattern')}<input aria-label={t('parser.pattern')} className={`${input} font-mono`} value={operation.pattern || ''} onChange={event => updateOperation(index, { ...operation, pattern: event.target.value })} /><span className={hint}>{operation.type === 'regex_rows' ? t('parser.rowPatternHelp') : t('parser.filterPatternHelp')}</span></label>}
          {operation.type === 'filter_lines' && <label className="text-xs font-medium">{t('parser.filterMode')}<select className={select} value={operation.mode || 'keep'} onChange={event => updateOperation(index, { ...operation, mode: event.target.value })}><option value="keep">{t('parser.keep')}</option><option value="drop">{t('parser.drop')}</option></select></label>}
          {operation.type === 'skip_lines' && <label className="text-xs font-medium">{t('parser.skipCount')}<input className={input} type="number" min="0" value={operation.count || 0} onChange={event => updateOperation(index, { ...operation, count: Number(event.target.value) })} /><span className={hint}>{t('parser.skipHelp')}</span></label>}
          {(operation.type === 'regex_rows' || operation.type === 'delimited_rows') && <label className="text-xs font-medium sm:col-span-2">{t('parser.columns')}<input aria-label={t('parser.columns')} className={input} value={columnsText(operation)} onChange={event => setColumns(index, event.target.value)} placeholder="port, status" /><span className={hint}>{t('parser.columnsHelp')}</span></label>}
          {operation.type === 'delimited_rows' && <>
            <label className="text-xs font-medium">{t('parser.delimiterType')}<select className={select} value={operation.delimiter_regex !== undefined ? 'regex' : 'literal'} onChange={event => updateOperation(index, event.target.value === 'regex' ? { ...operation, delimiter: undefined, delimiter_regex: '\\s+' } : { ...operation, delimiter: ',', delimiter_regex: undefined })}><option value="literal">{t('parser.literal')}</option><option value="regex">Regex</option></select></label>
            <label className="text-xs font-medium">{t('parser.delimiter')}<input className={`${input} font-mono`} value={operation.delimiter_regex ?? operation.delimiter ?? ''} onChange={event => updateOperation(index, operation.delimiter_regex !== undefined ? { ...operation, delimiter_regex: event.target.value } : { ...operation, delimiter: event.target.value })} /></label>
          </>}
          {(operation.type === 'delimited_rows' || operation.type === 'fixed_width_rows') && <label className="flex items-center gap-2 self-center text-xs"><input type="checkbox" checked={!!operation.strict} onChange={event => updateOperation(index, { ...operation, strict: event.target.checked })} />{t('parser.strict')}<span className="font-normal text-slate-500">— {t('parser.strictHelp')}</span></label>}
        </div>
        {operation.type === 'fixed_width_rows' && <div className="mt-3 space-y-2">{(operation.columns || []).map((column, columnIndex) => <div key={columnIndex} className="grid grid-cols-[1fr_90px_90px_36px] items-end gap-2">
          <label className="text-xs">{t('parser.columnName')}<input className={input} value={column.name} onChange={event => updateOperation(index, { ...operation, columns: operation.columns?.map((item, i) => i === columnIndex ? { ...item, name: event.target.value } : item) })} /></label>
          <label className="text-xs">{t('parser.start')}<input type="number" min="0" className={input} value={column.start || 0} onChange={event => updateOperation(index, { ...operation, columns: operation.columns?.map((item, i) => i === columnIndex ? { ...item, start: Number(event.target.value) } : item) })} /></label>
          <label className="text-xs">{t('parser.length')}<input type="number" min="1" className={input} value={column.length || 1} onChange={event => updateOperation(index, { ...operation, columns: operation.columns?.map((item, i) => i === columnIndex ? { ...item, length: Number(event.target.value) } : item) })} /></label>
          <Button variant="ghost" size="sm" aria-label={t('parser.deleteColumn', { number: columnIndex + 1 })} onClick={() => updateOperation(index, { ...operation, columns: operation.columns?.filter((_, i) => i !== columnIndex) })}><Trash2 /></Button>
        </div>)}<Button variant="outline" size="sm" onClick={() => updateOperation(index, { ...operation, columns: [...(operation.columns || []), { name: '', start: 0, length: 20 }] })}><Plus />{t('parser.addColumn')}</Button><p className="text-xs text-slate-500">{t('parser.fixedWidthHelp')}</p></div>}
      </div>)}
      <Button variant="outline" size="sm" onClick={() => update([...config.operations, defaultOperation('filter_lines')])}><Plus />{t('parser.addOperation')}</Button>
    </div>}
  </div>
}
