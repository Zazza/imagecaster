import { t } from './i18n/index.js'

const stages = new Set(['selecting', 'planning', 'repairing_series', 'repairing_shot', 'translating', 'validating', 'repairing_plan'])

export function planningProgress(job) {
  if (job?.type !== 'stylist_plan' || job.status !== 'running') return null
  try {
    const progress = JSON.parse(job.progress_detail || '{}').planning
    return progress && stages.has(progress.stage) ? progress : null
  } catch (error) {
    return null
  }
}

export function planningProgressText(progress) {
  if (!progress || !stages.has(progress.stage)) return ''
  const parts = []
  const counter = (current, total, key) => {
    if (!Number.isInteger(current) || current < 1) return
    parts.push(t(key, { n: current, total: Number.isInteger(total) && total >= current ? total : '…' }))
  }
  counter(progress.shoot, progress.shoot_count, 'stylist.progress_shoot')
  counter(progress.series, progress.series_count, 'stylist.progress_series')
  counter(progress.shot, progress.shot_count, 'stylist.progress_shot')
  parts.push(t('stylist.progress_' + progress.stage))
  if (Number.isInteger(progress.attempt) && progress.attempt > 0) {
    parts.push(t('stylist.progress_attempt', { n: progress.attempt, total: progress.max_attempts }))
  }
  return parts.join(' · ')
}
