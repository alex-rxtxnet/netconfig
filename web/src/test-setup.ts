import { afterEach, beforeEach, vi } from 'vitest'
import { initI18n } from './lib/i18n'

beforeEach(() => initI18n('ru'))
afterEach(() => vi.restoreAllMocks())
