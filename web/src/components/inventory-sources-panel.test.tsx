// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { InventorySourcesPanel } from './inventory-sources-panel'
import { initI18n } from '@/lib/i18n'

const source = {
  id: 'lab-csv', name: 'Лабораторный CSV', type: 'csv', active: true,
  settings: { path: '/tmp/devices.csv', delimiter: ',' },
  mapping: { external_id: 'id', hostname: 'name', address: 'ip_address', vendor: 'vendor', model: 'model' },
  schedule_enabled: false, schedule_time: '03:17', timezone: 'Europe/Moscow', timeout_seconds: 30,
  max_records: 1000, missing_policy: 'disable', enable_new: true, enable_returning: true, secret_set: false,
}
const createdSource = { ...source, id: 'new-csv', name: 'Новый CSV' }
const group = { id: 'lab-credentials', name: 'Учётные данные лаборатории', username: 'admin', secret_set: true }
const enableCredential = { id: 'cisco-enable', name: 'Cisco enable', secret_set: true }
const rule = { id: 'lab-rule', source_id: 'lab-csv', priority: 100, vendor: 'MikroTik', models: ['CHR'], profile_name: 'mikrotik', transport: 'ssh', port: 22, methods: [{ transport: 'ssh', port: 22 }], credential_group_id: group.id, enable_credential_id: '', host_key_policy: 'insecure' }
const summary = { added: 1, updated: 0, disabled: 0, missing: 0, skipped: 0, errors: 0 }
const previousRun = { id: 'run-old', status: 'success', started_at: '2026-01-02T03:04:05Z', finished_at: '2026-01-02T03:04:06Z', summary }
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
const saveFailure = () => new Response(JSON.stringify({ error: 'Не удалось сохранить' }), { status: 500, headers: { 'Content-Type': 'application/json' } })

function stubSourceRequests({ failSave = false } = {}) {
  const calls: { url: string; method: string; body?: Record<string, unknown> }[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method || 'GET'
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push(body === undefined ? { url, method } : { url, method, body })
    if (url === '/api/v1/admin/inventory-sources' && method === 'GET') return json([source])
    if (url === '/api/v1/admin/credential-groups') return json([group])
    if (url === '/api/v1/admin/enable-credentials' && method === 'GET') return json([enableCredential])
    if (url === '/api/v1/admin/enable-credentials' && method === 'POST') return json({ id: 'new-enable', name: 'New enable', secret_set: true })
    if (url === '/api/v1/admin/assignment-rules') return json([rule])
    if (url === '/api/v1/admin/profiles') return json([])
    if (url === '/api/v1/admin/jump-hosts') return json([{ id: 'lab-jump', name: 'Lab jump', address: '127.0.0.1', port: 22, username: 'jump', auth_method: 'password', host_key_policy: 'insecure', timeout_seconds: 20, password_set: true, private_key_set: false, passphrase_set: false }])
    if (url === '/api/v1/admin/inventory-sources/lab-csv/runs') return json([previousRun])
    if (url === '/api/v1/admin/inventory-sources/new-csv/runs') return json([])
    if (url === '/api/v1/admin/inventory-sources' && method === 'POST') return failSave ? saveFailure() : json(createdSource)
    if (url === '/api/v1/admin/inventory-sources/lab-csv' && method === 'PUT') return failSave ? saveFailure() : json(source)
    if (url === '/api/v1/admin/inventory-sources/lab-csv/sync' && method === 'POST') return json(summary)
    if (method === 'DELETE') return new Response(null, { status: 204 })
    throw new Error(`Unexpected request: ${method} ${url}`)
  }))
  return calls
}

async function openEditor(onSynced?: () => void) {
  const Panel = InventorySourcesPanel as typeof InventorySourcesPanel & ((props: { onSynced?: () => void }) => unknown)
  render(<Panel onSynced={onSynced} />)
  await userEvent.click(await screen.findByText('Лабораторный CSV'))
  return screen.findByRole('button', { name: 'Сохранить' })
}

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

