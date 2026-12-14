import { ref, reactive, computed, watch, nextTick } from 'vue'
import { api } from '../api.js'
import { STYLIST_BASES } from '../people.js'
import { parseSeedInput } from '../seed.js'
import { locale, t } from '../i18n/index.js'
import { planningProgress as readPlanningProgress } from '../planningProgress.js'

export const ASPECTS = ['outfit', 'hair', 'makeup', 'background', 'pose']
export const FRAMES_MAX = 24
export const FRAMES_PER_SERIES = 4
export const PRESET_NAME_MAX = 60
export const PLACE_ANY = 'any'
export const PRESET_TEXT_MAX = 1000
export const EDIT_INSTRUCTION_MAX = 2000
export const FACE_RESTORE_DEFAULT = 0.6
export const FACE_RESTORE_MIN = 0
export const FACE_RESTORE_MAX = 1
export const FACE_RESTORE_STEP = 0.05
export const PLANNING_MODES = ['manual', 'auto', 'mixed']

export function defaultAspects() {
  return Object.fromEntries(ASPECTS.map(a => [a, { mode: 'auto', ids: [], text: '' }]))
}

export function stylistPeople(list, swapOff = false) {
  if (!Array.isArray(list)) return []
  return list.filter(p => (p?.lora || (!swapOff && p?.identity)) && STYLIST_BASES.includes(p.base))
}

export function clampFrames(v) {
  const n = Math.round(Number(v))
  if (!Number.isFinite(n) || n < 1) return 1
  return Math.min(n, FRAMES_MAX)
}

export function randomSeed() {
  return Math.floor(Math.random() * 2147483646) + 1
}

export function buildPlanRequest(form, seed = randomSeed()) {
  const aspects = {}
  for (const a of ASPECTS) {
    const c = form.aspects?.[a] || { mode: 'auto', ids: [] }
    aspects[a] = { mode: c.mode, ids: c.mode === 'pick' ? [...(c.ids || [])] : [], text: c.mode === 'custom' ? (c.text || '') : '' }
  }
  if (form.garment) aspects.outfit = { mode: 'keep', ids: [], text: '' }
  return {
    person: form.person || '',
    gender: form.gender || '',
    wish: form.wish || '',
    frames: clampFrames(form.frames),
    themes: [...(form.themes || [])],
    aspects,
    garment: !!form.garment,
    seed,
    locale: locale.value,
  }
}

const CYRILLIC = /[А-Яа-яЁё]/

let garmentEn = { from: '', en: '' }

export function rememberGarmentEnglish(shown, en) {
  garmentEn = { from: shown, en }
}

export async function garmentOutfitEnglish(text) {
  const v = (text || '').trim()
  if (!v || !CYRILLIC.test(v)) return v
  if (garmentEn.from === v && garmentEn.en) return garmentEn.en
  const [en] = (await api.stylistTranslate([v])) || []
  if (!en || !en.trim()) throw new Error(t('stylist.translate_count', { got: 0, want: 1 }))
  garmentEn = { from: v, en: en.trim() }
  return garmentEn.en
}

export async function garmentOutfitShown(en) {
  if (locale.value !== 'ru' || !en) return en
  const [ru] = (await api.stylistTranslateRu([en])) || []
  if (!ru || !ru.trim()) return en
  rememberGarmentEnglish(ru.trim(), en)
  return ru.trim()
}

export async function translateCustom(req) {
  if (locale.value !== 'ru') return req
  const keys = Object.keys(req.aspects).filter(a => req.aspects[a].mode === 'custom' && CYRILLIC.test(req.aspects[a].text || ''))
  if (!keys.length) return req
  const english = (await api.stylistTranslate(keys.map(a => req.aspects[a].text))) || []
  if (english.length !== keys.length) throw new Error(t('stylist.translate_count', { got: english.length, want: keys.length }))
  const aspects = { ...req.aspects }
  keys.forEach((a, k) => {
    aspects[a] = { ...aspects[a], text: english[k], text_ru: req.aspects[a].text }
  })
  return { ...req, aspects }
}

export function regenerateRequest(form, series, index, seed = randomSeed()) {
  const shots = Math.max(1, Math.min(series?.[index]?.shots?.length || FRAMES_PER_SERIES, FRAMES_PER_SERIES))
  return { ...buildPlanRequest(form, seed), shots }
}

export function removeSeries(series, index) {
  return series.filter((_, i) => i !== index)
}

export function removeShot(series, index, shot) {
  const out = series.map((s, i) => i === index ? { ...s, shots: s.shots.filter((_, j) => j !== shot) } : s)
  return out.filter(s => s.shots.length > 0)
}

export function replaceSeries(series, index, next) {
  return series.map((s, i) => i === index ? next : s)
}

export const FRAME_SIZES = ['draft', 'normal', 'large']

export const SERIES_FIELDS = ['outfit', 'hair', 'makeup', 'background']

function withoutKey(obj, key) {
  const { [key]: _, ...rest } = obj
  return rest
}

