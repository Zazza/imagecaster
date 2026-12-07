import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'

import PeoplePage from '../components/PeoplePage.vue'
import {
  PersonSetSummary, PersonSetList, PersonSetThumb, TrainPersonFromSet, RollbackPerson,
  ListPeople, TrainingStatus, FaceSwapStatus, TrainingBases, ListTrainingJobs, CreatePerson, PersonWithoutLoraStatus,
} from '../wailsjs/go/main/App.js'
import { setLocale, t } from '../i18n/index.js'
import { settle } from './helpers/index.js'

enableAutoUnmount(afterEach)

const TID = id => `[data-testid="${id}"]`

const T0 = '2026-11-10T10:00:00Z'
const BEFORE = ['2026-11-01T10:00:00Z', '2026-11-05T10:00:00Z']
const AFTER = ['2026-11-12T10:00:00Z', '2026-11-15T10:00:00Z', '2026-11-18T10:00:00Z']

function set(key, count, added = []) {
  return { key, count, front: count, half: 0, profile: 0, last_added: added[added.length - 1] || '', added }
}

function lora(over) {
  return {
    name: 'kira_z', lora: 'kira_z', base: 'Z-Image', gender: 'woman', display_name: 'Кира', steps: 2000,
    created_at: '2026-11-01T00:00:00Z', mode: 'full', rounds: 0, photos_at: T0, previous: false,
    ...over,
  }
}

let confirmSpy

beforeEach(() => {
  vi.clearAllMocks()
  vi.useRealTimers()
  setLocale('ru')
  document.body.innerHTML = ''
  TrainingStatus.mockImplementation(() => Promise.resolve('ok'))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  TrainingBases.mockImplementation(() => Promise.resolve(['Z-Image', 'SDXL']))
  ListTrainingJobs.mockImplementation(() => Promise.resolve([]))
  ListPeople.mockImplementation(() => Promise.resolve([]))
  PersonSetSummary.mockImplementation(() => Promise.resolve([]))
  PersonSetList.mockImplementation(() => Promise.resolve([]))
  PersonSetThumb.mockImplementation(() => Promise.resolve('QUJD'))
  RollbackPerson.mockImplementation(() => Promise.resolve())
  CreatePerson.mockImplementation((name, gender, base) => Promise.resolve({ name, gender, base, lora: '', identity: false }))
  PersonWithoutLoraStatus.mockImplementation(() => Promise.resolve('ok'))
  TrainPersonFromSet.mockImplementation((key, name, gender, base) => Promise.resolve({ id: 'j1', name, base, status: 'queued', progress: { step: 0, steps: 2000 } }))
  confirmSpy = vi.fn(() => true)
  window.confirm = confirmSpy
})

afterEach(() => {
  delete window.confirm
})

async function mountPeople() {
  const w = mount(PeoplePage, { attachTo: document.body })
  await settle()
  return w
}

function cardOf(w, key) {
  return w.findAll(TID('set-card')).find(c => c.text().includes(key))
}

function rowsOf(w, key) {
  const card = cardOf(w, key)
  expect(card, `set card «${key}»`).toBeTruthy()
  return card.findAll(TID('set-lora'))
}

function rowOf(w, key, base) {
  const row = rowsOf(w, key).find(r => r.text().includes(base))
  expect(row, `LoRA row ${base} in «${key}»`).toBeTruthy()
  return row
}

function norm(s) {
  return s.replace(/\s+/g, ' ').trim()
}

