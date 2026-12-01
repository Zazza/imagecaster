import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { api } from '../api.js'
import { clearEventMocks, EventsEmit } from './mocks/runtime'
import { settle } from './helpers/index.js'
import { resetStylistPlan, useStylistPlan } from '../composables/useStylistPlan.js'
import { useStylistCollection } from '../composables/useStylistCollection.js'
import { setLocale } from '../i18n/index.js'
import {
  ListPeople, StylistPresets, FaceSwapStatus, GetQueue, GetSessionThumb, UpscaleSessionItem,
  StylistLastShoot, StylistLoadPlan, StylistSavePlan, StylistLoadGarment,
} from '../wailsjs/go/main/App.js'
import StylistPage from '../components/StylistPage.vue'

enableAutoUnmount(afterEach)

const tid = id => `[data-testid="${id}"]`
const FIRST_JOB = 101
const SECOND_JOB = 102
const FIRST_ITEM = 1001
const UPSCALED_ITEM = 500
const LIVE_B = 'data:image/png;base64,collection-preview-B'
const entry = id => ({ id, plan: { target: 'base:Z-Image', concept: `Shoot ${id}`, series: [{ outfit: `coat ${id}`, shots: [{ prompt: `pose ${id}` }] }] }, job_ids: [] })
const draft = (revision, status, requestID) => ({ revision, status, count: 2, request: { request_id: requestID, count: 2, suggest: { plan: { person: 'Example', frames: 1 } }, shoot: {} }, items: [entry(1), entry(2)] })
const deferred = () => {
  let resolve
  const promise = new Promise(yes => { resolve = yes })
  return { promise, resolve }
}

beforeEach(() => {
  vi.restoreAllMocks()
  vi.clearAllMocks()
  clearEventMocks()
  resetStylistPlan()
  setLocale('en')
})

describe('collection selected shoot preview regression', () => {
  it('shows the running second shoot after picking and upscaling the first completed shoot', async () => {
    ListPeople.mockResolvedValue([{ name: 'Example', base: 'Z-Image', lora: 'example_z', gender: 'woman', identity: true }])
    StylistPresets.mockResolvedValue({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] })
    FaceSwapStatus.mockResolvedValue('ok')
    GetQueue.mockResolvedValue([])
    GetSessionThumb.mockResolvedValue('thumb')
    StylistLastShoot.mockResolvedValue([])
    StylistLoadPlan.mockResolvedValue('')
    StylistSavePlan.mockResolvedValue(undefined)
    StylistLoadGarment.mockResolvedValue('')
    UpscaleSessionItem.mockResolvedValue({ image: 'upscaled A', session_item_id: UPSCALED_ITEM })
    const launched = draft(9, 'launched', 'launched-collection')
    launched.items[0].job_ids = [FIRST_JOB]
    launched.items[1].job_ids = [SECOND_JOB]
    vi.spyOn(api, 'stylistCollectionGet').mockResolvedValue(launched)
    vi.spyOn(api, 'stylistFrames').mockImplementation(async ids => ids.map(id => ({ job_id: id, status: id === FIRST_JOB ? 'completed' : 'running', item_id: id === FIRST_JOB ? FIRST_ITEM : 0 })))
    vi.spyOn(api, 'getSessionImage').mockImplementation(async id => `image-${id}`)
    const page = mount(StylistPage)
    await settle()
    await page.get(tid('stylist-frame')).trigger('click')
    await settle()
    expect(page.get(tid('stylist-big')).attributes('src')).toContain(`image-${FIRST_ITEM}`)
    await page.get(tid('stylist-upscale')).trigger('click')
    await settle()
    expect(page.get(tid('stylist-big')).attributes('src')).toContain(`image-${UPSCALED_ITEM}`)
    await page.get(tid('collection-item-2')).trigger('click')
    await settle()
    EventsEmit('queue:started', { job_id: SECOND_JOB })
    EventsEmit('sd:progress', { queue_job_id: SECOND_JOB, job: 'remote-B', stage: 1, preview_pass: 1, preview_frame: 1, preview: LIVE_B, progress: 0.5, steps: 20 })
    await settle()
    expect(page.get(tid('stylist-big')).attributes('src')).toBe(LIVE_B)
    expect(page.find(`img[src*="image-${UPSCALED_ITEM}"]`).exists()).toBe(false)
    expect(page.get(tid('stylist-progress')).text()).toContain('50%')
  })
})

describe('collection lifecycle revision regression', () => {
  it('discards an old collection poll after pause, clear and starting a new collection', async () => {
    const plan = useStylistPlan()
    Object.assign(plan.form, { person: 'Example', planningMode: 'auto', frames: 1 })
    const collection = useStylistCollection()
    const old = draft(7, 'planning', 'old-collection')
    const get = vi.spyOn(api, 'stylistCollectionGet').mockResolvedValue(old)
    await collection.restore()
    const stale = deferred()
    get.mockReturnValueOnce(stale.promise)
    const oldPoll = collection.poll()
    vi.spyOn(api, 'stylistCollectionPause').mockResolvedValue(draft(8, 'paused', 'old-collection'))
    await collection.pause()
    expect(collection.collection.value.revision).toBe(8)
    vi.spyOn(api, 'stylistCollectionClear').mockResolvedValue(undefined)
    await collection.newCollection()
    expect(collection.collection.value).toBeNull()
    vi.spyOn(api, 'stylistCollectionStart').mockResolvedValue(draft(1, 'planning', 'new-collection'))
    collection.count.value = 2
    await collection.start(false, 'Example')
    expect(collection.collection.value.request.request_id).toBe('new-collection')
    expect(collection.collection.value.revision).toBe(1)
    stale.resolve(old)
    await oldPoll
    expect(collection.collection.value.request.request_id).toBe('new-collection')
    expect(collection.collection.value.revision).toBe(1)
    get.mockResolvedValue(draft(3, 'ready', 'new-collection'))
    await collection.poll()
    expect(collection.collection.value.request.request_id).toBe('new-collection')
    expect(collection.collection.value.revision).toBe(3)
    expect(collection.collection.value.status).toBe('ready')
  })
})
