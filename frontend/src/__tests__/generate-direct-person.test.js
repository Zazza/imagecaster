import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { clearEventMocks } from './mocks/runtime'

import GeneratePage from '../components/GeneratePage.vue'
import {
  GetSettings, ListPresets, GetModelCatalog, ListPeople, FaceSwapStatus, EnqueueTxt2Img, GenerateImage,
} from '../wailsjs/go/main/App.js'
import { t } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { loadPeople } from '../peopleStore.js'

enableAutoUnmount(afterEach)

const tid = (id) => `[data-testid="${id}"]`
const PRESETS = [
  { id: 1, name: 'Photo', preset_type: 'general', loras: '', model_name: 'z-image-turbo-fp8-aio.gguf' },
  { id: 2, name: 'Chroma', preset_type: 'general', loras: '', model_name: 'Chroma1-HD.gguf' },
]
const CATALOG = {
  sd_models: [
    { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' },
    { name: 'Chroma1-HD', base: 'Chroma', filename: 'Chroma1-HD.gguf' },
  ],
}
const TEST_WOMAN = { name: 'test_woman', trigger: 'test_woman', gender: 'woman', base: 'Z-Image', lora: 'test_woman', steps: 2000, identity: true }

beforeEach(async () => {
  vi.clearAllMocks()
  clearEventMocks()
  ListPresets.mockImplementation(() => Promise.resolve(PRESETS.map(p => ({ ...p }))))
  GetModelCatalog.mockImplementation(() => Promise.resolve(structuredClone(CATALOG)))
  ListPeople.mockImplementation(() => Promise.resolve([{ ...TEST_WOMAN }]))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  EnqueueTxt2Img.mockImplementation(() => Promise.resolve(101))
  GenerateImage.mockImplementation(() => Promise.resolve({ image: 'IMG', info: '{}' }))
  await loadPeople()
})

async function mountPage(s) {
  GetSettings.mockImplementation(() => Promise.resolve(s))
  const w = mount(GeneratePage, { attachTo: document.body })
  await settle()
  return w
}

const directButton = w => w.findAll('button').find(b => b.text() === t('generate.btn_generate_directly'))

async function runDirect(w) {
  await directButton(w).trigger('click')
  await settle()
}

async function pickWithSwapOnly(w) {
  await w.find(tid('gen-person-select')).setValue('test_woman')
  await settle()
  await w.find(tid('gen-person-lora-input')).setValue(false)
  await w.find(tid('gen-face-swap-input')).setValue(true)
  await settle()
}

describe('generate directly: the picked person goes with the style', () => {
  it('Z-Image style: the LoRA of the picked person goes into overrides of the direct call', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_extra_prompt: 'ready prompt' })
    await w.find(tid('gen-person-select')).setValue('test_woman')
    await settle()
    await runDirect(w)
    expect(EnqueueTxt2Img).not.toHaveBeenCalled()
    expect(GenerateImage).toHaveBeenCalledTimes(1)
    expect(GenerateImage.mock.calls[0][0]).toMatchObject({ preset_id: 1, extra_prompt: 'ready prompt', overrides: { person: { name: 'test_woman' } } })
  })

  it('LoRA off and the swap on: the direct call gets the face without the LoRA', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_extra_prompt: 'ready prompt' })
    await pickWithSwapOnly(w)
    await runDirect(w)
    expect(GenerateImage.mock.calls[0][0].overrides).toEqual({ person: { name: 'test_woman', face_swap: true, lora: false } })
  })

  it('Chroma style without a LoRA for it: the direct call gets the face only', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '2', gen_extra_prompt: 'ready prompt' })
    await w.find(tid('gen-person-select')).setValue('test_woman')
    await settle()
    await w.find(tid('gen-face-swap-input')).setValue(true)
    await runDirect(w)
    expect(GenerateImage.mock.calls[0][0].overrides).toEqual({ person: { name: 'test_woman', face_swap: true, lora: false } })
  })

  it('the queue and the direct call carry the same person', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_extra_prompt: 'ready prompt' })
    await pickWithSwapOnly(w)
    const ta = w.findAll('textarea').find(x => x.attributes('placeholder') === t('generate.placeholder_description'))
    await ta.setValue('a woman in a cafe')
    await w.find('.btn-generate').trigger('click')
    await settle()
    await runDirect(w)
    expect(EnqueueTxt2Img.mock.calls[0][0].overrides).toEqual(GenerateImage.mock.calls[0][0].overrides)
    expect(GenerateImage.mock.calls[0][0].overrides.person).toEqual({ name: 'test_woman', face_swap: true, lora: false })
  })

  it('no pick: overrides stay null', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1', gen_extra_prompt: 'ready prompt' })
    await runDirect(w)
    expect(GenerateImage.mock.calls[0][0].overrides).toBeNull()
  })
})
