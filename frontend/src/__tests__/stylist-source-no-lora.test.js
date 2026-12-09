import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { api } from '../api.js'
import { people } from '../peopleStore.js'
import { sourceSubmitting } from '../composables/useStylistPlan.js'
import { usePostEditor } from '../composables/usePostEditor.js'
import { settle } from './helpers/async.js'
import SourceVariantsPanel from '../components/stylist/SourceVariantsPanel.vue'

vi.mock('../api.js', () => ({ api: { stylistSourcePlan: vi.fn(), stylistSourceShoot: vi.fn() } }))
vi.mock('../imageFile.js', () => ({ readImageFile: vi.fn(async () => 'source-photo') }))
vi.mock('../peopleStore.js', async () => ({ people: (await vi.importActual('vue')).ref([]) }))
vi.mock('../composables/usePostEditor.js', () => ({ usePostEditor: vi.fn() }))
vi.mock('../composables/useStylistPlan.js', async () => ({ adoptSourceFrames: vi.fn(), sourceSubmitting: (await vi.importActual('vue')).ref(false) }))
vi.mock('../components/post/SettingsPanel.vue', () => ({ default: { template: '<div />' } }))

enableAutoUnmount(afterEach)
const tid = id => `[data-testid="${id}"]`
let editor
beforeEach(() => {
  vi.clearAllMocks()
  sourceSubmitting.value = false
  people.value = [
    { name: 'test_woman_z', display_name: 'Женя', lora: 'test_woman_z.safetensors', base: 'Z-Image', identity: true },
    { name: 'test_woman_flux', display_name: 'Женя', lora: 'test_woman_flux.safetensors', base: 'Flux.1', identity: false },
  ]
  editor = { model: 'pose-editor.gguf', loras: [] }
  usePostEditor.mockReturnValue({ ready: ref(true), snapshot: () => editor })
  api.stylistSourcePlan.mockResolvedValue(['Turn left.', 'Turn right.', 'Relax arms.'])
  api.stylistSourceShoot.mockResolvedValue({ job_ids: [41] })
})

async function panel(props) {
  const wrapper = mount(SourceVariantsPanel, { props: { faceSwapOn: true, ...props } })
  const input = wrapper.get(tid('source-photo-input'))
  Object.defineProperty(input.element, 'files', { configurable: true, value: [new File(['photo'], 'source.png', { type: 'image/png' })] })
  await input.trigger('change')
  await settle()
  await wrapper.get(tid('source-plan')).trigger('click')
  await settle()
  return wrapper
}

async function shootWithPerson(wrapper, { faceSwap = false } = {}) {
  await wrapper.get(tid('source-person')).setValue('Женя')
  if (faceSwap) await wrapper.get(tid('source-face-swap')).setValue(true)
  await wrapper.get(tid('source-run')).trigger('click')
  expect(api.stylistSourceShoot).toHaveBeenCalledTimes(1)
  return api.stylistSourceShoot.mock.calls[0][0]
}

describe('source photo variants follow the Stylist «apply the LoRA» checkbox', () => {
  it('checkbox off: the request asks for the person without the LoRA', async () => {
    const wrapper = await panel({ useLora: false })
    const request = await shootWithPerson(wrapper)
    expect(request).toMatchObject({ person: 'Женя', base: '', face_swap: false, no_lora: true })
    expect(wrapper.find(tid('source-no-lora')).exists()).toBe(true)
  })

  it('checkbox off and a chosen model: the model still goes with no_lora', async () => {
    const wrapper = await panel({ useLora: false })
    await wrapper.get(tid('source-person')).setValue('Женя')
    await wrapper.get(tid('source-face-model')).setValue('Flux.1')
    await wrapper.get(tid('source-run')).trigger('click')
    expect(api.stylistSourceShoot.mock.calls[0][0]).toMatchObject({ person: 'Женя', base: 'Flux.1', no_lora: true })
  })

  it('checkbox off and the swap on: both flags travel together', async () => {
    const wrapper = await panel({ useLora: false })
    const request = await shootWithPerson(wrapper, { faceSwap: true })
    expect(request).toMatchObject({ person: 'Женя', face_swap: true, no_lora: true })
  })

  it.each([
    ['the prop is not given (older callers)', {}],
    ['checkbox on', { useLora: true }],
  ])('%s: the LoRA path is requested as before, without the key', async (_name, props) => {
    const wrapper = await panel(props)
    const request = await shootWithPerson(wrapper)
    expect(request).toMatchObject({ person: 'Женя', base: '', face_swap: false })
    expect(request).not.toHaveProperty('no_lora')
    expect(wrapper.find(tid('source-no-lora')).exists()).toBe(false)
  })

  it('checkbox off without a person: no identity fields at all', async () => {
    const wrapper = await panel({ useLora: false })
    await wrapper.get(tid('source-run')).trigger('click')
    const request = api.stylistSourceShoot.mock.calls[0][0]
    for (const key of ['person', 'base', 'face_swap', 'no_lora']) expect(request).not.toHaveProperty(key)
  })
})
