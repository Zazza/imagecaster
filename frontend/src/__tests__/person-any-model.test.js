import { describe, it, expect } from 'vitest'
import { peopleForStyle, peopleState, personOverride, peopleGroups } from '../people.js'

const ZIMAGE = { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' }
const MOSS = { name: 'moss_image_sft_bf16', base: 'Moss-Image', filename: 'moss_image_sft_bf16.safetensors' }
const SDXL = { name: 'juggernautXL_ragnarokBy', base: 'SDXL', filename: 'juggernautXL_ragnarokBy.safetensors' }
const QWEN = { name: 'qwen-image-2.1', base: 'Qwen-Image', filename: 'qwen-image-2.1.safetensors' }
const CHROMA = { name: 'Chroma1-HD', base: 'Chroma', filename: 'Chroma1-HD.gguf' }
const FLUX3 = { name: 'flux-3', base: 'Flux.3', filename: 'flux-3.safetensors' }
const ANIMA = { name: 'anima', base: 'Anima', filename: 'anima.safetensors' }
const SD15 = { name: 'sd15', base: 'SD 1.5', filename: 'sd15.ckpt' }
const PONY = { name: 'pony', base: 'Pony/Illustrious', filename: 'pony.safetensors' }
const UNKNOWN = { name: 'some-merge', base: 'Flux.1', filename: 'some-merge.safetensors', variants: [{ filename: 'some-merge-Q4.gguf' }] }
const catalog = { sd_models: [ZIMAGE, MOSS, SDXL, QWEN, CHROMA, FLUX3, ANIMA, SD15, PONY, UNKNOWN] }

const style = (model) => ({ id: 1, name: 'style', model_name: model })
const MAR = { name: 'marina_test', trigger: 'mar_woman', gender: 'woman', base: 'Z-Image', lora: 'marina_test', steps: 2000, identity: true, display_name: 'Марина' }
const MAR_MOSS = { ...MAR, name: 'marina_test_moss', base: 'Moss-Image', lora: 'marina_test_moss', identity: false }
const FACE_ONLY = { name: 'zhenya', trigger: 'zhenya_woman', gender: 'woman', base: 'Z-Image', lora: '', identity: true, display_name: 'Женя' }
const ALL = [MAR, MAR_MOSS, FACE_ONLY]

describe('«04 Человек» on models nobody trains a LoRA for', () => {
  const cases = [
    ['Qwen-Image', QWEN.filename],
    ['Chroma', CHROMA.filename],
    ['Flux.3', FLUX3.filename],
    ['Anima', ANIMA.filename],
    ['SD 1.5', SD15.filename],
    ['Pony', PONY.filename],
    ['a model missing from the catalog', 'not-in-the-catalog.safetensors'],
  ]

  it.each(cases)('%s: the section is on and every person with a face is listed', (_, model) => {
    const preset = style(model)
    expect(peopleState(catalog, 'preset', preset, {}, ALL, true)).toBe('ok')
    expect(peopleForStyle(catalog, preset, {}, ALL, true).map(p => p.name).sort()).toEqual(['marina_test', 'zhenya'])
  })

  it.each(cases)('%s: the swap goes without a LoRA', (_, model) => {
    const preset = style(model)
    expect(personOverride(catalog, preset, {}, ALL, 'Марина', true)).toEqual({ name: 'marina_test', face_swap: true, lora: false })
    expect(personOverride(catalog, preset, {}, ALL, 'Женя', true)).toEqual({ name: 'zhenya', face_swap: true, lora: false })
    expect(personOverride(catalog, preset, {}, ALL, 'Марина', false)).toBeNull()
  })

  it('with no LoRA checkbox the swap still goes; a model override is followed too', () => {
    expect(personOverride(catalog, style(QWEN.filename), {}, ALL, 'Марина', true, false)).toEqual({ name: 'marina_test', face_swap: true, lora: false })
    const viaOverride = style(ZIMAGE.filename)
    expect(peopleState(catalog, 'preset', viaOverride, { model_name: CHROMA.filename }, ALL, true)).toBe('ok')
  })

  it('no face swap on the server: nobody can be applied on such a model, the section is off', () => {
    expect(peopleState(catalog, 'preset', style(QWEN.filename), {}, ALL, false)).toBe('no_people_base')
    expect(personOverride(catalog, style(QWEN.filename), {}, ALL, 'Марина', true, true, false)).toBeNull()
  })

  it('a person whose card is on such a base is in the list too', () => {
    const onQwen = { name: 'kira_qwen', trigger: 'kira_woman', gender: 'woman', base: 'Qwen-Image', lora: '', identity: true, display_name: 'Кира' }
    expect(peopleGroups([onQwen]).map(g => g.key)).toEqual(['Кира'])
    expect(personOverride(catalog, style(MOSS.filename), {}, [onQwen], 'Кира', true)).toEqual({ name: 'kira_qwen', face_swap: true, lora: false })
  })

  it('a person without a face and without a LoRA for the base is still not offered there', () => {
    const Z_NOFACE = { name: 'zkv', trigger: 'zkv_man', gender: 'man', base: 'Z-Image', lora: 'zkv', steps: 2000 }
    expect(peopleState(catalog, 'preset', style(QWEN.filename), {}, [Z_NOFACE], true)).toBe('no_people_base')
  })
})
