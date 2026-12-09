import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import * as App from '../wailsjs/go/main/App.js'
import { api } from '../api.js'
import StylistPage from '../components/StylistPage.vue'
import { planSnapshot, resetStylistPlan, useStylistPlan } from '../composables/useStylistPlan.js'
import { setLocale } from '../i18n/index.js'
import { clearEventMocks, EventsEmit } from './mocks/runtime'

enableAutoUnmount(afterEach)
const JOB_ID = 701
const POLL_WINDOW_MS = 2000
const PRIVATE_GARMENT = 'SYNTHETIC_PRIVATE_GARMENT_BYTES'
const PERSON = { name: 'Example', base: 'Z-Image', lora: 'example_z', gender: 'woman', identity: true }
const series = outfit => ({ outfit, hair: 'bun', makeup: 'neutral', background: 'studio', shots: [{ prompt: 'standing portrait' }] })
const proposal = () => ({ concept: 'Window portrait', light: 'Window light', focus: 'Portrait', target: 'base:Z-Image', series: [series('new coat')], warnings: [] })
const oldSeries = () => [series('existing coat')]
const tid = id => `[data-testid="${id}"]`
const queueMethods = ['enqueueStylistPlanning', 'getLatestStylistPlanning', 'consumeStylistPlanning']
const originalQueueMethods = Object.fromEntries(queueMethods.map(name => [name, api[name]]))
let state, currentJob, latestJob, enqueue, consume, getResult, save

async function drain() {
  await flushPromises()
  await nextTick()
  await flushPromises()
}

async function tick() {
  EventsEmit('queue:changed')
  await vi.advanceTimersByTimeAsync(POLL_WINDOW_MS)
  await drain()
}

async function pageWithOldPlan() {
  const page = mount(StylistPage)
  await drain()
  Object.assign(state.form, { person: PERSON.name, frames: 1, target: 'base:Z-Image', targetKind: 'base', wish: 'portrait at a window' })
  state.series.value = oldSeries()
  await drain()
  return page
}

async function start(mode = 'suggest') {
  state.form.planningMode = mode === 'suggest' ? 'auto' : 'manual'
  const action = mode === 'suggest' ? state.suggestPlan() : mode === 'regenerate' ? state.regenerate(0) : state.makePlan()
  void action
  await drain()
}

function completed(mode = 'suggest') {
  const planning = mode === 'suggest' ? { mode, suggestion: proposal() }
    : mode === 'regenerate' ? { mode, series: { series: series('new coat'), warnings: [], used_llm: true } }
      : { mode, plan: { series: [series('new coat')], warnings: [], used_llm: true } }
  currentJob = { ...currentJob, status: 'completed', result: JSON.stringify({ planning }) }
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval'] })
  vi.clearAllMocks()
  clearEventMocks()
  setLocale('en')
  resetStylistPlan()
  state = useStylistPlan()
  currentJob = { id: JOB_ID, type: 'stylist_plan', source: 'stylist_planning', status: 'pending', progress: 0, params: '{}', result: '' }
  latestJob = null
  enqueue = api.enqueueStylistPlanning = vi.fn(async request => {
    currentJob.params = JSON.stringify(request)
    return JOB_ID
  })
  api.getLatestStylistPlanning = vi.fn(async () => latestJob)
  consume = api.consumeStylistPlanning = vi.fn(async () => {})
  getResult = vi.spyOn(api, 'getQueueJobResult').mockImplementation(async () => structuredClone(currentJob))
  save = vi.spyOn(api, 'stylistSavePlan').mockResolvedValue(undefined)
  vi.spyOn(api, 'cancelQueueJob').mockImplementation(async () => { currentJob.status = 'cancelled' })
  App.ListPeople.mockResolvedValue([PERSON])
  App.StylistPresets.mockResolvedValue({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] })
  App.FaceSwapStatus.mockResolvedValue('ok')
  App.StylistAppearance.mockResolvedValue('')
  App.GetQueue.mockResolvedValue([])
  App.StylistFrames.mockResolvedValue([])
  App.StylistLastShoot.mockResolvedValue([])
  App.StylistLoadPlan.mockResolvedValue('')
  App.StylistPlan.mockResolvedValue({ series: [series('new coat')], warnings: [], used_llm: true })
  App.StylistSuggest.mockResolvedValue(proposal())
  App.StylistRegenerateSeries.mockResolvedValue({ series: series('new coat'), warnings: [], used_llm: true })
  App.StylistTranslateRu.mockImplementation(async texts => texts)
})

