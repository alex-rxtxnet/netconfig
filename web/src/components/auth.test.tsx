// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { Login, Unlock } from './auth'
import { initI18n } from '../lib/i18n'

const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

it('requests TOTP before completing login', async () => {
  const onLogin = vi.fn()
  vi.stubGlobal('fetch', vi.fn()
    .mockResolvedValueOnce(json({ totp_required: true, challenge_token: 'challenge', enrollment_required: false }))
    .mockResolvedValueOnce(json({ id: 'u1', username: 'admin', role: 'admin', active: true })))
  render(<Login onLogin={onLogin} />)
  await userEvent.type(screen.getByLabelText('Имя пользователя'), 'admin')
  await userEvent.type(screen.getByLabelText('Пароль'), 'password')
  await userEvent.click(screen.getByRole('button', { name: 'Войти' }))
  expect(await screen.findByRole('textbox', { name: 'Код из приложения' })).toBeTruthy()
  expect(onLogin).not.toHaveBeenCalled()
  await userEvent.type(screen.getByRole('textbox', { name: 'Код из приложения' }), '123456')
  await userEvent.click(screen.getByRole('button', { name: 'Подтвердить' }))
  expect(onLogin).toHaveBeenCalledWith(expect.objectContaining({ id: 'u1' }))
})

it('switches the login form between English and Russian', async () => {
  await initI18n('en')
  render(<Login onLogin={vi.fn()} />)
  expect(screen.getByRole('button', { name: 'Sign in' })).toBeTruthy()
  await initI18n('ru')
  expect(screen.getByRole('button', { name: 'Войти' })).toBeTruthy()
})


it('keeps an invalid master key in the unlock form', async () => {
  await initI18n('ru')
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ error: 'master key could not be verified' }), { status: 401 })))
  render(<Unlock onUnlocked={vi.fn()} />)
  const input = screen.getByLabelText('Основной ключ')
  await userEvent.type(input, 'ab'.repeat(32))
  await userEvent.click(screen.getByRole('button', { name: 'Разблокировать' }))
  expect(await screen.findByRole('alert')).toHaveProperty('textContent', 'Не удалось проверить основной ключ')
  expect(input).toHaveProperty('value', 'ab'.repeat(32))
})

it('unlocks without signing in', async () => {
  const onUnlocked = vi.fn()
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json({ state: 'unlocked' })))
  render(<Unlock onUnlocked={onUnlocked} />)
  await userEvent.type(screen.getByLabelText('Основной ключ'), 'ab'.repeat(32))
  await userEvent.click(screen.getByRole('button', { name: 'Разблокировать' }))
  expect(onUnlocked).toHaveBeenCalledTimes(1)
  expect(fetch).toHaveBeenCalledWith('/api/v1/security/unlock', expect.objectContaining({ method: 'POST' }))
})
