import { useTranslation } from 'react-i18next'
import { LoaderCircle } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import { runView, type PollResult, type Run } from '@/lib/run-status'

const classes: Record<PollResult, string> = {
  received: 'bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-600/20',
  partial: 'bg-amber-50 text-amber-700 ring-1 ring-inset ring-amber-600/20',
  failed: 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-600/10',
  queued: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-700/10',
  running: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-700/10',
  cancelled: 'bg-slate-100 text-slate-600',
  empty: 'bg-slate-100 text-slate-500',
}

export function RunResultBadges({ run }: { run?: Run }) {
  const { t } = useTranslation()
  const { result, changed } = runView(run)
  const label = changed ? 'changed' : result
  return <div className="flex shrink-0 flex-wrap justify-end gap-2" role="status">
    <Badge className={cn('whitespace-nowrap shadow-none', classes[result])}>
      {['queued', 'running'].includes(result) && <LoaderCircle className="mr-1 size-3 animate-spin" />}
      {t(`result.${label}`)}
    </Badge>
  </div>
}
