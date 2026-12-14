<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { api } from '../api.js'
import { t } from '../i18n/index.js'
import { loadPeople, people } from '../peopleStore.js'
import { trainBaseLabel, failedTrainings, personKey } from '../people.js'
import PhotoSetCard from './people/PhotoSetCard.vue'

const status = ref('')
const sets = ref([])
const source = ref('folder')
const setKey = ref('')
const withoutLora = ref('')
const faceFiles = ref([])
const busyNames = computed(() => shownJobs.value.map(j => j.name))
const MIN_SET = 10
const chosenSet = computed(() => sets.value.find(x => x.key === setKey.value) || null)
const foldKey = (k) => String(k || '').trim().replace(/\s+/g, ' ').toLowerCase()
const lorasFor = (key) => people.value.filter(p => foldKey(personKey(p)) === foldKey(key))
const available = computed(() => status.value === 'ok')
const jobs = ref([])
const folder = ref('')
const name = ref('')
const gender = ref('man')
const bases = ref([])
const basesLoaded = ref(false)
const base = ref('')
const busy = ref(false)
const hold = ref(false)
const holdIgnored = ref(false)
const error = ref('')
const renaming = ref('')
const displayName = ref('')
const naming = ref('')
const namingValue = ref('')
const knownNames = computed(() => [...new Set(people.value.map(p => (p.display_name || '').trim()).filter(Boolean))])
const renameValue = ref('')
const faceStatus = ref('')
const faceReady = computed(() => faceStatus.value === 'ok')
const identityBusy = ref('')
const installing = ref(false)
let timer = null
let installTimer = null
let closed = false

const ACTIVE = ['queued', 'running']
const SHOWN = [...ACTIVE, 'paused']
const activeJobs = computed(() => jobs.value.filter(j => ACTIVE.includes(j.status)))
const shownJobs = computed(() => jobs.value.filter(j => SHOWN.includes(j.status)))
const finishedJobs = computed(() => failedTrainings(jobs.value))
const NAME_RE = /^[A-Za-z0-9_ -]{2,32}$/
const canTrain = computed(() => available.value && (source.value === 'set' ? (chosenSet.value?.count || 0) >= MIN_SET : !!folder.value) && NAME_RE.test(name.value.trim()) && !!base.value && !busy.value)
const SERVER_CODES = ['name_taken', 'display_taken', 'invalid_request', 'not_found', 'not_running', 'not_paused', 'busy']

function errorText(e) {
  const msg = String(e)
  const code = msg.match(/\((\w+)\)\s*$/)?.[1]
  return SERVER_CODES.includes(code) ? t('people.err_' + code) : msg
}

function percent(j) {
  const s = j.progress?.steps || 0
  return s ? Math.min(100, Math.round((j.progress.step / s) * 100)) : 0
}

function notStarted(j) {
  return j.status === 'paused' && !j.started_at
}

function statusText(j) {
  if (notStarted(j)) return t('people.status_not_started')
  if (j.status === 'running' || j.status === 'paused') return t('people.status_' + j.status, { step: j.progress?.step || 0, steps: j.progress?.steps || 0 })
  return t('people.status_' + j.status)
}

async function refresh() {
  try {
    jobs.value = (await api.listTrainingJobs()) || []
  } catch (e) {
    console.error('listTrainingJobs:', e)
  }
  if (closed) return
  schedule()
  if (activeJobs.value.length === 0) await loadPeople()
}

function schedule() {
  clearTimeout(timer)
  timer = null
  if (!closed && activeJobs.value.length > 0) timer = setTimeout(refresh, 3000)
}

function pollInstall() {
  clearTimeout(installTimer)
  installTimer = null
  if (closed || !installing.value) return
  installTimer = setTimeout(async () => {
    try {
      status.value = await api.trainingStatus()
      if (status.value === 'ok') installing.value = false
    } catch (e) {
      console.error('trainingStatus poll:', e)
    }
    pollInstall()
  }, 2000)
}

async function installAitk() {
  if (installing.value) return
  error.value = ''
  installing.value = true
  try {
    await api.installServerComponent('aitk')
  } catch (e) {
    installing.value = false
    error.value = errorText(e)
    return
  }
  pollInstall()
}