function dirtyList(s) {
  return Array.isArray(s.ru_dirty) ? s.ru_dirty : []
}

function cleanDirty(obj, list) {
  return list.length ? { ...obj, ru_dirty: list } : withoutKey(obj, 'ru_dirty')
}

function withoutAI(s, field) {
  if (!Array.isArray(s.ru_ai)) return s
  const rest = s.ru_ai.filter(f => f !== field)
  return rest.length ? { ...s, ru_ai: rest } : withoutKey(s, 'ru_ai')
}

export function setRuField(s, field, value) {
  if (!String(value).trim()) return setEnField(s, field, '')
  return { ...withoutAI(s, field), [field + '_ru']: value, ru_dirty: [...dirtyList(s).filter(f => f !== field), field] }
}

export function setEnField(s, field, value) {
  return cleanDirty({ ...withoutAI(s, field), [field]: value, [field + '_ru']: '' }, dirtyList(s).filter(f => f !== field))
}

export function setShotRu(s, j, value) {
  if (!String(value).trim()) return setShotEn(s, j, '')
  return { ...s, shots: s.shots.map((sh, i) => i === j ? { ...withoutKey(sh, 'framing'), prompt_ru: value, ru_dirty: true } : sh) }
}

export function setShotEn(s, j, value) {
  return { ...s, shots: s.shots.map((sh, i) => i === j ? withoutKey(withoutKey({ ...sh, prompt: value, prompt_ru: '' }, 'ru_dirty'), 'framing') : sh) }
}

export function setShotWear(s, j, value) {
  const v = String(value || '').trim()
  return {
    ...s,
    shots: s.shots.map((sh, i) => {
      if (i !== j) return sh
      const base = withoutKey(withoutKey(withoutKey(sh, 'wear_dirty'), 'wear_ru'), 'wear')
      if (!v) return base
      return CYRILLIC.test(v) ? { ...base, wear_ru: v, wear_dirty: true } : { ...base, wear: v }
    }),
  }
}

export function shotWearText(sh, english = false) {
  if (english) return sh.wear || ''
  return sh.wear_ru || sh.wear || ''
}

export function keepWear(prev, next) {
  if (!prev?.shots || !next?.shots) return next
  return {
    ...next,
    shots: next.shots.map((sh, j) => {
      const old = prev.shots[j]
      if (!old) return sh
      const out = { ...sh }
      for (const k of ['wear', 'wear_ru', 'wear_dirty']) if (old[k]) out[k] = old[k]
      return out
    }),
  }
}

export function dirtyRefs(series, skipOutfit = false) {
  const out = []
  ;(series || []).forEach((s, i) => {
    for (const f of dirtyList(s)) {
      if (skipOutfit && f === 'outfit') continue
      const text = String(s[f + '_ru'] || '').trim()
      if (text) out.push({ series: i, field: f, shot: -1, text })
    }
    ;(s.shots || []).forEach((sh, j) => {
      const text = String(sh.prompt_ru || '').trim()
      if (sh.ru_dirty && text) out.push({ series: i, field: 'prompt', shot: j, text })
      const wear = String(sh.wear_ru || '').trim()
      if (sh.wear_dirty && wear) out.push({ series: i, field: 'wear', shot: j, text: wear })
    })
  })
  return out
}

function sameText(v, text) {
  return String(v || '').trim() === text
}

export function applyTranslations(series, refs, english) {
  const out = series.map(s => ({ ...s, shots: [...(s.shots || [])] }))
  refs.forEach((r, k) => {
    const s = out[r.series]
    if (!s) return
    if (r.shot >= 0) {
      const sh = s.shots[r.shot]
      if (r.field === 'wear') {
        if (!sh?.wear_dirty || !sameText(sh.wear_ru, r.text)) return
        s.shots[r.shot] = withoutKey({ ...sh, wear: english[k] }, 'wear_dirty')
        return
      }
      if (!sh?.ru_dirty || !sameText(sh.prompt_ru, r.text)) return
      s.shots[r.shot] = withoutKey({ ...sh, prompt: english[k] }, 'ru_dirty')
      return
    }
    if (!dirtyList(s).includes(r.field) || !sameText(s[r.field + '_ru'], r.text)) return
    out[r.series] = cleanDirty({ ...s, [r.field]: english[k] }, dirtyList(s).filter(f => f !== r.field))
  })
  return out
}

export function presetFromField(series, field, ru) {
  return {
    aspect: field,
    prompt: series[field] || '',
    prompt_ru: ru ? (series[field + '_ru'] || '') : '',
    place: field === 'background' ? (series.place || '') : '',
    dirty: !!ru && dirtyList(series).includes(field),
  }
}

export function presetFromShot(series, j, ru) {
  const shot = series.shots[j]
  return {
    aspect: 'pose',
    prompt: shot.prompt || '',
    prompt_ru: ru ? (shot.prompt_ru || '') : '',
    framing: shot.framing || '',
    orientation: shot.landscape ? 'landscape' : 'portrait',
    places: [series.place || PLACE_ANY],
    dirty: !!ru && !!shot.ru_dirty,
  }
}

