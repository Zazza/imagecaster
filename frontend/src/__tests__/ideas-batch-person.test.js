import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { mount, enableAutoUnmount } from '@vue/test-utils'
import { clearEventMocks } from './mocks/runtime'

import GeneratePage from '../components/GeneratePage.vue'
import { useIdeasBatch } from '../composables/useIdeasBatch.js'
import { api } from '../api.js'
import {
  GetSettings, ListPresets, ListCompoundPresets, ListDescriptions, EnqueueTxt2Img, EnqueueCompound, GetModelCatalog, ListPeople, FaceSwapStatus,
} from '../wailsjs/go/main/App.js'
import { t } from '../i18n/index.js'
import { settle } from './helpers/index.js'
import { loadPeople } from '../peopleStore.js'
import { useKidsMode } from '../composables/useKidsMode.js'

enableAutoUnmount(afterEach)

const tid = (id) => `[data-testid="${id}"]`
const PRESETS = [
  { id: 1, name: 'Photo', preset_type: 'general', loras: '', model_name: 'z-image-turbo-fp8-aio.gguf' },
  { id: 2, name: 'XL', preset_type: 'general', loras: '', model_name: 'juggernautXL.safetensors' },
]
const CATALOG = {
  sd_models: [
    { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' },
    { name: 'juggernautXL', base: 'SDXL', filename: 'juggernautXL.safetensors' },
  ],
}
const NAT = { name: 'natasha_curated', trigger: 'nat_woman', gender: 'woman', base: 'Z-Image', lora: 'natasha_curated', steps: 2000, display_name: 'Наташа', identity: true }
const ZX = { id: 10, name: 'ZX', steps: [{ preset_id: 1, denoising_strength: 0 }, { preset_id: 2, denoising_strength: 0.4 }] }
const IDEAS = [
  { id: 1, name: 'Cafe', text: 'a woman in a cafe', type: '', negative_prompt: '', created_at: '2026-03-01T10:00:00Z' },
  { id: 2, name: 'Street', text: 'a woman on a night street', type: '', negative_prompt: '', created_at: '2026-01-01T10:00:00Z' },
]
const PERSON = { name: 'natasha_curated' }

beforeEach(() => {
  vi.clearAllMocks()
  vi.restoreAllMocks()
  clearEventMocks()
  ListPresets.mockImplementation(() => Promise.resolve(PRESETS.map(p => ({ ...p }))))
  ListCompoundPresets.mockImplementation(() => Promise.resolve([structuredClone(ZX)]))
  ListDescriptions.mockImplementation(() => Promise.resolve(IDEAS.map(d => ({ ...d }))))
  GetModelCatalog.mockImplementation(() => Promise.resolve(structuredClone(CATALOG)))
  ListPeople.mockImplementation(() => Promise.resolve([{ ...NAT }]))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  EnqueueTxt2Img.mockImplementation(() => Promise.resolve(101))
  EnqueueCompound.mockImplementation(() => Promise.resolve(201))
})

const enqueued = (mock) => mock.mock.calls.map(c => c[0])

async function mountPage(s) {
  GetSettings.mockImplementation(() => Promise.resolve(s))
  const w = mount(GeneratePage, { attachTo: document.body })
  await settle()
  return w
}

async function pickPerson(w) {
  const sel = w.find(tid('gen-person-select'))
  await sel.setValue(sel.findAll('option').find(o => o.element.value)?.element.value)
  await settle()
}

async function runIdeas(w, { perIdea = 1, ideas = 1 } = {}) {
  const open = w.findAll('button').find(b => b.text().includes(t('generate.saved_ideas')))
  await open.trigger('click')
  await settle()
  for (const box of w.findAll(tid('sdm-check')).slice(0, ideas)) await box.setValue(true)
  await settle()
  await w.find(tid('sdm-per-idea')).setValue(String(perIdea))
  await settle()
  await w.find(tid('sdm-batch-run')).trigger('click')
  await settle()
}

function setupBatch(mode, extra = {}) {
  const enqueueTxt2Img = vi.fn(() => Promise.resolve(1))
  const enqueueCompound = vi.fn(() => Promise.resolve(2))
  vi.spyOn(api, 'enqueueTxt2Img').mockImplementation(enqueueTxt2Img)
  vi.spyOn(api, 'enqueueCompound').mockImplementation(enqueueCompound)
  const presetParams = vi.fn(() => ({ overrides: { person: { ...PERSON } } }))
  const pipelineParams = vi.fn(() => ({ person: { ...PERSON, loras: { 'Z-Image': 'natasha_curated' } } }))
  const batch = useIdeasBatch({
    savedDescs: ref(IDEAS.map(d => ({ ...d }))),
    showSavedDescs: ref(false),
    genMode: ref(mode),
    presets: ref(PRESETS.map(p => ({ ...p }))),
    compoundPresets: ref([structuredClone(ZX)]),
    selectedPresetId: ref(1),
    selectedCompoundPresetId: ref(10),
    presetParams,
    pipelineParams,
    customSteps: ref([{ preset_id: 1, denoising_strength: 0.4 }]),
    customValid: ref(true),
    selectedResolutionId: ref(0),
    selectedHiresProfileId: ref(0),
    jobs: { pending: ref(new Set()), done: ref(0), track: vi.fn() },
    batchTotal: ref(0),
    generatingImage: ref(false),
    generationStage: ref(''),
    error: ref(''),
    successMsg: ref(''),
    resetProgress: vi.fn(),
    saveGenState: vi.fn(),
    ...extra,
  })
  return { ...batch, enqueueTxt2Img, enqueueCompound, presetParams, pipelineParams }
}

describe('generate: ideas batch keeps the picked person', () => {
  beforeEach(async () => { await loadPeople() })

  it('style mode: the person and the face swap go into overrides of every job', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pickPerson(w)
    await w.find(tid('gen-face-swap-input')).setValue(true)
    await runIdeas(w, { perIdea: 2 })
    const jobs = enqueued(EnqueueTxt2Img)
    expect(jobs).toHaveLength(2)
    expect(jobs[0].idea).toBe('a woman in a cafe')
    expect(jobs[0].overrides.person).toEqual({ name: 'natasha_curated', face_swap: true })
    expect(jobs[1].overrides.person).toEqual({ name: 'natasha_curated', face_swap: true })
    expect(EnqueueCompound).not.toHaveBeenCalled()
  })

  it('style mode: no pick — no person in overrides', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await runIdeas(w)
    expect(EnqueueTxt2Img).toHaveBeenCalledTimes(1)
    expect(enqueued(EnqueueTxt2Img)[0].overrides?.person).toBeUndefined()
  })

  it('kids mode turned on after a pick: no person in the batch jobs', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pickPerson(w)
    const { kidsModeActive } = useKidsMode()
    kidsModeActive.value = true
    await settle()
    await runIdeas(w)
    kidsModeActive.value = false
    expect(EnqueueTxt2Img).toHaveBeenCalledTimes(1)
    expect(enqueued(EnqueueTxt2Img)[0].overrides?.person).toBeUndefined()
  })

  it('workflow mode: the person goes into every job like on the normal Generate', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10' })
    await pickPerson(w)
    await runIdeas(w, { perIdea: 2 })
    const jobs = enqueued(EnqueueCompound)
    expect(jobs).toHaveLength(2)
    expect(jobs[0].compound_preset_id).toBe(10)
    expect(jobs[0].person).toMatchObject({ name: 'natasha_curated', loras: { 'Z-Image': 'natasha_curated' } })
    expect(jobs[1].person).toEqual(jobs[0].person)
    expect(EnqueueTxt2Img).not.toHaveBeenCalled()
  })

  it('workflow mode: no pick — no person in the job', async () => {
    const w = await mountPage({ gen_mode: 'compound', gen_compound_preset_id: '10' })
    await runIdeas(w)
    expect(EnqueueCompound).toHaveBeenCalledTimes(1)
    expect(enqueued(EnqueueCompound)[0].person).toBeFalsy()
  })

  it('two ideas in one batch: the person is the same in all four jobs', async () => {
    const w = await mountPage({ gen_mode: 'preset', gen_preset_id: '1' })
    await pickPerson(w)
    await runIdeas(w, { perIdea: 2, ideas: 2 })
    const jobs = enqueued(EnqueueTxt2Img)
    expect(jobs.map(j => j.idea)).toEqual(['a woman in a cafe', 'a woman in a cafe', 'a woman on a night street', 'a woman on a night street'])
    expect(jobs.every(j => j.overrides?.person?.name === 'natasha_curated')).toBe(true)
  })
})