afterEach(() => {
  resetStylistPlan()
  vi.restoreAllMocks()
  for (const name of queueMethods) {
    if (originalQueueMethods[name] === undefined) delete api[name]
    else api[name] = originalQueueMethods[name]
  }
  vi.clearAllTimers()
  vi.useRealTimers()
})

for (const mode of ['plan', 'suggest', 'regenerate']) {
  it(`queues ${mode}, preserves the visible plan while waiting, and installs only its completed result`, async () => {
    const page = await pageWithOldPlan()
    await start(mode)
    expect(enqueue).toHaveBeenCalledOnce()
    expect(enqueue.mock.calls[0][0]).toMatchObject({ mode })
    expect(state.series.value).toEqual(oldSeries())
    if (mode === 'regenerate') expect(page.get(tid('series-regenerate')).element.disabled).toBe(true)
    else expect(state.planning.value).toBe(true)
    expect(App.StylistPlan).not.toHaveBeenCalled()
    expect(App.StylistSuggest).not.toHaveBeenCalled()
    expect(App.StylistRegenerateSeries).not.toHaveBeenCalled()
    expect(App.StylistTranslateRu).not.toHaveBeenCalled()
    currentJob.status = 'running'
    await tick()
    expect(state.series.value).toEqual(oldSeries())
    completed(mode)
    await tick()
    expect(getResult).toHaveBeenCalledWith(JOB_ID)
    expect(state.series.value).toEqual([series('new coat')])
    expect(consume).toHaveBeenCalledWith(JOB_ID)
  })
}

it('submits untranslated mixed constraints and a restorable object snapshot without garment pixels', async () => {
  await pageWithOldPlan()
  setLocale('ru')
  Object.assign(state.form, { planningMode: 'mixed', garment: PRIVATE_GARMENT, garmentOutfit: 'шерстяное пальто', wish: 'портрет у окна' })
  state.form.aspects.hair = { mode: 'custom', ids: [], text: 'аккуратный пучок' }
  void state.suggestPlan()
  await drain()
  expect(enqueue).toHaveBeenCalledOnce()
  const request = enqueue.mock.calls[0][0]
  expect(request.suggest).toMatchObject({ garment_outfit: 'шерстяное пальто', plan: { wish: 'портрет у окна', aspects: { hair: { text: 'аккуратный пучок' } } } })
  expect(request.client_state).toMatchObject({ v: 1 })
  expect(typeof request.client_state).toBe('object')
  expect(JSON.stringify(request)).not.toContain(PRIVATE_GARMENT)
  expect(App.StylistTranslateRu).not.toHaveBeenCalled()
})

it('tells the planner whether the person’s LoRA is applied, so a locked style off the LoRA bases is accepted', async () => {
  await pageWithOldPlan()
  state.form.planningMode = 'auto'
  state.form.useLora = false
  state.form.targetLocked = true
  state.form.target = 'preset:777'
  void state.suggestPlan()
  await drain()
  expect(enqueue).toHaveBeenCalledOnce()
  expect(enqueue.mock.calls[0][0].suggest).toMatchObject({ use_lora: false, target: 'preset:777' })

  resetStylistPlan()
  state = useStylistPlan()
  await pageWithOldPlan()
  state.form.planningMode = 'auto'
  state.form.targetLocked = true
  state.form.target = 'preset:777'
  void state.suggestPlan()
  await drain()
  const calls = enqueue.mock.calls
  expect(calls).toHaveLength(2)
  expect(calls[1][0].suggest).toMatchObject({ use_lora: true })
  expect(App.StylistPlan).not.toHaveBeenCalled()
})

it('shows waiting, planning, and pause honestly, and cancels only on an explicit click', async () => {
  const page = await pageWithOldPlan()
  await start()
  expect(page.get(tid('stylist-planning-status')).text()).toMatch(/wait|queue/i)
  expect(page.get(tid('stylist-planning-cancel')).element.disabled).toBe(false)
  currentJob.status = 'running'
  await tick()
  expect(page.get(tid('stylist-planning-status')).text()).toMatch(/planning/i)
  currentJob.status = 'paused'
  await tick()
  expect(page.get(tid('stylist-planning-status')).text()).toMatch(/paus/i)
  expect(state.series.value).toEqual(oldSeries())
  expect(api.cancelQueueJob).not.toHaveBeenCalled()
  await page.get(tid('stylist-planning-cancel')).trigger('click')
  await tick()
  expect(api.cancelQueueJob).toHaveBeenCalledWith(JOB_ID)
  expect(state.series.value).toEqual(oldSeries())
  expect(consume).not.toHaveBeenCalled()
})