export function presetFromText(aspect, text) {
  const v = String(text || '').trim()
  const ru = CYRILLIC.test(v)
  return { aspect, prompt: v, prompt_ru: ru ? v : '', dirty: ru, place: '', framing: 'full', places: [PLACE_ANY], orientation: 'portrait' }
}

export function dropChoiceId(aspects, id) {
  return Object.fromEntries(Object.entries(aspects).map(([a, c]) => [a, { ...c, ids: (c.ids || []).filter(x => x !== id) }]))
}

export function totalShots(series) {
  return (series || []).reduce((n, s) => n + (s.shots?.length || 0), 0)
}

function checkPlanFrameCount(plan, expected) {
  const count = totalShots(plan)
  if (count !== expected) throw new Error(t('stylist.frame_count_mismatch', { got: count, want: expected }))
}

export function framesFrom(list, ids) {
  const byId = new Map((list || []).map(f => [f.job_id, f]))
  return ids.map(id => {
    const f = byId.get(id)
    return { jobId: id, status: f?.status || 'gone', itemId: f?.item_id || 0, error: f?.error || '', shot: f?.shot || '', garment: f?.garment || '', ...(f?.face_swap ? { faceSwap: f.face_swap } : {}), ...(f?.face_pass ? { facePass: f.face_pass } : {}), ...(f?.anatomy_warning ? { anatomyWarning: f.anatomy_warning } : {}) }
  })
}

export function latestDone(frames) {
  for (let i = frames.length - 1; i >= 0; i--) {
    if (frames[i].status === 'completed' && frames[i].itemId) return frames[i]
  }
  return null
}

const form = reactive({
  person: '',
  gender: '',
  appearance: '',
  wish: '',
  frames: 8,
  themes: [],
  aspects: defaultAspects(),
  garment: '',
  garmentIdentity: '',
  garmentOutfit: '',
  seed: '',
  target: '',
  targetKind: 'base',
  presetGroup: null,
  faceSwap: true,
  useLora: true,
  facePass: false,
  faceRestoreBlend: FACE_RESTORE_DEFAULT,
  overrides: null,
  frameSize: 'normal',
  planningMode: 'manual',
  targetLocked: false,
  shootConcept: null,
})
const series = ref([])
const warnings = ref([])
const usedLLM = ref(false)
const planning = ref(false)
const regenerating = ref(-1)
const shooting = ref(false)
const translating = ref(false)
const error = ref('')
const notice = ref('')
export const sourceSubmitting = ref(false)
const jobIds = ref([])
const frames = ref([])
const view = ref('plan')
const planEpoch = ref(0)
let framesSeq = 0
const inputRevision = ref(0)
const suggestionInputs = computed(() => {
  const source = form.planningMode === 'auto' ? { ...form, aspects: defaultAspects() } : form
  return JSON.stringify({
    mode: form.planningMode,
    plan: buildPlanRequest(source, 0),
    garment: form.garment ? form.garmentIdentity : '',
    garmentOutfit: form.garment ? form.garmentOutfit : '',
    targetLocked: form.targetLocked,
    target: form.targetLocked ? form.target : '',
  })
})
watch([suggestionInputs, series], () => { inputRevision.value++ }, { deep: true, flush: 'sync' })

watch(() => form.garment, value => {
  form.garmentIdentity = value ? (globalThis.crypto?.randomUUID?.() || `${Date.now()}:${randomSeed()}`) : ''
}, { flush: 'sync' })
const selectionSignature = computed(() => JSON.stringify({
  mode: form.planningMode,
  person: form.person,
  gender: form.gender,
  wish: form.wish,
  themes: form.themes,
  garment: form.garment ? form.garmentIdentity : '',
  garmentOutfit: form.garmentOutfit,
  aspects: form.planningMode === 'mixed' ? buildPlanRequest(form, 0).aspects : null,
  targetLocked: form.targetLocked,
  target: form.targetLocked ? form.target : '',
}))
const appliedSelectionCurrent = computed(() => form.planningMode === 'manual' || !!(
  form.shootConcept?.selection_signature &&
  form.shootConcept.selection_signature === selectionSignature.value &&
  form.shootConcept.target === form.target
))

function invalidateSelection() {
  if (form.shootConcept?.selection_signature) {
    const { selection_signature, ...concept } = form.shootConcept
    form.shootConcept = concept
  }
}


function restorePlanningOptions(saved) {
  form.planningMode = PLANNING_MODES.includes(saved.planningMode) ? saved.planningMode : 'manual'
  form.targetLocked = saved.targetLocked === true
  form.shootConcept = saved.shootConcept && typeof saved.shootConcept === 'object' ? saved.shootConcept : null
  planning.value = false
}

