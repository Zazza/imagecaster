<script setup>
import { computed } from 'vue'
import { useQueue } from '../../composables/useQueue.js'
import { RotateCcw, Trash2, Plus, Pause, Play } from 'lucide-vue-next'
import { locale, t } from '../../i18n/index.js'
import { planningProgress } from '../../planningProgress.js'
import PlanningProgress from './PlanningProgress.vue'
const props = defineProps({ collection: { type: Object, required: true }, selectedId: { type: Number, default: null }, busy: Boolean, readonly: Boolean, launchable: Boolean })
const { jobs, paused } = useQueue()
const progress = computed(() => props.collection.status === 'planning'
  ? planningProgress(jobs.value.find(job => job.id === props.collection.planning_job_id)) : null)
const statusKey = computed(() => {
  if (props.collection.status === 'planning') {
    const job = jobs.value.find(job => job.id === props.collection.planning_job_id && job.type === 'stylist_plan')
    if (job?.status === 'paused' || (job?.status === 'pending' && paused.value)) return 'stylist.planning_paused'
    if (job?.status === 'pending') return 'stylist.planning_pending'
  }
  return 'collection.status_' + props.collection.status
})
defineEmits(['select', 'pause', 'resume', 'remove', 'regenerate', 'launch', 'new', 'history'])
const title = item => (locale.value === 'ru' ? item.plan.concept_ru : '') || item.plan.concept || t('collection.shoot', { n: item.id })
</script>

<template>
  <section class="collection-plans" data-testid="stylist-collection">
    <div class="collection-status" role="status">
      <strong>{{ t('collection.progress', { ready: collection.items.length, count: collection.count }) }}</strong>
      <button v-if="collection.status === 'launched'" class="btn btn-secondary btn-xs" :title="t('collection.history_hint')" data-testid="collection-history" @click="$emit('history')">{{ t('collection.in_history') }}</button>
      <span v-else>{{ t(statusKey) }}</span>
    </div>
    <PlanningProgress :progress="progress" />
    <p v-if="collection.error" class="status status-error" data-testid="collection-error">{{ collection.error }}</p>
    <div class="collection-list" :title="t('collection.hint')" :aria-label="t('collection.list')" data-testid="collection-list">
      <button v-for="item in collection.items" :key="item.id" class="btn btn-sm collection-item" :class="item.id === selectedId ? 'btn-primary' : 'btn-secondary'" :disabled="busy" :aria-pressed="item.id === selectedId" :data-testid="'collection-item-' + item.id" @click="$emit('select', item.id)">{{ item.id }} · {{ title(item) }}</button>
    </div>
    <div class="collection-actions">
      <button v-if="collection.status === 'planning'" class="btn btn-secondary btn-sm btn-icon" :disabled="busy" data-testid="collection-pause" @click="$emit('pause')" :title="t('collection.pause')" :aria-label="t('collection.pause')"><Pause :size="14" /></button>
      <button v-if="['paused', 'failed'].includes(collection.status)" class="btn btn-primary btn-sm btn-icon" :disabled="busy" data-testid="collection-resume" @click="$emit('resume')" :title="t('collection.resume')" :aria-label="t('collection.resume')"><Play :size="14" /></button>
      <button class="btn btn-secondary btn-sm btn-icon" :disabled="readonly || selectedId === null" data-testid="collection-regenerate" @click="$emit('regenerate')" :title="t('collection.regenerate')" :aria-label="t('collection.regenerate')"><RotateCcw :size="14" /></button>
      <button class="btn btn-danger-quiet btn-sm btn-icon" :disabled="readonly || selectedId === null" data-testid="collection-delete" @click="$emit('remove')" :title="t('collection.remove')" :aria-label="t('collection.remove')"><Trash2 :size="14" /></button>
      <button v-if="collection.status !== 'planning'" class="btn btn-secondary btn-sm" :disabled="busy" data-testid="collection-new" @click="$emit('new')" :title="t('collection.new_hint')"><Plus :size="14" /> {{ t('collection.new') }}</button>
      <button class="btn btn-primary btn-sm" :disabled="!launchable" data-testid="collection-launch" @click="$emit('launch')">{{ t('collection.launch') }}</button>
    </div>

  </section>
</template>

<style scoped>
.collection-plans { display: flex; flex-direction: column; gap: var(--sp-2); flex: 0 0 auto; min-width: 0; padding: var(--sp-2); border: 1px solid var(--border); border-radius: var(--radius); background: var(--surface); }
.collection-plans > * { flex-shrink: 0; }
.collection-status, .collection-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-2); }
.collection-status { font-size: var(--fs-sm); }
.collection-status span { color: var(--text-dim); }
.collection-actions .btn-icon { flex: 0 0 auto; }
.collection-list { display: flex; gap: var(--sp-2); overflow-x: auto; padding: var(--sp-2) 0 var(--sp-3); }
.collection-item { flex: 0 0 auto; max-width: 18rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
p { margin: var(--sp-2) 0 0; }
</style>
