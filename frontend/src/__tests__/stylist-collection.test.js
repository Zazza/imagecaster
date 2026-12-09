import { beforeEach, expect, it, vi } from 'vitest'
import { api } from '../api.js'
import { resetStylistPlan, useStylistPlan } from '../composables/useStylistPlan.js'
import { useStylistCollection } from '../composables/useStylistCollection.js'
import { setLocale } from '../i18n/index.js'

const item = id => ({ id, plan: { target: 'base:Z-Image', concept: `Shoot ${id}`, series: [{ outfit: 'coat', shots: [{ prompt: `pose ${id}` }] }] }, job_ids: [] })
const draft = (count = 50) => ({ revision: 7, status: 'ready', count, request: { count, suggest: { plan: { person: 'Example', frames: 1 } }, shoot: {} }, items: Array.from({ length: count }, (_, i) => item(i + 1)) })
let plan
let collection
beforeEach(() => {
  vi.restoreAllMocks()
  setLocale('en')
  resetStylistPlan()
  plan = useStylistPlan()
  Object.assign(plan.form, { person: 'Example', planningMode: 'auto', frames: 1 })
  collection = useStylistCollection()
  vi.spyOn(api, 'stylistCollectionGet').mockResolvedValue(draft())
  vi.spyOn(api, 'stylistCollectionUpdateItem').mockImplementation(async (id, revision, edited) => ({ ...draft(), revision: revision + 1, items: draft().items.map(entry => entry.id === id ? { ...entry, plan: edited } : entry) }))
})

it('restores all 50 editable plans without generating a frame; launch submits once and displays only the selected shoot', async () => {
  const launch = vi.spyOn(api, 'stylistCollectionLaunch').mockResolvedValue(Array.from({ length: 50 }, (_, i) => i + 101))
  const shoot = vi.spyOn(api, 'stylistShoot')
  await collection.restore()
  expect(collection.collection.value.items).toHaveLength(50)
  expect(plan.series.value[0].shots[0].prompt).toBe('pose 1')
  expect(shoot).not.toHaveBeenCalled()
  api.stylistCollectionGet.mockResolvedValue({ ...draft(), status: 'launched', items: draft().items.map(entry => ({ ...entry, job_ids: [entry.id + 100] })) })
  await Promise.all([collection.launch(), collection.launch()])
  expect(launch).toHaveBeenCalledOnce()
  expect(plan.jobIds.value).toEqual([101])
})

it('saves editor changes before switching and deletes only the requested shoot', async () => {
  await collection.restore()
  plan.series.value[0].outfit = 'manually edited'
  await collection.select(2)
  expect(api.stylistCollectionUpdateItem).toHaveBeenCalledWith(1, 7, expect.objectContaining({ series: [expect.objectContaining({ outfit: 'manually edited' })] }))
  expect(plan.series.value[0].shots[0].prompt).toBe('pose 2')
  const remove = vi.spyOn(api, 'stylistCollectionDeleteItem').mockResolvedValue({ ...draft(), revision: 9, items: draft().items.filter(entry => entry.id !== 2) })
  await collection.remove()
  expect(remove).toHaveBeenCalledWith(2, 8)
  expect(collection.collection.value.items).toHaveLength(49)
})

it('keeps selected edits and blocks launch when saving fails', async () => {
  await collection.restore()
  plan.series.value[0].outfit = 'unsaved'
  api.stylistCollectionUpdateItem.mockRejectedValue(new Error('save conflict'))
  const launch = vi.spyOn(api, 'stylistCollectionLaunch')
  await collection.select(2)
  expect(collection.selectedId.value).toBe(1)
  expect(plan.series.value[0].outfit).toBe('unsaved')
  await collection.launch()
  expect(launch).not.toHaveBeenCalled()
  expect(plan.error.value).toContain('save conflict')
})

it('translates Russian edits before saving and does not launch a draft while planning', async () => {
  setLocale('ru')
  await collection.restore()
  plan.series.value[0] = { ...plan.series.value[0], outfit_ru: 'синее пальто', ru_dirty: ['outfit'] }
  const translate = vi.spyOn(api, 'stylistTranslate').mockResolvedValue(['blue coat'])
  await collection.select(2)
  expect(translate).toHaveBeenCalledWith(['синее пальто'])
  expect(api.stylistCollectionUpdateItem.mock.calls[0][2].series[0].outfit).toBe('blue coat')
  collection.collection.value.status = 'planning'
  const launch = vi.spyOn(api, 'stylistCollectionLaunch')
  await collection.launch()
  expect(launch).not.toHaveBeenCalled()
})

