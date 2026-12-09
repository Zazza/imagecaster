import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { reactive } from 'vue'
import { clearEventMocks } from './mocks/runtime'

import GeneratePage from '../components/GeneratePage.vue'
import UnifiedGeneratePage from '../components/UnifiedGeneratePage.vue'
import App from '../App.vue'
import {
  GetSettings, UpdateSettings, ListPresets, ListCompoundPresets, ListDescriptions, EnqueueTxt2Img, GetModelCatalog, ListPeople, FaceSwapStatus,
  IsKidsModeActive,
} from '../wailsjs/go/main/App.js'
import { t } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { people, loadPeople } from '../peopleStore.js'
import { useKidsMode } from '../composables/useKidsMode.js'

enableAutoUnmount(afterEach)

const tid = (id) => `[data-testid="${id}"]`
const PRESETS = [
  { id: 1, name: 'Photo', preset_type: 'general', loras: '', model_name: 'z-image-turbo-fp8-aio.gguf' },
  { id: 2, name: 'Klein', preset_type: 'general', loras: '', model_name: 'flux-2-klein-4b' },
  { id: 4, name: 'XL', preset_type: 'general', loras: '', model_name: 'juggernautXL.safetensors' },
]
const CATALOG = {
  sd_models: [
    { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' },
    { name: 'flux-2-klein-4b', base: 'Flux.2' },
    { name: 'juggernautXL', base: 'SDXL', filename: 'juggernautXL.safetensors' },
  ],
}
const XL_FLOW = { id: 10, name: 'Flow', steps: [{ preset_id: 4, denoising_strength: 0 }] }
const TEST_WOMAN = { name: 'test_woman', trigger: 'test_woman', gender: 'woman', base: 'Z-Image', lora: 'test_woman', steps: 2000, identity: true }
const FACE_ONLY = { name: 'zhenya', trigger: 'zhenya_woman', gender: 'woman', base: 'Z-Image', lora: '', identity: true, display_name: 'Женя' }
const LORA_ONLY = { name: 'lora_only_man', trigger: 'lora_only_man', gender: 'man', base: 'Z-Image', lora: 'lora_only_man', steps: 2000 }
const IDEAS = [{ id: 1, name: 'Cafe', text: 'a woman in a cafe', type: '', negative_prompt: '', created_at: '2026-03-01T10:00:00Z' }]

const emptyShared = () => reactive({
  description: '', negative: '', selectedPresetId: null, selectedCompoundPresetId: null, genMode: 'preset',
  selectedResolutionId: null, selectedHiresProfileId: null,
})

beforeEach(async () => {
  vi.clearAllMocks()
  clearEventMocks()
  ListPresets.mockImplementation(() => Promise.resolve(PRESETS.map(p => ({ ...p }))))
  ListCompoundPresets.mockImplementation(() => Promise.resolve([structuredClone(XL_FLOW)]))
  ListDescriptions.mockImplementation(() => Promise.resolve(IDEAS.map(d => ({ ...d }))))
  GetModelCatalog.mockImplementation(() => Promise.resolve(structuredClone(CATALOG)))
  ListPeople.mockImplementation(() => Promise.resolve([TEST_WOMAN, FACE_ONLY, LORA_ONLY].map(p => ({ ...p }))))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  EnqueueTxt2Img.mockImplementation(() => Promise.resolve(101))
  IsKidsModeActive.mockImplementation(() => Promise.resolve(false))
  await loadPeople()
})

async function mountPage(s, shared) {
  GetSettings.mockImplementation(() => Promise.resolve(s))
  const global = shared ? { provide: { sharedGenState: shared } } : {}
  const w = mount(GeneratePage, { attachTo: document.body, global })
  await settle()
  return w
}

const personSelect = w => w.find(tid('gen-person-select'))
const personCard = w => w.find(tid('gen-person'))
const loraChecked = w => w.find(tid('gen-person-lora-input')).element.checked
const swapChecked = w => w.find(tid('gen-face-swap-input')).element.checked
const saves = () => UpdateSettings.mock.calls.map(c => c[0])
const lastSave = () => saves().filter(o => 'gen_person' in o).at(-1)
const finalSettings = () => Object.assign({}, ...saves())
const styleSelect = w => w.findAll('select').find(s => s.findAll('option').some(o => o.element.value === '2'))

async function pick(w, value) {
  await personSelect(w).setValue(value)
  await settle()
}

async function switchStyle(w, id) {
  await styleSelect(w).setValue(String(id))
  await settle()
}

async function generate(w) {
  const ta = w.findAll('textarea').find(x => x.attributes('placeholder') === t('generate.placeholder_description'))
  await ta.setValue('a woman in a cafe')
  await w.find('.btn-generate').trigger('click')
  await settle()
}

async function runIdeas(w) {
  const open = w.findAll('button').find(b => b.text().includes(t('generate.saved_ideas')))
  await open.trigger('click')
  await settle()
  await w.find(tid('sdm-check')).setValue(true)
  await settle()
  await w.find(tid('sdm-batch-run')).trigger('click')
  await settle()
}

async function pickSwapOnly(w) {
  await pick(w, 'test_woman')
  await w.find(tid('gen-person-lora-input')).setValue(false)
  await w.find(tid('gen-face-swap-input')).setValue(true)
  await settle()
}

describe('«04 Человек»: the pick and both checkboxes are remembered like the style', () => {
  it('leaving the page saves the person and both checkboxes; coming back restores them from the shared state', async () => {
    const shared = emptyShared()
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' }, shared)
    await pickSwapOnly(w)
    w.unmount()
    expect(lastSave()).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(shared).toMatchObject({ person: 'test_woman', personLora: false, faceSwap: true })
    const back = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' }, shared)
    expect(personSelect(back).element.value).toBe('test_woman')
    expect(loraChecked(back)).toBe(false)
    expect(swapChecked(back)).toBe(true)
    await generate(back)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides.person).toEqual({ name: 'test_woman', face_swap: true, lora: false })
  })

  it('the whole page: leaving saves the person to settings and returning restores them', async () => {
    GetSettings.mockImplementation(() => Promise.resolve({ gen_mode: 'preset', gen_preset_id: '1' }))
    const w = mount(UnifiedGeneratePage, { attachTo: document.body })
    await settle()
    await pickSwapOnly(w)
    UpdateSettings.mockClear()
    w.unmount()
    await settle()
    const saved = finalSettings()
    expect(saved).toMatchObject({ gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    const pageSave = saves().find(o => 'gen_preset_id' in o && !('gen_type_id' in o))
    expect(pageSave).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    GetSettings.mockImplementation(() => Promise.resolve(saved))
    const back = mount(UnifiedGeneratePage, { attachTo: document.body })
    await settle()
    expect(personSelect(back).element.value).toBe('test_woman')
    expect(loraChecked(back)).toBe(false)
    expect(swapChecked(back)).toBe(true)
  })

  it('after a restart the person and both checkboxes come from the settings and go into the job', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(personSelect(w).element.value).toBe('test_woman')
    expect(loraChecked(w)).toBe(false)
    expect(swapChecked(w)).toBe(true)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides.person).toEqual({ name: 'test_woman', face_swap: true, lora: false })
  })

  it('defaults: no person, the swap off, the LoRA on when the person has one', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    expect(personSelect(w).element.value).toBe('')
    expect(w.find(tid('gen-person-lora')).exists()).toBe(false)
    expect(w.find(tid('gen-face-swap')).exists()).toBe(false)
    await pick(w, 'test_woman')
    expect(loraChecked(w)).toBe(true)
    expect(swapChecked(w)).toBe(false)
    w.unmount()
    expect(lastSave()).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'true', gen_face_swap: 'false' })
  })

  it.each([
    ['a person that is gone', 'ghost_man', '1'],
    ['a person without a LoRA for the restored style', 'lora_only_man', '2'],
  ])('%s: «— нет —» and no person in the job', async (_, name, presetId) => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: presetId, gen_person: name, gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(personSelect(w).element.value).toBe('')
    expect(w.find(tid('gen-person-lora')).exists()).toBe(false)
    expect(w.find(tid('gen-face-swap')).exists()).toBe(false)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides?.person).toBeUndefined()
    w.unmount()
    expect(lastSave()).toMatchObject({ gen_person: '', gen_person_lora: 'true', gen_face_swap: 'false' })
  })

  it('a face-only person is restored on a model without their LoRA, with the swap as saved', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '2', gen_person: 'Женя', gen_face_swap: 'true' })
    expect(personSelect(w).element.value).toBe('Женя')
    expect(w.find(tid('gen-person-lora')).exists()).toBe(false)
    expect(swapChecked(w)).toBe(true)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides.person).toEqual({ name: 'zhenya', face_swap: true, lora: false })
  })

  it('the saved swap stays off for a person without a face', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'lora_only_man', gen_face_swap: 'true' })
    expect(personSelect(w).element.value).toBe('lora_only_man')
    expect(w.find(tid('gen-face-swap')).exists()).toBe(false)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides.person).toEqual({ name: 'lora_only_man' })
  })

  it('a pipeline without the person: «— нет —»', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10', gen_person: 'lora_only_man' })
    expect(personSelect(w).element.value).toBe('')
  })

  it('the person list arriving after the settings does not lose the restored pick', async () => {
    people.value = []
    let releasePeople
    ListPeople.mockImplementation(() => new Promise(resolve => { releasePeople = () => resolve([{ ...TEST_WOMAN }]) }))
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(personSelect(w).exists()).toBe(false)
    releasePeople()
    await settle()
    expect(personSelect(w).element.value).toBe('test_woman')
    expect(loraChecked(w)).toBe(false)
    expect(swapChecked(w)).toBe(true)
  })

  it('kids mode on at start: the person and both checkboxes wait as saved and show up once it is off', async () => {
    IsKidsModeActive.mockImplementation(() => Promise.resolve(true))
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(personSelect(w).exists()).toBe(false)
    const { kidsModeActive } = useKidsMode()
    kidsModeActive.value = false
    await settle()
    expect(personSelect(w).element.value).toBe('test_woman')
    expect(loraChecked(w)).toBe(false)
    expect(swapChecked(w)).toBe(true)
  })

  it.each([
    ['the model catalog', () => GetModelCatalog.mockRejectedValue(new Error('server is starting')), 'lora_only_man', '1'],
    ['the face swap status', () => FaceSwapStatus.mockImplementation(() => Promise.resolve('unreachable')), 'Женя', '2'],
  ])('%s not loading at start: the saved pick is kept for the next start instead of being dropped', async (_, breakInput, name, presetId) => {
    breakInput()
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: presetId, gen_person: name, gen_person_lora: 'false', gen_face_swap: 'true' })
    w.unmount()
    expect(lastSave()).toMatchObject({ gen_person: name, gen_person_lora: 'false', gen_face_swap: 'true' })
  })

  it('leaving before the person list arrives keeps the saved pick as it was', async () => {
    people.value = []
    ListPeople.mockImplementation(() => new Promise(() => {}))
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    expect(personSelect(w).exists()).toBe(false)
    w.unmount()
    expect(lastSave()).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
  })

  it('changing the person returns both checkboxes to their defaults', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    await pick(w, '')
    await pick(w, 'test_woman')
    expect(loraChecked(w)).toBe(true)
    expect(swapChecked(w)).toBe(false)
  })

  it('the ideas batch, Generate and the saved state use the same current values', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pickSwapOnly(w)
    await runIdeas(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides.person).toEqual({ name: 'test_woman', face_swap: true, lora: false })
    expect(lastSave()).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
    UpdateSettings.mockClear()
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[1][0].overrides.person).toEqual({ name: 'test_woman', face_swap: true, lora: false })
    expect(lastSave()).toMatchObject({ gen_person: 'test_woman', gen_person_lora: 'false', gen_face_swap: 'true' })
  })
  it('«Сбросить всё» clears the person together with the style', async () => {
    const w = mount(App, { attachTo: document.body, global: { stubs: { SettingsPage: true, AppFooter: true, WelcomeModal: true, ServerCheckModal: true } } })
    await settle()
    await w.findComponent(GeneratePage).find(tid('gen-person-select')).setValue('test_woman')
    await settle()
    const reset = w.find('.sidebar-footer .sidebar-reset-btn')
    await reset.trigger('click')
    expect(saves().some(o => o.gen_preset_id === '')).toBe(false)
    await reset.trigger('click')
    await settle()
    const payload = saves().find(o => o.gen_preset_id === '')
    expect(payload).toMatchObject({ gen_person: '', gen_person_lora: 'true', gen_face_swap: 'false' })
    expect(w.findComponent(GeneratePage).find(tid('gen-person-select')).element.value).toBe('')
    expect(saves().slice(saves().indexOf(payload) + 1).some(o => o.gen_person === 'test_woman')).toBe(false)
  })
})

