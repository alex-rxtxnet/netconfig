// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { ProfilesPanel } from './profiles-panel'
import { initI18n } from '@/lib/i18n'

afterEach(() => { cleanup(); vi.unstubAllGlobals() })

it('uses the shared sortable and paginated profiles table', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([{ id: 'mikrotik', yaml: 'name: MikroTik\ncommands: []\n', version: 1, updated_by: 'admin' }]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  const search = await screen.findByRole('textbox', { name: 'Поиск профилей' })
  expect(search.closest('div')?.querySelector('button')?.textContent).toContain('Новый профиль')
  expect(screen.getByRole('button', { name: 'Сортировать по столбцу Профиль' })).toBeTruthy()
  expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
})


it('hides a technical ID when it duplicates the display name', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
    { id: 'eltex', yaml: 'name: Eltex\ncommands: []\n', version: 1, updated_by: 'admin' },
    { id: 'lab-r1', yaml: 'name: Cisco R1 Lab\ncommands: []\n', version: 1, updated_by: 'admin' },
  ]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  expect(await screen.findByText('Eltex')).toBeTruthy()
  expect(screen.queryByText('eltex')).toBeNull()
  expect(screen.getByText('lab-r1')).toBeTruthy()
})

it('replaces the profiles table with the editor and restores it on close', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
    { id: 'mikrotik', yaml: 'name: MikroTik\ncommands: []\n', version: 1, updated_by: 'admin' },
  ]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('MikroTik'))
  expect(screen.queryByRole('textbox', { name: 'Поиск профилей' })).toBeNull()
  expect(screen.getByRole('textbox', { name: 'Название' })).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
  expect(screen.getByRole('textbox', { name: 'Поиск профилей' })).toBeTruthy()
})

it('confirms closing a dirty profile without losing edits accidentally', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
    { id: 'mikrotik', yaml: 'name: MikroTik\ncommands: []\n', version: 1, updated_by: 'admin' },
  ]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('MikroTik'))
  await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
  expect(screen.queryByRole('alertdialog', { name: 'Несохранённые изменения' })).toBeNull()

  await userEvent.click(screen.getByText('MikroTik'))
  const name = screen.getByRole('textbox', { name: 'Название' })
  await userEvent.clear(name)
  await userEvent.type(name, 'MikroTik changed')
  await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
  expect(screen.getByRole('alertdialog', { name: 'Несохранённые изменения' })).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Продолжить редактирование' }))
  expect(name).toHaveProperty('value', 'MikroTik changed')

  await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
  await userEvent.click(screen.getByRole('button', { name: 'Закрыть без сохранения' }))
  expect(screen.queryByRole('button', { name: 'Сохранить' })).toBeNull()
})


it('bulk deletes selected profiles and keeps failed rows selected', async () => {
  const user = userEvent.setup()
  const calls: { url: string; method: string }[] = []
  vi.stubGlobal('confirm', vi.fn(() => true))
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input); const method = init?.method || 'GET'
    calls.push({ url, method })
    if (method === 'DELETE' && url.endsWith('/used')) return new Response(JSON.stringify({ error: 'используется правилом' }), { status: 409 })
    if (method === 'DELETE') return new Response(null, { status: 204 })
    return new Response(JSON.stringify([
      { id: 'free', yaml: 'name: Free\ncommands: []\n', version: 1, updated_by: 'admin' },
      { id: 'used', yaml: 'name: Used\ncommands: []\n', version: 1, updated_by: 'admin' },
    ]), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }))
  render(<ProfilesPanel />)
  await user.click(await screen.findByRole('checkbox', { name: 'Выбрать free' }))
  await user.click(screen.getByRole('checkbox', { name: 'Выбрать used' }))
  expect(screen.queryByRole('textbox', { name: 'Название' })).toBeNull()
  await user.click(screen.getByRole('button', { name: 'Удалить выбранные (2)' }))
  expect(await screen.findByText(/Не удалось удалить:/)).toBeTruthy()
  expect(screen.getByRole('checkbox', { name: 'Выбрать used' })).toHaveProperty('checked', true)
  expect(calls).toContainEqual({ url: '/api/v1/admin/profiles/free', method: 'DELETE' })
})