async function init() {
  error.value = ''
  try {
    status.value = await api.trainingStatus()
  } catch (e) {
    status.value = 'unreachable'
  }
  try {
    faceStatus.value = await api.faceSwapStatus()
  } catch (e) {
    faceStatus.value = 'unreachable'
  }
  try {
    withoutLora.value = await api.personWithoutLoraStatus()
  } catch (e) {
    withoutLora.value = 'unreachable'
  }
  await loadBases()
  await loadPeople()
  await loadSets()
  await refresh()
}

async function loadSets() {
  try {
    sets.value = (await api.personSetSummary()) || []
  } catch (e) {
    error.value = errorText(e)
  }
  if (sets.value.length && !sets.value.some(x => x.key === setKey.value)) setKey.value = sets.value[0].key
  if (!sets.value.length) source.value = 'folder'
}

function trainFromSet(key) {
  source.value = 'set'
  setKey.value = key
  document.querySelector('[data-testid="people-train-card"]')?.scrollIntoView?.({ behavior: 'smooth' })
}

function onSetError(e) {
  error.value = errorText(e)
}

async function addIdentity(p) {
  error.value = ''
  let dir = ''
  try {
    dir = await api.pickPeopleFolder()
  } catch (e) {
    error.value = errorText(e)
    return
  }
  if (!dir) return
  identityBusy.value = p.name
  try {
    await api.addPersonIdentity(dir, p.name)
    await loadPeople()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    identityBusy.value = ''
  }
}

async function loadBases() {
  try {
    const list = await api.trainingBases()
    bases.value = Array.isArray(list) ? list : []
    basesLoaded.value = true
  } catch (e) {
    console.error('trainingBases:', e)
  }
  if (!bases.value.includes(base.value)) base.value = bases.value[0] || ''
}

async function pickFolder() {
  try {
    const dir = await api.pickPeopleFolder()
    if (dir) folder.value = dir
  } catch (e) {
    error.value = String(e)
  }
}

async function train() {
  busy.value = true
  error.value = ''
  holdIgnored.value = false
  try {
    const fromSet = source.value === 'set'
    const display = fromSet ? setKey.value : displayName.value.trim()
    const call = fromSet
      ? (replace) => api.trainPersonFromSet(setKey.value, name.value.trim(), gender.value, base.value, '', hold.value, replace)
      : (replace) => api.trainPerson(folder.value, name.value.trim(), display, gender.value, base.value, hold.value, ...(replace ? [true] : []))
    let job
    try {
      job = await call(false)
    } catch (e) {
      if (!display || !/\(display_taken\)\s*$/.test(String(e)) || !window.confirm(t('people.display_replace_confirm', { name: display }))) throw e
      job = await call(true)
    }
    holdIgnored.value = hold.value && job?.status !== 'paused'
    folder.value = ''
    name.value = ''
    displayName.value = ''
    await refresh()
  } catch (e) {
    error.value = /\(display_taken\)\s*$/.test(String(e)) ? t('people.err_display_taken') : String(e)
  } finally {
    busy.value = false
  }
}

const canCreate = computed(() => withoutLora.value === 'ok' && NAME_RE.test(name.value.trim()) && !!base.value && !busy.value)
const canPickFace = computed(() => withoutLora.value === 'ok' && available.value && faceReady.value && !busy.value)

async function pickFaceFiles() {
  try {
    const picked = await api.pickFacePhotos()
    if (picked?.length) faceFiles.value = [...picked]
  } catch (e) {
    error.value = errorText(e)
  }
}