export function resetStylistPlan() {
  stopPlanningTracking()
  planningPoll = null
  Object.assign(form, {
    person: '', gender: '', appearance: '', wish: '', frames: 8, themes: [],
    aspects: defaultAspects(), garment: '', garmentIdentity: '', garmentOutfit: '', seed: '', target: '', targetKind: 'base', presetGroup: null, faceSwap: true, useLora: true, facePass: false, faceRestoreBlend: FACE_RESTORE_DEFAULT, overrides: null, frameSize: 'normal',
  })
  restorePlanningOptions({})
  series.value = []
  warnings.value = []
  usedLLM.value = false
  planning.value = false
  regenerating.value = -1
  shooting.value = false
  translating.value = false
  error.value = ''
  notice.value = ''
  jobIds.value = []
  frames.value = []
  view.value = 'plan'
  framesSeq++
  restored = false
  planRestored = false
  loadedPlanningSnapshot = null
  planBaseline = null
  currentPlanName.value = ''
  lastSavedGarment = ''
  garmentEn = { from: '', en: '' }
  clearTimeout(planTimer)
  planTimer = null
}

export async function refreshFrames() {
  const ids = [...jobIds.value]
  if (!ids.length) return
  const seq = ++framesSeq
  try {
    const list = await api.stylistFrames(ids)
    if (seq !== framesSeq) return
    const all = framesFrom(list, ids)
    const deleted = new Set(all.filter(f => f.status === 'deleted').map(f => f.jobId))
    frames.value = all.filter(f => !deleted.has(f.jobId))
    if (deleted.size) jobIds.value = jobIds.value.filter(id => !deleted.has(id))
  } catch (e) {
    console.warn('stylistFrames:', e)
  }
}

let restored = false
let planRestored = false
let loadedPlanningSnapshot = null
let planTimer = null
let lastSavedGarment = ''
const PLAN_VERSION = 1
const PLAN_FORM_KEYS = ['person', 'gender', 'appearance', 'wish', 'frames', 'themes', 'aspects', 'garmentIdentity', 'garmentOutfit', 'seed', 'target', 'targetKind', 'presetGroup', 'faceSwap', 'useLora', 'facePass', 'faceRestoreBlend', 'frameSize', 'planningMode', 'targetLocked', 'shootConcept']

export function planSnapshot() {
  const f = {}
  for (const k of PLAN_FORM_KEYS) f[k] = form[k]
  return JSON.stringify({ v: PLAN_VERSION, form: f, series: series.value })
}

const PERSON_KEYS = new Set(['person', 'gender', 'appearance', 'garmentIdentity', 'garmentOutfit'])
const TEMPLATE_KEYS = PLAN_FORM_KEYS.filter(k => !PERSON_KEYS.has(k))
let planBaseline = null
export const currentPlanName = ref('')

export function templateSnapshot() {
  const f = {}
  for (const k of TEMPLATE_KEYS) f[k] = k === 'shootConcept' && form[k] ? withoutKey(form[k], 'selection_signature') : form[k]
  return JSON.stringify({ v: PLAN_VERSION, form: f, series: series.value })
}

export function planDirty() {
  return series.value.length > 0 && templateSnapshot() !== planBaseline
}

export function markPlanSaved(name) {
  planBaseline = templateSnapshot()
  currentPlanName.value = name || ''
}

export function planSummary(raw) {
  try {
    const data = JSON.parse(raw)
    const list = Array.isArray(data?.series) ? data.series : []
    return { series: list.length, frames: totalShots(list) }
  } catch (e) {
    console.warn('stylist plan summary:', e)
    return { series: 0, frames: 0 }
  }
}

export function applyTemplate(raw, name) {
  let data
  try {
    data = JSON.parse(raw)
  } catch (e) {
    console.warn('stylist plan:', e)
    return false
  }
  if (!data || data.v !== PLAN_VERSION || typeof data.form !== 'object') return false
  for (const k of TEMPLATE_KEYS) {
    if (k in data.form) form[k] = data.form[k]
  }
  restorePlanningOptions(data.form)
  invalidateSelection()
  form.facePass = data.form.facePass === true
  form.faceRestoreBlend = Number.isFinite(data.form.faceRestoreBlend) && data.form.faceRestoreBlend >= FACE_RESTORE_MIN && data.form.faceRestoreBlend <= FACE_RESTORE_MAX ? data.form.faceRestoreBlend : FACE_RESTORE_DEFAULT
  form.aspects = { ...defaultAspects(), ...(data.form.aspects || {}) }
  series.value = Array.isArray(data.series) ? data.series : []
  warnings.value = []
  usedLLM.value = false
  planEpoch.value++
  markPlanSaved(name)
  return true
}