describe('InventorySourcesPanel', () => {
  it('replaces the table with an inline editor and preserves entered values on failed save', async () => {
    const user = userEvent.setup()
    stubSourceRequests({ failSave: true })
    render(<InventorySourcesPanel />)
    await user.click(await screen.findByText('Лабораторный CSV'))
    expect(screen.getByRole('region', { name: 'Лабораторный CSV' })).toBeTruthy()
    expect(screen.queryByRole('table')).toBeNull()
    expect(screen.queryByRole('textbox', { name: 'Поиск источников' })).toBeNull()
    expect(screen.queryByRole('dialog')).toBeNull()
    const name = screen.getByRole('textbox', { name: 'Название' }) as HTMLInputElement
    await user.clear(name)
    await user.type(name, 'Изменённый источник')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    expect((await within(screen.getByRole('region')).findByRole('alert')).textContent).toContain('Не удалось сохранить')
    expect(name.value).toBe('Изменённый источник')
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    await user.click(screen.getByRole('button', { name: 'Закрыть без сохранения' }))
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.getByRole('table')).toBeTruthy()
    expect(screen.getByRole('textbox', { name: 'Поиск источников' })).toBeTruthy()
  })

  it('saves and applies a source without synchronizing or opening inventory', async () => {
    const calls = stubSourceRequests()
    const onSynced = vi.fn()
    const save = await openEditor(onSynced)
    await userEvent.click(save)
    await waitFor(() => expect(calls.filter(call => call.url === '/api/v1/admin/inventory-sources' && call.method === 'GET')).toHaveLength(2))
    expect(calls).toContainEqual(expect.objectContaining({ url: '/api/v1/admin/inventory-sources/lab-csv', method: 'PUT' }))
    expect(calls.some(call => call.url.endsWith('/sync'))).toBe(false)
    expect(onSynced).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Предпросмотр' })).toBeTruthy()
  })

  it('clears dirty after a successful save and closes without confirmation', async () => {
    const user = userEvent.setup()
    stubSourceRequests()
    await openEditor()
    const dialog = screen.getByRole('region')
    const name = within(dialog).getByRole('textbox', { name: 'Название' })
    await user.clear(name)
    await user.type(name, 'Изменённый источник')
    await user.click(within(dialog).getByRole('button', { name: 'Сохранить' }))
    expect(await within(dialog).findByText('Источник сохранён и применён')).toBeTruthy()
    await user.click(within(dialog).getByRole('button', { name: 'Закрыть' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect(screen.queryByRole('region')).toBeNull()
  })

  it('preserves an entered secret after a failed save', async () => {
    const user = userEvent.setup()
    stubSourceRequests({ failSave: true })
    render(<InventorySourcesPanel />)
    await user.click(await screen.findByRole('button', { name: 'Добавить источник' }))
    const dialog = screen.getByRole('region')
    await user.selectOptions(within(dialog).getByRole('combobox', { name: 'Тип' }), 'postgresql')
    const secret = within(dialog).getByLabelText('Пароль') as HTMLInputElement
    await user.type(secret, 'new-secret')
    await user.click(within(dialog).getByRole('button', { name: 'Сохранить' }))
    expect((await within(dialog).findByRole('alert')).textContent).toContain('Не удалось сохранить')
    expect(secret.value).toBe('new-secret')
  })

  it('creates a clean source and updates its baseline', async () => {
    const user = userEvent.setup()
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    await user.click(await screen.findByText('Лабораторный CSV'))
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    await user.click(screen.getByRole('button', { name: 'Добавить источник' }))
    const dialog = screen.getByRole('region', { name: 'Новый источник' })
    expect(within(dialog).getByRole('tab', { name: 'Подключение' }).getAttribute('aria-selected')).toBe('true')
    await user.type(within(dialog).getByRole('textbox', { name: 'ID' }), 'new-csv')
    await user.type(within(dialog).getByRole('textbox', { name: 'Название' }), 'Новый CSV')
    await user.click(within(dialog).getByRole('button', { name: 'Сохранить' }))
    expect(await within(dialog).findByText('Источник сохранён и применён')).toBeTruthy()
    await user.click(within(dialog).getByRole('button', { name: 'Закрыть' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect(screen.queryByRole('region')).toBeNull()
  })

  it('saves and synchronizes a source before opening its inventory preview', async () => {
    const calls = stubSourceRequests()
    const onSynced = vi.fn()
    await openEditor(onSynced)
    await userEvent.click(screen.getByRole('button', { name: 'Предпросмотр' }))
    await waitFor(() => expect(onSynced).toHaveBeenCalledOnce())
    const relevant = calls.filter(call => call.method !== 'GET').map(call => `${call.method} ${call.url}`)
    expect(relevant).toEqual([
      'PUT /api/v1/admin/inventory-sources/lab-csv',
      'POST /api/v1/admin/inventory-sources/lab-csv/sync',
    ])
  })

  it('opens inventory immediately after synchronization even when duplicates exist', async () => {
    const onSynced = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url.endsWith('/sync') && method === 'POST') return json({ ...summary, duplicates: [{ device_id: 'new-device', other_device_id: 'existing', hostname: true, address: true }] })
      if (url === '/api/v1/admin/inventory-sources' && method === 'GET') return json([source])
      if (url === '/api/v1/admin/credential-groups' || url === '/api/v1/admin/assignment-rules' || url === '/api/v1/admin/profiles' || url === '/api/v1/admin/jump-hosts') return json([])
      if (url === '/api/v1/admin/inventory-sources/lab-csv' && method === 'PUT') return json(source)
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false)
    await openEditor(onSynced)
    await userEvent.click(screen.getByRole('button', { name: 'Предпросмотр' }))
    await waitFor(() => expect(onSynced).toHaveBeenCalledOnce())
    expect(confirm).not.toHaveBeenCalled()
  })

  it('shows connection fields for each supported SQL database', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    await userEvent.click(await screen.findByRole('button', { name: 'Добавить источник' }))
    const type = screen.getByRole('combobox', { name: 'Тип' })
    await userEvent.selectOptions(type, 'mysql')
    expect(screen.getByRole('textbox', { name: 'Сервер' })).toBeTruthy()
    expect((screen.getByRole('spinbutton', { name: 'Порт' }) as HTMLInputElement).value).toBe('3306')
    expect(screen.getByRole('combobox', { name: 'TLS' })).toBeTruthy()
    await userEvent.selectOptions(type, 'sqlite')
    expect(screen.getByRole('textbox', { name: /^Путь к файлу SQLite на сервере/ })).toBeTruthy()
    expect(screen.queryByRole('textbox', { name: 'Сервер' })).toBeNull()
    await userEvent.selectOptions(type, 'postgresql')
    expect((screen.getByRole('spinbutton', { name: 'Порт' }) as HTMLInputElement).value).toBe('5432')
    expect(screen.getByRole('combobox', { name: 'SSL' })).toBeTruthy()
  })

  it('keeps the editor open when preview synchronization fails', async () => {
    const onSynced = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url.endsWith('/sync') && method === 'POST') return new Response(JSON.stringify({ error: 'Источник недоступен' }), { status: 500, headers: { 'Content-Type': 'application/json' } })
      if (url === '/api/v1/admin/inventory-sources' && method === 'GET') return json([source])
      if (url === '/api/v1/admin/credential-groups' || url === '/api/v1/admin/assignment-rules' || url === '/api/v1/admin/profiles' || url === '/api/v1/admin/jump-hosts') return json([])
      if (url === '/api/v1/admin/inventory-sources/lab-csv' && method === 'PUT') return json(source)
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    await openEditor(onSynced)
    await userEvent.click(screen.getByRole('button', { name: 'Предпросмотр' }))
    expect((await within(screen.getByRole('region')).findByRole('alert')).textContent).toContain('Источник сохранён, но синхронизация не выполнена: Источник недоступен')
    expect(onSynced).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Предпросмотр' })).toBeTruthy()
  })

  it('keeps the tablist and footer outside the active tab scroll container', async () => {
    stubSourceRequests()
    await openEditor()
    const tablist = screen.getByRole('tablist')
    const content = tablist.nextElementSibling as HTMLElement
    const editor = screen.getByRole('region', { name: 'Лабораторный CSV' })

    expect(tablist.classList.contains('shrink-0')).toBe(true)
    expect(content.classList.contains('min-h-0')).toBe(true)
    expect(content.classList.contains('flex-1')).toBe(true)
    expect(content.classList.contains('overflow-y-auto')).toBe(true)
    expect(content.scrollTop).toBe(0)
    content.scrollTop = 120
    fireEvent.scroll(content)

    expect(content.scrollTop).toBe(120)
    expect(editor.scrollTop).toBe(0)
    expect(screen.getByRole('button', { name: 'Сохранить' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Закрыть' })).toBeTruthy()
  })

  it('does not reopen the editor when a delayed save resolves after close', async () => {
    let resolveSave!: (response: Response) => void
    const delayedSave = new Promise<Response>(resolve => { resolveSave = resolve })
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url === '/api/v1/admin/inventory-sources' && method === 'GET') return json([source])
      if (url === '/api/v1/admin/credential-groups' || url === '/api/v1/admin/assignment-rules' || url === '/api/v1/admin/profiles' || url === '/api/v1/admin/jump-hosts') return json([])
      if (url === '/api/v1/admin/inventory-sources/lab-csv' && method === 'PUT') return delayedSave
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    const save = await openEditor()
    await userEvent.click(save)
    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.queryByRole('region')).toBeNull()

    await act(async () => {
      resolveSave(json(source))
      await delayedSave
    })
    expect(screen.queryByRole('region')).toBeNull()
  })

  it('does not call onSynced when delayed preview resolves after close', async () => {
    let resolvePreview!: (response: Response) => void
    const delayedPreview = new Promise<Response>(resolve => { resolvePreview = resolve })
    const onSynced = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url === '/api/v1/admin/inventory-sources' && method === 'GET') return json([source])
      if (url === '/api/v1/admin/credential-groups' || url === '/api/v1/admin/assignment-rules' || url === '/api/v1/admin/profiles' || url === '/api/v1/admin/jump-hosts') return json([])
      if (url === '/api/v1/admin/inventory-sources/lab-csv' && method === 'PUT') return json(source)
      if (url === '/api/v1/admin/inventory-sources/lab-csv/sync' && method === 'POST') return delayedPreview
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    await openEditor(onSynced)
    await userEvent.click(screen.getByRole('button', { name: 'Предпросмотр' }))
    await waitFor(() => expect(fetch).toHaveBeenCalledWith(
      '/api/v1/admin/inventory-sources/lab-csv/sync',
      expect.objectContaining({ method: 'POST' }),
    ))
    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.queryByRole('region')).toBeNull()

    await act(async () => {
      resolvePreview(json(summary))
      await delayedPreview
    })
    expect(onSynced).not.toHaveBeenCalled()
    expect(screen.queryByRole('region')).toBeNull()
  })
})