it('drops a completed result after the user changes the planning form', async () => {
  await pageWithOldPlan()
  await start()
  state.form.wish = 'a different shoot'
  completed()
  await tick()
  expect(state.form.wish).toBe('a different shoot')
  expect(state.series.value).toEqual(oldSeries())
  expect(state.appliedSelectionCurrent.value).toBe(false)
})

for (const status of ['failed', 'cancelled']) {
  it(`keeps the old plan after a ${status} job and never consumes it as a saved result`, async () => {
    await pageWithOldPlan()
    await start()
    currentJob = { ...currentJob, status, error: status === 'failed' ? 'Planner unavailable' : '' }
    await tick()
    expect(state.planning.value).toBe(false)
    expect(state.series.value).toEqual(oldSeries())
    expect(consume).not.toHaveBeenCalled()
    if (status === 'failed') expect(state.error.value).toContain('Planner unavailable')
  })
}

it('does not cancel a durable waiting job on navigation and restores it without re-enqueue', async () => {
  const first = await pageWithOldPlan()
  await start()
  expect(enqueue).toHaveBeenCalledOnce()
  first.unmount()
  expect(api.cancelQueueJob).not.toHaveBeenCalled()
  latestJob = structuredClone(currentJob)
  const second = mount(StylistPage)
  await drain()
  expect(enqueue).toHaveBeenCalledOnce()
  expect(second.get(tid('stylist-planning-status')).text()).toMatch(/wait|queue/i)
  completed()
  await tick()
  expect(state.series.value).toEqual([series('new coat')])
})

it('restores an unconsumed completed plan after restart without asking the planner again', async () => {
  const first = await pageWithOldPlan()
  await start()
  expect(enqueue).toHaveBeenCalledOnce()
  completed()
  latestJob = structuredClone(currentJob)
  first.unmount()
  resetStylistPlan()
  state = useStylistPlan()
  mount(StylistPage)
  await tick()
  expect(api.getLatestStylistPlanning).toHaveBeenCalled()
  expect(enqueue).toHaveBeenCalledOnce()
  expect(state.series.value).toEqual([series('new coat')])
  expect(state.form.wish).toBe('portrait at a window')
  expect(consume).toHaveBeenCalledWith(JOB_ID)
  expect(App.StylistSuggest).not.toHaveBeenCalled()
})

it('acknowledges the completed job only after its plan snapshot has been saved', async () => {
  await pageWithOldPlan()
  await start()
  await tick()
  let finishSave
  save.mockClear().mockImplementation(() => new Promise(resolve => { finishSave = resolve }))
  completed()
  await tick()
  expect(save).toHaveBeenCalled()
  expect(consume).not.toHaveBeenCalled()
  expect(finishSave).toBeTypeOf('function')
  finishSave()
  await tick()
  expect(consume).toHaveBeenCalledWith(JOB_ID)
  expect(JSON.parse(planSnapshot()).series).toEqual([series('new coat')])
})

it('keeps a completed job unconsumed if saving the installed plan fails', async () => {
  await pageWithOldPlan()
  await start()
  await tick()
  save.mockClear().mockRejectedValue(new Error('disk full'))
  completed()
  await tick()
  expect(save).toHaveBeenCalled()
  expect(consume).not.toHaveBeenCalled()
  expect(App.StylistSuggest).not.toHaveBeenCalled()
})

it('preserves a newer saved form and plan when an older completed job is restored after restart', async () => {
  const first = await pageWithOldPlan()
  await start()
  expect(enqueue).toHaveBeenCalledOnce()
  state.form.wish = 'newer portrait in the garden'
  state.series.value = [series('manually chosen garden coat')]
  const newerSnapshot = planSnapshot()
  await api.stylistSavePlan(newerSnapshot)
  completed()
  latestJob = structuredClone(currentJob)
  first.unmount()
  resetStylistPlan()
  state = useStylistPlan()
  App.StylistLoadPlan.mockResolvedValue(newerSnapshot)
  mount(StylistPage)
  await tick()
  expect(api.getLatestStylistPlanning).toHaveBeenCalled()
  expect(enqueue).toHaveBeenCalledOnce()
  expect(state.form.wish).toBe('newer portrait in the garden')
  expect(state.series.value).toEqual([series('manually chosen garden coat')])
})

