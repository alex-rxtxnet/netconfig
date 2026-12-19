import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import { RunResultBadges } from './run-status-badges'
import { initI18n } from '../lib/i18n'
import type { Run } from '../lib/run-status'

const makeRun = (value: Partial<Run>): Run => ({ id: 'run', device_id: 'dev', results: [], started_at: '', finished_at: '', ...value } as Run)
afterEach(cleanup)

it('shows changes only for a confirmed configuration change', async () => {
  await initI18n('ru')
  const { rerender } = render(<RunResultBadges run={makeRun({ status: 'unchanged' })} />)
  expect(screen.getByText('Данные получены')).toBeTruthy()
  expect(screen.queryByText('Данные получены, есть изменения')).toBeNull()
  expect(screen.queryByText('Без изменений')).toBeNull()
  rerender(<RunResultBadges run={makeRun({ status: 'success' })} />)
  const changed = screen.getByText('Данные получены, есть изменения')
  expect(changed).toBeTruthy()
  expect(changed.classList.contains('bg-emerald-50')).toBe(true)
  expect(changed.classList.contains('bg-blue-50')).toBe(false)
  expect(screen.queryByText('Данные получены')).toBeNull()
  expect(screen.getAllByRole('status')).toHaveLength(1)
})

it('explains that partial polling did not retrieve all data', async () => {
  await initI18n('ru')
  render(<RunResultBadges run={makeRun({ status: 'partial', results: [{ command_id: 'one', session: 1, status: 'success', started_at: '', finished_at: '' }, { command_id: 'two', session: 1, status: 'failed', started_at: '', finished_at: '' }] })} />)
  expect(screen.getByText('Данные получены не полностью')).toBeTruthy()
  expect(screen.queryByText('Получены не полностью')).toBeNull()
})

it('shows no data when a run does not exist', async () => {
  await initI18n('ru')
  render(<RunResultBadges />)
  expect(screen.getByText('Нет данных')).toBeTruthy()
})