describe('condition 1: LoRA rows in the set card', () => {
  it('one row per LoRA of that person (display_name match, case/spaces ignored, name fallback); others excluded', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([
      lora({ name: 'kira_z', base: 'Z-Image', display_name: '  кира ' }),
      lora({ name: 'кира', base: 'SDXL', display_name: '' }),
      lora({ name: 'olya_z', base: 'Z-Image', display_name: 'Оля' }),
    ]))
    const w = await mountPeople()
    const rows = rowsOf(w, 'Кира')
    expect(rows).toHaveLength(2)
    expect(rows.some(r => r.text().includes('Z-Image'))).toBe(true)
    expect(rows.some(r => r.text().includes('SDXL'))).toBe(true)
  })

  it('no LoRAs for the person — no rows', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ display_name: 'Оля' })]))
    const w = await mountPeople()
    expect(rowsOf(w, 'Кира')).toHaveLength(0)
  })

  it('state is the same for an old quick LoRA, a continued one and a full one', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([
      lora({ name: 'kira_z', base: 'Z-Image', mode: 'quick', rounds: 0 }),
      lora({ name: 'kira_x', base: 'SDXL', mode: 'full', rounds: 3 }),
      lora({ name: 'kira_f', base: 'Flux.1', mode: '' }),
    ]))
    const w = await mountPeople()
    for (const base of ['Z-Image', 'SDXL', 'Flux.1']) {
      const state = rowOf(w, 'Кира', base).find(TID('set-lora-state'))
      expect(state.exists()).toBe(true)
      expect(norm(state.text())).toBe('обучена')
    }
  })

  it('a person without a LoRA has no LoRA row and is marked in the list', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Женя', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([
      lora({ name: 'zhenya', lora: '', display_name: 'Женя', identity: true }),
    ]))
    const w = await mountPeople()
    expect(rowsOf(w, 'Женя')).toHaveLength(0)
    const item = w.findAll(TID('people-item')).find(i => i.text().includes('zhenya'))
    expect(item.find(TID('people-no-lora')).exists()).toBe(true)
    const trained = w.findAll(TID('people-item')).find(i => i.text().includes('kira_z'))
    expect(trained).toBeUndefined()
  })

  it('new photos: counts only `added` later than photos_at', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, [...BEFORE, ...AFTER])]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ photos_at: T0 })]))
    const w = await mountPeople()
    const el = rowOf(w, 'Кира', 'Z-Image').find(TID('set-lora-new'))
    expect(norm(el.text())).toContain('новых фото: 3')
  })

  it('new photos: none later than photos_at → no «new photos» note', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, BEFORE)]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ photos_at: T0 })]))
    const w = await mountPeople()
    expect(rowOf(w, 'Кира', 'Z-Image').find(TID('set-lora-new')).exists()).toBe(false)
  })

  it('new photos: empty `added` → no note', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, [])]))
    ListPeople.mockImplementation(() => Promise.resolve([lora()]))
    const w = await mountPeople()
    expect(rowOf(w, 'Кира', 'Z-Image').find(TID('set-lora-new')).exists()).toBe(false)
  })

  it('new photos: without photos_at falls back to created_at', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, [...BEFORE, ...AFTER])]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ photos_at: '', created_at: '2026-11-03T00:00:00Z' })]))
    const w = await mountPeople()
    expect(norm(rowOf(w, 'Кира', 'Z-Image').find(TID('set-lora-new')).text())).toContain('новых фото: 4')
  })

  it('new photos are counted per LoRA (each against its own photos_at)', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, [...BEFORE, ...AFTER])]))
    ListPeople.mockImplementation(() => Promise.resolve([
      lora({ name: 'kira_z', base: 'Z-Image', photos_at: T0 }),
      lora({ name: 'kira_x', base: 'SDXL', photos_at: '2026-11-20T00:00:00Z' }),
    ]))
    const w = await mountPeople()
    expect(norm(rowOf(w, 'Кира', 'Z-Image').find(TID('set-lora-new')).text())).toContain('новых фото: 3')
    expect(rowOf(w, 'Кира', 'SDXL').find(TID('set-lora-new')).exists()).toBe(false)
  })
})