describe('inventory source schedule', () => {
  it('explains synchronization and disables time fields while scheduling is off', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    await userEvent.click(await screen.findByText('Лабораторный CSV'))
    await userEvent.click(screen.getByRole('tab', { name: 'Расписание' }))
    expect(screen.getByText(/обновляет устройства в инвентаре, но не запускает их опрос/i)).toBeTruthy()
    expect((screen.getByLabelText(/^Время/) as HTMLInputElement).disabled).toBe(true)
    expect((screen.getByLabelText(/^Часовой пояс/) as HTMLInputElement).disabled).toBe(true)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Автоматическая синхронизация' }))
    expect((screen.getByLabelText(/^Время/) as HTMLInputElement).disabled).toBe(false)
    expect((screen.getByLabelText(/^Часовой пояс/) as HTMLInputElement).disabled).toBe(false)
  })

  it('uses the shared sortable and paginated sources table', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    expect(await screen.findByRole('button', { name: 'Сортировать по столбцу Источник' })).toBeTruthy()
    expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
  })
})


describe('credential groups and assignment rules tables', () => {
  it.each([
    { view: 'credentials' as const, search: 'Поиск групп', sort: 'Сортировать по столбцу Группа' },
    { view: 'rules' as const, search: 'Поиск правил', sort: 'Сортировать по столбцу Производитель' },
  ])('uses the shared table for $view', async ({ view, search, sort }) => {
    stubSourceRequests()
    render(<InventorySourcesPanel view={view} />)
    const field = await screen.findByRole('textbox', { name: search })
    expect(field.closest('div')?.querySelector('button')?.textContent).toContain('Добавить')
    expect(screen.getByRole('button', { name: sort })).toBeTruthy()
    expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
  })

  it.each([
    { view: 'credentials' as const, row: group.name, search: 'Поиск групп', region: group.name },
    { view: 'rules' as const, row: rule.vendor, search: 'Поиск правил', region: rule.id },
  ])('replaces the $view table with its editor and restores it on close', async ({ view, row, search, region }) => {
    const user = userEvent.setup()
    stubSourceRequests()
    render(<InventorySourcesPanel view={view} />)
    await user.click(await screen.findByText(row))
    expect(screen.getByRole('region', { name: region })).toBeTruthy()
    expect(screen.queryByRole('table')).toBeNull()
    expect(screen.queryByRole('textbox', { name: search })).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.getByRole('table')).toBeTruthy()
    expect(screen.getByRole('textbox', { name: search })).toBeTruthy()
  })

  it.each([
    { view: 'credentials' as const, row: group.name, field: 'Понятное название', value: 'Изменённая группа' },
    { view: 'rules' as const, row: rule.vendor, field: 'Производитель из источника', value: 'Изменённый производитель' },
  ])('confirms closing a dirty $view editor without losing edits accidentally', async ({ view, row, field, value }) => {
    const user = userEvent.setup()
    stubSourceRequests()
    render(<InventorySourcesPanel view={view} />)
    await user.click(await screen.findByText(row))
    const input = screen.getByRole('textbox', { name: field })
    await user.clear(input)
    await user.type(input, value)
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.getByRole('alertdialog', { name: 'Несохранённые изменения' })).toBeTruthy()
    await user.click(screen.getByRole('button', { name: 'Продолжить редактирование' }))
    expect((screen.getByRole('textbox', { name: field }) as HTMLInputElement).value).toBe(value)
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    await user.click(screen.getByRole('button', { name: 'Закрыть без сохранения' }))
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.getByRole('table')).toBeTruthy()
  })
})


