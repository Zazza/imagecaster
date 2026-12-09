import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, enableAutoUnmount } from '@vue/test-utils'

import PeoplePage from '../components/PeoplePage.vue'
import {
  CreatePerson, PersonWithoutLoraStatus, PickFacePhotos, AddPersonIdentityFiles,
  ListPeople, TrainingStatus, FaceSwapStatus, TrainingBases, ListTrainingJobs, PersonSetSummary,
} from '../wailsjs/go/main/App.js'
import { setLocale, t } from '../i18n/index.js'
import { ru } from '../i18n/ru.js'
import { en } from '../i18n/en.js'
import { settle } from './helpers/index.js'

enableAutoUnmount(afterEach)

const TID = id => `[data-testid="${id}"]`
const PHOTOS = ['/photos/test_woman/1.jpg', '/photos/test_woman/2.png', '/photos/test_woman/3.jpg']
const CARD = { name: 'test_woman', gender: 'man', base: 'Z-Image', lora: '', identity: false }
const FACE_ERROR = 'на фото мало чётко видных лиц: нужно хотя бы несколько фото, где лицо крупно и смотрит в камеру'

function norm(s) {
  return s.replace(/\s+/g, ' ').trim()
}

function order(mock) {
  return mock.mock.invocationCallOrder[0]
}

beforeEach(() => {
  vi.clearAllMocks()
  setLocale('ru')
  TrainingStatus.mockImplementation(() => Promise.resolve('ok'))
  FaceSwapStatus.mockImplementation(() => Promise.resolve('ok'))
  PersonWithoutLoraStatus.mockImplementation(() => Promise.resolve('ok'))
  TrainingBases.mockImplementation(() => Promise.resolve(['Z-Image']))
  ListTrainingJobs.mockImplementation(() => Promise.resolve([]))
  ListPeople.mockImplementation(() => Promise.resolve([]))
  PersonSetSummary.mockImplementation(() => Promise.resolve([]))
  PickFacePhotos.mockImplementation(() => Promise.resolve([]))
  CreatePerson.mockImplementation(() => Promise.resolve({ ...CARD }))
})

async function mountPeople() {
  const w = mount(PeoplePage, { attachTo: document.body })
  await settle()
  return w
}

async function fillName(w, name = 'Test Woman') {
  await w.find(TID('people-name')).setValue(name)
  await w.find(TID('people-display')).setValue('Женя')
  await w.find(TID('people-gender')).setValue('man')
}

async function pickPhotos(w, photos) {
  PickFacePhotos.mockImplementation(() => Promise.resolve(photos))
  await w.find(TID('people-face-pick')).trigger('click')
  await settle()
}

