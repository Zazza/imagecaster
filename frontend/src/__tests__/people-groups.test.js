import { describe, it, expect } from 'vitest'
import { personKey, peopleGroups, groupLoraForBase, groupIdentity, groupHasLora, pipelinePerson, pipelineOverride } from '../people.js'

const ZIMAGE = { name: 'z-image-turbo-fp8-aio', base: 'Z-Image', filename: 'z-image-turbo-fp8-aio.gguf' }
const MOSS = { name: 'moss_image_sft_bf16', base: 'Moss-Image', filename: 'moss_image_sft_bf16.safetensors' }
const SDXL = { name: 'juggernautXL_ragnarokBy', base: 'SDXL' }
const FLUX1 = {
  name: 'flux1-dev-fp8', base: 'Flux.1', filename: 'flux1-dev-fp8.gguf',
  variants: [{ filename: 'flux1-dev-Q8_0.gguf' }],
}
const CHROMA = { name: 'Chroma1-HD', base: 'Chroma', filename: 'Chroma1-HD.gguf' }
const catalog = { sd_models: [ZIMAGE, MOSS, SDXL, FLUX1, CHROMA] }

const STEPS = ['z-image-turbo-fp8-aio.gguf', 'juggernautXL_ragnarokBy', 'flux1-dev-Q8_0.gguf']

const M_Z = { name: 'marina_test', lora: 'marina_test', display_name: 'Марина', base: '', identity: false }
const M_MOSS = { name: 'marina_test_moss', lora: 'marina_test_moss', display_name: ' Марина ', base: 'Moss-Image', identity: true }
const M_F1 = { name: 'marina_test_flux1', lora: 'marina_test_flux1', display_name: 'Марина', base: 'Flux.1', identity: true }
const ANNA = { name: 'anna', lora: 'anna', base: 'Z-Image', identity: true }
const CHR = { name: 'chroma_guy', lora: 'chroma_guy', display_name: 'Хром', base: 'Chroma' }
const FACE_ONLY = { name: 'face_only', lora: '', display_name: 'Женя', base: 'Z-Image', identity: true }

const people = () => [M_Z, ANNA, M_MOSS, CHR, M_F1].map(p => ({ ...p }))

function group(list, key) {
  return peopleGroups(list).find(g => g.key === key)
}

describe('personKey', () => {
  it.each([
    ['display name', { name: 'marina_test', display_name: 'Марина' }, 'Марина'],
    ['trimmed', { name: 'marina_test', display_name: '  Марина  ' }, 'Марина'],
    ['no display name', { name: 'anna' }, 'anna'],
    ['empty display name', { name: 'anna', display_name: '' }, 'anna'],
    ['spaces only', { name: 'anna', display_name: '   ' }, 'anna'],
  ])('%s', (_, p, want) => {
    expect(personKey(p)).toBe(want)
  })
})

describe('peopleGroups', () => {
  it('groups by key in order of first appearance', () => {
    const groups = peopleGroups(people())
    expect(groups.map(g => g.key)).toEqual(['Марина', 'anna'])
    expect(groups[0].loras.map(p => p.name)).toEqual(['marina_test', 'marina_test_moss', 'marina_test_flux1'])
    expect(groups[1].loras.map(p => p.name)).toEqual(['anna'])
  })

  it('skips loras with base outside train bases', () => {
    expect(peopleGroups(people()).map(g => g.key)).not.toContain('Хром')
  })

  it('lora name is not a separate entry when lora has display name', () => {
    expect(peopleGroups(people()).map(g => g.key)).not.toContain('marina_test')
  })

  it('old server without display_name: one group per lora', () => {
    const list = [{ name: 'anna', lora: 'anna', base: 'Z-Image' }, { name: 'olga', lora: 'olga', base: 'SDXL' }]
    expect(peopleGroups(list).map(g => g.key)).toEqual(['anna', 'olga'])
  })

  it('empty list', () => {
    expect(peopleGroups([])).toEqual([])
  })

  it('a person without a LoRA is a group with the face only', () => {
    const g = peopleGroups([FACE_ONLY])[0]
    expect(g.key).toBe('Женя')
    expect(groupHasLora(g)).toBe(false)
    expect(groupIdentity(g)?.name).toBe('face_only')
    expect(groupHasLora(peopleGroups(people()).find(x => x.key === 'Марина'))).toBe(true)
  })
})

describe('groupLoraForBase', () => {
  it.each([
    ['empty lora base is Z-Image', 'Z-Image', 'marina_test'],
    ['moss', 'Moss-Image', 'marina_test_moss'],
    ['flux1', 'Flux.1', 'marina_test_flux1'],
  ])('%s', (_, base, want) => {
    expect(groupLoraForBase(group(people(), 'Марина'), base)?.name).toBe(want)
  })

  it('no lora for base', () => {
    expect(groupLoraForBase(group(people(), 'Марина'), 'SDXL')).toBeNull()
  })

  it('a card without a LoRA file is not a LoRA for its base', () => {
    expect(groupLoraForBase(peopleGroups([FACE_ONLY])[0], 'Z-Image')).toBeNull()
  })
})