it('keeps profile editing visual without copy or YAML controls', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
    { id: 'cisco', yaml: 'name: Cisco\ncommands: []\n', version: 1, updated_by: 'admin' },
  ]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  expect(screen.queryByRole('button', { name: 'Копировать' })).toBeNull()
  expect(screen.queryByRole('tab', { name: 'YAML' })).toBeNull()
  expect(screen.queryByRole('textbox', { name: 'YAML профиля' })).toBeNull()
  expect(screen.getByText('Шаблоны помогают распознать приглашения устройства и вовремя отправить следующую команду.')).toBeTruthy()
})

it('explains every profile field and command setting', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([
    { id: 'cisco', yaml: 'name: Cisco\ncommands:\n  - id: config\n    command: show running-config\n    output: config.txt\n', version: 1, updated_by: 'admin' },
  ]), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  await userEvent.click(screen.getByRole('checkbox', { name: 'Переходить в привилегированный режим enable' }))
  const hints = [
    'Понятное имя профиля для списка и правил назначения.',
    'Сколько ждать перед новым подключением, например 2s или 500ms.',
    'Ограничение числа подключений за один опрос.',
    'Выполняются после enable при каждом подключении. Их вывод не сохраняется как снимок и не создаёт отдельный результат.',
    'Шаблон строки входа, после которой отправляется имя пользователя.',
    'Шаблон запроса пароля при входе.',
    'Дополнительный запрос устройства перед началом работы, если он есть.',
    'Команда перехода в привилегированный режим, обычно enable.',
    'Шаблон запроса пароля после команды enable.',
    'ID используется в результатах, «Файл» задаёт имя сохранённого вывода, «Таймаут» — время выполнения. «Обязательная» означает, что ошибка этой команды делает весь опрос неуспешным.',
  ]
  for (const hint of hints) expect(screen.getByText(hint)).toBeTruthy()
  await userEvent.click(screen.getByRole('tab', { name: 'Replacement' }))
  await userEvent.click(screen.getByRole('button', { name: 'Добавить правило' }))
  expect(screen.getByText('Регулярное выражение для поиска изменяемых или секретных данных.')).toBeTruthy()
  expect(screen.getByText('Текст, который будет сохранён вместо найденного фрагмента.')).toBeTruthy()
})

it('shows post-processing help once above the commands instead of repeating it per command', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/v1/admin/enable-credentials') return new Response('[]', { status: 200 })
    return new Response(JSON.stringify([{ id: 'cisco', yaml: 'name: Cisco\ncommands:\n  - id: config\n    command: show running-config\n    output: config.txt\n  - id: ports\n    command: show interfaces\n    output: ports.txt\n', version: 1, updated_by: 'admin' }]), { status: 200 })
  }))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  expect(screen.getAllByText('Операции выполняются сверху вниз после очистки и маскирования. Последняя операция должна сформировать таблицу. Исходный вывод сохраняется даже при ошибке парсера.')).toHaveLength(1)
})