it('rejects invalid counts before starting and snapshots generation settings', async () => {
  const start = vi.spyOn(api, 'stylistCollectionStart').mockResolvedValue({ ...draft(), status: 'planning' })
  for (const count of ['', 0, 1.5, 51]) {
    collection.count.value = count
    await collection.start(false, 'Example')
  }
  expect(start).not.toHaveBeenCalled()
  collection.count.value = 50
  Object.assign(plan.form, { seed: '123', frameSize: 'large', facePass: true, garment: 'image', garmentOutfit: 'coat' })
  await collection.start(true, 'Example')
  expect(start).toHaveBeenCalledWith(expect.objectContaining({ count: 50, request_id: expect.any(String), shoot: expect.objectContaining({ person: 'Example', seed: 123, size: 'large', face_pass: true, face_swap: true, garment: 'image' }) }))
})

it('preserves editor text during background progress and ignores an older poll after a save', async () => {
  api.stylistCollectionGet.mockResolvedValue({ ...draft(), status: 'planning' })
  await collection.restore()
  plan.series.value[0].outfit = 'retained local text'
  let reply
  api.stylistCollectionGet.mockImplementationOnce(() => new Promise(resolve => { reply = resolve }))
  const pending = collection.poll()
  collection.collection.value.status = 'ready'
  await collection.select(2)
  reply({ ...draft(), status: 'planning' })
  await pending
  expect(collection.collection.value.revision).toBe(8)
  expect(collection.collection.value.status).toBe('ready')
  expect(api.stylistCollectionUpdateItem.mock.calls[0][2].series[0].outfit).toBe('retained local text')
})

it('restores the generation snapshot and collection count, then persistently clears a new draft', async () => {
  const saved = draft()
  saved.request.shoot = { appearance: 'saved appearance', garment: 'saved image', garment_outfit: 'blue coat', size: 'large', face_swap: true, face_pass: true, seed: 456, face_restore_blend: 0.8 }
  api.stylistCollectionGet.mockResolvedValue(saved)
  await collection.restore()
  expect(collection.count.value).toBe(50)
  expect(plan.form).toMatchObject({ appearance: 'saved appearance', garment: 'saved image', garmentOutfit: 'blue coat', frameSize: 'large', faceSwap: true, facePass: true, seed: '456', faceRestoreBlend: 0.8 })
  const clear = vi.spyOn(api, 'stylistCollectionClear').mockResolvedValue()
  await collection.newCollection()
  expect(clear).toHaveBeenCalledOnce()
  expect(collection.collection.value).toBeNull()
})

it('refreshes a regenerated shoot in the same selected editor', async () => {
  await collection.restore()
  await collection.select(12)
  vi.spyOn(api, 'stylistCollectionRegenerateItem').mockResolvedValue({ ...draft(), revision: 8, status: 'planning' })
  await collection.regenerate()
  api.stylistCollectionGet.mockResolvedValue({ ...draft(), revision: 9, items: draft().items.map(entry => entry.id === 12 ? { ...entry, plan: { ...entry.plan, series: [{ outfit: 'new outfit', shots: [{ prompt: 'new selected pose' }] }] } } : entry) })
  await collection.poll()
  expect(collection.selectedId.value).toBe(12)
  expect(plan.series.value[0].outfit).toBe('new outfit')
})

it('saves the selected plan before leaving collection mode and reloads it before returning', async () => {
  await collection.restore()
  plan.series.value[0].outfit = 'collection edit'
  await collection.setEnabled(false)
  expect(api.stylistCollectionUpdateItem).toHaveBeenCalledOnce()
  expect(collection.enabled.value).toBe(false)
  plan.series.value = [{ outfit: 'ordinary plan', shots: [] }]
  api.stylistCollectionGet.mockResolvedValue({ ...draft(), revision: 8 })
  await collection.setEnabled(true)
  expect(collection.enabled.value).toBe(true)
  expect(plan.series.value[0].shots[0].prompt).toBe('pose 1')
})

