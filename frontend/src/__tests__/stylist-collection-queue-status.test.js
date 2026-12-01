import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import CollectionPlans from '../components/stylist/CollectionPlans.vue'
import { useQueue } from '../composables/useQueue.js'
import { setLocale } from '../i18n/index.js'

vi.mock('../composables/useQueue.js', async () => {
  const { ref } = await import('vue')
  const jobs = ref([])
  const paused = ref(false)
  return {
    useQueue: () => ({ jobs, paused }),
    resetQueueState: () => { jobs.value = []; paused.value = false },
  }
})

enableAutoUnmount(afterEach)
const PLANNING_JOB_ID = 701
const OTHER_PLANNING_JOB_ID = 702
const IMAGE_JOB_ID = 703
const COLLECTION_SIZE = 2
const queue = useQueue()
const planningJob = status => ({ id: PLANNING_JOB_ID, type: 'stylist_plan', status })
const collection = () => ({ status: 'planning', planning_job_id: PLANNING_JOB_ID, items: [], count: COLLECTION_SIZE })
const status = page => page.get('.collection-status[role="status"]').text()

beforeEach(() => {
  setLocale('en')
  queue.jobs.value = []
  queue.paused.value = false
})

it('shows waiting for its pending planning job and preparing only when that job starts', async () => {
  queue.jobs.value = [planningJob('pending')]
  const page = mount(CollectionPlans, { props: { collection: collection() } })
  expect(status(page)).toContain('Waiting in queue')
  queue.jobs.value = [planningJob('running')]
  await nextTick()
  expect(status(page)).toMatch(/preparing plans|planning/i)
  expect(status(page)).not.toContain('Waiting in queue')
})

it('shows paused while its pending planning job waits in the globally paused queue', async () => {
  queue.jobs.value = [planningJob('pending')]
  queue.paused.value = true
  const page = mount(CollectionPlans, { props: { collection: collection() } })
  expect(status(page)).toMatch(/paused/i)
})

it('keeps its waiting label while unrelated image and other planning jobs are running', () => {
  queue.jobs.value = [
    { id: IMAGE_JOB_ID, type: 'txt2img', status: 'running' },
    { id: OTHER_PLANNING_JOB_ID, type: 'stylist_plan', status: 'running' },
    planningJob('pending'),
  ]
  const page = mount(CollectionPlans, { props: { collection: collection() } })
  expect(status(page)).toContain('Waiting in queue')
})