export function applyPlanSnapshot(raw) {
  let data
  try {
    data = JSON.parse(raw)
  } catch (e) {
    console.warn('stylist plan:', e)
    return false
  }
  if (!data || data.v !== PLAN_VERSION || typeof data.form !== 'object') return false
  const currentGarmentIdentity = form.garment ? form.garmentIdentity : null
  for (const k of PLAN_FORM_KEYS) {
    if (k in data.form) form[k] = data.form[k]
  }
  if (currentGarmentIdentity !== null) form.garmentIdentity = currentGarmentIdentity
  else form.garmentIdentity = typeof data.form.garmentIdentity === 'string' ? data.form.garmentIdentity : ''
  restorePlanningOptions(data.form)
  form.facePass = data.form.facePass === true
  form.faceRestoreBlend = Number.isFinite(data.form.faceRestoreBlend) && data.form.faceRestoreBlend >= FACE_RESTORE_MIN && data.form.faceRestoreBlend <= FACE_RESTORE_MAX ? data.form.faceRestoreBlend : FACE_RESTORE_DEFAULT
  form.aspects = { ...defaultAspects(), ...(data.form.aspects || {}) }
  series.value = Array.isArray(data.series) ? data.series : []
  return true
}

export async function restorePlan() {
  if (planRestored) return
  try {
    const [raw, garment] = await Promise.all([api.stylistLoadPlan(), api.stylistLoadGarment()])
    if (planRestored) return
    planRestored = true
    if (raw) {
      try { loadedPlanningSnapshot = JSON.parse(raw) }
      catch (e) { console.warn('stylist planning snapshot:', e) }
    }
    if (raw && !series.value.length && applyPlanSnapshot(raw) && garment && !form.garment) {
      const savedGarmentIdentity = form.garmentIdentity
      form.garment = garment
      form.garmentIdentity = savedGarmentIdentity || form.garmentIdentity
      lastSavedGarment = garment
    }
  } catch (e) {
    console.warn('stylistLoadPlan:', e)
  }
}

function persistPlanNow(snapshot, garment = form.garment) {
  const save = api.stylistSavePlan(snapshot)
  if (garment === lastSavedGarment) return save
  return Promise.all([save, api.stylistSaveGarment(garment)]).then(() => { lastSavedGarment = garment })
}

export function savePlanSoon(delay = 800) {
  if (!planRestored || pendingPlanning?.installed) return
  clearTimeout(planTimer)
  planTimer = setTimeout(() => {
    planTimer = null
    api.stylistSavePlan(planSnapshot()).catch(e => { error.value = t('stylist.plan_save_failed', { error: errText(e) }) })
    if (form.garment !== lastSavedGarment) {
      const g = form.garment
      api.stylistSaveGarment(g).then(() => { lastSavedGarment = g }).catch(e => { error.value = t('stylist.plan_save_failed', { error: errText(e) }) })
    }
  }, delay)
}

export async function editFrame(jobId, instruction, editor) {
  const snapshot = editor ? { model: editor.model, loras: (editor.loras || []).map(lora => ({ ...lora })) } : undefined
  const context = jobIds.value
  const isCurrent = () => jobIds.value === context && context.includes(jobId)
  let text = instruction.trim()
  if (!text || [...text].length > EDIT_INSTRUCTION_MAX) throw new Error(t('stylist.edit_invalid'))
  if (!isCurrent()) throw new Error(t('stylist.edit_shoot_changed'))
  if (CYRILLIC.test(text)) {
    const translated = (await api.stylistTranslate([text])) || []
    if (translated.length !== 1 || !translated[0]?.trim()) throw new Error(t('stylist.edit_translation_failed'))
    text = translated[0].trim()
  }
  if (!isCurrent()) return 0
  const id = await api.stylistEdit(jobId, text, snapshot)
  if (!id || !isCurrent()) return 0
  framesSeq++
  jobIds.value = [...context, id]
  frames.value = [...frames.value, { jobId: id, status: 'pending', itemId: 0, error: '', shot: text, garment: '' }]
  refreshFrames()
  return id
}

export async function restoreDetailsFrame(params) {
  const context = jobIds.value
  if (!context.includes(params.job_id)) throw new Error(t('stylist.edit_shoot_changed'))
  const snapshot = { job_id: params.job_id, stage: params.stage, mask_base64: params.mask_base64, aligned: params.aligned === true }
  const id = await api.stylistRestoreDetails(snapshot)
  if (!id || jobIds.value !== context) return 0
  framesSeq++
  jobIds.value = [...context, id]
  frames.value = [...frames.value, { jobId: id, status: 'pending', itemId: 0, error: '', shot: t('stylist.detail_title'), garment: '' }]
  refreshFrames()
  return id
}

export async function reshootFrame(jobId) {
  const newId = await api.stylistReshoot(jobId, form.frameSize || 'normal')
  if (!newId) return 0
  framesSeq++
  jobIds.value = jobIds.value.map(id => (id === jobId ? newId : id))
  frames.value = frames.value.map(f => (f.jobId === jobId ? { jobId: newId, status: 'pending', itemId: 0, error: '', shot: f.shot, garment: '' } : f))
  refreshFrames()
  return newId
}

export function adoptSourceFrames(ids) {
  framesSeq++
  jobIds.value = [...ids]
  frames.value = ids.map(id => ({ jobId: id, status: 'pending', itemId: 0, error: '', shot: '' }))
  view.value = 'frames'
  refreshFrames()
}

