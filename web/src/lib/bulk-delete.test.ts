// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest'
import { deleteBulk } from './bulk-delete'

afterEach(() => vi.unstubAllGlobals())

it('deletes every item and URL-encodes ids', async () => {
  const fetchMock = vi.fn(async () => new Response(null, { status: 204 }))
  vi.stubGlobal('fetch', fetchMock)
  const result = await deleteBulk([{ id: 'group/one', label: 'Group one' }], '/api/v1/admin/credential-groups')
  expect(fetchMock).toHaveBeenCalledWith('/api/v1/admin/credential-groups/group%2Fone', { method: 'DELETE' })
  expect([...result.deleted]).toEqual(['group/one'])
  expect(result.failures).toEqual([])
})

it('keeps failures and continues after rejected requests', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url.endsWith('/used')) return new Response(JSON.stringify({ error: 'используется устройством' }), { status: 409 })
    if (url.endsWith('/network')) throw new Error('network down')
    return new Response(null, { status: 204 })
  }))
  const result = await deleteBulk([
    { id: 'used', label: 'Занятая' }, { id: 'network', label: 'Сетевая' }, { id: 'free', label: 'Свободная' },
  ], '/api/v1/admin/profiles')
  expect([...result.deleted]).toEqual(['free'])
  expect(result.failures).toEqual(['Занятая: используется устройством', 'Сетевая: network down'])
})
