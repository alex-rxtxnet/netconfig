import { expect, it } from 'vitest'
import { runView, type Run } from './run-status'

const run = (value: Partial<Run>): Run => ({ id: 'run', device_id: 'dev', results: [], started_at: '', finished_at: '', ...value } as Run)

it.each([
  [{ status: 'success' }, { result: 'received', changed: true }],
  [{ status: 'unchanged' }, { result: 'received', changed: false }],
  [{ status: 'partial', results: [{ status: 'success' }, { status: 'failed' }] }, { result: 'partial', changed: false }],
  [{ status: 'partial', results: [{ status: 'unchanged' }, { status: 'failed' }] }, { result: 'partial', changed: false }],
  [{ status: 'partial', results: [{ status: 'failed' }] }, { result: 'failed', changed: false }],
  [{ status: 'partial', attempts: [{ status: 'success' }], results: [{ status: 'failed' }] }, { result: 'failed', changed: false }],
  [{ status: 'failed' }, { result: 'failed', changed: false }],
  [{ status: 'failed', attempts: [{ status: 'success' }] }, { result: 'failed', changed: false }],
  [{ status: 'running' }, { result: 'running', changed: false }],
  [{ status: 'queued' }, { result: 'queued', changed: false }],
  [{ status: 'cancelled' }, { result: 'cancelled', changed: false }],
  [{ status: 'future' }, { result: 'failed', changed: false }],
  [undefined, { result: 'empty', changed: false }],
])('maps run %#', (value, expected) => {
  expect(runView(value ? run(value as Partial<Run>) : undefined)).toEqual(expected)
})
