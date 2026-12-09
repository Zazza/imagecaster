import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { api } from '../api.js'
import { en } from '../i18n/en.js'
import { ru } from '../i18n/ru.js'
import { setLocale } from '../i18n/index.js'
import { people } from '../peopleStore.js'
import { sourceSubmitting } from '../composables/useStylistPlan.js'
import { usePostEditor } from '../composables/usePostEditor.js'
import { readImageFile } from '../imageFile.js'
import { settle } from './helpers/async.js'
import SourceVariantsPanel from '../components/stylist/SourceVariantsPanel.vue'

vi.mock('../api.js', () => ({ api: { stylistSourcePlan: vi.fn(), stylistSourceShoot: vi.fn() } }))
vi.mock('../imageFile.js', () => ({ readImageFile: vi.fn() }))
vi.mock('../peopleStore.js', async () => ({ people: (await vi.importActual('vue')).ref([]) }))
vi.mock('../composables/usePostEditor.js', () => ({ usePostEditor: vi.fn() }))
vi.mock('../composables/useStylistPlan.js', async () => {
  const { ref } = await vi.importActual('vue')
  return { adoptSourceFrames: vi.fn(), sourceSubmitting: ref(false) }
})
vi.mock('../components/post/SettingsPanel.vue', () => ({ default: { template: '<div />' } }))

enableAutoUnmount(afterEach)

const KEY = 'source.hair_only'
const TITLE = 'Только причёска'
const ORIGINAL = 'SYNTHETIC_ORIGINAL_PHOTO'
const WISH = 'Short hairstyles'
const COUNT = 3
const POSE_PLAN = ['Turn slightly left, keeping the setting.', 'Look over the shoulder.', 'Relax the arms.']
const HAIR_PLAN = ['Short bob (wig).', 'Low chignon.', 'Long Hollywood waves.']
const JOB_ID = 51
const tid = id => `[data-testid="${id}"]`
const hairOnlyBox = wrapper => wrapper.get(tid('source-hair-only'))
const instructions = wrapper => wrapper.findAll(tid('source-instruction'))
const planRequests = () => api.stylistSourcePlan.mock.calls.map(call => call[0])
const shootRequests = () => api.stylistSourceShoot.mock.calls.map(call => call[0])

function caption(wrapper) {
  const box = hairOnlyBox(wrapper).element
  const own = box.closest('label')
  if (own) return own.textContent
  return box.id ? wrapper.find(`label[for="${box.id}"]`).text() : ''
}

let editor
beforeEach(() => {
  vi.clearAllMocks()
  sourceSubmitting.value = false
  people.value = []
  setLocale('ru')
  editor = { ready: ref(true), snapshot: vi.fn(() => ({ model: 'selected-editor.gguf', loras: [] })) }
  usePostEditor.mockReturnValue(editor)
  readImageFile.mockResolvedValue(ORIGINAL)
  api.stylistSourcePlan.mockResolvedValue([...POSE_PLAN])
  api.stylistSourceShoot.mockResolvedValue({ job_ids: [JOB_ID], error: '' })
})

async function upload(wrapper) {
  const input = wrapper.get(tid('source-photo-input'))
  Object.defineProperty(input.element, 'files', { configurable: true, value: [new File(['synthetic'], 'source.png', { type: 'image/png' })] })
  await input.trigger('change')
  await settle()
}

async function plannedPanel({ hairOnly = false, plan = POSE_PLAN } = {}) {
  api.stylistSourcePlan.mockResolvedValue([...plan])
  const wrapper = mount(SourceVariantsPanel, { props: { faceSwapOn: true } })
  await upload(wrapper)
  if (hairOnly) await hairOnlyBox(wrapper).setValue(true)
  await wrapper.get(tid('source-wish')).setValue(WISH)
  await wrapper.get(tid('source-plan')).trigger('click')
  await settle()
  return wrapper
}

