<script setup>
import { ref, computed } from 'vue'
import { useQueue } from '../composables/useQueue.js'
import { api } from '../api.js'
import { t } from '../i18n/index.js'
import { planningProgress } from '../planningProgress.js'
import PlanningProgress from './stylist/PlanningProgress.vue'
import { X, Pause, Play, AlertCircle, Loader, RotateCcw } from 'lucide-vue-next'

const {
  jobs, paused, pending, running, pausedJobs,
  currentJob, pendingCount, hasActiveJobs, hasPausedJobs, refresh,
} = useQueue()

const statusOrder = { running: 0, pending: 1, paused: 2, failed: 3 }
const hiddenStatuses = new Set(['completed', 'cancelled'])

const sortedJobs = computed(() => {
  return jobs.value.filter(j => !hiddenStatuses.has(j.status)).sort((a, b) => {
    const diff = (statusOrder[a.status] ?? 9) - (statusOrder[b.status] ?? 9)
    if (diff !== 0) return diff
    return a.id - b.id
  })
})

const confirmCancel = ref(false)
let cancelTimer = null

const typeLabelKeys = {
  txt2img: 'queue.type_txt2img',
  from_image: 'queue.type_from_image',
  batch_item: 'queue.type_batch_item',
  compound: 'queue.type_compound',
  stylist_plan: 'queue.type_stylist_plan',
  stylist_frame: 'queue.type_stylist_frame',
  retouch: 'queue.type_retouch',
  post_save: 'queue.type_post_save',
  upscale_4k: 'queue.type_upscale_4k',
}

function typeLabel(type) {
  const key = typeLabelKeys[type]
  return key ? t(key) : type
}

function jobLabel(job) {
  try {
    const label = JSON.parse(job.progress_detail || '{}').label
    if (typeof label === 'string' && label) return label
  } catch (e) {
    return typeLabel(job.type)
  }
  return typeLabel(job.type)
}

async function removeJob(id) {
  try {
    await api.removeQueueJob(id)
    await refresh()
  } catch (e) {
    console.warn('remove queue job failed', e)
  }
}

async function cancelJob(id) {
  try {
    await api.cancelQueueJob(id)
    await refresh()
  } catch (e) {
    console.warn('cancel queue job failed', e)
  }
}

async function togglePause() {
  try {
    if (paused.value) {
      await api.resumeQueue()
    } else {
      await api.pauseQueue()
    }
    paused.value = !paused.value
  } catch (e) {
    console.warn('toggle queue pause failed', e)
  }
}

async function cancelAll() {
  if (!confirmCancel.value) {
    confirmCancel.value = true
    clearTimeout(cancelTimer)
    cancelTimer = setTimeout(() => { confirmCancel.value = false }, 3000)
    return
  }
  confirmCancel.value = false
  clearTimeout(cancelTimer)
  try {
    await api.cancelQueue()
    await refresh()
  } catch (e) {
    console.warn('cancel queue failed', e)
  }
}

async function resumePausedJobs() {
  try {
    await api.resumePausedQueueJobs()
    await refresh()
  } catch (e) {
    console.warn('resume paused queue jobs failed', e)
  }
}

async function retryJob(id) {
  try {
    await api.retryQueueJob(id)
    await refresh()
  } catch (e) {
    console.warn('retry queue job failed', e)
  }
}

function formatProgress(p) {
  return Math.round(p * 100) + '%'
}

function formatTime(ts) {
  if (!ts) return ''
  return ts.replace(/^.*?(\d{2}:\d{2}).*/, '$1')
}
</script>