it('retries a failed completion save with the current manual edit before consuming, and keeps later autosaves working', async () => {
  await pageWithOldPlan()
  await start()
  await tick()
  let rejectInitialSave
  save.mockClear().mockImplementationOnce(() => new Promise((resolve, reject) => { rejectInitialSave = reject })).mockResolvedValue(undefined)
  completed()
  await tick()
  expect(rejectInitialSave).toBeTypeOf('function')
  expect(consume).not.toHaveBeenCalled()
  rejectInitialSave(new Error('disk full'))
  await drain()
  expect(consume).not.toHaveBeenCalled()
  state.series.value[0].outfit = 'manual edit after failed save'
  await drain()
  await tick()
  expect(consume).toHaveBeenCalledWith(JOB_ID)
  const manualSaveIndex = save.mock.calls.findIndex(([snapshot]) => JSON.parse(snapshot).series[0]?.outfit === 'manual edit after failed save')
  expect(manualSaveIndex).toBeGreaterThan(0)
  expect(save.mock.invocationCallOrder[manualSaveIndex]).toBeLessThan(consume.mock.invocationCallOrder[0])
  state.series.value[0].outfit = 'later manual edit after acknowledgement'
  await tick()
  expect(JSON.parse(save.mock.lastCall[0]).series[0].outfit).toBe('later manual edit after acknowledgement')
})

it('persists a newly changed garment before enqueue even when planning starts before the autosave debounce', async () => {
  await pageWithOldPlan()
  let finishGarmentSave
  const saveGarment = vi.spyOn(api, 'stylistSaveGarment').mockImplementation(() => new Promise(resolve => { finishGarmentSave = resolve }))
  Object.assign(state.form, { garment: PRIVATE_GARMENT, garmentOutfit: 'new wool coat' })
  await start()
  expect(saveGarment).toHaveBeenCalledWith(PRIVATE_GARMENT)
  expect(enqueue).not.toHaveBeenCalled()
  finishGarmentSave()
  await drain()
  expect(enqueue).toHaveBeenCalledOnce()
  expect(JSON.stringify(enqueue.mock.calls[0][0])).not.toContain(PRIVATE_GARMENT)
})

for (const restoredStatus of ['pending', 'completed']) {
  it(`keeps newer saved generation settings while restoring a ${restoredStatus} planning job`, async () => {
    const first = await pageWithOldPlan()
    Object.assign(state.form, { frameSize: 'normal', faceSwap: true, seed: '1' })
    await start('plan')
    expect(enqueue).toHaveBeenCalledOnce()
    Object.assign(state.form, { frameSize: 'large', faceSwap: false, seed: '42' })
    const newerSnapshot = planSnapshot()
    await api.stylistSavePlan(newerSnapshot)
    if (restoredStatus === 'completed') completed('plan')
    latestJob = structuredClone(currentJob)
    first.unmount()
    resetStylistPlan()
    state = useStylistPlan()
    App.StylistLoadPlan.mockResolvedValue(newerSnapshot)
    mount(StylistPage)
    await drain()
    expect(state.form).toMatchObject({ frameSize: 'large', faceSwap: false, seed: '42' })
    completed('plan')
    await tick()
    expect(state.form).toMatchObject({ frameSize: 'large', faceSwap: false, seed: '42' })
    expect(state.series.value).toEqual([series('new coat')])
    expect(enqueue).toHaveBeenCalledOnce()
  })
}

it('preserves a live wish edit made while page metadata delays queued job restoration', async () => {
  const first = await pageWithOldPlan()
  await start()
  expect(enqueue).toHaveBeenCalledOnce()
  const oldSnapshot = planSnapshot()
  completed()
  latestJob = structuredClone(currentJob)
  first.unmount()
  resetStylistPlan()
  state = useStylistPlan()
  App.StylistLoadPlan.mockResolvedValue(oldSnapshot)
  let finishMetadata
  App.StylistPresets.mockImplementation(() => new Promise(resolve => { finishMetadata = resolve }))
  const second = mount(StylistPage)
  await drain()
  expect(state.form.wish).toBe('portrait at a window')
  await second.get(tid('stylist-wish')).setValue('new live wish during metadata loading')
  finishMetadata({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] })
  await tick()
  expect(api.getLatestStylistPlanning).toHaveBeenCalled()
  expect(state.form.wish).toBe('new live wish during metadata loading')
  expect(state.series.value).toEqual(oldSeries())
  expect(enqueue).toHaveBeenCalledOnce()
})
