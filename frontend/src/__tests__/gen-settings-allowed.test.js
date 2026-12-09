import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, it, expect } from 'vitest'

const ALLOW_LIST = resolve(process.cwd(), '..', 'internal/config/allowed_settings.go')
const KEPT_BY_GENERATE_PAGE = ['gen_person', 'gen_person_lora', 'gen_face_swap']

describe('settings kept by the Generate page are stored by the backend', () => {
  it.each(KEPT_BY_GENERATE_PAGE)('%s is in config.AllowedSettings', (key) => {
    const source = readFileSync(ALLOW_LIST, 'utf8')
    expect(source).toMatch(new RegExp(`"${key}"\\s*:\\s*true`))
  })
})