<template>
  <div class="queue-panel">
    <div class="queue-toolbar">
      <div class="queue-info">
        <span v-if="currentJob" class="queue-active">
          <Loader :size="12" class="spin" />
          {{ typeLabel(currentJob.type) }}
        </span>
        <span v-if="pendingCount > 0" class="queue-pending-count">
          {{ t('queue.pending_count', { count: pendingCount }) }}
        </span>
      </div>
      <div class="queue-controls">
        <button class="q-btn" :class="{ active: paused }" @click="togglePause" :title="paused ? t('queue.resume') : t('queue.pause')">
          <Pause v-if="!paused" :size="12" />
          <Play v-else :size="12" />
          {{ paused ? t('queue.resume') : t('queue.pause') }}
        </button>
        <button v-if="hasPausedJobs" class="q-btn q-btn-resume" @click="resumePausedJobs" :title="t('queue.resume_paused')">
          <RotateCcw :size="12" /> {{ t('queue.resume_paused') }}
        </button>
        <button class="q-btn q-btn-danger" :class="{ confirm: confirmCancel }" @click="cancelAll" :disabled="!hasActiveJobs" :title="t('queue.cancel_all')">
          <X :size="12" /> {{ confirmCancel ? t('queue.confirm_cancel') : t('queue.cancel_all') }}
        </button>
      </div>
    </div>

    <div class="queue-list">
      <div v-if="sortedJobs.length === 0" class="queue-empty">{{ t('queue.empty') }}</div>

      <div v-for="job in sortedJobs" :key="job.id" class="queue-item" :class="'status-' + job.status">
        <div class="qi-icon">
          <Loader v-if="job.status === 'running'" :size="14" class="spin" />
          <AlertCircle v-else-if="job.status === 'failed'" :size="14" class="text-danger" />
          <Pause v-else-if="job.status === 'paused'" :size="14" class="text-warning" />
          <div v-else class="qi-dot" :class="{ active: job.status === 'pending' }"></div>
        </div>

        <div class="qi-content">
          <div class="qi-header">
            <span class="qi-type" :title="jobLabel(job)">{{ jobLabel(job) }}</span>
            <span class="qi-time">{{ formatTime(job.created_at) }}</span>
          </div>

          <PlanningProgress :progress="planningProgress(job)" />
          <div v-if="job.type !== 'stylist_plan' && job.status === 'running' && job.progress > 0" class="qi-progress">
            <div class="qi-progress-bar">
              <div class="qi-progress-fill" :style="{ width: formatProgress(job.progress) }"></div>
            </div>
            <span class="qi-progress-text">{{ formatProgress(job.progress) }}</span>
          </div>

          <div v-if="job.status === 'failed' && job.error" class="qi-error" :title="job.error">
            {{ job.error }}
          </div>

          <div v-if="job.status === 'paused'" class="qi-paused-info">
            <span class="qi-paused-label">{{ t('queue.paused_label') }}</span>
            <span v-if="job.retry_count > 0" class="qi-retry-info">({{ job.retry_count }}/{{ job.max_retries }})</span>
          </div>

          <div v-if="job.status === 'pending' && job.retry_count > 0" class="qi-retry-badge">
            {{ t('queue.retrying') }} {{ job.retry_count }}/{{ job.max_retries }}
          </div>
        </div>

        <div class="qi-actions">
          <button v-if="job.status === 'paused'" class="qi-resume" @click="resumePausedJobs" :title="t('queue.resume_paused')">
            <RotateCcw :size="12" />
          </button>
          <button v-if="job.status === 'failed'" class="qi-retry" @click="retryJob(job.id)" :title="t('queue.retry')" :aria-label="t('queue.retry')">
            <RotateCcw :size="12" />
          </button>
          <button v-if="job.status === 'pending' || job.status === 'failed'" class="qi-remove" @click="removeJob(job.id)" :title="t('queue.remove')">
            <X :size="12" />
          </button>
          <button v-if="job.status === 'running'" class="qi-remove" @click="cancelJob(job.id)" :title="t('queue.cancel')">
            <X :size="12" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default { name: 'QueuePanel' }
</script>

<style scoped>
.queue-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.queue-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 12px;
  background: var(--surface-2);
  border-bottom: 1px solid var(--border);
  gap: 8px;
  flex-wrap: wrap;
}

.queue-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--fs-sm);
}

.queue-active {
  display: flex;
  align-items: center;
  gap: 4px;
  color: var(--accent);
  font-weight: 500;
}

