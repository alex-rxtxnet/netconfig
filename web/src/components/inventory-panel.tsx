import { useCallback, useEffect, useState } from 'react'
import { ArrowLeft } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { DataTable } from '@/components/data-table'
import { useTranslation } from 'react-i18next'
import i18n from '@/lib/i18n'

type Item = {
  id: string; hostname: string; address: string; vendor: string; model: string; profile_name: string
  transport: string; port: number; active: boolean; source_id: string; external_id: string
  missing: boolean; sync_protected: boolean; overrides: string[]; disabled_reason: string
}

async function request(url: string) {
  const response = await fetch(url)
  const body = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(body.error || i18n.t('inventory.operationFailed'))
  return body
}

export function InventoryPanel({ onBack }: { onBack?: () => void }) {
  const { t } = useTranslation()
  const [items, setItems] = useState<Item[]>([])
  const [error, setError] = useState('')
  const load = useCallback(async () => {
    try {
      setItems(await request('/api/v1/admin/inventory') || [])
      setError('')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : t('inventory.loadFailed'))
    }
  }, [])
  useEffect(() => { void load() }, [load])

  return <div>
    {onBack && <Button variant="ghost" size="sm" onClick={onBack}><ArrowLeft />{t('inventory.backToSource')}</Button>}
    {error && <div role="alert" className="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</div>}
    <DataTable rows={items} rowKey={item => item.id} searchLabel={t('inventory.search')} searchPlaceholder={t('inventory.searchPlaceholder')} searchText={item => `${item.hostname} ${item.address} ${item.vendor} ${item.model} ${item.source_id} ${item.external_id} ${item.profile_name}`} emptyMessage={t('inventory.empty')} minWidth={1080} columns={[
      { key: 'hostname', label: t('inventory.device'), sortValue: item => item.hostname, render: item => <><div className="font-medium">{item.hostname}</div><div className="mt-1 text-slate-500">{item.vendor} {item.model} · {item.id}</div></> },
      { key: 'source', label: t('inventory.source'), sortValue: item => item.source_id, render: item => <><div className="font-medium">{item.source_id}</div><div className="mt-1 font-mono text-slate-500">{item.external_id}</div></> },
      { key: 'connection', label: t('inventory.connection'), sortValue: item => `${item.transport}://${item.address}:${item.port}`, render: item => <span className="font-mono">{item.transport ? `${item.transport}://${item.address}:${item.port}` : t('inventory.notAssigned')}</span> },
      { key: 'profile', label: t('inventory.profile'), sortValue: item => item.profile_name, render: item => <><div className="font-mono">{item.profile_name || t('inventory.profileNotAssigned')}</div>{item.overrides.length > 0 && <div className="mt-1 text-blue-600">{item.overrides.length} overrides</div>}</> },
      { key: 'state', label: t('inventory.state'), sortValue: item => item.active, render: item => <><div className="flex flex-wrap gap-1"><Badge className={item.active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-500'}>{item.active ? t('inventory.active') : t('inventory.disabled')}</Badge>{item.missing && <Badge className="bg-amber-50 text-amber-700">{t('inventory.missing')}</Badge>}{item.sync_protected && <Badge className="bg-blue-50 text-blue-700">{t('inventory.protected')}</Badge>}</div>{item.disabled_reason && <div className="mt-1 text-slate-500">{item.disabled_reason === 'missing_from_source' ? t('inventory.missingFromSource') : item.disabled_reason === 'no_assignment' ? t('inventory.noAssignment') : item.disabled_reason}</div>}</> },
    ]} />
  </div>
}