describe('«Переобучить» in the set card', () => {
  const LORA = lora({ name: 'kira_z', base: 'Z-Image', gender: 'woman' })

  it('one button: no «Дообучить», the retrain asks confirmation; OK → TrainPersonFromSet(set, lora, gender, base, "retrain", false, false)', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    const w = await mountPeople()
    const row = rowOf(w, 'Кира', 'Z-Image')
    expect(row.find(TID('set-continue')).exists()).toBe(false)
    const btn = row.find(TID('set-retrain'))
    expect(btn.exists()).toBe(true)
    expect(norm(btn.text())).toBe('Переобучить')
    expect(btn.element.disabled).toBe(false)
    await btn.trigger('click')
    await settle()
    expect(confirmSpy).toHaveBeenCalledTimes(1)
    expect(confirmSpy.mock.calls[0][0]).not.toContain('400 шагов')
    expect(TrainPersonFromSet).toHaveBeenCalledTimes(1)
    expect(TrainPersonFromSet).toHaveBeenCalledWith('Кира', 'kira_z', 'woman', 'Z-Image', 'retrain', false, false)
  })

  it('Cancel → nothing called', async () => {
    confirmSpy.mockImplementation(() => false)
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    const w = await mountPeople()
    await rowOf(w, 'Кира', 'Z-Image').find(TID('set-retrain')).trigger('click')
    await settle()
    expect(confirmSpy).toHaveBeenCalledTimes(1)
    expect(TrainPersonFromSet).not.toHaveBeenCalled()
    expect(RollbackPerson).not.toHaveBeenCalled()
  })

  it('disabled when the set has fewer than 10 photos', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 9, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    const w = await mountPeople()
    const btn = rowOf(w, 'Кира', 'Z-Image').find(TID('set-retrain'))
    expect(btn.element.disabled).toBe(true)
    await btn.trigger('click')
    await settle()
    expect(TrainPersonFromSet).not.toHaveBeenCalled()
  })

  it('enabled at exactly 10 photos', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 10, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    const w = await mountPeople()
    expect(rowOf(w, 'Кира', 'Z-Image').find(TID('set-retrain')).element.disabled).toBe(false)
  })

  it.each(['queued', 'running', 'paused'])('disabled with set-lora-busy while a job for that LoRA is %s', async status => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    ListTrainingJobs.mockImplementation(() => Promise.resolve([{ id: 'j9', name: 'kira_z', base: 'Z-Image', status, progress: { step: 10, steps: 2000 } }]))
    const w = await mountPeople()
    const row = rowOf(w, 'Кира', 'Z-Image')
    expect(row.find(TID('set-lora-busy')).exists()).toBe(true)
    expect(row.find(TID('set-retrain')).element.disabled).toBe(true)
  })

  it.each(['completed', 'failed', 'cancelled'])('a %s job for that LoRA does not block', async status => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([LORA]))
    ListTrainingJobs.mockImplementation(() => Promise.resolve([{ id: 'j9', name: 'kira_z', base: 'Z-Image', status, progress: { step: 2000, steps: 2000 } }]))
    const w = await mountPeople()
    const row = rowOf(w, 'Кира', 'Z-Image')
    expect(row.find(TID('set-lora-busy')).exists()).toBe(false)
    expect(row.find(TID('set-retrain')).element.disabled).toBe(false)
  })

  it('a running job of another LoRA blocks only that LoRA', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12, AFTER)]))
    ListPeople.mockImplementation(() => Promise.resolve([
      LORA,
      lora({ name: 'kira_x', base: 'SDXL' }),
    ]))
    ListTrainingJobs.mockImplementation(() => Promise.resolve([{ id: 'j9', name: 'kira_x', base: 'SDXL', status: 'running', progress: { step: 10, steps: 2000 } }]))
    const w = await mountPeople()
    const z = rowOf(w, 'Кира', 'Z-Image')
    expect(z.find(TID('set-lora-busy')).exists()).toBe(false)
    expect(z.find(TID('set-retrain')).element.disabled).toBe(false)
    const x = rowOf(w, 'Кира', 'SDXL')
    expect(x.find(TID('set-lora-busy')).exists()).toBe(true)
    expect(x.find(TID('set-retrain')).element.disabled).toBe(true)
  })
})

describe('condition 3: «Вернуть прошлую»', () => {
  it('hidden when previous is false', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ previous: false })]))
    const w = await mountPeople()
    expect(rowOf(w, 'Кира', 'Z-Image').find(TID('set-rollback')).exists()).toBe(false)
  })

  it('shown when previous is true; confirm OK → RollbackPerson(loraName)', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ name: 'kira_z', previous: true })]))
    const w = await mountPeople()
    const btn = rowOf(w, 'Кира', 'Z-Image').find(TID('set-rollback'))
    expect(btn.exists()).toBe(true)
    await btn.trigger('click')
    await settle()
    expect(confirmSpy).toHaveBeenCalledTimes(1)
    expect(RollbackPerson).toHaveBeenCalledTimes(1)
    expect(RollbackPerson).toHaveBeenCalledWith('kira_z')
    expect(TrainPersonFromSet).not.toHaveBeenCalled()
  })

  it('confirm Cancel → RollbackPerson not called', async () => {
    confirmSpy.mockImplementation(() => false)
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([lora({ previous: true })]))
    const w = await mountPeople()
    await rowOf(w, 'Кира', 'Z-Image').find(TID('set-rollback')).trigger('click')
    await settle()
    expect(RollbackPerson).not.toHaveBeenCalled()
  })

  it('per LoRA: shown only on the row that has previous', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([
      lora({ name: 'kira_z', base: 'Z-Image', previous: true }),
      lora({ name: 'kira_x', base: 'SDXL', previous: false }),
    ]))
    const w = await mountPeople()
    expect(rowOf(w, 'Кира', 'Z-Image').find(TID('set-rollback')).exists()).toBe(true)
    expect(rowOf(w, 'Кира', 'SDXL').find(TID('set-rollback')).exists()).toBe(false)
  })
})