.queue-pending-count {
  color: var(--text-dim);
}

.queue-controls {
  display: flex;
  gap: 4px;
  align-items: center;
}

.q-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 3px;
  color: var(--text-dim);
  cursor: pointer;
  font-size: var(--fs-xs);
  padding: 2px 8px;
  height: 24px;
  min-width: 112px;
  white-space: nowrap;
}

.q-btn:hover:not(:disabled) {
  color: var(--text);
  border-color: var(--text-dim);
}

.q-btn:disabled {
  opacity: 0.5;
  cursor: default;
}

.q-btn.active {
  background: var(--accent-bg);
  border-color: var(--accent);
  color: var(--text-bright);
}

.q-btn-danger:hover:not(:disabled) {
  color: var(--danger, #e55);
  border-color: var(--danger, #e55);
}

.q-btn.confirm {
  color: #fff;
  background: var(--danger, #e55);
  border-color: var(--danger, #e55);
}

.queue-list {
  flex: 1;
  overflow-y: auto;
  padding: 4px 0;
}

.queue-empty {
  text-align: center;
  color: var(--text-dim);
  padding: 20px;
  font-size: var(--fs-md);
}

.queue-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-bottom: 1px solid transparent;
}

.queue-item:hover {
  background: var(--surface-2);
}

.queue-item.status-running {
  background: rgba(var(--accent-rgb), 0.05);
}

.queue-item.status-paused {
  background: rgba(240, 160, 48, 0.08);
}

.qi-icon {
  flex-shrink: 0;
  width: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.qi-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-dim);
  opacity: 0.4;
}

.qi-dot.active {
  opacity: 1;
  background: var(--warning, #f0a030);
}

.text-danger { color: var(--danger, #e55); }

.qi-content {
  flex: 1;
  min-width: 0;
}

.qi-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: var(--fs-sm);
}

.qi-type {
  font-weight: 500;
  color: var(--text);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.qi-time {
  flex-shrink: 0;
  margin-left: 6px;
  color: var(--text-dim);
  font-size: var(--fs-2xs);
}

.qi-progress {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
}

.qi-progress-bar {
  flex: 1;
  height: 4px;
  background: var(--surface-2);
  border-radius: 2px;
  overflow: hidden;
}

.qi-progress-fill {
  height: 100%;
  background: var(--accent);
  border-radius: 2px;
  transition: width 0.3s ease;
}

.qi-progress-text {
  font-size: var(--fs-2xs);
  color: var(--text-dim);
  width: 32px;
  text-align: right;
}

.qi-error {
  font-size: var(--fs-xs);
  color: var(--danger, #e55);
  margin-top: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.qi-paused-info {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 2px;
  font-size: var(--fs-xs);
}

.qi-paused-label {
  color: var(--warning, #f0a030);
}

.qi-retry-info {
  color: var(--text-dim);
  font-size: var(--fs-2xs);
}

.qi-retry-badge {
  font-size: var(--fs-2xs);
  color: var(--warning, #f0a030);
  margin-top: 2px;
}

.text-warning { color: var(--warning, #f0a030); }

.qi-actions {
  flex-shrink: 0;
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.15s;
}

.queue-item:hover .qi-actions {
  opacity: 1;
}

.qi-remove {
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 3px;
  color: var(--text-dim);
  cursor: pointer;
  padding: 0;
}

.qi-remove:hover {
  color: var(--danger, #e55);
  border-color: var(--danger, #e55);
}

.qi-retry {
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 3px;
  color: var(--text-dim);
  cursor: pointer;
  padding: 0;
}

.qi-retry:hover {
  color: var(--accent);
  border-color: var(--accent);
}

.qi-resume {
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 3px;
  color: var(--warning, #f0a030);
  cursor: pointer;
  padding: 0;
}

.qi-resume:hover {
  color: var(--success);
  border-color: var(--success);
}

.q-btn-resume {
  color: var(--warning, #f0a030);
  border-color: var(--warning, #f0a030);
}

.q-btn-resume:hover {
  color: var(--success);
  border-color: var(--success);
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