describe('inventory source editor layout', () => {
  it('keeps history in the general log instead of a separate editor tab', async () => {
    stubSourceRequests()
    await openEditor()
    expect(screen.queryByRole('tab', { name: 'История' })).toBeNull()
  })

  it('aligns every source checkbox with the adjacent input controls', async () => {
    stubSourceRequests()
    await openEditor()
    const active = screen.getByRole('checkbox', { name: 'Источник активен' })
    expect(['h-10', 'items-center', 'self-end'].every(name => active.closest('label')!.classList.contains(name))).toBe(true)
    await userEvent.click(screen.getByRole('tab', { name: 'Расписание' }))
    for (const name of ['Автоматическая синхронизация', 'Включать новые устройства', 'Включать вернувшиеся устройства']) {
      const label = screen.getByRole('checkbox', { name }).closest('label')!
      expect(['h-10', 'items-center', 'self-end'].every(className => label.classList.contains(className))).toBe(true)
    }
  })
})


describe('inventory source guidance', () => {
  it('explains connection fields for CSV, SQL and NetBox and schedule settings', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    await userEvent.click(await screen.findByText('Лабораторный CSV'))
    expect(screen.getByText('Уникальный идентификатор источника. После создания изменить его нельзя.')).toBeTruthy()
    expect(screen.getByText('Путь к CSV-файлу на сервере NetConfig, а не на вашем компьютере.')).toBeTruthy()
    expect(screen.getByText('Символ между колонками CSV, обычно запятая или точка с запятой.')).toBeTruthy()

    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    await userEvent.click(screen.getByRole('button', { name: 'Добавить источник' }))
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Тип' }), 'postgresql')
    expect(screen.getByText('IP-адрес или DNS-имя сервера базы данных.')).toBeTruthy()
    expect(screen.getByText('Запрос должен вернуть колонки, указанные на вкладке «Соответствие полей».')).toBeTruthy()
    expect(screen.getByText('require шифрует соединение; verify-full дополнительно проверяет имя сервера в сертификате.')).toBeTruthy()

    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Тип' }), 'netbox')
    expect(screen.getByText('Базовый адрес NetBox без пути API, например https://netbox.example.local.')).toBeTruthy()
    expect(screen.getByText('Токен NetBox с правом чтения устройств. Оставьте пустым, чтобы сохранить текущий.')).toBeTruthy()
    expect(screen.getByText('Используйте только для стенда: HTTP передаёт токен без шифрования.')).toBeTruthy()

    await userEvent.click(screen.getByRole('tab', { name: 'Соответствие полей' }))
    expect(screen.getByText('Колонка со стабильным уникальным ID записи в источнике.')).toBeTruthy()
    await userEvent.click(screen.getByRole('tab', { name: 'Расписание' }))
    expect(screen.getByText('Включает ежедневное обновление инвентаря из этого источника.')).toBeTruthy()
    expect(screen.getByText('Что делать с устройством, которого больше нет в результатах синхронизации.')).toBeTruthy()
  })

  it('hides credential tabs while a login group is being edited and restores them on close', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel view="credentials" />)
    await userEvent.click(await screen.findByText(group.name))
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Группы входа' })).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Enable-пароли' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.getByRole('tab', { name: 'Группы входа' })).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Enable-пароли' })).toBeTruthy()
  })
})


