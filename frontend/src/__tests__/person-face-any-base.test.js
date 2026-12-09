import { describe, it, expect } from 'vitest'
import { peopleForStyle, peopleState, personOverride } from '../people.js'

const ZIMAGE = { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' }
const MOSS = { name: 'moss_image_sft_bf16', base: 'Moss-Image', filename: 'moss_image_sft_bf16.safetensors' }
const SDXL = { name: 'juggernautXL_ragnarokBy', base: 'SDXL', filename: 'juggernautXL_ragnarokBy.safetensors' }

const catalog = { sd_models: [ZIMAGE, MOSS, SDXL] }
const mossPreset = { id: 1, name: 'Moss', model_name: 'moss_image_sft_bf16.safetensors' }
const sdxlPreset = { id: 2, name: 'XL', model_name: 'juggernautXL_ragnarokBy.safetensors' }

const names = (list) => list.map(p => p.name).sort()

describe('a person with a face is good for any style', () => {
  const FACE_ONLY = { name: 'zhenya', trigger: 'zhenya_woman', gender: 'woman', base: 'Z-Image', lora: '', identity: true }
  const Z_LORA_NO_FACE = { name: 'zkv', trigger: 'zkv_man', gender: 'man', base: 'Z-Image', lora: 'zkv', steps: 2000 }

  it('created without a LoRA on Z-Image: listed for a Moss style', () => {
    expect(names(peopleForStyle(catalog, mossPreset, {}, [FACE_ONLY]))).toEqual(['zhenya'])
  })

  it('created without a LoRA on Z-Image: the section is on for a Moss style', () => {
    expect(peopleState(catalog, 'preset', mossPreset, {}, [FACE_ONLY])).toBe('ok')
  })

  it('a person without a face and without a LoRA for the base stays out', () => {
    expect(peopleForStyle(catalog, mossPreset, {}, [Z_LORA_NO_FACE])).toEqual([])
    expect(peopleState(catalog, 'preset', mossPreset, {}, [Z_LORA_NO_FACE])).toBe('no_people_base')
  })

  it('override: name of the face card, no LoRA, swap on', () => {
    expect(personOverride(catalog, mossPreset, {}, [FACE_ONLY], 'zhenya', true)).toEqual({ name: 'zhenya', face_swap: true, lora: false })
  })

  it('override without the swap checkbox: nothing to apply, so no person in the job', () => {
    expect(personOverride(catalog, mossPreset, {}, [FACE_ONLY], 'zhenya', false)).toBeNull()
  })

  it('picked by the display name', () => {
    const shown = { ...FACE_ONLY, display_name: 'Женя' }
    expect(personOverride(catalog, sdxlPreset, {}, [shown], 'женя', true)).toEqual({ name: 'zhenya', face_swap: true, lora: false })
  })

})

describe('a person with a LoRA elsewhere and a face: the LoRA follows the base, the face does not', () => {
  const MAR_Z = { name: 'mar_z', trigger: 'mar_woman', gender: 'woman', base: 'Z-Image', lora: 'mar_z', steps: 2000, identity: true, display_name: 'Марина' }
  const MAR_MOSS = { name: 'mar_moss', trigger: 'mar_woman', gender: 'woman', base: 'Moss-Image', lora: 'mar_moss', steps: 2000, identity: false, display_name: 'Марина' }
  const ALL = [MAR_Z, MAR_MOSS]

  it('Moss style: LoRA of Moss, face from the Z-Image card', () => {
    expect(personOverride(catalog, mossPreset, {}, ALL, 'Марина', true)).toEqual({ name: 'mar_moss', face_swap: true, face_swap_name: 'mar_z' })
  })

  it('SDXL style, no LoRA there: the face alone', () => {
    expect(personOverride(catalog, sdxlPreset, {}, ALL, 'Марина', true)).toEqual({ name: 'mar_z', face_swap: true, lora: false })
  })

  it('Moss style with the LoRA switched off: no LoRA, the face is swapped', () => {
    expect(personOverride(catalog, mossPreset, {}, ALL, 'Марина', true, false)).toEqual({ name: 'mar_z', face_swap: true, lora: false })
  })
})