export async function restoreLastShoot() {
  if (restored || jobIds.value.length) return
  try {
    const ids = (await api.stylistLastShoot()) || []
    if (restored || jobIds.value.length) return
    restored = true
    if (!ids.length) return
    jobIds.value = [...ids]
    frames.value = ids.map(id => ({ jobId: id, status: 'pending', itemId: 0, error: '', shot: '' }))
    if (!series.value.length) view.value = 'frames'
    await refreshFrames()
  } catch (e) {
    console.warn('stylistLastShoot:', e)
  }
}

function errText(e) {
  return String(e?.message || e || '')
}

const PLANNING_POLL_MS = 1000
const planningStatus = ref('')
const planningProgress = ref(null)
const planningJobId = ref(0)
let pendingPlanning = null
let planningTimer = null
let planningPoll = null

function stopPlanningTracking() {
  clearTimeout(planningTimer)
  planningTimer = null
  pendingPlanning?.resolve?.()
  pendingPlanning = null
  planningStatus.value = ''
  planningProgress.value = null
  planningJobId.value = 0
  planning.value = false
  regenerating.value = -1
}

function trackPlanning(id, request, index = request.index) {
  pendingPlanning = { id, request, index, baseline: planSnapshot(), revision: inputRevision.value, installed: false }
  planningStatus.value = 'pending'
  planningProgress.value = null
  planningJobId.value = id || 0
  planning.value = request.mode !== 'regenerate'
  regenerating.value = request.mode === 'regenerate' ? index : -1
  return pendingPlanning
}

async function enqueuePlanning(request, index) {
  if (pendingPlanning) return
  error.value = ''
  notice.value = ''
  const immutable = JSON.parse(JSON.stringify({ ...request, client_state: JSON.parse(planSnapshot()) }))
  const pending = trackPlanning(null, immutable, index)
  const done = new Promise(resolve => { pending.resolve = resolve })
  try {
    clearTimeout(planTimer)
    await persistPlanNow(JSON.stringify(immutable.client_state))
    if (pendingPlanning !== pending) return
    const id = await api.enqueueStylistPlanning(immutable)
    if (pendingPlanning !== pending) return
    if (!id) throw new Error(t('stylist.auto_invalid'))
    pending.id = id
    planningJobId.value = id
    await refreshPlanning()
    return done
  } catch (e) {
    if (pendingPlanning === pending) {
      error.value = errText(e)
      stopPlanningTracking()
    }
  }
}

function planningSnapshotSignature(snapshot) {
  const saved = snapshot?.form || {}
  const source = { ...saved, garment: !!saved.garmentIdentity, ...(saved.planningMode === 'auto' ? { aspects: defaultAspects() } : {}) }
  return JSON.stringify({
    mode: saved.planningMode,
    plan: buildPlanRequest(source, 0),
    garment: saved.garmentIdentity || '',
    garmentOutfit: saved.garmentOutfit || '',
    targetLocked: !!saved.targetLocked,
    target: saved.targetLocked ? saved.target : '',
    series: snapshot?.series || [],
  })
}

export async function restorePlanning() {
  if (pendingPlanning) return refreshPlanning()
  await nextTick()
  const baseline = planSnapshot()
  try {
    const job = await api.getLatestStylistPlanning()
    if (!job || pendingPlanning || baseline !== planSnapshot()) return
    if (['failed', 'cancelled'].includes(job.status)) return
    const request = JSON.parse(job.params)
    if (!request?.client_state) return
    const preserveCurrent = !!loadedPlanningSnapshot
    const obsolete = preserveCurrent && planningSnapshotSignature(JSON.parse(planSnapshot())) !== planningSnapshotSignature(request.client_state)
    if (!preserveCurrent && !applyPlanSnapshot(JSON.stringify(request.client_state))) return
    await nextTick()
    const index = request.mode === 'regenerate' ? series.value.findIndex((s, i) => (Number.isInteger(s.slot) ? s.slot : i) === request.index) : undefined
    const pending = trackPlanning(job.id, request, index)
    pending.obsolete = obsolete
    await refreshPlanning()
  } catch (e) {
    error.value = errText(e)
  }
}

export async function cancelPlanning() {
  const pending = pendingPlanning
  if (!pending?.id) return
  try {
    await api.cancelQueueJob(pending.id)
    await refreshPlanning()
  } catch (e) {
    error.value = errText(e)
  }
}

export function refreshPlanning() {
  if (planningPoll) return planningPoll
  const pending = pendingPlanning
  if (!pending?.id) return Promise.resolve()
  clearTimeout(planningTimer)
  const poll = pollPlanning(pending).finally(() => {
    if (planningPoll !== poll) return
    planningPoll = null
    if (pendingPlanning) planningTimer = setTimeout(refreshPlanning, PLANNING_POLL_MS)
  })
  planningPoll = poll
  return poll
}

