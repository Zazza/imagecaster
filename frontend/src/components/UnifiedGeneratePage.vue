<script setup>
import { reactive, ref, onMounted, onUnmounted, provide } from 'vue'
import { api } from '../api.js'
import { t } from '../i18n/index.js'
import GeneratePage from './GeneratePage.vue'
import StatusMessage from './StatusMessage.vue'
import { readImageFile } from '../imageFile.js'

const props = defineProps({
  resetting: { type: Boolean, default: false },
})

const emit = defineEmits(['navigate'])

const shared = reactive({
  description: '',
  negative: '',
  selectedPresetId: null,
  selectedCompoundPresetId: null,
  genMode: 'preset',
  person: '',
  personLora: true,
  faceSwap: false,
})

provide('sharedGenState', shared)

const isDragOver = ref(false)
const dropError = ref('')

function onDragOver(e) {
  if (e.dataTransfer?.types?.includes('Files')) {
    e.preventDefault()
    isDragOver.value = true
  }
}

function onDragLeave(e) {
  if (!e.currentTarget?.contains(e.relatedTarget)) {
    isDragOver.value = false
  }
}

function onDrop(e) {
  e.preventDefault()
  isDragOver.value = false
  const files = [...(e.dataTransfer?.files || [])]
  if (!files.length) return
  const file = files.find(f => f.type?.startsWith('image/')) || files[0]
  dropError.value = ''
  readImageFile(file)
    .then(base64 => emit('navigate', { page: 'postprocess', section: 'remix', image: base64 }))
    .catch(err => { dropError.value = err.message })
}

onMounted(async () => {
  try {
    const s = await api.getSettings()
    if (s.gen_preset_id) shared.selectedPresetId = Number(s.gen_preset_id)
    if (s.gen_compound_preset_id) shared.selectedCompoundPresetId = Number(s.gen_compound_preset_id)
    if (s.gen_mode) shared.genMode = s.gen_mode
    if (s.gen_description) shared.description = s.gen_description
    if (s.gen_negative) shared.negative = s.gen_negative
    if (s.gen_person) {
      shared.person = s.gen_person
      shared.personLora = s.gen_person_lora !== 'false'
      shared.faceSwap = s.gen_face_swap === 'true'
    }
  } catch (e) {
    console.warn('UnifiedGeneratePage.onMounted:', e)
  }
})

onUnmounted(() => {
  if (props.resetting) return
  api.updateSettings({
    gen_preset_id: String(shared.selectedPresetId || ''),
    gen_compound_preset_id: String(shared.selectedCompoundPresetId || ''),
    gen_mode: shared.genMode,
    gen_description: shared.description || '',
    gen_negative: shared.negative || '',
    gen_person: shared.person || '',
    gen_person_lora: String(!!shared.personLora),
    gen_face_swap: String(!!shared.faceSwap),
  }).catch(e => console.warn('UnifiedGeneratePage.onUnmounted:', e))
})
</script>

<template>
  <div class="page-enter" @dragover="onDragOver" @dragleave="onDragLeave" @drop="onDrop">
    <div v-if="isDragOver" class="drop-zone-overlay">
      {{ t('gen.drop_postprocess') }}
    </div>
    <StatusMessage v-if="dropError" :text="dropError" @close="dropError = ''" />
    <div class="unified-tab-content">
      <GeneratePage :resetting="resetting" @navigate="emit('navigate', $event)" />
    </div>
  </div>
</template>