describe('«04 Человек»: the LoRA switched off stays off', () => {
  it('the style moves to a model without the LoRA and back: the LoRA is still off and stays out of the job', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pick(w, 'test_woman')
    await w.find(tid('gen-person-lora-input')).setValue(false)
    await settle()
    await switchStyle(w, 2)
    expect(personCard(w).classes()).not.toContain('card-inactive')
    expect(w.find(tid('gen-person-lora')).exists()).toBe(false)
    await switchStyle(w, 1)
    expect(personSelect(w).element.value).toBe('test_woman')
    expect(w.find(tid('gen-person-lora')).exists()).toBe(true)
    expect(loraChecked(w)).toBe(false)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides?.person).toBeUndefined()
  })

  it('the person section hides on a model without the person and comes back: the LoRA is still off', async () => {
    ListPeople.mockImplementation(() => Promise.resolve([{ ...LORA_ONLY }]))
    await loadPeople()
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pick(w, 'lora_only_man')
    await w.find(tid('gen-person-lora-input')).setValue(false)
    await settle()
    await switchStyle(w, 2)
    expect(personCard(w).classes()).toContain('card-inactive')
    expect(personSelect(w).exists()).toBe(false)
    await switchStyle(w, 1)
    expect(personSelect(w).element.value).toBe('lora_only_man')
    expect(loraChecked(w)).toBe(false)
  })

  it('another person starts with the LoRA on', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pick(w, 'test_woman')
    await w.find(tid('gen-person-lora-input')).setValue(false)
    await settle()
    await pick(w, 'lora_only_man')
    expect(loraChecked(w)).toBe(true)
  })
})