describe('useIdeasBatch: person params', () => {
  it('style mode: overrides with the person go to every job; params are asked once per batch', async () => {
    const s = setupBatch('preset')
    await s.runIdeasBatchFromModal({ ids: [1, 2], perIdea: 2 })
    expect(s.presetParams).toHaveBeenCalledTimes(1)
    expect(s.pipelineParams).toHaveBeenCalledTimes(1)
    expect(s.enqueueCompound).not.toHaveBeenCalled()
    const jobs = enqueued(s.enqueueTxt2Img)
    expect(jobs).toHaveLength(4)
    expect(jobs.every(j => j.overrides?.person?.name === 'natasha_curated')).toBe(true)
  })

  it('workflow mode: the pipeline person goes to every job', async () => {
    const s = setupBatch('compound')
    await s.runIdeasBatchFromModal({ ids: [1], perIdea: 2 })
    expect(s.enqueueTxt2Img).not.toHaveBeenCalled()
    const jobs = enqueued(s.enqueueCompound)
    expect(jobs).toHaveLength(2)
    expect(jobs[0].compound_preset_id).toBe(10)
    expect(jobs.every(j => j.person?.loras?.['Z-Image'] === 'natasha_curated')).toBe(true)
  })

  it('custom mode: the pipeline person goes to every job', async () => {
    const s = setupBatch('custom')
    await s.runIdeasBatchFromModal({ ids: [1], perIdea: 2 })
    const jobs = enqueued(s.enqueueCompound)
    expect(jobs).toHaveLength(2)
    expect(jobs[0].steps).toEqual([{ preset_id: 1, denoising_strength: 0.4 }])
    expect(jobs.every(j => j.person?.name === 'natasha_curated')).toBe(true)
  })

  it('params are a snapshot of the batch start: a later change of the pick does not reach the jobs', async () => {
    let person = { name: 'natasha_curated' }
    const s = setupBatch('preset', { presetParams: () => ({ overrides: { person } }) })
    s.enqueueTxt2Img.mockImplementation(async () => { person = { name: 'someone_else' }; return 1 })
    await s.runIdeasBatchFromModal({ ids: [1, 2], perIdea: 2 })
    const names = enqueued(s.enqueueTxt2Img).map(j => j.overrides.person.name)
    expect(names).toEqual(['natasha_curated', 'natasha_curated', 'natasha_curated', 'natasha_curated'])
  })

  it('no person: overrides stay null, no person key in the pipeline job', async () => {
    const s = setupBatch('preset', { presetParams: () => ({ overrides: null }), pipelineParams: () => ({}) })
    await s.runIdeasBatchFromModal({ ids: [1], perIdea: 1 })
    expect(enqueued(s.enqueueTxt2Img)[0].overrides).toBeNull()
    const p = setupBatch('compound', { presetParams: () => ({ overrides: null }), pipelineParams: () => ({}) })
    await p.runIdeasBatchFromModal({ ids: [1], perIdea: 1 })
    expect('person' in enqueued(p.enqueueCompound)[0]).toBe(false)
  })

  it('enqueue throws: the idea gets an error with the message, the batch goes on', async () => {
    const s = setupBatch('preset', { presetParams: () => ({ overrides: null }), pipelineParams: () => ({}) })
    s.enqueueTxt2Img.mockRejectedValue(new Error('queue full'))
    await s.runIdeasBatchFromModal({ ids: [1], perIdea: 2 })
    expect(s.ideasBatchProgress.value.errors).toHaveLength(1)
    expect(s.ideasBatchProgress.value.errors[0].error).toContain('queue full')
    expect(enqueued(s.enqueueTxt2Img)).toHaveLength(1)
  })
})
