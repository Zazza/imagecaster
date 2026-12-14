import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { clearEventMocks } from './mocks/runtime'
import { StylistPresets, ListPeople, FaceSwapStatus, StylistAppearance, GetQueue, StylistFrames, StylistPlan, StylistShoot, GetModelCatalog } from '../wailsjs/go/main/App.js'
import { setLocale, t } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { loadPeople } from '../peopleStore.js'
import { resetStylistPlan, useStylistPlan, stylistPeople } from '../composables/useStylistPlan.js'
import StylistPage from '../components/StylistPage.vue'

enableAutoUnmount(afterEach)

const tid = (id) => `[data-testid="${id}"]`

async function usePeople(list) {
  ListPeople.mockImplementation(() => Promise.resolve(list.map(p => ({ ...p }))))
  await loadPeople()
}

beforeEach(() => {
  vi.clearAllMocks()
  clearEventMocks()
  setLocale('ru')
  resetStylistPlan()
  StylistPresets.mockImplementation(() => Promise.resolve({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] }))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  StylistAppearance.mockImplementation(() => Promise.resolve(''))
  GetQueue.mockImplementation(() => Promise.resolve([]))
  StylistFrames.mockImplementation(() => Promise.resolve([]))
  StylistPlan.mockImplementation(() => Promise.resolve({ series: [], warnings: [], used_llm: false }))
  StylistShoot.mockImplementation(() => Promise.resolve([1]))
})

describe('Stylist: link to «Люди»', () => {
  it('no people at all → warning and a button to «Люди», no person select', async () => {
    await usePeople([])
    const w = mount(StylistPage)
    await settle()
    const box = w.find(tid('stylist-no-people'))
    expect(box.classes()).toContain('status-warning')
    expect(box.text()).toContain(t('stylist.no_people'))
    expect(w.find(tid('stylist-person')).exists()).toBe(false)
    expect(w.find(tid('stylist-add-person')).exists()).toBe(false)
    await w.find(tid('stylist-no-people-go')).trigger('click')
    expect(w.emitted('navigate')).toEqual([[{ page: 'people' }]])
  })

  it('a person with a face only is offered: no LoRA toggle, the swap works', async () => {
    resetStylistPlan()
    useStylistPlan().form.frames = 1
    await usePeople([{ name: 'face_only', base: 'Z-Image', lora: '', display_name: 'Женя', gender: 'woman', identity: true }])
    StylistPlan.mockImplementation(() => Promise.resolve({ series: [{ outfit: 'white dress', hair: 'low bun', background: 'studio', place: 'studio', shots: [{ pose: 'Анфас', prompt: 'facing camera', landscape: false }] }], warnings: [], used_llm: false }))
    const w = mount(StylistPage)
    await settle()
    expect(w.find(tid('stylist-no-people')).exists()).toBe(false)
    expect(w.find(tid('stylist-person')).exists()).toBe(true)
    expect(w.find(tid('stylist-use-lora')).exists()).toBe(false)
    expect(w.find(tid('stylist-face-swap-toggle')).exists()).toBe(true)
    await w.find(tid('stylist-plan')).trigger('click')
    await settle()
    await w.find(tid('stylist-shoot')).trigger('click')
    await settle()
    expect(StylistShoot).toHaveBeenCalledTimes(1)
    const req = StylistShoot.mock.calls[0][0]
    expect(req.person).toBe('Женя')
    expect(req.face_swap).toBe(true)
    expect(req.no_lora).toBe(true)
  })

  it('manual mode: a face-only person gets every supported model as the target, not an empty one', async () => {
    resetStylistPlan()
    useStylistPlan().form.frames = 1
    await usePeople([{ name: 'face_only', base: 'Z-Image', lora: '', display_name: 'Женя', gender: 'woman', identity: true }])
    GetModelCatalog.mockImplementation(() => Promise.resolve({ sd_models: [
      { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' },
      { name: 'moss_image_sft_bf16', base: 'Moss-Image' },
      { name: 'juggernautXL_ragnarokBy', base: 'SDXL' },
    ] }))
    const w = mount(StylistPage)
    await settle()
    const opts = w.find(tid('stylist-target')).findAll('option').map(o => o.element.value)
    expect(opts).toContain('base:Z-Image')
    expect(opts).toContain('base:Moss-Image')
    expect(opts).toContain('base:SDXL')
    expect(useStylistPlan().form.target).toBe('base:Z-Image')
    expect(w.find(tid('stylist-no-lora-for-target')).exists()).toBe(true)
  })

  it('with people → «Добавить человека» next to the select leads to «Люди»', async () => {
    await usePeople([{ name: 'anna', base: 'Z-Image', lora: 'anna_z', gender: 'woman' }])
    const w = mount(StylistPage)
    await settle()
    expect(w.find(tid('stylist-no-people')).exists()).toBe(false)
    expect(w.find(tid('stylist-person')).exists()).toBe(true)
    const add = w.find(tid('stylist-add-person'))
    expect(add.text()).toBe(t('stylist.add_person'))
    await add.trigger('click')
    expect(w.emitted('navigate')).toEqual([[{ page: 'people' }]])
  })
})

describe('stylistPeople: face swap availability', () => {
  const FACE_ONLY = { name: 'face_only', base: 'Z-Image', lora: '', display_name: 'Женя', gender: 'woman', identity: true }
  const ANNA = { name: 'anna', base: 'Z-Image', lora: 'anna', display_name: 'Аня', gender: 'woman', identity: false }

  it('by default and with the swap on: people with a LoRA and people with a face only', () => {
    expect(stylistPeople([FACE_ONLY, ANNA]).map(p => p.name)).toEqual(['face_only', 'anna'])
    expect(stylistPeople([FACE_ONLY, ANNA], false).map(p => p.name)).toEqual(['face_only', 'anna'])
  })

  it('a LoRA trained only on a base outside the shoot table is not offered, Qwen-Image is in the shoot table', () => {
    expect(stylistPeople([{ name: 'chroma_only', base: 'Chroma', lora: 'chroma_only' }])).toEqual([])
    expect(stylistPeople([{ name: 'qwen_only', base: 'Qwen-Image', lora: 'qwen_only' }]).map(p => p.name)).toEqual(['qwen_only'])
  })

  it('no swap on the server: people with a face only are not offered', () => {
    expect(stylistPeople([FACE_ONLY, ANNA], true).map(p => p.name)).toEqual(['anna'])
    expect(stylistPeople([FACE_ONLY], true)).toEqual([])
  })
})
