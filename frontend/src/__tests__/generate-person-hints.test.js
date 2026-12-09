import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { clearEventMocks } from './mocks/runtime'

import GeneratePage from '../components/GeneratePage.vue'
import { personApplyState } from '../people.js'
import {
  GetSettings, ListPresets, ListCompoundPresets, EnqueueTxt2Img, EnqueueCompound, GetModelCatalog, ListPeople, FaceSwapStatus,
} from '../wailsjs/go/main/App.js'
import { t } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { loadPeople } from '../peopleStore.js'

enableAutoUnmount(afterEach)

const tid = (id) => `[data-testid="${id}"]`
const PRESETS = [
  { id: 1, name: 'Photo', preset_type: 'general', loras: '', model_name: 'z-image-turbo-fp8-aio.gguf' },
  { id: 2, name: 'Klein', preset_type: 'general', loras: '', model_name: 'flux-2-klein-4b' },
  { id: 3, name: 'Moss', preset_type: 'general', loras: '', model_name: 'moss_image_sft_bf16.safetensors' },
  { id: 4, name: 'XL', preset_type: 'general', loras: '', model_name: 'juggernautXL.safetensors' },
]
const CATALOG = {
  sd_models: [
    { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' },
    { name: 'flux-2-klein-4b', base: 'Flux.2' },
    { name: 'moss_image_sft_bf16', base: 'Moss-Image', filename: 'moss_image_sft_bf16.safetensors' },
    { name: 'juggernautXL', base: 'SDXL', filename: 'juggernautXL.safetensors' },
  ],
}
const FLOWS = [
  { id: 10, name: 'Z + XL', steps: [{ preset_id: 1, denoising_strength: 0 }, { preset_id: 4, denoising_strength: 0.4 }] },
  { id: 11, name: 'XL only', steps: [{ preset_id: 4, denoising_strength: 0 }] },
]
const TEST_WOMAN = { name: 'test_woman', trigger: 'test_woman', gender: 'woman', base: 'Z-Image', lora: 'test_woman', steps: 2000, identity: true }
const FACE_ONLY = { name: 'zhenya', trigger: 'zhenya_woman', gender: 'woman', base: 'Z-Image', lora: '', identity: true, display_name: 'Женя' }
const LORA_ONLY = { name: 'lora_only_man', trigger: 'lora_only_man', gender: 'man', base: 'Z-Image', lora: 'lora_only_man', steps: 2000 }

beforeEach(async () => {
  vi.clearAllMocks()
  clearEventMocks()
  ListPresets.mockImplementation(() => Promise.resolve(PRESETS.map(p => ({ ...p }))))
  ListCompoundPresets.mockImplementation(() => Promise.resolve(structuredClone(FLOWS)))
  GetModelCatalog.mockImplementation(() => Promise.resolve(structuredClone(CATALOG)))
  ListPeople.mockImplementation(() => Promise.resolve([TEST_WOMAN, FACE_ONLY, LORA_ONLY].map(p => ({ ...p }))))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  EnqueueTxt2Img.mockImplementation(() => Promise.resolve(101))
  EnqueueCompound.mockImplementation(() => Promise.resolve(201))
  await loadPeople()
})

async function mountPage(s) {
  GetSettings.mockImplementation(() => Promise.resolve(s))
  const w = mount(GeneratePage, { attachTo: document.body })
  await settle()
  return w
}

const style = (id, extra = {}) => mountPage({ gen_mode: 'preset', gen_preset_id: String(id), ...extra })
const personSelect = w => w.find(tid('gen-person-select'))
const personCard = w => w.find(tid('gen-person'))
const hint = w => w.find(tid('gen-person-hint'))
const warn = w => w.find(tid('gen-person-warn'))
const subtitle = w => personCard(w).find('.card-subtitle')
const optionText = (w, value) => personSelect(w).findAll('option').find(o => o.element.value === value)?.text()

async function pick(w, value) {
  await personSelect(w).setValue(value)
  await settle()
}

async function setSwap(w, on) {
  await w.find(tid('gen-face-swap-input')).setValue(on)
  await settle()
}

async function setLora(w, on) {
  await w.find(tid('gen-person-lora-input')).setValue(on)
  await settle()
}

async function generate(w) {
  const ta = w.findAll('textarea').find(x => x.attributes('placeholder') === t('generate.placeholder_description'))
  await ta.setValue('a woman in a cafe')
  await w.find('.btn-generate').trigger('click')
  await settle()
}

describe('«04 Человек»: hints follow what really goes into the job', () => {
  it('no person: the hint says what to do instead of promising a LoRA', async () => {
    const w = await style(1)
    expect(hint(w).text()).toBe(t('people.pick_none_hint'))
    expect(w.text()).not.toContain(t('people.pick_hint', { name: '' }))
    expect(w.find(tid('gen-person-lora-off')).exists()).toBe(false)
    expect(w.find(tid('gen-person-swap-hint')).exists()).toBe(false)
  })

  it('a person without a LoRA for this model, the swap on: the model draws, the face is swapped', async () => {
    const w = await style(2)
    await pick(w, 'Женя')
    await setSwap(w, true)
    expect(hint(w).text()).toBe(t('people.no_lora_hint', { name: 'Женя' }))
    expect(w.text()).not.toContain(t('people.pick_hint', { name: 'Женя' }))
    expect(w.find(tid('gen-person-lora-off')).exists()).toBe(false)
  })

  it('a person with a LoRA for this model: the LoRA hint names the person', async () => {
    const w = await style(1)
    await pick(w, 'test_woman')
    expect(hint(w).text()).toBe(t('people.pick_hint', { name: 'test_woman' }))
    expect(w.find(tid('gen-person-swap-hint')).exists()).toBe(false)
  })

  it('the swap hint is shown only with the swap on', async () => {
    const w = await style(1)
    await pick(w, 'test_woman')
    expect(w.find(tid('gen-person-swap-hint')).exists()).toBe(false)
    await setSwap(w, true)
    expect(w.find(tid('gen-person-swap-hint')).text()).toBe(t('people.face_swap_hint'))
    await setSwap(w, false)
    expect(w.find(tid('gen-person-swap-hint')).exists()).toBe(false)
  })

  it('the LoRA is off, the swap is on: no LoRA hint, the line under the checkbox explains', async () => {
    const w = await style(1)
    await pick(w, 'test_woman')
    await setLora(w, false)
    await setSwap(w, true)
    expect(hint(w).exists()).toBe(false)
    expect(w.find(tid('gen-person-lora-off')).text()).toBe(t('people.use_lora_off_hint'))
  })

  it.each([
    ['the LoRA is off and the swap is off', '1', 'test_woman', true, 'people.not_applied_hint'],
    ['no LoRA for this model and the swap is off', '2', 'Женя', false, 'people.not_applied_hint'],
    ['the LoRA is off and there is no face', '1', 'lora_only_man', true, 'people.not_applied_no_face_hint'],
  ])('%s: an explicit warning, and the job goes without the person', async (_, presetId, name, hasLora, key) => {
    const w = await style(presetId)
    await pick(w, name)
    if (hasLora) await setLora(w, false)
    expect(warn(w).text()).toBe(t(key))
    expect(warn(w).classes()).toContain('gen-person-warn')
    expect(hint(w).exists()).toBe(false)
    expect(w.find(tid('gen-person-lora-off')).exists()).toBe(false)
    expect(w.find(tid('gen-person-swap-hint')).exists()).toBe(false)
    await generate(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides?.person).toBeUndefined()
  })

  it('a person without a LoRA for this model and the swap available but off: the warning speaks of the switch', async () => {
    const w = await style(2)
    await pick(w, 'Женя')
    expect(warn(w).text()).toBe(t('people.not_applied_hint'))
  })

  it('pipeline: no person — what to do; with a LoRA on one step — the LoRA hint and the step without it', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10' })
    expect(hint(w).text()).toBe(t('people.pick_none_hint'))
    await pick(w, 'test_woman')
    expect(hint(w).text()).toBe(t('people.pick_hint_pipeline', { name: 'test_woman' }))
    expect(w.find(tid('gen-person-missing')).text()).toBe(t('people.pipeline_missing', { steps: '2' }))
  })

  it('pipeline without the LoRA: the face hint with the swap on, the warning with it off', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '11' })
    await pick(w, 'test_woman')
    expect(warn(w).text()).toBe(t('people.not_applied_hint'))
    await setSwap(w, true)
    expect(hint(w).text()).toBe(t('people.no_lora_hint_pipeline', { name: 'test_woman' }))
    expect(w.find(tid('gen-person-lora')).exists()).toBe(false)
  })

  it('pipeline: the LoRA off with the swap on — the line under the checkbox, no LoRA hint', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10' })
    await pick(w, 'test_woman')
    await setLora(w, false)
    expect(warn(w).text()).toBe(t('people.not_applied_hint'))
    await setSwap(w, true)
    expect(hint(w).exists()).toBe(false)
    expect(w.find(tid('gen-person-lora-off')).exists()).toBe(true)
  })
})

