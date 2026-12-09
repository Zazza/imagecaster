import { computed, ref } from 'vue'
import { api } from '../api.js'
import { t } from '../i18n/index.js'
import { parseSeedInput } from '../seed.js'
import { useStylistPlan, buildPlanRequest, defaultAspects, garmentOutfitEnglish, adoptSourceFrames, totalShots, FRAMES_MAX } from './useStylistPlan.js'

export const COLLECTION_COUNT_DEFAULT = 10
export const COLLECTION_COUNT_MAX = 50
export const COLLECTION_POLL_MS = 750
const PLANNING = 'planning'
const LAUNCHED = 'launched'
const clone = value => JSON.parse(JSON.stringify(value))

export function useStylistCollection() {
  const plan = useStylistPlan()
  const enabled = ref(false)
  const count = ref(COLLECTION_COUNT_DEFAULT)
  const collection = ref(null)
  const selectedId = ref(null)
  const busy = ref(false)
  const selected = computed(() => collection.value?.items?.find(item => item.id === selectedId.value))
  const preparing = computed(() => collection.value?.status === PLANNING)
  const readonly = computed(() => preparing.value || collection.value?.status === LAUNCHED || busy.value)
  const launchable = computed(() => collection.value?.status === 'ready' && collection.value.items.length > 0 && !busy.value)
  let baseline = ''
  let polling = false
  let disposed = false
  let requestId = ''
  let actionEpoch = 0
  let regeneratingId = null

  function install(item) {
    selectedId.value = item?.id ?? null
    if (!item) {
      plan.series.value = []
      baseline = ''
      return
    }
    plan.form.frames = totalShots(item.plan.series)
    plan.installSuggestedPlan(item.plan)
    baseline = JSON.stringify(plan.series.value)
    adoptSourceFrames(item.job_ids || [])
    if (!item.job_ids?.length) plan.view.value = 'plan'
  }

  function receive(result, replace = false) {
    if (disposed) return
    if (result && collection.value && result.request?.request_id === collection.value.request?.request_id && result.revision < collection.value.revision) return
    collection.value = result
    if (!result) return
    enabled.value = true
    if (regeneratingId !== null && result.status !== PLANNING) {
      install(result.items?.find(item => item.id === regeneratingId) || result.items?.[0])
      regeneratingId = null
    } else if (replace || !selected.value) install(result.items?.[0])
    else if (baseline === JSON.stringify(plan.series.value) && baseline !== JSON.stringify(selected.value.plan.series)) install(selected.value)
  }

  async function guard(action) {
    if (busy.value) return false
    actionEpoch++
    busy.value = true
    plan.error.value = ''
    try {
      await action()
      return true
    } catch (error) {
      plan.error.value = String(error?.message || error)
      return false
    } finally {
      busy.value = false
    }
  }

  async function restore() {
    return guard(async () => {
      const result = await api.stylistCollectionGet()
      if (!result || disposed) return
      const source = result.request?.suggest?.plan || {}
      for (const key of ['person', 'gender', 'wish', 'themes', 'aspects', 'frames']) {
        if (source[key] !== undefined) plan.form[key] = clone(source[key])
      }
      plan.form.aspects = { ...defaultAspects(), ...(source.aspects || {}) }
      const shoot = result.request?.shoot || {}
      Object.assign(plan.form, {
        appearance: shoot.appearance || '', garment: shoot.garment || '', garmentOutfit: result.request?.suggest?.garment_outfit || shoot.garment_outfit || '',
        frameSize: shoot.size || 'normal', faceSwap: !!shoot.face_swap, facePass: !!shoot.face_pass,
        seed: shoot.seed == null ? '' : String(shoot.seed), overrides: shoot.overrides || null,
        targetLocked: !!result.request?.suggest?.target,
        ...(shoot.no_lora === undefined ? {} : { useLora: !shoot.no_lora }),
      })
      if (Number.isFinite(shoot.face_restore_blend)) plan.form.faceRestoreBlend = shoot.face_restore_blend
      plan.form.planningMode = Object.entries(source.aspects || {}).some(([key, aspect]) => aspect.mode !== 'auto' && !(key === 'outfit' && source.garment && aspect.mode === 'keep')) ? 'mixed' : 'auto'
      count.value = result.count
      receive(result, true)
    })
  }

  async function poll() {
    if (disposed || polling || busy.value || !preparing.value) return
    const epoch = actionEpoch
    polling = true
    try {
      const result = await api.stylistCollectionGet()
      if (!busy.value && epoch === actionEpoch) receive(result)
    } catch (error) {
      if (!disposed && epoch === actionEpoch) plan.error.value = String(error?.message || error)
    } finally {
      polling = false
    }
  }

  async function save() {
    if (!selected.value || collection.value.status === LAUNCHED || baseline === JSON.stringify(plan.series.value)) return
    if (!(await plan.translateDirty())) throw new Error(plan.error.value)
    const edited = { ...selected.value.plan, series: clone(plan.series.value) }
    receive(await api.stylistCollectionUpdateItem(selectedId.value, collection.value.revision, edited))
    baseline = JSON.stringify(plan.series.value)
  }

  async function select(id) {
    if (id === selectedId.value) return
    return guard(async () => {
      await save()
      const item = collection.value.items.find(entry => entry.id === id)
      if (item) install(item)
    })
  }

  async function start(canFaceSwap, person, skipLora = false) {
    if (preparing.value) return
    return guard(async () => {
      const snapshot = clone(plan.form)
      if (snapshot.targetLocked && !snapshot.target) throw new Error(t('stylist.auto_need_target'))
      const value = Number(count.value)
      if (!Number.isInteger(value) || value < 1 || value > COLLECTION_COUNT_MAX || !Number.isInteger(snapshot.frames) || snapshot.frames < 1 || snapshot.frames > FRAMES_MAX) throw new Error(t('collection.invalid_count'))
      const source = snapshot.planningMode === 'auto' ? { ...snapshot, aspects: defaultAspects() } : snapshot
      const suggest = { plan: buildPlanRequest(source), target: snapshot.targetLocked ? snapshot.target : '', garment_outfit: snapshot.garmentOutfit, use_lora: !!snapshot.useLora }
      const shoot = {
        person: person || snapshot.person, appearance: snapshot.appearance,
        garment: snapshot.garment, garment_outfit: snapshot.garment ? await garmentOutfitEnglish(snapshot.garmentOutfit) : '',
        size: snapshot.frameSize, face_swap: !!canFaceSwap, face_pass: !!snapshot.facePass,
        face_restore_blend: snapshot.faceRestoreBlend, overrides: snapshot.targetLocked ? clone(snapshot.overrides) : null,
        ...(skipLora ? { no_lora: true } : {}),
      }
      const seed = parseSeedInput(snapshot.seed)
      if (seed != null) shoot.seed = seed
      requestId ||= globalThis.crypto?.randomUUID?.() || String(Date.now())
      receive(await api.stylistCollectionStart({ request_id: requestId, count: value, suggest, shoot }), true)
      requestId = ''
    })
  }

  async function pause() {
    return guard(async () => receive(await api.stylistCollectionPause()))
  }

  async function resume() {
    return guard(async () => { await save(); receive(await api.stylistCollectionResume()) })
  }

  async function remove() {
    if (readonly.value || !selected.value) return
    return guard(async () => {
      const id = selectedId.value
      await save()
      receive(await api.stylistCollectionDeleteItem(id, collection.value.revision), true)
    })
  }

  async function regenerate() {
    if (readonly.value || !selected.value) return
    return guard(async () => {
      await save()
      regeneratingId = selectedId.value
      receive(await api.stylistCollectionRegenerateItem(selectedId.value, collection.value.revision))
    })
  }

  async function setEnabled(value) {
    if (value && collection.value) return restore()
    if (value) {
      enabled.value = true
      return
    }
    if (preparing.value) return
    return guard(async () => {
      await save()
      enabled.value = false
    })
  }

  async function newCollection() {
    if (preparing.value) return
    return guard(async () => {
      await save()
      await api.stylistCollectionClear()
      collection.value = null
      selectedId.value = null
      baseline = ''
    })
  }

  async function launch() {
    if (!launchable.value) return
    return guard(async () => {
      await save()
      await api.stylistCollectionLaunch(collection.value.revision)
      receive(await api.stylistCollectionGet())
      if (selected.value?.job_ids?.length) adoptSourceFrames(selected.value.job_ids)
    })
  }

  async function dispose() {
    disposed = true
    if (enabled.value && !busy.value) await guard(save)
  }

  return { enabled, count, collection, selectedId, selected, busy, preparing, readonly, launchable, start, restore, poll, save, select, pause, resume, remove, regenerate, launch, newCollection, setEnabled, dispose }
}
