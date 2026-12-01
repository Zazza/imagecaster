import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { api } from '../api.js'
import { MOSS_EDIT_LORA, editorFamily, providePostEditor } from '../composables/usePostEditor.js'
import SettingsPanel from '../components/post/SettingsPanel.vue'
import PostProcessPage from '../components/PostProcessPage.vue'
import { clearEventMocks } from './mocks/runtime'
import { useFakeImage, useFakeCanvas } from './helpers/dom.js'
import { settle } from './helpers/async.js'
import { t } from '../i18n/index.js'

enableAutoUnmount(afterEach)
useFakeImage()
useFakeCanvas()
const SOURCE = 'c291cmNl'
const KLEIN = 'flux-2-klein-4b-Q8_0.gguf'
const QWEN = 'qwen_image_2.1-Q8_0.gguf'
const MOSS = 'moss_image_sft_bf16.safetensors'
const MOSS_GGUF = 'MOSS-Image-SFT-Q4_K.gguf'
const VISION = 'mmproj-qwen35-9b-F16.gguf'
const CATALOG = [
  { name: 'flux-2-klein-4b', filename: KLEIN, modules: [{ type: 'text_encoder', filename: 'klein-te' }, { type: 'vae', filename: 'klein-vae' }] },
  { name: 'qwen_image_2.1', filename: QWEN, modules: [{ type: 'text_encoder', filename: 'qwen-te' }, { type: 'text_encoder', filename: 'qwen-mmproj' }, { type: 'vae', filename: 'qwen-vae' }] },
  { name: 'moss_image_sft_bf16', filename: MOSS, variants: [{ filename: MOSS_GGUF }],
    modules: [{ type: 'text_encoder', filename: 'moss-te' }, { type: 'vae', filename: 'moss-vae' }, { type: 'text_encoder', filename: VISION }, { type: 'text_encoder', filename: 'moss.tokenizer.json' }] },
]
const EFFECT = { id: 10, name: 'Soft Focus', preset_type: 'post', type_id: 1, model_name: KLEIN, loras: '[]' }
let files, settings
beforeEach(() => {
  vi.clearAllMocks()
  clearEventMocks()
  localStorage.clear()
  settings = {}
  files = { sd: [KLEIN, QWEN, MOSS], text_encoder: ['klein-te', 'qwen-te', 'qwen-mmproj', 'moss-te', VISION, 'moss.tokenizer.json'], vae: ['klein-vae', 'qwen-vae', 'moss-vae'], lora: [MOSS_EDIT_LORA] }
  vi.spyOn(api, 'getSettings').mockImplementation(async () => settings)
  vi.spyOn(api, 'updateSettings').mockImplementation(async values => { Object.assign(settings, values) })
  vi.spyOn(api, 'getModelCatalog').mockImplementation(async () => ({ sd_models: CATALOG }))
  vi.spyOn(api, 'getServerModels').mockImplementation(async type => (files[type] || []).map(name => ({ name })))
  vi.spyOn(api, 'getActiveSessionItem').mockResolvedValue({ id: 3 })
  vi.spyOn(api, 'getSessionImage').mockImplementation(async id => id === 3 ? SOURCE : 'cmVzdWx0')
  vi.spyOn(api, 'listPresets').mockResolvedValue([EFFECT])
  vi.spyOn(api, 'listPresetTypes').mockResolvedValue([{ id: 1, name: 'post' }])
  vi.spyOn(api, 'listHiresProfiles').mockResolvedValue([])
  vi.spyOn(api, 'getQueue').mockResolvedValue([])
  vi.spyOn(api, 'listPostRecipes').mockResolvedValue([])
})
afterEach(() => { vi.useRealTimers(); vi.restoreAllMocks() })
async function mountEditor(options = {}) {
  let editor
  const Host = defineComponent({ setup() { editor = providePostEditor(options); return () => h('div', [h(SettingsPanel)]) } })
  const wrapper = mount(Host)
  await settle()
  return { wrapper, editor }
}
const optionValues = w => w.find('[data-testid="post-editor-model"]').findAll('option').map(o => o.element.value)
const select = async (w, model) => { await w.find('[data-testid="post-editor-model"]').setValue(model); await settle() }
const flushSave = async editor => { vi.useFakeTimers(); await vi.runAllTimersAsync(); editor.dispose(); await flushPromises() }