describe('InventorySourcesPanel bulk deletion', () => {
  it.each([
    { view: 'sources' as const, search: 'Поиск источников', label: 'Выбрать Лабораторный CSV', endpoint: '/api/v1/admin/inventory-sources/lab-csv' },
    { view: 'credentials' as const, search: 'Поиск групп', label: 'Выбрать Учётные данные лаборатории', endpoint: '/api/v1/admin/credential-groups/lab-credentials' },
    { view: 'rules' as const, search: 'Поиск правил', label: 'Выбрать lab-rule', endpoint: '/api/v1/admin/assignment-rules/lab-rule' },
  ])('bulk deletes selected rows in $view without opening the editor', async ({ view, search, label, endpoint }) => {
    const user = userEvent.setup()
    const calls = stubSourceRequests()
    vi.stubGlobal('confirm', vi.fn(() => true))
    render(<InventorySourcesPanel view={view} />)
    await screen.findByRole('textbox', { name: search })
    await user.click(screen.getByRole('checkbox', { name: label }))
    expect(screen.queryByRole('region')).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Удалить выбранные (1)' }))
    await waitFor(() => expect(calls).toContainEqual(expect.objectContaining({ url: endpoint, method: 'DELETE' })))
    expect(screen.queryByRole('region')).toBeNull()
  })

  it('does not call DELETE when confirmation is cancelled', async () => {
    const calls = stubSourceRequests()
    vi.stubGlobal('confirm', vi.fn(() => false))
    render(<InventorySourcesPanel />)
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать Лабораторный CSV' }))
    await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранные (1)' }))
    expect(calls.some(call => call.method === 'DELETE')).toBe(false)
  })

  it('selects the visible page', async () => {
    stubSourceRequests()
    render(<InventorySourcesPanel />)
    const page = await screen.findByRole('checkbox', { name: 'Выбрать все строки на странице' })
    await userEvent.click(page)
    expect(screen.getByRole('checkbox', { name: 'Выбрать Лабораторный CSV' })).toHaveProperty('checked', true)
    expect(screen.getByRole('button', { name: 'Удалить выбранные (1)' })).toBeTruthy()
  })

  it('keeps failed rows selected after a partial failure', async () => {
    const user = userEvent.setup()
    const second = { ...source, id: 'used', name: 'Используемый источник' }
    vi.stubGlobal('confirm', vi.fn(() => true))
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (method === 'DELETE' && url.endsWith('/used')) return new Response(JSON.stringify({ error: 'используется правилом' }), { status: 409 })
      if (method === 'DELETE') return new Response(null, { status: 204 })
      if (url === '/api/v1/admin/inventory-sources') return json([source, second])
      if (url === '/api/v1/admin/credential-groups' || url === '/api/v1/admin/assignment-rules' || url === '/api/v1/admin/profiles' || url === '/api/v1/admin/jump-hosts') return json([])
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    render(<InventorySourcesPanel />)
    await user.click(await screen.findByRole('checkbox', { name: 'Выбрать Лабораторный CSV' }))
    await user.click(screen.getByRole('checkbox', { name: 'Выбрать Используемый источник' }))
    await user.click(screen.getByRole('button', { name: 'Удалить выбранные (2)' }))
    expect(await screen.findByText(/Не удалось удалить:/)).toBeTruthy()
    expect(screen.getByText('Удалено: 1')).toBeTruthy()
    expect(screen.getByRole('checkbox', { name: 'Выбрать Используемый источник' })).toHaveProperty('checked', true)
  })
})


