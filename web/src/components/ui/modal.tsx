import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { createPortal } from 'react-dom'
import { X } from 'lucide-react'
import { Button } from './button'

const focusableSelector = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

function getFocusable(container: HTMLElement | null) {
  return container ? Array.from(container.querySelectorAll<HTMLElement>(focusableSelector)) : []
}

export function Modal({ title, description, onClose, children, footer, dirty = false }: {
  title: string; description?: string; onClose: () => void; children: ReactNode
  footer?: ReactNode; dirty?: boolean
}) {
  const { t } = useTranslation()
  const [confirming, setConfirming] = useState(false)
  const panel = useRef<HTMLDivElement>(null)
  const confirmation = useRef<HTMLDivElement>(null)
  const confirmationTrigger = useRef<HTMLElement | null>(null)
  const requestClose = () => {
    if (dirty) {
      confirmationTrigger.current = document.activeElement as HTMLElement | null
      setConfirming(true)
    } else {
      onClose()
    }
  }
  const requestCloseRef = useRef(requestClose)
  requestCloseRef.current = requestClose

  useEffect(() => {
    const previous = document.activeElement as HTMLElement | null
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    panel.current?.focus()
    const key = (event: KeyboardEvent) => {
      if (event.key === 'Escape') requestCloseRef.current()
      if (event.key !== 'Tab') return

      const activePanel = confirmation.current ?? panel.current
      const focusable = getFocusable(activePanel)
      if (!activePanel) return
      if (focusable.length === 0) {
        event.preventDefault()
        activePanel.focus()
        return
      }

      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      const active = document.activeElement
      if (event.shiftKey && (active === first || !activePanel.contains(active))) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && (active === last || !activePanel.contains(active))) {
        event.preventDefault()
        first.focus()
      }
    }
    document.addEventListener('keydown', key)
    return () => {
      document.body.style.overflow = overflow
      document.removeEventListener('keydown', key)
      previous?.focus()
    }
  }, [])

  useEffect(() => {
    if (confirming) {
      getFocusable(confirmation.current)[0]?.focus()
    } else if (confirmationTrigger.current) {
      confirmationTrigger.current.focus()
      confirmationTrigger.current = null
    }
  }, [confirming])

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-3 sm:p-6" onMouseDown={event => { if (event.target === event.currentTarget) requestClose() }}>
      <div ref={panel} tabIndex={-1} role="dialog" aria-modal="true" aria-label={title} className="flex max-h-[94vh] w-full max-w-6xl flex-col rounded-xl bg-white shadow-2xl outline-none">
        <div className="flex items-center justify-between border-b px-5 py-4">
          <div>
            <h2 className="font-medium">{title}</h2>
            {description && <p className="mt-1 text-xs text-slate-500">{description}</p>}
          </div>
          <Button variant="ghost" size="sm" aria-label={t('modal.close')} onClick={requestClose}><X /></Button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
        {footer && <div className="border-t bg-slate-50 px-5 py-4">{footer}</div>}
      </div>
      {confirming && (
        <div ref={confirmation} tabIndex={-1} role="alertdialog" aria-label={t('modal.unsaved')} className="absolute inset-0 grid place-items-center bg-slate-950/40 p-4">
          <div className="rounded-xl bg-white p-6 shadow-xl">
            <h3 className="font-medium">{t('modal.closeWithoutSaving')}</h3>
            <p className="mt-2 text-sm text-slate-600">{t('modal.changesLost')}</p>
            <div className="mt-5 flex gap-2">
              <Button variant="outline" onClick={() => setConfirming(false)}>{t('modal.continueEditing')}</Button>
              <Button className="bg-red-600" onClick={onClose}>{t('common.closeWithoutSavingAction')}</Button>
            </div>
          </div>
        </div>
      )}
    </div>,
    document.body,
  )
}