async function pollPlanning(pending) {
  let completed = false
  let fetched = false
  try {
    const job = await api.getQueueJobResult(pending.id)
    fetched = true
    if (!job || pendingPlanning !== pending) return
    planningStatus.value = job.status
    planningProgress.value = readPlanningProgress(job)
    if (['failed', 'cancelled'].includes(job.status)) {
      if (job.status === 'failed') error.value = job.error || t('stylist.auto_invalid')
      stopPlanningTracking()
      return
    }
    if (job.status !== 'completed') return
    completed = true
    if (!pending.installed && (pending.obsolete || inputRevision.value !== pending.revision)) {
      error.value = t('stylist.auto_stale')
      await persistPlanNow(planSnapshot())
      if (pendingPlanning !== pending) return
      await api.consumeStylistPlanning(pending.id)
      if (pendingPlanning === pending) stopPlanningTracking()
      return
    }
    if (!pending.installed) {
      const result = JSON.parse(job.result).planning
      if (!result || result.mode !== pending.request.mode) throw new Error(t('stylist.auto_invalid'))
      if (result.mode === 'suggest') {
        const suggestion = result.suggestion
        if (!suggestion?.target || !Array.isArray(suggestion.series) || !suggestion.series.length) throw new Error(t('stylist.auto_invalid'))
        checkPlanFrameCount(suggestion.series, pending.request.suggest.plan.frames)
        useStylistPlan().installSuggestedPlan(suggestion)
      } else if (result.mode === 'plan') {
        checkPlanFrameCount(result.plan?.series, pending.request.plan.frames)
        series.value = result.plan.series
        form.shootConcept = null
        warnings.value = result.plan.warnings || []
        usedLLM.value = !!result.plan.used_llm
        currentPlanName.value = ''
        planEpoch.value++
        view.value = 'plan'
      } else {
        const res = result.series
        const next = res?.series || res
        if (!Array.isArray(next?.shots) || !next.shots.length) throw new Error(t('stylist.auto_invalid'))
        series.value = replaceSeries(series.value, pending.index, keepWear(series.value[pending.index], next))
        warnings.value = res.warnings || []
        usedLLM.value = !!res.used_llm
        planEpoch.value++
      }
      pending.installed = true
      pending.baseline = planSnapshot()
    }
    clearTimeout(planTimer)
    do {
      pending.baseline = planSnapshot()
      await persistPlanNow(pending.baseline)
      if (pendingPlanning !== pending) return
    } while (pending.baseline !== planSnapshot())
    await api.consumeStylistPlanning(pending.id)
    if (pendingPlanning === pending) stopPlanningTracking()
  } catch (e) {
    if (pendingPlanning === pending) {
      error.value = errText(e)
      if (completed && !pending.installed) stopPlanningTracking()
      else if (!fetched) {
        try {
          const latest = await api.getLatestStylistPlanning()
          if (pendingPlanning === pending && latest?.id !== pending.id) stopPlanningTracking()
        } catch (lookupError) {
          console.warn('stylist planning recovery:', lookupError)
        }
      }
    }
  }
}

