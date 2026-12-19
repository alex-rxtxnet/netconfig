import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { LoaderCircle } from 'lucide-react'
import type { Device } from '@/App'

type Props = { value: Device | null; onChange: (device: Device | null) => void }

export function DeviceCombobox({ value, onChange }: Props) {
  const { t } = useTranslation()
  const [text, setText] = useState('')
  const [items, setItems] = useState<Device[]>([])
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(-1)
  const [loading, setLoading] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const abort = useRef<AbortController | null>(null)
  const shownText = value ? `${value.hostname} · ${value.address} · ${value.id}` : text

  useEffect(() => {
    if (value || !open) return
    abort.current?.abort()
    const controller = new AbortController()
    abort.current = controller
    setLoading(true); setLoaded(false)
    const timer = window.setTimeout(() => {
      const params = new URLSearchParams({ q: text.trim(), page: '1', page_size: '20' })
      fetch(`/api/v1/devices?${params}`, { signal: controller.signal })
        .then(response => response.ok ? response.json() : { items: [] })
        .then(body => {
          setItems(body.items || []); setActive(-1); setLoaded(true); setLoading(false)
        })
        .catch(reason => {
          if (reason instanceof DOMException && reason.name === 'AbortError') return
          setItems([]); setLoaded(true); setLoading(false)
        })
    }, 200)
    return () => { window.clearTimeout(timer); controller.abort() }
  }, [text, open, value])

  useEffect(() => () => abort.current?.abort(), [])

  const choose = (device: Device) => {
    onChange(device); setText(''); setOpen(false); setItems([]); setActive(-1)
  }
  const edit = (next: string) => {
    setText(next); if (value) onChange(null); setOpen(true)
  }

  return <div className="relative">
    <div className="relative">
      <input role="combobox" aria-label={t('search.device')} aria-autocomplete="list"
        aria-expanded={open && !value} aria-controls="device-search-options"
        aria-activedescendant={active >= 0 ? `device-option-${active}` : undefined}
        autoComplete="off" className="mt-1.5 h-10 w-full rounded-md border bg-white px-3 pr-9 text-sm outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
        value={shownText} placeholder={t('search.deviceHint')}
        onFocus={() => setOpen(true)} onBlur={() => { setOpen(false); setActive(-1) }}
        onChange={event => edit(event.target.value)}
        onKeyDown={event => {
          if (event.key === 'ArrowDown') { event.preventDefault(); setOpen(true); setActive(current => Math.min(current + 1, items.length - 1)) }
          if (event.key === 'ArrowUp') { event.preventDefault(); setActive(current => Math.max(current - 1, 0)) }
          if (event.key === 'Enter' && open && active >= 0 && items[active]) { event.preventDefault(); choose(items[active]) }
          if (event.key === 'Escape') { setOpen(false); setActive(-1) }
        }} />
      {loading && open && !value && <LoaderCircle className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-slate-400" />}
    </div>
    {open && !value && <div id="device-search-options" role="listbox" aria-label={t('search.device')} className="absolute z-20 mt-1 max-h-72 w-full overflow-auto rounded-md border bg-white p-1 shadow-lg">
      {items.map((device, index) => <button type="button" role="option" aria-selected={active === index} id={`device-option-${index}`} key={device.id}
        className={`block w-full rounded px-3 py-2 text-left text-sm ${active === index ? 'bg-blue-50 text-blue-800' : 'hover:bg-slate-50'}`}
        onMouseDown={event => event.preventDefault()} onClick={() => choose(device)}>
        <span className="block font-medium">{device.hostname}</span><span className="block text-xs text-slate-500">{device.address} · {device.id}</span>
      </button>)}
      {loaded && !loading && items.length === 0 && <div className="px-3 py-2 text-sm text-slate-500">{t('search.noDevices')}</div>}
    </div>}
  </div>
}