describe('source photo variants: «Только причёска»', () => {
  it('offers an unchecked «Только причёска» checkbox next to the wish', async () => {
    const wrapper = mount(SourceVariantsPanel, { props: { faceSwapOn: true } })
    await upload(wrapper)
    const box = hairOnlyBox(wrapper)
    expect(box.element.type).toBe('checkbox')
    expect(box.element.checked).toBe(false)
    const card = box.element.closest('.card')
    expect(card).not.toBeNull()
    expect(card).toBe(wrapper.get(tid('source-wish')).element.closest('.card'))
    expect(caption(wrapper)).toContain(TITLE)
  })

  it('translates the label for ru and en', async () => {
    expect(ru[KEY]).toBe(TITLE)
    expect(en[KEY]).toMatch(/hair/i)
    expect(en[KEY]).not.toBe(ru[KEY])
    const wrapper = mount(SourceVariantsPanel, { props: { faceSwapOn: true } })
    await upload(wrapper)
    setLocale('en')
    await settle()
    expect(caption(wrapper)).toContain(en[KEY])
  })

  it('off: neither the plan request nor the enqueue carries hair_only', async () => {
    const wrapper = await plannedPanel()
    await wrapper.get(tid('source-run')).trigger('click')
    await settle()
    expect(planRequests()).toHaveLength(1)
    expect(planRequests()[0]).not.toHaveProperty('hair_only')
    expect(shootRequests()).toHaveLength(1)
    expect(shootRequests()[0]).not.toHaveProperty('hair_only')
  })

  it('on: the planner and the enqueue both receive hair_only', async () => {
    const wrapper = await plannedPanel({ hairOnly: true, plan: HAIR_PLAN })
    expect(planRequests()).toEqual([expect.objectContaining({ image_base64: ORIGINAL, wish: WISH, count: COUNT, locale: 'ru', hair_only: true })])
    expect(instructions(wrapper).map(input => input.element.value)).toEqual(HAIR_PLAN)
    await wrapper.get(tid('source-run')).trigger('click')
    await settle()
    expect(shootRequests()).toEqual([expect.objectContaining({ image_base64: ORIGINAL, instructions: HAIR_PLAN, hair_only: true })])
  })

  it('switched back off: hair_only leaves both requests', async () => {
    const wrapper = await plannedPanel({ hairOnly: true, plan: HAIR_PLAN })
    await hairOnlyBox(wrapper).setValue(false)
    await wrapper.get(tid('source-wish')).setValue('Relaxed poses')
    await wrapper.get(tid('source-plan')).trigger('click')
    await settle()
    expect(planRequests()[1]).not.toHaveProperty('hair_only')
    await wrapper.get(tid('source-run')).trigger('click')
    await settle()
    expect(shootRequests()[0]).not.toHaveProperty('hair_only')
  })

  it('keeps the optional person and the face swap next to hair_only', async () => {
    people.value = [{ name: 'selina_test_z', display_name: 'Селина', lora: 'selina_test_z.safetensors', base: 'Z-Image', identity: true }]
    const wrapper = await plannedPanel({ hairOnly: true, plan: HAIR_PLAN })
    await wrapper.get(tid('source-person')).setValue('Селина')
    await wrapper.get(tid('source-face-swap')).setValue(true)
    await wrapper.get(tid('source-run')).trigger('click')
    await settle()
    expect(shootRequests()[0]).toMatchObject({ person: 'Селина', face_swap: true, hair_only: true })
  })

  it.each([
    ['a pose plan after the mode is switched on', false],
    ['a hairstyle plan after the mode is switched off', true],
  ])('never enqueues %s under the other mode', async (_name, plannedWith) => {
    const wrapper = await plannedPanel({ hairOnly: plannedWith, plan: plannedWith ? HAIR_PLAN : POSE_PLAN })
    await hairOnlyBox(wrapper).setValue(!plannedWith)
    await settle()
    await wrapper.get(tid('source-run')).trigger('click')
    await settle()
    for (const request of shootRequests()) expect(request.hair_only).toBe(plannedWith)
  })
})