describe('post editor: Moss family', () => {
  it('recognises Moss checkpoints only', () => {
    expect(editorFamily(MOSS)).toBe('moss')
    expect(editorFamily(MOSS_GGUF)).toBe('moss')
    expect(editorFamily('moss_image_base_bf16')).toBe('moss')
    expect(editorFamily(KLEIN)).toBe('klein')
    expect(editorFamily(QWEN)).toBe('qwen')
    expect(editorFamily('z-image-turbo-fp8-aio.gguf')).toBe('')
    expect(editorFamily('moss')).toBe('')
  })

  it('listed after Qwen with a short timing note and is ready like any other editor', async () => {
    const { wrapper, editor } = await mountEditor()
    const options = optionValues(wrapper)
    expect(options.indexOf(MOSS)).toBeGreaterThan(options.indexOf(QWEN))
    expect(wrapper.find('[data-testid="post-editor-model"]').text()).toContain(t('post_editor.moss_edit_short'))
    await select(wrapper, MOSS)
    expect(editor.ready.value).toBe(true)
    expect(editor.snapshot()).toEqual({ model: MOSS, loras: [] })
    expect(wrapper.text()).toContain(t('post_editor.moss_edit_hint'))
    expect(wrapper.find('[data-testid="post-editor-unavailable"]').exists()).toBe(false)
  })

  it('keeps its own LoRA slot apart from Klein', async () => {
    settings = { post_editor_model: MOSS, post_editor_loras: JSON.stringify({ klein: [{ name: 'KleinLora', weight: 1 }], moss: [{ name: 'MossLora', weight: 0.8 }] }) }
    const { wrapper, editor } = await mountEditor()
    expect(editor.snapshot()).toEqual({ model: MOSS, loras: [{ name: 'MossLora', weight: 0.8 }] })
    expect(wrapper.find('[data-testid="post-editor-lora-name"]').element.value).toBe('MossLora')
    await select(wrapper, KLEIN)
    expect(editor.snapshot().loras).toEqual([{ name: 'KleinLora', weight: 1 }])
  })

  it('unavailable until the vision projector and the edit LoRA are on the server, and names both', async () => {
    files.text_encoder = files.text_encoder.filter(name => name !== VISION)
    files.lora = []
    const { wrapper, editor } = await mountEditor()
    await select(wrapper, MOSS)
    expect(editor.ready.value).toBe(false)
    expect(() => editor.snapshot()).toThrow()
    const text = wrapper.text()
    expect(text.includes(VISION)).toBe(true)
    expect(text.includes(MOSS_EDIT_LORA)).toBe(true)
  })

  it('persists the Moss LoRA slot separately from the Klein one', async () => {
    const { wrapper, editor } = await mountEditor()
    await select(wrapper, MOSS)
    await wrapper.find('[data-testid="post-editor-lora-add"]').trigger('click')
    await wrapper.find('[data-testid="post-editor-lora-name"]').setValue('MossLora')
    await wrapper.find('[data-testid="post-editor-lora-weight"]').setValue('0.7')
    expect(editor.snapshot()).toEqual({ model: MOSS, loras: [{ name: 'MossLora', weight: 0.7 }] })
    await flushSave(editor)
    expect(JSON.parse(settings.post_editor_loras)).toEqual({ klein: [], flux3: [], qwen: [], moss: [{ name: 'MossLora', weight: 0.7 }] })
    expect(settings.post_editor_model).toBe(MOSS)
  })

  it('Post-Process keeps Moss ready in every section that has the editor', async () => {
    const w = mount(PostProcessPage, { props: { initialSection: 'edit' }, attachTo: document.body })
    await settle()
    const modelSelect = () => w.find('[data-testid="post-editor-model"]')
    expect(modelSelect().findAll('option').map(o => o.element.value)).toContain(MOSS)
    await modelSelect().setValue(MOSS)
    await settle()
    for (const section of ['effect', 'object', 'repair', 'settings', 'edit']) {
      await w.setProps({ initialSection: section })
      await settle()
      expect(modelSelect().element.value, section).toBe(MOSS)
      expect(w.find('[data-testid="post-editor-unavailable"]').exists(), section).toBe(false)
    }
  })
})
