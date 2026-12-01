import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import * as App from '../wailsjs/go/main/App.js'
import { api } from '../api.js'
import { planningProgress } from '../planningProgress.js'
import CollectionPlans from '../components/stylist/CollectionPlans.vue'
import StylistPage from '../components/StylistPage.vue'
import { resetQueueState, useQueue } from '../composables/useQueue.js'
import { resetStylistPlan, useStylistPlan } from '../composables/useStylistPlan.js'
import { setLocale } from '../i18n/index.js'
import { clearEventMocks, EventsEmit } from './mocks/runtime'

enableAutoUnmount(afterEach)
const JOB_ID = 701
const OTHER_JOB_ID = 702
const POLL_WINDOW_MS = 2000
const PROGRESS = { stage: 'repairing_shot', shoot: 2, shoot_count: 5, series: 1, series_count: 3, shot: 4, shot_count: 8, attempt: 1, max_attempts: 2 }
const PROGRESS_SELECTOR = '[data-testid="stylist-planning-progress"]'
const PERSON = { name: 'Example', base: 'Z-Image', lora: 'example_z', gender: 'woman', identity: true }
const queue = useQueue()
let state, currentJob

function job(status = 'running', extra = {}) {
  return { id: JOB_ID, type: 'stylist_plan', status, progress: 0, params: '{}', result: '', progress_detail: JSON.stringify({ label: 'Retained label', planning: PROGRESS }), ...extra }
}

async function drain() {
  await flushPromises()
  await nextTick()
  await flushPromises()
}

async function poll() {
  EventsEmit('queue:changed')
  await vi.advanceTimersByTimeAsync(POLL_WINDOW_MS)
  await drain()
}

function expectProgressText(wrapper) {
  const text = wrapper.get(PROGRESS_SELECTOR).text()
  for (const part of ['Correcting shot', 'Shoot 2/5', 'Series 1/3', 'Shot 4/8', 'Attempt 1/2']) expect(text).toContain(part)
  expect(text).not.toContain('%')
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval'] })
  vi.clearAllMocks()
  clearEventMocks()
  resetQueueState()
  resetStylistPlan()
  setLocale('en')
  state = useStylistPlan()
  currentJob = job('pending')
  vi.spyOn(api, 'enqueueStylistPlanning').mockResolvedValue(JOB_ID)
  vi.spyOn(api, 'getLatestStylistPlanning').mockResolvedValue(null)
  vi.spyOn(api, 'getQueueJobResult').mockImplementation(async () => structuredClone(currentJob))
  vi.spyOn(api, 'stylistSavePlan').mockResolvedValue(undefined)
  vi.spyOn(api, 'stylistCollectionGet').mockResolvedValue(null)
  App.ListPeople.mockResolvedValue([PERSON])
  App.StylistPresets.mockResolvedValue({ version: 1, themes: [], outfit: [], hair: [], makeup: [], background: [], pose: [] })
  App.FaceSwapStatus.mockResolvedValue('ok')
  App.StylistAppearance.mockResolvedValue('')
  App.GetQueue.mockResolvedValue([])
  App.StylistFrames.mockResolvedValue([])
  App.StylistLastShoot.mockResolvedValue([])
  App.StylistLoadPlan.mockResolvedValue('')
})

afterEach(() => {
  resetStylistPlan()
  resetQueueState()
  vi.restoreAllMocks()
  vi.clearAllTimers()
  vi.useRealTimers()
})

it('reads structured progress only from a running planning job', () => {
  expect(planningProgress(job())).toEqual(PROGRESS)
  for (const status of ['pending', 'paused', 'completed', 'failed', 'cancelled']) expect(planningProgress(job(status))).toBeFalsy()
  expect(planningProgress(job('running', { type: 'txt2img' }))).toBeFalsy()
  expect(planningProgress(job('running', { progress_detail: 'malformed json' }))).toBeFalsy()
  expect(planningProgress(null)).toBeFalsy()
})

it('shows collection counters for its planning job and drops them on pause or job replacement', async () => {
  queue.jobs.value = [job()]
  const collection = { status: 'planning', planning_job_id: JOB_ID, items: [], count: 5 }
  const page = mount(CollectionPlans, { props: { collection } })
  expectProgressText(page)
  queue.jobs.value = [job('paused')]
  await nextTick()
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
  queue.jobs.value = [job('pending'), job('running', { id: OTHER_JOB_ID })]
  await nextTick()
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
  await page.setProps({ collection: { ...collection, planning_job_id: OTHER_JOB_ID } })
  expectProgressText(page)
  await page.setProps({ collection: { ...collection, status: 'ready', planning_job_id: OTHER_JOB_ID } })
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
})

it('polls standalone stages only while its own job runs and clears progress at the end', async () => {
  const page = mount(StylistPage)
  await drain()
  Object.assign(state.form, { person: PERSON.name, frames: 1, target: 'base:Z-Image', targetKind: 'base', wish: 'portrait at a window', planningMode: 'auto' })
  void state.suggestPlan()
  await drain()
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
  currentJob = job('running')
  await poll()
  expect(api.getQueueJobResult).toHaveBeenCalledWith(JOB_ID)
  expectProgressText(page)
  currentJob = job('paused')
  await poll()
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
  currentJob = job('running')
  await poll()
  expectProgressText(page)
  currentJob = job('failed', { error: 'Planner unavailable' })
  await poll()
  expect(state.planning.value).toBe(false)
  expect(state.planningProgress.value).toBeNull()
  expect(page.find(PROGRESS_SELECTOR).exists()).toBe(false)
})