describe('training from the set: one full mode', () => {
  async function openSetForm(hold = false) {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Кира', 12)]))
    const w = await mountPeople()
    await cardOf(w, 'Кира').find(TID('set-train')).trigger('click')
    await settle()
    await w.find(TID('people-name')).setValue('kira_new')
    if (hold) await w.find(TID('people-hold')).setValue(true)
    return w
  }

  it('no mode select: «Обучить» always sends the full run without a mode', async () => {
    const w = await openSetForm()
    expect(w.find(TID('people-train-mode')).exists()).toBe(false)
    expect(w.find(TID('people-mode-ignored')).exists()).toBe(false)
    await w.find(TID('people-train')).trigger('click')
    await settle()
    expect(TrainPersonFromSet).toHaveBeenCalledTimes(1)
    expect(TrainPersonFromSet).toHaveBeenCalledWith('Кира', 'kira_new', 'man', 'Z-Image', '', false, false)
  })

  it('hold checkbox is passed to TrainPersonFromSet', async () => {
    const w = await openSetForm(true)
    await w.find(TID('people-train')).trigger('click')
    await settle()
    expect(TrainPersonFromSet).toHaveBeenCalledWith('Кира', 'kira_new', 'man', 'Z-Image', '', true, false)
  })
})

describe('person without a LoRA', () => {
  it('«Добавить без LoRA» sends the name, gender, base and display name, then the list reloads', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([]))
    ListPeople.mockImplementation(() => Promise.resolve([]))
    const w = await mountPeople()
    await w.find(TID('people-name')).setValue('Zhenya')
    await w.find(TID('people-display')).setValue('Женя')
    await w.find(TID('people-gender')).setValue('man')
    await w.find(TID('people-base')).setValue('SDXL')
    const btn = w.find(TID('people-create'))
    expect(btn.element.disabled).toBe(false)
    await btn.trigger('click')
    await settle()
    expect(CreatePerson).toHaveBeenCalledTimes(1)
    expect(CreatePerson).toHaveBeenCalledWith('Zhenya', 'man', 'SDXL', 'Женя')
    expect(w.find(TID('people-name')).element.value).toBe('')
  })

  it('from a set: the set key becomes the display name', async () => {
    PersonSetSummary.mockImplementation(() => Promise.resolve([set('Женя', 12)]))
    ListPeople.mockImplementation(() => Promise.resolve([]))
    const w = await mountPeople()
    await cardOf(w, 'Женя').find(TID('set-train')).trigger('click')
    await settle()
    await w.find(TID('people-name')).setValue('zhenya')
    await w.find(TID('people-create')).trigger('click')
    await settle()
    expect(CreatePerson).toHaveBeenCalledWith('zhenya', 'man', 'Z-Image', 'Женя')
  })

  it('an old server: the button is disabled and says why', async () => {
    PersonWithoutLoraStatus.mockImplementation(() => Promise.resolve('not_installed'))
    ListPeople.mockImplementation(() => Promise.resolve([]))
    const w = await mountPeople()
    await w.find(TID('people-name')).setValue('zhenya')
    expect(w.find(TID('people-create')).element.disabled).toBe(true)
    expect(norm(w.find(TID('people-create-hint')).text())).toContain('обновите его')
  })

  it('a server error is shown', async () => {
    CreatePerson.mockImplementation(() => Promise.reject(new Error('training: name is already used (name_taken)')))
    ListPeople.mockImplementation(() => Promise.resolve([]))
    const w = await mountPeople()
    await w.find(TID('people-name')).setValue('kira_z')
    await w.find(TID('people-create')).trigger('click')
    await settle()
    expect(norm(w.find(TID('people-error')).text())).toContain(t('people.err_name_taken'))
  })
})