describe('«04 Человек»: a face-only person is visible as such', () => {
  it('style on a model without their LoRA: the list marks them "face swap only", the name stays the value', async () => {
    const w = await style(2)
    expect(optionText(w, 'test_woman')).toBe(t('people.face_only_option', { name: 'test_woman' }))
    expect(optionText(w, 'Женя')).toBe(t('people.face_only_option', { name: 'Женя' }))
    expect(optionText(w, 'lora_only_man')).toBe(t('people.no_lora_for_base', { name: 'lora_only_man', base: 'Flux.2 Klein 4B' }))
    await pick(w, 'Женя')
    expect(personSelect(w).element.value).toBe('Женя')
  })

  it('style on a model with their LoRA: no mark', async () => {
    const w = await style(1)
    expect(optionText(w, 'test_woman')).toBe('test_woman')
    expect(optionText(w, 'Женя')).toBe(t('people.face_only_option', { name: 'Женя' }))
  })

  it('pipeline: the mark when not one step has their LoRA', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '11' })
    expect(optionText(w, 'test_woman')).toBe(t('people.face_only_option', { name: 'test_woman' }))
    const partial = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10' })
    expect(optionText(partial, 'test_woman')).toBe('test_woman')
  })

  it.each([
    ['the LoRA on, the swap off', true, false, 'gen.sub_people_lora', '{name}: LoRA'],
    ['the LoRA on, the swap on', true, true, 'gen.sub_people_lora_face', '{name}: LoRA + подмена лица'],
    ['the LoRA off, the swap on', false, true, 'gen.sub_people_face', '{name}: подмена лица'],
    ['the LoRA off, the swap off', false, false, 'gen.sub_people_none', '{name}: не применяется'],
  ])('subtitle with %s', async (_, lora, swap, key, ruText) => {
    const w = await style(1)
    await pick(w, 'test_woman')
    await setLora(w, lora)
    await setSwap(w, swap)
    expect(t(key, { name: 'test_woman' })).toBe(ruText.replace('{name}', 'test_woman'))
    expect(personCard(w).classes()).toContain('collapsed')
    expect(subtitle(w).text()).toBe(t(key, { name: 'test_woman' }))
    await personCard(w).find('.card-header').trigger('click')
    await settle()
    expect(personCard(w).classes()).not.toContain('collapsed')
    expect(subtitle(w).text()).toBe(t(key, { name: 'test_woman' }))
  })

  it('subtitle without a person and with the section off stays as it was; a dropped person reads as no person', async () => {
    const w = await style(1)
    expect(subtitle(w).text()).toBe(t('gen.sub_people'))
    ListPeople.mockImplementation(() => Promise.resolve([{ ...LORA_ONLY }]))
    await loadPeople()
    const off = await style(2)
    expect(subtitle(off).text()).toBe(t('gen.sub_people_no_people_base'))
    const dropped = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10', gen_person: 'test_woman', gen_face_swap: 'true' })
    expect(subtitle(dropped).text()).toBe(t('gen.sub_people'))
  })
})

describe('personApplyState', () => {
  it.each([
    [true, true, 'lora_face'], [true, false, 'lora'], [false, true, 'face'], [false, false, 'none'],
  ])('LoRA %s, swap %s → %s', (lora, face, want) => {
    expect(personApplyState({ lora, face })).toBe(want)
  })
})
