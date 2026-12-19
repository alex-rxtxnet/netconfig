// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { Modal } from './modal'

afterEach(cleanup)

it('keeps background fixed, manages initial focus and closes on Escape', async () => {
  const previous = document.createElement('button')
  document.body.append(previous)
  previous.focus()
  const onClose = vi.fn()
  const { unmount } = render(<Modal title="Источник" onClose={onClose}><button>Внутри</button></Modal>)

  const dialog = screen.getByRole('dialog', { name: 'Источник' })
  expect(dialog).toBeTruthy()
  expect(document.activeElement).toBe(dialog)
  expect(document.body.style.overflow).toBe('hidden')

  await userEvent.keyboard('{Escape}')
  expect(onClose).toHaveBeenCalledOnce()

  unmount()
  expect(document.body.style.overflow).toBe('')
  expect(document.activeElement).toBe(previous)
  previous.remove()
})

it('confirms closing a dirty form', async () => {
  const onClose = vi.fn()
  render(<Modal title="Источник" dirty onClose={onClose}>Форма</Modal>)

  await userEvent.click(screen.getByRole('button', { name: 'Закрыть окно' }))
  expect(onClose).not.toHaveBeenCalled()
  expect(screen.getByRole('alertdialog', { name: 'Несохранённые изменения' })).toBeTruthy()

  await userEvent.click(screen.getByRole('button', { name: 'Закрыть без сохранения' }))
  expect(onClose).toHaveBeenCalledOnce()
})

it('requests closing when the backdrop is clicked', async () => {
  const onClose = vi.fn()
  render(<Modal title="Источник" onClose={onClose}>Форма</Modal>)

  const backdrop = screen.getByRole('dialog', { name: 'Источник' }).parentElement
  expect(backdrop).not.toBeNull()
  await userEvent.click(backdrop!)

  expect(onClose).toHaveBeenCalledOnce()
})

it('preserves focus and uses current dirty state after rerender', async () => {
  const initialClose = vi.fn()
  const currentClose = vi.fn()
  const { rerender } = render(<Modal title="Источник" dirty={false} onClose={initialClose}><button>Внутри</button></Modal>)
  const inside = screen.getByRole('button', { name: 'Внутри' })
  inside.focus()

  rerender(<Modal title="Источник" dirty onClose={currentClose}><button>Внутри</button></Modal>)

  expect(document.activeElement).toBe(inside)
  expect(document.body.style.overflow).toBe('hidden')
  await userEvent.keyboard('{Escape}')
  expect(initialClose).not.toHaveBeenCalled()
  expect(currentClose).not.toHaveBeenCalled()
  await userEvent.click(screen.getByRole('button', { name: 'Закрыть без сохранения' }))
  expect(currentClose).toHaveBeenCalledOnce()
})

it('uses the latest onClose after rerender', async () => {
  const initialClose = vi.fn()
  const currentClose = vi.fn()
  const { rerender } = render(<Modal title="Источник" onClose={initialClose}>Форма</Modal>)

  rerender(<Modal title="Источник" onClose={currentClose}>Форма</Modal>)
  await userEvent.keyboard('{Escape}')

  expect(initialClose).not.toHaveBeenCalled()
  expect(currentClose).toHaveBeenCalledOnce()
})

it('traps forward and backward focus inside the dialog', async () => {
  render(<Modal title="Источник" onClose={vi.fn()}><button>Внутри</button></Modal>)
  const close = screen.getByRole('button', { name: 'Закрыть окно' })
  const inside = screen.getByRole('button', { name: 'Внутри' })

  inside.focus()
  await userEvent.keyboard('{Tab}')
  expect(document.activeElement).toBe(close)

  await userEvent.keyboard('{Shift>}{Tab}{/Shift}')
  expect(document.activeElement).toBe(inside)
})

it('moves focus into confirmation, traps it and restores the trigger on cancel', async () => {
  render(<Modal title="Источник" dirty onClose={vi.fn()}><button>Внутри</button></Modal>)
  const close = screen.getByRole('button', { name: 'Закрыть окно' })
  await userEvent.click(close)

  const resume = screen.getByRole('button', { name: 'Продолжить редактирование' })
  const discard = screen.getByRole('button', { name: 'Закрыть без сохранения' })
  expect(document.activeElement).toBe(resume)

  await userEvent.keyboard('{Shift>}{Tab}{/Shift}')
  expect(document.activeElement).toBe(discard)
  await userEvent.keyboard('{Tab}')
  expect(document.activeElement).toBe(resume)

  await userEvent.click(resume)
  expect(screen.queryByRole('alertdialog')).toBeNull()
  expect(document.activeElement).toBe(close)
})
