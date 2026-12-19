// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { useState } from 'react'
import { ParserEditor, type ParserConfig } from './parser-editor'

afterEach(cleanup)

it('enables parser and adds an operation', async () => {
  const user = userEvent.setup()
  const onChange = vi.fn()
  function Harness() {
    const [value, setValue] = useState<ParserConfig>()
    return <><ParserEditor value={value} onChange={next => { onChange(next); setValue(next) }} /><output data-testid="value">{JSON.stringify(value)}</output></>
  }
  render(<Harness />)
  await user.click(screen.getByRole('checkbox', { name: 'Постобработка вывода' }))
  await user.click(screen.getByRole('button', { name: 'Добавить операцию' }))
  expect(onChange).toHaveBeenLastCalledWith({ enabled: true, operations: [{ type: 'filter_lines', pattern: '', mode: 'keep' }] })
})

it('changes operation type without leaking stale fields', async () => {
  const user = userEvent.setup()
  const onChange = vi.fn()
  const value: ParserConfig = { enabled: true, operations: [{ type: 'delimited_rows', delimiter: ',', columns: [{ name: 'port' }] }] }
  render(<ParserEditor value={value} onChange={onChange} />)
  await user.selectOptions(screen.getByLabelText('Тип операции'), 'regex_rows')
  expect(onChange).toHaveBeenCalledWith({ enabled: true, operations: [{ type: 'regex_rows', pattern: '', columns: [{ name: 'port' }] }] })
})

it('moves and removes operations', async () => {
  const user = userEvent.setup()
  const onChange = vi.fn()
  const value: ParserConfig = { enabled: true, operations: [{ type: 'skip_lines', count: 1 }, { type: 'delimited_rows', delimiter: ',', columns: [{ name: 'port' }] }] }
  render(<ParserEditor value={value} onChange={onChange} />)
  await user.click(screen.getByRole('button', { name: 'Удалить операцию 1' }))
  expect(onChange).toHaveBeenCalledWith({ enabled: true, operations: [{ type: 'delimited_rows', delimiter: ',', columns: [{ name: 'port' }] }] })
})