export function useStylistPlan() {
  const frameCount = computed(() => totalShots(series.value))
  const frameCountMismatch = computed(() => series.value.length > 0 && frameCount.value !== clampFrames(form.frames))
  const outfitLocked = computed(() => !!form.garment)

  async function suggestPlan() {
    if (planning.value || shooting.value || regenerating.value >= 0 || form.planningMode === 'manual') return
    error.value = ''
    notice.value = ''
    if (form.targetLocked && !form.target) {
      error.value = t('stylist.auto_need_target')
      return
    }
    const source = form.planningMode === 'auto' ? { ...form, aspects: defaultAspects() } : form
    return enqueuePlanning({ mode: 'suggest', suggest: { plan: buildPlanRequest(source), target: form.targetLocked ? form.target : '', garment_outfit: form.garment ? form.garmentOutfit : '', use_lora: !!form.useLora } })
  }

  function installSuggestedPlan(result) {
    if (!form.targetLocked) form.overrides = null
    form.targetKind = result.target.split(':')[0]
    form.presetGroup = null
    form.target = result.target
    form.shootConcept = { concept: result.concept, concept_ru: result.concept_ru, light: result.light, light_ru: result.light_ru, focus: result.focus, focus_ru: result.focus_ru, target: result.target, target_name: result.target_name, target_model: result.target_model, target_reason: result.target_reason, target_reason_ru: result.target_reason_ru, selection_signature: selectionSignature.value }
    series.value = JSON.parse(JSON.stringify(result.series))
    warnings.value = [...(result.warnings || [])]
    usedLLM.value = true
    currentPlanName.value = ''
    planEpoch.value++
    view.value = 'plan'
    return true
  }

  async function makePlan() {
    if (form.planningMode !== 'manual') return suggestPlan()
    if (planning.value || shooting.value || regenerating.value >= 0) return
    return enqueuePlanning({ mode: 'plan', plan: buildPlanRequest(form) })
  }

  async function regenerate(index) {
    if (series.value[index]?.direction || regenerating.value >= 0 || shooting.value || planning.value) return
    const slot = series.value[index]?.slot
    return enqueuePlanning({ mode: 'regenerate', plan: regenerateRequest(form, series.value, index), index: Number.isInteger(slot) ? slot : index }, index)
  }

  function deleteSeries(index) {
    if (shooting.value) return
    series.value = removeSeries(series.value, index)
    if (totalShots(series.value) > 0) form.frames = totalShots(series.value)
    planEpoch.value++
  }

  function deleteShot(index, shot) {
    if (shooting.value) return
    series.value = removeShot(series.value, index, shot)
    if (totalShots(series.value) > 0) form.frames = totalShots(series.value)
    planEpoch.value++
  }

  function updateSeries(index, next) {
    series.value = replaceSeries(series.value, index, next)
  }

  async function translateDirty() {
    const ru = locale.value === 'ru'
    const pending = () => dirtyRefs(series.value, !!form.garment).filter(r => ru || r.field === 'wear')
    const refs = pending()
    if (!refs.length) return true
    translating.value = true
    try {
      const english = (await api.stylistTranslate(refs.map(r => r.text))) || []
      if (english.length !== refs.length) throw new Error(t('stylist.translate_count', { got: english.length, want: refs.length }))
      series.value = applyTranslations(series.value, refs, english)
      if (pending().length) {
        error.value = t('stylist.plan_changed')
        return false
      }
      return true
    } catch (e) {
      error.value = t('stylist.translate_failed', { error: errText(e) })
      return false
    } finally {
      translating.value = false
    }
  }

  async function shoot(canFaceSwap, skipLora = false) {
    if (shooting.value || planning.value || regenerating.value >= 0 || !series.value.length) return []
    shooting.value = true
    error.value = ''
    notice.value = ''
    try {
      if (!appliedSelectionCurrent.value) throw new Error(t('stylist.auto_apply_required'))
      checkPlanFrameCount(series.value, clampFrames(form.frames))
      if (!(await translateDirty())) return []
      let outfitEn = ''
      if (form.garment) {
        translating.value = true
        try {
          outfitEn = await garmentOutfitEnglish(form.garmentOutfit)
        } catch (e) {
          error.value = t('stylist.garment_translate_failed', { error: errText(e) })
          return []
        } finally {
          translating.value = false
        }
      }
      if (!appliedSelectionCurrent.value) throw new Error(t('stylist.auto_apply_required'))
      checkPlanFrameCount(series.value, clampFrames(form.frames))
      const seed = parseSeedInput(form.seed)
      const req = {
        person: form.person,
        ...(skipLora ? { no_lora: true } : {}),
        appearance: form.appearance,
        garment: form.garment,
        garment_outfit: outfitEn,
        series: series.value,
        face_swap: !!canFaceSwap,
        size: form.frameSize || 'normal',
        ...(form.facePass ? { face_pass: true } : {}),
        ...(canFaceSwap && form.faceRestoreBlend !== FACE_RESTORE_DEFAULT ? { face_restore_blend: form.faceRestoreBlend } : {}),
      }
      if (form.target.startsWith('pipe:')) req.pipeline = Number(form.target.slice(5))
      else if (form.target.startsWith('preset:')) req.preset = Number(form.target.slice(7))
      else if (form.target.startsWith('base:')) req.base = form.target.slice(5)
      if (form.overrides && !form.target.startsWith('pipe:')) req.overrides = form.overrides
      if (seed != null) req.seed = seed
      const ids = (await api.stylistShoot(req)) || []
      if (ids.length) {
        framesSeq++
        jobIds.value = [...ids]
        frames.value = ids.map(id => ({ jobId: id, status: 'pending', itemId: 0, error: '', shot: '' }))
      }
      if (ids.length) view.value = 'frames'
      refreshFrames()
      return ids
    } catch (e) {
      error.value = errText(e)
      return []
    } finally {
      shooting.value = false
    }
  }

  async function savePreset(payload) {
    error.value = ''
    const { dirty, ...preset } = payload
    const ru = String(preset.prompt_ru || '').trim()
    try {
      if (dirty && ru) {
        const english = (await api.stylistTranslate([ru])) || []
        if (english.length !== 1 || !String(english[0] || '').trim()) throw new Error(t('stylist.translate_count', { got: english.length, want: 1 }))
        preset.prompt = english[0]
      }
    } catch (e) {
      error.value = t('stylist.preset_translate_failed', { error: errText(e) })
      return ''
    }
    try {
      return (await api.stylistSavePreset(preset)) || ''
    } catch (e) {
      error.value = errText(e)
      return ''
    }
  }

  return {
    planningStatus, planningProgress, planningJobId, cancelPlanning, refreshPlanning, restorePlanning, savePreset, planEpoch, appliedSelectionCurrent, invalidateSelection, suggestPlan, installSuggestedPlan, translateDirty,
    form, series, warnings, usedLLM, planning, regenerating, shooting, translating, error, notice, jobIds, frames, view,
    frameCount, frameCountMismatch, outfitLocked, refreshFrames,
    makePlan, regenerate, deleteSeries, deleteShot, updateSeries, shoot,
  }
}