describe('person without a LoRA: face photos in the same form', () => {
  it('with photos: createPerson first, then addPersonIdentityFiles with the technical name from the answer', async () => {
    AddPersonIdentityFiles.mockImplementation(() => Promise.resolve({ ...CARD, identity: true }))
    const w = await mountPeople()
    await pickPhotos(w, PHOTOS)
    expect(norm(w.find(TID('people-face-count')).text())).toBe(t('people.face_picked', { n: PHOTOS.length }))
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()

    expect(CreatePerson).toHaveBeenCalledTimes(1)
    expect(CreatePerson).toHaveBeenCalledWith('Test Woman', 'man', 'Z-Image', 'Женя')
    expect(AddPersonIdentityFiles).toHaveBeenCalledTimes(1)
    expect(AddPersonIdentityFiles).toHaveBeenCalledWith(PHOTOS, 'test_woman')
    expect(order(AddPersonIdentityFiles)).toBeGreaterThan(order(CreatePerson))
    expect(ListPeople).toHaveBeenCalled()
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
    expect(w.find(TID('people-name')).element.value).toBe('')
    expect(w.find(TID('people-error')).exists()).toBe(false)
  })

  it('without photos: only createPerson', async () => {
    const w = await mountPeople()
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()

    expect(CreatePerson).toHaveBeenCalledTimes(1)
    expect(AddPersonIdentityFiles).not.toHaveBeenCalled()
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
  })

  it('a cancelled photo dialog changes nothing', async () => {
    const w = await mountPeople()
    await pickPhotos(w, [])
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
    expect(PickFacePhotos).toHaveBeenCalledTimes(1)
  })

  it('picked photos can be reset before sending', async () => {
    const w = await mountPeople()
    await pickPhotos(w, PHOTOS)
    await w.find(TID('people-face-clear')).trigger('click')
    await settle()
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()
    expect(AddPersonIdentityFiles).not.toHaveBeenCalled()
  })

  it('the face is not added: the error says so, the person stays in the list, the photos are reset', async () => {
    AddPersonIdentityFiles.mockImplementation(() => Promise.reject(new Error(FACE_ERROR)))
    ListPeople.mockImplementation(() => Promise.resolve([{ ...CARD, display_name: 'Женя' }]))
    const w = await mountPeople()
    await pickPhotos(w, PHOTOS)
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()

    const err = w.find(TID('people-error'))
    expect(err.exists()).toBe(true)
    const prefix = t('people.create_face_failed', { error: '' })
    expect(norm(err.text()).startsWith(prefix)).toBe(true)
    expect(norm(err.text())).toContain(FACE_ERROR)
    const item = w.findAll(TID('people-item')).find(i => i.text().includes('test_woman'))
    expect(item, 'the created person is in the list').toBeTruthy()
    expect(w.find(TID('people-face-count')).exists()).toBe(false)
    expect(w.find(TID('people-name')).element.value).toBe('')
    expect(w.find(TID('people-face-pick')).element.disabled).toBe(false, 'the form is not left busy')
  })

  it('a server code in the face error is translated', async () => {
    AddPersonIdentityFiles.mockImplementation(() => Promise.reject(new Error('training: server is busy (busy)')))
    const w = await mountPeople()
    await pickPhotos(w, PHOTOS)
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()

    expect(norm(w.find(TID('people-error')).text())).toBe(t('people.create_face_failed', { error: t('people.err_busy') }))
  })

  it('a failed createPerson keeps the picked photos for a retry', async () => {
    CreatePerson.mockImplementation(() => Promise.reject(new Error('training: name is already used (name_taken)')))
    const w = await mountPeople()
    await pickPhotos(w, PHOTOS)
    await fillName(w)
    await w.find(TID('people-create')).trigger('click')
    await settle()

    expect(AddPersonIdentityFiles).not.toHaveBeenCalled()
    expect(norm(w.find(TID('people-error')).text())).toContain(t('people.err_name_taken'))
    expect(w.find(TID('people-face-count')).exists()).toBe(true)
  })

  it.each([
    ['face swap', () => FaceSwapStatus.mockImplementation(() => Promise.resolve('not_installed'))],
    ['the person without a LoRA', () => PersonWithoutLoraStatus.mockImplementation(() => Promise.resolve('not_installed'))],
    ['training', () => TrainingStatus.mockImplementation(() => Promise.resolve('not_installed'))],
  ])('photo picking needs %s on the server', async (_name, arrange) => {
    arrange()
    const w = await mountPeople()
    expect(w.find(TID('people-face-pick')).element.disabled).toBe(true)
    await w.find(TID('people-face-pick')).trigger('click')
    expect(PickFacePhotos).not.toHaveBeenCalled()
  })
})

describe('people i18n: face photos in the create form', () => {
  it.each(['people.face_pick', 'people.face_pick_hint', 'people.face_picked', 'people.face_clear', 'people.create_face_failed'])('%s exists in ru and en', (key) => {
    expect(typeof ru[key], `ru ${key}`).toBe('string')
    expect(ru[key].trim()).not.toBe('')
    expect(typeof en[key], `en ${key}`).toBe('string')
    expect(en[key].trim()).not.toBe('')
  })

  it('the create hint says the photos can be chosen right away', () => {
    expect(ru['people.create_hint']).toContain(ru['people.face_pick'].replace(/…$/, ''))
    expect(en['people.create_hint']).toContain(en['people.face_pick'].replace(/…$/, ''))
  })
})
