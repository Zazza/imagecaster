import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { clearEventMocks } from './mocks/runtime'
import { StylistPresets, ListPeople, FaceSwapStatus, StylistAppearance, GetQueue, StylistFrames } from '../wailsjs/go/main/App.js'
import { setLocale } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { loadPeople } from '../peopleStore.js'
import { resetStylistPlan } from '../composables/useStylistPlan.js'
import SourceVariantsPanel from '../components/stylist/SourceVariantsPanel.vue'
import StylistPage from '../components/StylistPage.vue'

enableAutoUnmount(afterEach)

const tid = id => `[data-testid="${id}"]`

beforeEach(async () => {
  vi.clearAllMocks()
  clearEventMocks()
  setLocale('ru')
  resetStylistPlan()
  StylistPresets.mockImplementation(() => Promise.resolve({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] }))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  StylistAppearance.mockImplementation(() => Promise.resolve(''))
  GetQueue.mockImplementation(() => Promise.resolve([]))
  StylistFrames.mockImplementation(() => Promise.resolve([]))
  ListPeople.mockImplementation(() => Promise.resolve([
    { name: 'test_woman_z', base: 'Z-Image', lora: 'test_woman_z.safetensors', display_name: 'Женя', gender: 'woman', identity: true },
  ]))
  await loadPeople()
})

describe('Stylist passes «Применять LoRA» to the source photo variants', () => {
  it('the panel follows the checkbox', async () => {
    const w = mount(StylistPage)
    await settle()
    const panel = w.findComponent(SourceVariantsPanel)
    expect(panel.exists()).toBe(true)
    expect(panel.props('useLora')).toBe(true)
    await w.find(tid('stylist-person')).setValue('Женя')
    await settle()
    const box = w.find(tid('stylist-use-lora'))
    expect(box.exists()).toBe(true)
    expect(box.element.checked).toBe(true)
    await box.setValue(false)
    await settle()
    expect(panel.props('useLora')).toBe(false)
    await box.setValue(true)
    await settle()
    expect(panel.props('useLora')).toBe(true)
  })
})