describe('separate enable credentials', () => {
  it('creates and bulk deletes enable credentials in a dedicated tab', async () => {
    const user = userEvent.setup()
    const calls = stubSourceRequests()
    vi.stubGlobal('confirm', vi.fn(() => true))
    render(<InventorySourcesPanel view="credentials" />)
    await screen.findByRole('textbox', { name: 'Поиск групп' })
    await user.click(screen.getByRole('tab', { name: 'Enable-пароли' }))
    expect(await screen.findByText('Cisco enable')).toBeTruthy()
    await user.click(screen.getByRole('button', { name: 'Добавить' }))
    await user.type(screen.getByRole('textbox', { name: 'ID' }), 'new-enable')
    await user.type(screen.getByRole('textbox', { name: 'Понятное название' }), 'New enable')
    await user.click(screen.getByRole('button', { name: 'Добавить пароль' }))
    await user.type(screen.getByLabelText('Новый пароль 1'), 'new-secret')
    await user.click(screen.getByRole('button', { name: 'Сохранить' }))
    await waitFor(() => expect(calls).toContainEqual(expect.objectContaining({ url: '/api/v1/admin/enable-credentials', method: 'POST' })))
    await user.click(screen.getByRole('checkbox', { name: 'Выбрать Cisco enable' }))
    await user.click(screen.getByRole('button', { name: 'Удалить выбранные (1)' }))
    await waitFor(() => expect(calls).toContainEqual(expect.objectContaining({ url: '/api/v1/admin/enable-credentials/cisco-enable', method: 'DELETE' })))
  })

  it('hides credential tabs while an enable credential is being edited and restores them on close', async () => {
    const user = userEvent.setup()
    stubSourceRequests()
    render(<InventorySourcesPanel view="credentials" />)
    await user.click(await screen.findByRole('tab', { name: 'Enable-пароли' }))
    await user.click(await screen.findByText('Cisco enable'))
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Группы входа' })).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Enable-пароли' })).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.getByRole('tab', { name: 'Группы входа' })).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Enable-пароли' })).toBeTruthy()
  })

  it('keeps enable secrets out of login groups and assignment rules', async () => {
    const user = userEvent.setup()
    stubSourceRequests()
    render(<InventorySourcesPanel view="credentials" />)
    await user.click(await screen.findByText(group.name))
    expect(screen.queryByText(/Enable-пароли, по одному/)).toBeNull()
    expect(screen.queryByRole('checkbox', { name: /Очистить сохранённые/ })).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Закрыть' }))
    cleanup()
    render(<InventorySourcesPanel view="rules" />)
    await user.click(await screen.findByText(rule.vendor))
    expect(screen.queryByRole('combobox', { name: 'Enable-пароль' })).toBeNull()
    expect(screen.getByText('Уникальный идентификатор правила, например: lab-cisco.')).toBeTruthy()
    expect(screen.getByText('Пусто — правило применяется к любой модели.')).toBeTruthy()
    expect(screen.getByText('Определяет команды и обработку вывода устройства.')).toBeTruthy()
  })
})