it('flushes selected editor changes when leaving the page and retains an actionable save error', async () => {
  await collection.restore()
  plan.series.value[0].outfit = 'edit before navigation'
  await collection.dispose()
  expect(api.stylistCollectionUpdateItem).toHaveBeenCalledWith(1, 7, expect.objectContaining({ series: [expect.objectContaining({ outfit: 'edit before navigation' })] }))
  collection = useStylistCollection()
  await collection.restore()
  plan.series.value[0].outfit = 'unsaved after failure'
  api.stylistCollectionUpdateItem.mockRejectedValue(new Error('cannot save draft'))
  await collection.dispose()
  expect(plan.error.value).toContain('cannot save draft')
})

it('ignores an outstanding progress reply after flushing edits on navigation', async () => {
  api.stylistCollectionGet.mockResolvedValue({ ...draft(), status: 'planning' })
  await collection.restore()
  let reply
  api.stylistCollectionGet.mockImplementationOnce(() => new Promise(resolve => { reply = resolve }))
  const pending = collection.poll()
  collection.collection.value.status = 'ready'
  plan.series.value[0].outfit = 'navigation edit'
  await collection.dispose()
  reply({ ...draft(), revision: 20, status: 'ready' })
  await pending
  expect(api.stylistCollectionUpdateItem.mock.calls[0][2].series[0].outfit).toBe('navigation edit')
  expect(plan.series.value[0].outfit).toBe('navigation edit')
})

it('does not overwrite a saved collection with the ordinary plan after leaving collection mode', async () => {
  await collection.restore()
  await collection.setEnabled(false)
  plan.series.value = [{ outfit: 'ordinary shoot', shots: [{ prompt: 'ordinary pose' }] }]
  await collection.dispose()
  expect(api.stylistCollectionUpdateItem).not.toHaveBeenCalled()
})

it('rejects a locked empty target before collection planning', async () => {
  plan.form.targetLocked = true
  plan.form.target = ''
  const start = vi.spyOn(api, 'stylistCollectionStart')
  await collection.start(false, 'Example')
  expect(start).not.toHaveBeenCalled()
  expect(plan.error.value).not.toBe('')
})

it('drops old target overrides for automatic selection and keeps them for a locked target', async () => {
  plan.form.overrides = { steps: 35, width: 768 }
  plan.form.target = 'base:Z-Image'
  const start = vi.spyOn(api, 'stylistCollectionStart').mockResolvedValue({ ...draft(), status: 'planning' })
  await collection.start(false, 'Example')
  expect(start.mock.calls[0][0].shoot.overrides).toBeNull()
  collection.collection.value.status = 'ready'
  plan.form.targetLocked = true
  plan.form.overrides = { steps: 35, width: 768 }
  await collection.start(false, 'Example')
  expect(start.mock.calls[1][0].shoot.overrides).toEqual({ steps: 35, width: 768 })
})

it('tells collection planning whether the person’s LoRA is applied, as the ordinary plan does', async () => {
  const start = vi.spyOn(api, 'stylistCollectionStart').mockResolvedValue({ ...draft(), status: 'planning' })
  plan.form.targetLocked = true
  plan.form.target = 'preset:777'
  plan.form.useLora = false
  await collection.start(false, 'Example', true)
  expect(start.mock.calls[0][0].suggest).toMatchObject({ use_lora: false, target: 'preset:777' })
  expect(start.mock.calls[0][0].shoot).toMatchObject({ no_lora: true })
  collection.collection.value.status = 'ready'
  plan.form.useLora = true
  await collection.start(false, 'Example')
  expect(start.mock.calls[1][0].suggest).toMatchObject({ use_lora: true })
})

it('restores the switched-off LoRA checkbox from the saved collection; without the field the checkbox stays as it is', async () => {
  const saved = draft()
  saved.request.shoot = { no_lora: true }
  api.stylistCollectionGet.mockResolvedValue(saved)
  await collection.restore()
  expect(plan.form.useLora).toBe(false)
  plan.form.useLora = false
  const applied = draft()
  applied.request.shoot = { no_lora: false }
  api.stylistCollectionGet.mockResolvedValue(applied)
  await collection.restore()
  expect(plan.form.useLora).toBe(true)
  const older = draft()
  api.stylistCollectionGet.mockResolvedValue(older)
  plan.form.useLora = false
  await collection.restore()
  expect(plan.form.useLora).toBe(false)
})
