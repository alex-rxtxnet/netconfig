export type CommandResult = {
  command_id: string
  session: number
  status: string
  error_code?: string
  error_message?: string
  started_at: string
  finished_at: string
}

export type ConnectionAttempt = {
  transport: string
  port: number
  status: string
  stage?: string
  error_code?: string
  jump_host_id?: string
  jump_host_name?: string
  jump_host_address?: string
  jump_host_port?: number
  error_message?: string
  started_at: string
  finished_at: string
}

export type Run = {
  id: string
  device_id: string
  status: string
  results: CommandResult[]
  started_at: string
  finished_at: string
  transport?: string
  port?: number
  attempts?: ConnectionAttempt[]
}

export type PollResult = 'received' | 'partial' | 'failed' | 'running' | 'queued' | 'cancelled' | 'empty'

export function runView(run?: Run): { result: PollResult; changed: boolean } {
  if (!run) return { result: 'empty', changed: false }
  if (['running', 'queued', 'cancelled'].includes(run.status)) return { result: run.status as PollResult, changed: false }
  if (run.status === 'success') return { result: 'received', changed: true }
  if (run.status === 'unchanged') return { result: 'received', changed: false }
  if (run.status === 'partial' && run.results?.some(item => ['success', 'unchanged'].includes(item.status))) {
    return { result: 'partial', changed: false }
  }
  return { result: 'failed', changed: false }
}