it('adds an ssh jump method and saves its host id', async () => {
  const user = userEvent.setup()
  const calls = stubSourceRequests()
  render(<InventorySourcesPanel view="rules" />)
  await user.click(await screen.findByText(rule.vendor))
  await user.click(screen.getByRole('button', { name: 'Добавить способ' }))
  const methods = screen.getAllByLabelText('Протокол')
  await user.selectOptions(methods.at(-1)!, 'ssh-jump')
  await user.selectOptions(screen.getByLabelText('Jump host'), 'lab-jump')
  expect(screen.queryByLabelText('Порт целевого устройства')).toBeNull()
  await user.click(screen.getByRole('button', { name: 'Сохранить' }))
  const put = calls.find(call => call.url.endsWith('/assignment-rules/lab-rule') && call.method === 'PUT')
  expect(put?.body?.methods).toEqual([{ transport: 'ssh', port: 22 }, { transport: 'ssh-jump', port: 22, jump_host_id: 'lab-jump' }])
})


it('renders source and credential controls in English', async () => {
  await initI18n('en')
  stubSourceRequests()
  render(<InventorySourcesPanel />)
  expect(await screen.findByRole('textbox', { name: 'Search sources' })).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Add source' })).toBeTruthy()
  cleanup()
  render(<InventorySourcesPanel view="credentials" />)
  expect(await screen.findByRole('textbox', { name: 'Search groups' })).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Enable passwords' })).toBeTruthy()
})