async function createPerson() {
  busy.value = true
  error.value = ''
  const files = faceFiles.value
  try {
    const person = await api.createPerson(name.value.trim(), gender.value, base.value, source.value === 'set' ? setKey.value : displayName.value.trim())
    name.value = ''
    displayName.value = ''
    faceFiles.value = []
    let faceError = ''
    if (files.length && person?.name) {
      try {
        await api.addPersonIdentityFiles(files, person.name)
      } catch (e) {
        faceError = errorText(e)
      }
    }
    await loadPeople()
    await loadSets()
    if (faceError) error.value = t('people.create_face_failed', { error: faceError })
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}

async function cancel(j) {
  try {
    await api.cancelTraining(j.id)
    await refresh()
  } catch (e) {
    error.value = errorText(e)
  }
}

async function jobAction(call, j) {
  try {
    await call(j.id)
    await refresh()
  } catch (e) {
    error.value = errorText(e)
  }
}

function startRename(p) {
  error.value = ''
  renaming.value = p.name
  renameValue.value = p.name
}

async function saveRename() {
  const from = renaming.value
  const next = renameValue.value.trim()
  if (!next || next === from) {
    renaming.value = ''
    return
  }
  if (!NAME_RE.test(next)) {
    error.value = t('people.err_invalid_request')
    return
  }
  try {
    await api.renamePerson(from, next)
    renaming.value = ''
    await loadPeople()
  } catch (e) {
    error.value = errorText(e)
  }
}

function startNaming(p) {
  error.value = ''
  naming.value = p.name
  namingValue.value = p.display_name || ''
}

async function saveNaming() {
  const lora = naming.value
  const next = namingValue.value.trim()
  try {
    await api.setPersonDisplay(lora, next, false)
  } catch (e) {
    if (!/\(display_taken\)\s*$/.test(String(e))) {
      error.value = errorText(e)
      return
    }
    if (!window.confirm(t('people.display_replace_confirm', { name: next }))) return
    try {
      await api.setPersonDisplay(lora, next, true)
    } catch (e2) {
      error.value = errorText(e2)
      return
    }
  }
  naming.value = ''
  await loadPeople()
}

async function remove(p) {
  if (!window.confirm(t('people.delete_confirm', { name: p.name }))) return
  try {
    await api.deletePerson(p.name)
    await loadPeople()
  } catch (e) {
    error.value = errorText(e)
  }
}

onMounted(init)
onUnmounted(() => {
  closed = true
  clearTimeout(timer)
  clearTimeout(installTimer)
})
</script>

<template>
  <div>
    <div class="page-header">
      <h1 class="page-title">{{ t('app.nav_people') }}</h1>
    </div>
    <div v-if="status && status !== 'ok'" class="card people-note" data-testid="people-unavailable">
      <span data-testid="people-unavailable-text">{{ t('people.unavailable_' + status) }}</span>
      <button v-if="status === 'not_installed' && !installing" class="btn btn-sm btn-primary" data-testid="people-install-aitk" @click="installAitk">{{ t('people.install_aitk') }}</button>
      <span v-else-if="status === 'not_installed' && installing" class="text-dim" data-testid="people-installing">{{ t('people.aitk_installing') }}</span>
    </div>
    <div v-if="error" class="card people-error" data-testid="people-error">{{ error }}</div>
    <div v-if="holdIgnored" class="card people-note" data-testid="people-hold-ignored">{{ t('people.hold_ignored') }}</div>

    <div class="card">
      <div class="card-title">{{ t('people.sets_title') }}</div>
      <p class="text-dim people-hint">{{ t('people.sets_hint') }}</p>
      <div v-if="!sets.length" class="text-dim" data-testid="sets-empty">{{ t('people.sets_empty') }}</div>
      <PhotoSetCard
        v-for="s in sets" :key="s.key" :set="s" :loras="lorasFor(s.key)" :can-face="faceReady" :available="available" :busy-names="busyNames"
        @train="trainFromSet" @changed="loadSets(); loadPeople()" @started="refresh()" @error="onSetError"
      />
    </div>

    <div class="card" data-testid="people-train-card">
      <div class="card-title">{{ t('people.train_title') }}</div>
      <p class="text-dim people-hint">{{ source === 'set' ? t('people.train_hint_set') : t('people.train_hint') }}</p>
      <div class="people-form">
        <div v-if="sets.length" class="people-source">
          <button class="btn btn-sm" :class="source === 'set' ? 'btn-primary' : 'btn-secondary'" :aria-pressed="source === 'set'" data-testid="people-source-set" @click="source = 'set'">{{ t('people.source_set') }}</button>
          <button class="btn btn-sm" :class="source === 'folder' ? 'btn-primary' : 'btn-secondary'" :aria-pressed="source === 'folder'" data-testid="people-source-folder" @click="source = 'folder'">{{ t('people.source_folder') }}</button>
        </div>
        <template v-if="source === 'set'">
          <label class="form-label">{{ t('people.display') }}</label>
          <select class="form-select" v-model="setKey" data-testid="people-set-key">
            <option v-for="s in sets" :key="s.key" :value="s.key">{{ t('people.set_option', { key: s.key, n: s.count }) }}</option>
          </select>
          <div v-if="chosenSet && chosenSet.count < MIN_SET" class="form-hint" data-testid="people-set-short">{{ t('people.set_missing', { n: MIN_SET - chosenSet.count }) }}</div>
          <div class="form-hint">{{ t('people.train_full_hint') }}</div>
        </template>
        <template v-else>
          <label class="form-label">{{ t('people.folder') }}</label>
          <div class="people-row">
            <input class="form-input" type="text" :value="folder" readonly :placeholder="t('people.folder_none')" data-testid="people-folder" />
            <button class="btn btn-secondary" :disabled="!available || busy" @click="pickFolder">{{ t('people.folder_pick') }}</button>
          </div>
        </template>
        <label class="form-label">{{ t('people.name') }}</label>
        <input class="form-input" type="text" v-model="name" maxlength="32" :placeholder="t('people.name_hint')" data-testid="people-name" />
        <template v-if="source !== 'set'">
          <label class="form-label">{{ t('people.display') }}</label>
          <input class="form-input" type="text" v-model="displayName" maxlength="40" list="people-known-names" :placeholder="t('people.display_hint')" data-testid="people-display" />
        </template>
        <datalist id="people-known-names"><option v-for="n in knownNames" :key="n" :value="n" /></datalist>
        <label class="form-label">{{ t('people.gender') }}</label>
        <select class="form-select" v-model="gender" data-testid="people-gender">
          <option value="man">{{ t('people.gender_man') }}</option>
          <option value="woman">{{ t('people.gender_woman') }}</option>
          <option value="person">{{ t('people.gender_person') }}</option>
        </select>
        <label class="form-label">{{ t('people.base') }}</label>
        <select class="form-select" v-model="base" data-testid="people-base">
          <option v-for="b in bases" :key="b" :value="b">{{ trainBaseLabel(b) }}</option>
        </select>
        <div v-if="basesLoaded && !bases.length" class="form-hint" data-testid="people-no-bases">{{ t('people.no_bases') }}</div>
        <div v-else class="form-hint">{{ t('people.base_hint') }}</div>
        <label class="people-check">
          <input type="checkbox" v-model="hold" class="accent-check" data-testid="people-hold" />
          <span>{{ t('people.hold') }}</span>
        </label>
        <div>
          <button class="btn btn-primary" :disabled="!canTrain" data-testid="people-train" @click="train">{{ busy ? t('people.uploading') : t('people.train') }}</button>
        </div>
        <div class="people-create">
          <div class="people-create-row">
            <button class="btn btn-secondary" :disabled="!canCreate" data-testid="people-create" @click="createPerson">{{ t('people.create') }}</button>
            <button class="btn btn-secondary" :disabled="!canPickFace" :title="faceReady ? t('people.face_pick_hint') : t('people.identity_unavailable')" data-testid="people-face-pick" @click="pickFaceFiles">{{ t('people.face_pick') }}</button>
          </div>
          <div v-if="faceFiles.length" class="people-create-row">
            <span class="text-dim" data-testid="people-face-count">{{ t('people.face_picked', { n: faceFiles.length }) }}</span>
            <button class="btn btn-sm btn-secondary" :disabled="busy" data-testid="people-face-clear" @click="faceFiles = []">{{ t('people.face_clear') }}</button>
          </div>
          <div class="form-hint" data-testid="people-create-hint">{{ withoutLora === 'ok' ? t('people.create_hint') : t('people.create_unavailable') }}</div>
        </div>
      </div>
    </div>

    <div v-for="j in shownJobs" :key="j.id" class="card" data-testid="people-job">
      <div class="people-row people-job-head">
        <span><b>{{ j.name }}</b> — {{ statusText(j) }}</span>
        <span class="people-actions">
          <button class="btn btn-sm btn-secondary" @click="cancel(j)">{{ t('people.cancel') }}</button>
          <button v-if="j.status === 'running'" class="btn btn-sm btn-secondary" @click="jobAction(api.pauseTraining, j)">{{ t('people.pause') }}</button>
          <button v-if="j.status === 'paused'" class="btn btn-sm btn-primary" @click="jobAction(api.resumeTraining, j)">{{ notStarted(j) ? t('people.start') : t('people.resume') }}</button>
        </span>
      </div>
      <div class="people-bar"><div class="people-bar-fill" :style="{ width: percent(j) + '%' }"></div></div>
      <p class="text-dim people-hint">{{ notStarted(j) ? t('people.not_started_hint') : j.status === 'paused' ? t('people.paused_hint') : t('people.gpu_busy') }}</p>
    </div>

    <div class="card">
      <div class="card-title">{{ t('people.list_title') }}</div>
      <div v-if="people.length === 0" class="text-dim">{{ t('people.empty') }}</div>
      <div v-for="p in people" :key="p.name" class="people-item" data-testid="people-item">
        <div v-if="renaming === p.name" class="people-rename">
          <div class="people-row">
            <input class="form-input" type="text" v-model="renameValue" maxlength="32" data-testid="people-rename-input" @keyup.enter="saveRename" @keyup.esc="renaming = ''" />
            <button class="btn btn-sm btn-primary" data-testid="people-rename-save" @click="saveRename">{{ t('people.rename_save') }}</button>
            <button class="btn btn-sm btn-secondary" @click="renaming = ''">{{ t('people.rename_cancel') }}</button>
          </div>
          <p class="text-dim people-hint">{{ t('people.rename_prompt', { name: p.name }) }}</p>
        </div>
        <div v-else-if="naming === p.name" class="people-rename">
          <div class="people-row">
            <input class="form-input" type="text" v-model="namingValue" maxlength="40" list="people-known-names" data-testid="people-display-input" @keyup.enter="saveNaming" @keyup.esc="naming = ''" />
            <button class="btn btn-sm btn-primary" data-testid="people-display-save" @click="saveNaming">{{ t('people.rename_save') }}</button>
            <button class="btn btn-sm btn-secondary" @click="naming = ''">{{ t('people.rename_cancel') }}</button>
          </div>
          <p class="text-dim people-hint">{{ t('people.display_prompt', { name: p.name }) }}</p>
        </div>
        <div v-else class="people-row">
          <span><b v-if="p.display_name" data-testid="people-display-name">{{ p.display_name }}</b> <b :class="{ 'text-dim': p.display_name }">{{ p.name }}</b> <span class="text-dim">{{ trainBaseLabel(p.base || 'Z-Image') }}</span> <span class="mono text-dim">{{ p.trigger }}</span> <span class="people-badge" :class="{ 'people-badge-on': p.identity }" data-testid="people-identity">{{ p.identity ? t('people.identity_yes') : t('people.identity_no') }}</span> <span v-if="!p.lora" class="people-badge" data-testid="people-no-lora">{{ t('people.no_lora') }}</span></span>
          <span class="people-actions">
            <button class="btn btn-sm btn-secondary" :disabled="!available || !faceReady || !!identityBusy" :title="faceReady ? t('people.identity_hint') : t('people.identity_unavailable')" data-testid="people-identity-add" @click="addIdentity(p)">{{ identityBusy === p.name ? t('people.uploading') : t('people.identity_add') }}</button>
            <button class="btn btn-sm btn-secondary" data-testid="people-display-edit" @click="startNaming(p)">{{ t('people.display_edit') }}</button>
            <button class="btn btn-sm btn-secondary" @click="startRename(p)">{{ t('people.rename') }}</button>
            <button class="btn btn-sm btn-secondary" @click="remove(p)">{{ t('people.delete') }}</button>
          </span>
        </div>
      </div>
    </div>

    <div v-if="finishedJobs.length" class="card">
      <div class="card-title">{{ t('people.recent') }}</div>
      <div v-for="j in finishedJobs" :key="j.id" class="people-row">
        <span>{{ j.name }} — {{ statusText(j) }}<span v-if="j.error" class="text-dim"> ({{ j.error.message }})</span></span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.card { margin-bottom: 12px; }
.people-form { display: flex; flex-direction: column; gap: 6px; max-width: 520px; }
.people-row { display: flex; align-items: center; gap: 8px; justify-content: space-between; }
.people-row .form-input { flex: 1; }
.people-actions { display: flex; gap: 6px; }
.people-item { padding: 6px 0; border-bottom: 1px solid var(--border); }
.people-hint { margin: 4px 0 8px; font-size: 12px; }
.people-check { display: flex; align-items: center; gap: 8px; }
.people-source { display: flex; gap: 6px; }
.people-create { display: flex; flex-direction: column; gap: 6px; }
.people-create-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.people-error { color: var(--danger, #e5484d); }
.people-badge { font-size: 11px; padding: 1px 6px; border-radius: 8px; border: 1px solid var(--border); color: var(--text-dim, inherit); }
.people-badge-on { border-color: var(--accent); color: var(--accent); }
.people-bar { height: 6px; background: var(--border); border-radius: 3px; overflow: hidden; margin-top: 8px; }
.people-bar-fill { height: 100%; background: var(--accent); transition: width 0.3s ease; }
</style>