describe('pipelinePerson', () => {
  it('Z-Image, SDXL, Flux.1: lora on steps 1 and 3, step 2 missing', () => {
    expect(pipelinePerson(catalog, STEPS, group(people(), 'Марина'))).toEqual({
      loras: ['marina_test', '', 'marina_test_flux1'],
      missing: [2],
      available: true,
    })
  })

  it('no step with lora, but the person has a face: usable for a swap', () => {
    const steps = ['juggernautXL_ragnarokBy', 'Chroma1-HD.gguf']
    expect(pipelinePerson(catalog, steps, group(people(), 'Марина'))).toEqual({
      loras: ['', ''],
      missing: [1, 2],
      available: true,
    })
  })

  it('no step with lora and no face: unavailable', () => {
    const list = people().map(p => ({ ...p, identity: false }))
    expect(pipelinePerson(catalog, ['juggernautXL_ragnarokBy'], group(list, 'Марина')).available).toBe(false)
  })

  it('model unknown to catalog counts as step without lora', () => {
    const r = pipelinePerson(catalog, ['unknown-model', 'z-image-turbo-fp8-aio.gguf'], group(people(), 'Марина'))
    expect(r.loras).toEqual(['', 'marina_test'])
    expect(r.missing).toEqual([1])
    expect(r.available).toBe(true)
  })

  it('lora without display name keyed by its name', () => {
    expect(pipelinePerson(catalog, STEPS, group(people(), 'anna'))).toEqual({
      loras: ['anna', '', ''],
      missing: [2, 3],
      available: true,
    })
  })
})

describe('pipelineOverride', () => {
  it('no LoRA and no face gives null', () => {
    const steps = ['juggernautXL_ragnarokBy']
    const list = people().map(p => ({ ...p, identity: false }))
    expect(pipelineOverride(catalog, steps, group(list, 'Марина'), true)).toBeNull()
  })

  it('no LoRA on the steps, face only: swap without a LoRA', () => {
    const steps = ['juggernautXL_ragnarokBy']
    expect(pipelineOverride(catalog, steps, group(people(), 'Марина'), true)).toEqual({
      name: 'marina_test_moss',
      loras: {},
      lora: false,
      face_swap: true,
      face_swap_name: 'marina_test_moss',
    })
  })

  it('LoRA switched off: no LoRA on any step, the face is still swapped', () => {
    const ov = pipelineOverride(catalog, STEPS, group(people(), 'Марина'), true, false)
    expect(ov.loras).toEqual({})
    expect(ov.lora).toBe(false)
    expect(ov.face_swap).toBe(true)
  })

  it('identity at second lora by step order: face swap uses it', () => {
    expect(pipelineOverride(catalog, STEPS, group(people(), 'Марина'), true)).toEqual({
      name: 'marina_test',
      loras: { 'Z-Image': 'marina_test', 'Flux.1': 'marina_test_flux1' },
      face_swap: true,
      face_swap_name: 'marina_test_flux1',
    })
  })

  it('face swap off: no face_swap flag', () => {
    const ov = pipelineOverride(catalog, STEPS, group(people(), 'Марина'), false)
    expect(ov.name).toBe('marina_test')
    expect(ov.loras).toEqual({ 'Z-Image': 'marina_test', 'Flux.1': 'marina_test_flux1' })
    expect(ov.face_swap).toBeFalsy()
  })

  it('no lora with identity on pipeline steps: no face swap', () => {
    const list = people().map(p => ({ ...p, identity: false }))
    const ov = pipelineOverride(catalog, STEPS, group(list, 'Марина'), true)
    expect(ov).not.toBeNull()
    expect(ov.face_swap).toBeFalsy()
    expect(ov.face_swap_name).toBeFalsy()
  })

  it('no identity on the step bases: the face is taken from any LoRA of the person', () => {
    const steps = ['z-image-turbo-fp8-aio.gguf', 'juggernautXL_ragnarokBy']
    const ov = pipelineOverride(catalog, steps, group(people(), 'Марина'), true)
    expect(ov).toEqual({ name: 'marina_test', loras: { 'Z-Image': 'marina_test' }, face_swap: true, face_swap_name: 'marina_test_moss' })
  })

  it('name is first found lora by step order', () => {
    const steps = ['juggernautXL_ragnarokBy', 'flux1-dev-Q8_0.gguf', 'z-image-turbo-fp8-aio.gguf']
    const ov = pipelineOverride(catalog, steps, group(people(), 'Марина'), true)
    expect(ov.name).toBe('marina_test_flux1')
    expect(ov.face_swap_name).toBe('marina_test_flux1')
  })
})