it('selects an enable credential group in the profile and saves its ID', async () => {
  const calls: { url: string; body?: string }[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    calls.push({ url, body: init?.body?.toString() })
    if (url === '/api/v1/admin/enable-credentials') return new Response(JSON.stringify([
      { id: 'cisco-enable', name: 'Cisco enable', secret_set: true },
      { id: 'backup-enable', name: 'Backup enable', secret_set: true },
    ]), { status: 200, headers: { 'Content-Type': 'application/json' } })
    if (url === '/api/v1/admin/profiles/cisco') return new Response(JSON.stringify({ id: 'cisco', yaml: init?.body ? JSON.parse(init.body.toString()).yaml : '', version: 2, updated_by: 'admin' }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    return new Response(JSON.stringify([
      { id: 'cisco', yaml: 'name: Cisco\nenable:\n  enabled: true\n  command: enable\n  credential_id: cisco-enable\ncommands: []\n', version: 1, updated_by: 'admin' },
    ]), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  const select = await screen.findByRole('combobox', { name: 'Группа enable-паролей' })
  expect(select).toHaveProperty('value', 'cisco-enable')
  await userEvent.selectOptions(select, 'backup-enable')
  await userEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  const save = calls.find(call => call.url === '/api/v1/admin/profiles/cisco')
  expect(save?.body).toContain('credential_id: backup-enable')
})

it('saves parser configuration in command YAML', async () => {
  const calls: { url: string; body?: string }[] = []
  const yaml = 'name: Cisco\ncommands:\n  - id: ports\n    command: show interfaces\n    output: ports.txt\n'
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    calls.push({ url, body: init?.body?.toString() })
    if (url === '/api/v1/admin/profiles/cisco') return new Response(JSON.stringify({ id: 'cisco', yaml: init?.body ? JSON.parse(init.body.toString()).yaml : yaml, version: 2, updated_by: 'admin' }), { status: 200 })
    if (url === '/api/v1/admin/enable-credentials') return new Response('[]', { status: 200 })
    return new Response(JSON.stringify([{ id: 'cisco', yaml, version: 1, updated_by: 'admin' }]), { status: 200 })
  }))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  await userEvent.click(screen.getByRole('checkbox', { name: 'Постобработка вывода' }))
  await userEvent.click(screen.getByRole('button', { name: 'Добавить операцию' }))
  await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Тип операции' }), 'delimited_rows')
  await userEvent.clear(screen.getByRole('textbox', { name: 'Колонки через запятую' }))
  await userEvent.type(screen.getByRole('textbox', { name: 'Колонки через запятую' }), 'port, status')
  await userEvent.click(screen.getByRole('button', { name: 'Сохранить' }))
  const save = calls.find(call => call.url === '/api/v1/admin/profiles/cisco' && call.body)
  expect(save?.body).toContain('enabled: true')
  expect(save?.body).toContain('type: delimited_rows')
  expect(save?.body).toContain('name: port')
  expect(save?.body).toContain('name: status')
})

it('shows parsed rows alongside raw profile test output', async () => {
  const yaml = 'name: Cisco\ncommands:\n  - id: ports\n    command: show interfaces\n    output: ports.txt\n'
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/api/v1/admin/enable-credentials') return new Response('[]', { status: 200 })
    if (url.startsWith('/api/v1/devices?')) return new Response(JSON.stringify({ items: [{ id: 'sw-1', hostname: 'Switch 1', address: '10.0.0.1', vendor: 'Cisco', model: 'IOS' }] }), { status: 200 })
    if (url === '/api/v1/admin/profiles/test') return new Response(JSON.stringify({ status: 'success', results: [{ command_id: 'ports', session: 1, status: 'success', data: btoa('eth1,up\neth2,down'), parser_status: 'success', parsed: { status: 'success', columns: ['port', 'status'], rows: [{ port: 'eth1', status: 'up' }, { port: 'eth2', status: 'down' }], row_count: 2 } }] }), { status: 200 })
    return new Response(JSON.stringify([{ id: 'cisco', yaml, version: 1, updated_by: 'admin' }]), { status: 200 })
  }))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByText('Cisco'))
  await userEvent.click(screen.getByRole('button', { name: 'Проверить' }))
  await userEvent.click(await screen.findByText('Switch 1'))
  await userEvent.click(screen.getByRole('button', { name: 'Запустить проверку на Switch 1' }))
  expect(await screen.findByText(/eth1,up/)).toBeTruthy()
  expect(screen.getByRole('columnheader', { name: 'port' })).toBeTruthy()
  expect(screen.getByRole('cell', { name: 'eth2' })).toBeTruthy()
  expect(screen.getByText('Парсер: success')).toBeTruthy()
})

it('does not delete profiles when confirmation is cancelled', async () => {
  const calls: { url: string; method: string }[] = []
  vi.stubGlobal('confirm', vi.fn(() => false))
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input); const method = init?.method || 'GET'
    calls.push({ url, method })
    return new Response(JSON.stringify([{ id: 'mikrotik', yaml: 'name: MikroTik\ncommands: []\n', version: 1, updated_by: 'admin' }]), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }))
  render(<ProfilesPanel />)
  await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать mikrotik' }))
  await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранные (1)' }))
  expect(calls.some(call => call.method === 'DELETE')).toBe(false)
})


it('renders profile controls in English', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify([{ id: 'cisco', yaml: 'name: Cisco\ncommands: []\n', version: 1, updated_by: 'admin' }]), { status: 200 })))
  render(<ProfilesPanel />)
  expect(await screen.findByRole('textbox', { name: 'Search profiles' })).toBeTruthy()
  await userEvent.click(screen.getByText('Cisco'))
  expect(screen.getByRole('textbox', { name: 'Name' })).toBeTruthy()
  expect(screen.getByText('Interactive CLI')).toBeTruthy()
  expect(screen.getByRole('button', { name: 'Test' })).toBeTruthy()
})
