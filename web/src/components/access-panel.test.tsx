// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AccessPanel } from './access-panel'
import { AuthPolicySettings } from './external-auth-settings'
import { initI18n } from '@/lib/i18n'

const users = [
  { id: 'admin-id', username: 'admin', role: 'admin', active: true },
  { id: 'viewer-id', username: 'viewer-test', role: 'viewer', active: true },
]
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })

afterEach(() => { cleanup(); vi.unstubAllGlobals(); vi.restoreAllMocks() })

describe('AccessPanel', () => {
  it('opens a user editor without a duplicate delete action', async () => {
    const calls: { url: string; method: string }[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      calls.push({ url, method })
      if (url === '/api/v1/admin/users' && method === 'GET') return json(users)
      if (url === '/api/v1/admin/users/viewer-id' && method === 'DELETE') return new Response(null, { status: 204 })
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AccessPanel />)

    expect(await screen.findByText('viewer-test')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Сортировать по столбцу Действия' })).toBeNull()
    await userEvent.click(screen.getByText('viewer-test'))
    expect(screen.getByRole('heading', { name: 'Изменить пользователя' })).toBeTruthy()
    expect(screen.getByRole('combobox', { name: 'Роль пользователя' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Сохранить пользователя' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Удалить пользователя' })).toBeNull()
  })

  it('replaces the users table with the create form and restores it on close', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(users)))
    render(<AccessPanel />)
    expect(await screen.findByRole('textbox', { name: 'Поиск пользователей' })).toBeTruthy()
    expect(screen.queryByRole('textbox', { name: 'Имя нового пользователя' })).toBeNull()

    await userEvent.click(screen.getByRole('button', { name: 'Новый пользователь' }))
    expect(screen.queryByRole('textbox', { name: 'Поиск пользователей' })).toBeNull()
    expect(screen.getByRole('textbox', { name: 'Имя нового пользователя' })).toBeTruthy()

    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    expect(screen.getByRole('textbox', { name: 'Поиск пользователей' })).toBeTruthy()
  })

  it('uses the shared searchable, sortable and paginated users table', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => json(users)))
    render(<AccessPanel />)
    expect(await screen.findByRole('textbox', { name: 'Поиск пользователей' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Сортировать по столбцу Пользователь' })).toBeTruthy()
    expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
  })

  it('deletes selected users after confirmation', async () => {
    let remaining = [...users]
    const calls: { url: string; method: string }[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      calls.push({ url, method })
      if (url === '/api/v1/admin/users' && method === 'GET') return json(remaining)
      if (method === 'DELETE' && (url === '/api/v1/admin/users/admin-id' || url === '/api/v1/admin/users/viewer-id')) {
        remaining = remaining.filter(user => !url.endsWith(user.id))
        return new Response(null, { status: 204 })
      }
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AccessPanel />)

    await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать все строки на странице' }))
    await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранных (2)' }))
    await screen.findByText('Пользователи не найдены')
    expect(calls).toContainEqual({ url: '/api/v1/admin/users/admin-id', method: 'DELETE' })
    expect(calls).toContainEqual({ url: '/api/v1/admin/users/viewer-id', method: 'DELETE' })
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining('admin'))
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining('viewer-test'))
    expect(screen.getByRole('status').textContent).toContain('Удалено пользователей: 2')
  })

  it('keeps failed users selected and reports partial deletion errors', async () => {
    let remaining = [...users]
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url === '/api/v1/admin/users' && method === 'GET') return json(remaining)
      if (url === '/api/v1/admin/users/admin-id' && method === 'DELETE') {
        remaining = remaining.filter(user => user.id !== 'admin-id')
        return new Response(null, { status: 204 })
      }
      if (url === '/api/v1/admin/users/viewer-id' && method === 'DELETE') return new Response(JSON.stringify({ error: 'protected user' }), { status: 500, headers: { 'Content-Type': 'application/json' } })
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AccessPanel />)

    await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать все строки на странице' }))
    await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранных (2)' }))
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('viewer-test')
    expect(alert.textContent).toContain('protected user')
    expect(screen.queryByText('admin')).toBeNull()
    expect(screen.getByText('viewer-test')).toBeTruthy()
    expect(screen.getByRole('checkbox', { name: 'Выбрать viewer-test' })).toHaveProperty('checked', true)
    expect(screen.getByRole('button', { name: 'Удалить выбранных (1)' })).toBeTruthy()
  })

  it('uses the shared searchable, sortable and paginated RADIUS table', async () => {
    const servers = [{ id: 'radius-1', name: 'FreeRADIUS-1', enabled: true, address: '203.0.113.190:1812', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' }]
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/radius') return json(servers)
      throw new Error(`Unexpected request: ${url}`)
    }))
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'RADIUS' }))

    expect(await screen.findByRole('textbox', { name: 'Поиск RADIUS-серверов' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Сортировать по столбцу Имя' })).toBeTruthy()
    expect(screen.getByText(/Строк на странице:/)).toBeTruthy()
  })

  it('opens a RADIUS server from a clean table row and keeps deletion inside the editor', async () => {
    const servers = [{ id: 'radius-1', name: 'FreeRADIUS-1', enabled: true, address: '203.0.113.190:1812', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' }]
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/radius') return json(servers)
      throw new Error(`Unexpected request: ${url}`)
    }))
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'RADIUS' }))

    expect(await screen.findByText('FreeRADIUS-1')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Сортировать по столбцу Действия' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Удалить FreeRADIUS-1' })).toBeNull()

    await userEvent.click(screen.getByText('FreeRADIUS-1'))
    expect(screen.getByRole('heading', { name: 'Изменить RADIUS' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Удалить сервер' })).toBeNull()
  })

  it('deletes selected RADIUS servers after confirmation', async () => {
    const servers = [
      { id: 'radius-1', name: 'FreeRADIUS-1', enabled: true, address: '203.0.113.190:1812', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' },
      { id: 'radius-2', name: 'FreeRADIUS-2', enabled: true, address: '203.0.113.190:1813', priority: 20, timeout_seconds: 5, role_map: {}, default_role: 'viewer' },
    ]
    let remaining = [...servers]
    const calls: { url: string; method: string }[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      calls.push({ url, method })
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/radius' && method === 'GET') return json(remaining)
      if (url === '/api/v1/admin/auth/radius/radius-1' && method === 'DELETE') {
        remaining = remaining.filter(server => server.id !== 'radius-1')
        return new Response(null, { status: 204 })
      }
      if (url === '/api/v1/admin/auth/radius/radius-2' && method === 'DELETE') {
        remaining = remaining.filter(server => server.id !== 'radius-2')
        return new Response(null, { status: 204 })
      }
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'RADIUS' }))
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать FreeRADIUS-1' }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Выбрать FreeRADIUS-2' }))
    await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранные (2)' }))

    await screen.findByText('RADIUS-серверы не настроены')
    expect(calls).toContainEqual({ url: '/api/v1/admin/auth/radius/radius-1', method: 'DELETE' })
    expect(calls).toContainEqual({ url: '/api/v1/admin/auth/radius/radius-2', method: 'DELETE' })
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining('FreeRADIUS-1'))
    expect(window.confirm).toHaveBeenCalledWith(expect.stringContaining('FreeRADIUS-2'))
    expect(screen.getByRole('status').textContent).toContain('Удалено RADIUS-серверов: 2')
  })

  it('keeps failed RADIUS servers selected and reports partial deletion errors', async () => {
    const servers = [
      { id: 'radius-1', name: 'FreeRADIUS-1', enabled: true, address: '203.0.113.190:1812', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' },
      { id: 'radius-2', name: 'FreeRADIUS-2', enabled: true, address: '203.0.113.190:1813', priority: 20, timeout_seconds: 5, role_map: {}, default_role: 'viewer' },
    ]
    let remaining = [...servers]
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = init?.method || 'GET'
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/radius' && method === 'GET') return json(remaining)
      if (url === '/api/v1/admin/auth/radius/radius-1' && method === 'DELETE') {
        remaining = remaining.filter(server => server.id !== 'radius-1')
        return new Response(null, { status: 204 })
      }
      if (url === '/api/v1/admin/auth/radius/radius-2' && method === 'DELETE') return new Response(JSON.stringify({ error: 'timeout' }), { status: 500, headers: { 'Content-Type': 'application/json' } })
      throw new Error(`Unexpected request: ${method} ${url}`)
    }))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'RADIUS' }))
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Выбрать все строки на странице' }))
    await userEvent.click(screen.getByRole('button', { name: 'Удалить выбранные (2)' }))

    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('FreeRADIUS-2')
    expect(alert.textContent).toContain('timeout')
    expect(screen.queryByText('FreeRADIUS-1')).toBeNull()
    expect(screen.getByText('FreeRADIUS-2')).toBeTruthy()
    expect(screen.getByRole('checkbox', { name: 'Выбрать FreeRADIUS-2' })).toHaveProperty('checked', true)
    expect(screen.getByRole('button', { name: 'Удалить выбранные (1)' })).toBeTruthy()
  })

  it('lists multiple LDAP servers in the standard table and opens an inline editor', async () => {
    const servers = [
      { id: 'default', name: 'OpenLDAP', enabled: true, url: 'ldap://ldap.example.com', base_dn: 'dc=test', priority: 10, user_filter: '(objectClass=inetOrgPerson)', username_attribute: 'uid', group_role_map: {}, default_role: 'viewer', sync_interval_seconds: 300, timeout_seconds: 10 },
      { id: 'secure', name: 'Secure LDAP', enabled: true, url: 'ldaps://ldap.example:636', base_dn: 'dc=example', priority: 20, insecure_skip_verify: true, user_filter: '(objectClass=inetOrgPerson)', username_attribute: 'uid', group_role_map: {}, default_role: 'viewer', sync_interval_seconds: 300, timeout_seconds: 10 },
    ]
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/ldap') return json(servers)
      throw new Error(`Unexpected request: ${url}`)
    }))
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'LDAP' }))
    expect(await screen.findByRole('textbox', { name: 'Поиск LDAP-серверов' })).toBeTruthy()
    expect(screen.getByText('Secure LDAP')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Синхронизировать сейчас' })).toBeNull()
    await userEvent.click(screen.getByText('Secure LDAP'))
    expect(screen.getByRole('heading', { name: 'Изменить LDAP' })).toBeTruthy()
    expect(screen.getByLabelText('URL')).toHaveProperty('value', 'ldaps://ldap.example:636')
    expect(screen.getByRole('button', { name: 'Синхронизировать сейчас' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Удалить сервер' })).toBeNull()
  })

  it('explains LDAP and RADIUS fields inside their editors', async () => {
    const ldap = { id: 'default', name: 'OpenLDAP', enabled: true, url: 'ldap://old', base_dn: 'dc=old', priority: 10, user_filter: '(objectClass=inetOrgPerson)', username_attribute: 'uid', group_role_map: {}, default_role: 'viewer', sync_interval_seconds: 300, timeout_seconds: 10 }
    const radius = { id: 'radius-1', name: 'FreeRADIUS-1', enabled: true, address: '203.0.113.190:1812', priority: 10, timeout_seconds: 5, role_map: {}, default_role: 'viewer' }
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/ldap') return json([ldap])
      if (url === '/api/v1/admin/auth/radius') return json([radius])
      throw new Error(`Unexpected request: ${url}`)
    }))
    render(<AccessPanel />)

    await userEvent.click(screen.getByRole('tab', { name: 'LDAP' }))
    await userEvent.click(await screen.findByText('OpenLDAP'))
    expect(screen.getByText('Адрес LDAP или LDAPS сервера, включая нестандартный порт.')).toBeTruthy()
    expect(screen.getByText('Корень каталога, в котором выполняется поиск пользователей.')).toBeTruthy()
    expect(screen.getByText('Меньшее число означает более раннюю проверку сервера в цепочке.')).toBeTruthy()
    expect(screen.getByText('При входе NetConfig читает атрибут memberOf пользователя. Укажите полный DN группы, затем «=» и роль admin, operator или viewer — по одной группе на строку.')).toBeTruthy()
    expect(screen.getByText('Снимите галочку, чтобы временно не использовать сервер при входе. Настройки и секрет сохранятся; включить можно позже.')).toBeTruthy()

    await userEvent.click(screen.getByRole('button', { name: 'Закрыть' }))
    await userEvent.click(screen.getByRole('tab', { name: 'RADIUS' }))
    await userEvent.click(await screen.findByText('FreeRADIUS-1'))
    expect(screen.getByText('IP-адрес или DNS-имя RADIUS-сервера и UDP-порт аутентификации, обычно 1812.')).toBeTruthy()
    expect(screen.getByText('Общий секрет для подписи RADIUS-пакетов. Оставьте пустым, чтобы сохранить текущий.')).toBeTruthy()
    expect(screen.getByText('RADIUS-сервер должен вернуть атрибут Class или Filter-Id в ответе Access-Accept. Здесь сопоставьте его значение с ролью admin, operator или viewer — по одному значению на строку.')).toBeTruthy()
    expect(screen.getByText('Проверка выполняется с сохранёнными настройками сервера и не изменяет учётную запись.')).toBeTruthy()
  })

  it('checks the current unsaved LDAP form including its group map', async () => {
    const server = { id: 'default', name: 'OpenLDAP', enabled: true, url: 'ldap://old', base_dn: 'dc=old', priority: 10, bind_password_set: true, user_filter: '(objectClass=inetOrgPerson)', username_attribute: 'uid', group_role_map: {}, default_role: 'viewer', sync_interval_seconds: 300, timeout_seconds: 10 }
    const calls: { url: string; init?: RequestInit }[] = []
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      calls.push({ url, init })
      if (url === '/api/v1/admin/users') return json(users)
      if (url === '/api/v1/admin/auth/ldap') return json([server])
      if (url === '/api/v1/admin/auth/ldap/check' && init?.method === 'POST') return json({ ok: true, users: 3 })
      throw new Error(`Unexpected request: ${init?.method || 'GET'} ${url}`)
    }))
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'LDAP' }))
    await userEvent.click(await screen.findByText('OpenLDAP'))
    const url = screen.getByLabelText('URL')
    await userEvent.clear(url)
    await userEvent.type(url, 'ldaps://unsaved:636')
    await userEvent.type(screen.getByLabelText(/Группы и роли/), 'cn=netconfig-admins,ou=groups,dc=example,dc=local=admin')
    await userEvent.click(screen.getByRole('button', { name: 'Проверить подключение' }))
    expect(await screen.findByRole('status')).toHaveProperty('textContent', 'Подключение успешно, пользователей: 3')
    const check = calls.find(call => call.url.endsWith('/check'))
    expect(JSON.parse(String(check?.init?.body))).toMatchObject({ id: 'default', url: 'ldaps://unsaved:636', bind_password: '', group_role_map: { 'cn=netconfig-admins,ou=groups,dc=example,dc=local': 'admin' } })
    expect(calls.some(call => call.init?.method === 'PUT')).toBe(false)
  })

  it('changes and saves the authentication method order', async () => {
    let saved: RequestInit | undefined
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PUT') { saved = init; return json({}) }
      return json({ local_enabled: true, ldap_enabled: true, radius_enabled: true, local_totp: false, ldap_totp: false, radius_totp: false, order: ['local', 'ldap', 'radius'] })
    }))
    render(<AuthPolicySettings />)

    await userEvent.click(await screen.findByRole('button', { name: 'Переместить RADIUS вверх' }))
    await userEvent.click(screen.getByRole('button', { name: 'Переместить RADIUS вверх' }))
    expect(screen.getByRole('heading', { name: 'Порядок проверки: RADIUS → Local → LDAP' })).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Сохранить политику' }))
    expect(JSON.parse(String(saved?.body))).toMatchObject({ order: ['radius', 'local', 'ldap'] })
  })

  it('gives the migrated unnamed LDAP server a usable display name', async () => {
    const server = { id: 'default', name: '', enabled: true, url: 'ldap://old', base_dn: 'dc=old', priority: 0, group_role_map: {}, default_role: 'viewer' }
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => String(input) === '/api/v1/admin/users' ? json(users) : json([server])))
    render(<AccessPanel />)
    await userEvent.click(screen.getByRole('tab', { name: 'LDAP' }))
    expect(await screen.findByRole('checkbox', { name: 'Выбрать LDAP' })).toBeTruthy()
    await userEvent.click(screen.getByRole('cell', { name: 'LDAP' }))
    expect(screen.getByLabelText('Имя')).toHaveProperty('value', 'LDAP')
  })
})


it('renders access controls and external authentication in English', async () => {
  await initI18n('en')
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/api/v1/admin/users') return json(users)
    if (String(input) === '/api/v1/admin/auth/ldap') return json([])
    return json({ local_enabled: true, ldap_enabled: false, radius_enabled: false, local_totp: false, ldap_totp: false, radius_totp: false, order: ['local', 'ldap', 'radius'] })
  }))
  render(<AccessPanel />)
  expect(await screen.findByRole('textbox', { name: 'Search users' })).toBeTruthy()
  expect(screen.getByRole('tab', { name: 'Sign-in policy' })).toBeTruthy()
  await userEvent.click(screen.getByRole('tab', { name: 'LDAP' }))
  expect(await screen.findByRole('textbox', { name: 'Search LDAP servers' })).toBeTruthy()
  await userEvent.click(screen.getByRole('button', { name: 'Add' }))
  expect(screen.getByRole('heading', { name: 'New LDAP' })).toBeTruthy()
  expect(screen.getByLabelText('Default role')).toBeTruthy()
})
