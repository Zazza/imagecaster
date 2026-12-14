import { modelBaseFor } from './fastMode.js'

export const STYLIST_BASES = ['Z-Image', 'Moss-Image', 'SDXL', 'Flux.2', 'Flux.1', 'Qwen-Image']

export const TRAIN_BASES = [...STYLIST_BASES]

const BASE_LABELS = { 'Flux.2': 'Flux.2 Klein 4B', 'Flux.1': 'Flux.1 dev' }

export function trainBaseLabel(base) {
  return BASE_LABELS[base] || base
}

function styleModel(preset, overrides) {
  return overrides?.model_name || preset?.model_name || ''
}

function personBase(p) {
  return p?.base || 'Z-Image'
}

function styleBase(catalog, preset, overrides) {
  return modelBaseFor(catalog, styleModel(preset, overrides))
}

export function canFaceSwap(person, featureOn) {
  return !!(featureOn && person?.identity)
}

export function personApplyState({ lora, face }) {
  if (lora && face) return 'lora_face'
  if (lora) return 'lora'
  if (face) return 'face'
  return 'none'
}

export function personUsableForStyle(person, base, swapOn) {
  return (!!person?.lora && personBase(person) === base) || canFaceSwap(person, swapOn)
}

export function peopleForStyle(catalog, preset, overrides, people, swapOn = true) {
  if (!preset || !Array.isArray(people)) return []
  const base = styleBase(catalog, preset, overrides)
  return people.filter(p => personUsableForStyle(p, base, swapOn))
}

export function hasLora(p) {
  return !!p?.lora
}

export function personOverride(catalog, preset, overrides, people, selectedName, faceSwap = false, useLora = true, swapOn = true) {
  if (!selectedName || peopleState(catalog, 'preset', preset, overrides, people, swapOn) !== 'ok') return null
  const group = peopleGroups(people).find(g => sameKey(g.key, selectedName)) || null
  const base = groupLoraForBase(group, styleBase(catalog, preset, overrides))
  const face = swapOn && faceSwap ? groupIdentity(group) : null
  const lora = useLora ? base : null
  if (!lora && !face) return null
  const out = { name: (lora || face).name }
  if (face) {
    out.face_swap = true
    if (face.name !== out.name) out.face_swap_name = face.name
  }
  if (!lora) out.lora = false
  return out
}

export function peopleState(catalog, mode, preset, overrides, people, swapOn = true) {
  if (!Array.isArray(people) || people.length === 0) return 'no_people'
  if (mode !== 'preset') return 'not_style'
  if (!preset) return 'no_style'
  if (!Array.isArray(catalog?.sd_models)) return 'no_catalog'
  if (peopleForStyle(catalog, preset, overrides, people, swapOn).length === 0) {
    if (!styleModel(preset, overrides)) return 'no_style_model'
    return 'no_people_base'
  }
  return 'ok'
}

export function peopleStyleBase(catalog, preset, overrides) {
  return styleBase(catalog, preset, overrides)
}

export function sameKey(a, b) {
  return String(a || '').toLocaleLowerCase() === String(b || '').toLocaleLowerCase()
}

export function personKey(p) {
  const d = String(p?.display_name || '').trim()
  return d || p?.name || ''
}

export function peopleGroups(people) {
  const groups = []
  const byKey = new Map()
  for (const p of Array.isArray(people) ? people : []) {
    if (!p?.identity && !(p?.lora && TRAIN_BASES.includes(personBase(p)))) continue
    const key = personKey(p)
    if (!key) continue
    let g = byKey.get(key.toLocaleLowerCase())
    if (!g) {
      g = { key, loras: [] }
      byKey.set(key.toLocaleLowerCase(), g)
      groups.push(g)
    }
    g.loras.push(p)
  }
  return groups
}

export function groupLoraForBase(group, base) {
  if (!group || !base) return null
  return group.loras.find(p => personBase(p) === base && hasLora(p)) || null
}

export function groupBases(group) {
  return group ? [...new Set(group.loras.map(personBase))] : []
}

export function groupHasLora(group) {
  return !!group && group.loras.some(hasLora)
}

export function groupIdentity(group) {
  return group?.loras.find(p => p.identity) || null
}

export function groupHasLoraForBase(group, base) {
  return !!groupLoraForBase(group, base)
}

export function pipelinePerson(catalog, stepModels, group, swapOn = true) {
  const loras = (stepModels || []).map(m => groupLoraForBase(group, modelBaseFor(catalog, m))?.name || '')
  const missing = loras.map((l, i) => (l ? 0 : i + 1)).filter(Boolean)
  return { loras, missing, available: loras.some(Boolean) || canFaceSwap(groupIdentity(group), swapOn) }
}

export function pipelineOverride(catalog, stepModels, group, faceSwap = false, useLora = true, swapOn = true) {
  const pp = pipelinePerson(catalog, stepModels, group, swapOn)
  if (!pp.available) return null
  const map = {}
  ;(stepModels || []).forEach(m => {
    const base = modelBaseFor(catalog, m)
    const p = groupLoraForBase(group, base)
    if (p && hasLora(p)) map[base] = p.name
  })
  const first = Object.values(map)[0] || ''
  let face = null
  for (const m of stepModels || []) {
    const p = groupLoraForBase(group, modelBaseFor(catalog, m))
    if (p?.identity && !face) face = p
  }
  face = face || groupIdentity(group)
  const out = { name: first || face?.name || group.loras[0]?.name || '', loras: useLora ? map : {} }
  if (!useLora || !first) out.lora = false
  if (faceSwap && face) {
    out.face_swap = true
    out.face_swap_name = face.name
  }
  return out
}

const FAILED_KEEP_MS = 7 * 24 * 3600 * 1000

function jobTime(j) {
  const v = Date.parse(j?.finished_at || j?.created_at || '')
  return Number.isFinite(v) ? v : 0
}

export function failedTrainings(jobs, now = Date.now()) {
  const list = Array.isArray(jobs) ? jobs : []
  const okAt = new Map()
  for (const j of list) {
    if (j.status === 'completed') okAt.set(j.name, Math.max(okAt.get(j.name) || 0, jobTime(j)))
  }
  return list
    .filter(j => ['failed', 'cancelled', 'lost'].includes(j.status))
    .filter(j => now - jobTime(j) <= FAILED_KEEP_MS)
    .filter(j => !(okAt.has(j.name) && okAt.get(j.name) >= jobTime(j)))
    .sort((a, b) => jobTime(b) - jobTime(a))
    .slice(0, 5)
}

const SEC_PER_STEP = { 'Z-Image': 2.3, 'Moss-Image': 2.06, SDXL: 0.63, 'Flux.2': 1.65, 'Qwen-Image': 1.92 }

export function trainMinutes(base) {
  const s = SEC_PER_STEP[base || 'Z-Image']
  if (!s) return 0
  return Math.round(2000 * s / 60 + 3)
}

export function newPhotosSince(added, since) {
  const t = Date.parse(since || '')
  if (!Number.isFinite(t)) return (added || []).length
  return (added || []).filter(a => Date.parse(a) > t).length
}
