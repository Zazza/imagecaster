import { vi } from 'vitest'

const actual = await vi.importActual('../../wailsjs/go/main/App.js')

export const appDefaults = {
  ListPresets: () => [],
  GetDefaultEditGarmentPrompt: () => '',
  GetSettings: () => ({}),
  ListDescriptions: () => [],
  ListPresetTypes: () => [],
  GetDefaultPromptInstructionProse: () => '',
  ListCompoundPresets: () => [],
  ListExportPresets: () => [],
  ListPostRecipes: () => [],
  AutoAdjust: () => ({ black_point: 0, white_point: 255, gamma: 1, temperature: 0 }),
  CompilePostStyle: () => ({ steps: [], adjust: {} }),
  DescribeForStyle: () => '',
  BatchSaveImage: () => '',
  EnqueueLook: () => 0,
  ApplyLookDirect: () => '',
  ListSessions: () => [],
  GetSessionItems: () => [],
  GetActiveSessionItem: () => null,
  GetLLMSetup: () => ({ needed: false, generate: [], vision: [], generate_selected: '', vision_selected: '' }),
  ListResolutions: () => [],
  ListHiresProfiles: () => [],
  GetQueue: () => [],
  GetLogEntries: () => [],
  GetModelPresets: () => ({}),
  GetServerProcessLogs: () => [],
  SyncPresets: () => ({ statuses: [], added: 0 }),
  GetSDModels: () => [],
  GetSDLoRAs: () => [],
  DiscoverServers: () => [],
  CheckServer: () => ({ state: 'ok', url: 'http://s:1', version: '2', missing: [], error: '' }),
  ListPeople: () => [],
  ListTrainingJobs: () => [],
  TrainingStatus: () => 'not_installed',
  TrainingBases: () => ['Z-Image'],
  FaceSwapStatus: () => 'not_installed',
}

export const appExportNames = Object.keys(actual).filter(name => typeof actual[name] === 'function')

const bindingsNotGeneratedYet = {
  PickFacePhotos: () => [],
  AddPersonIdentityFiles: () => null,
}

const defaults = { ...bindingsNotGeneratedYet, ...appDefaults }
const mockExportNames = [...new Set([...appExportNames, ...Object.keys(bindingsNotGeneratedYet)])]

for (const name of Object.keys(appDefaults)) {
  if (!appExportNames.includes(name)) throw new Error(`appDefaults: "${name}" is not exported by App.js`)
}

export function createAppMock(overrides = {}) {
  const mock = {}
  for (const name of mockExportNames) {
    const value = defaults[name]
    mock[name] = vi.fn(() => Promise.resolve(value ? value() : undefined))
  }
  for (const [name, fn] of Object.entries(overrides)) {
    if (!mockExportNames.includes(name)) throw new Error(`createAppMock: "${name}" is not exported by App.js`)
    mock[name] = fn
  }
  return mock
}

const shared = createAppMock()
let planningAPI
export function configurePlanningAdapter(api) { planningAPI = api }
let planningID = 0
const planningJobs = new Map()
shared.EnqueueStylistPlanning.mockImplementation(async request => {
  const id = ++planningID
  const result = (async () => {
    const api = planningAPI
    try {
      let planning
      if (request.mode === 'suggest') planning = { mode: request.mode, suggestion: await api.stylistSuggest(request.suggest) }
      else {
        const { translateCustom } = await import('../../composables/useStylistPlan.js')
        const { t } = await import('../../i18n/index.js')
        let plan
        try { plan = await translateCustom(request.plan) }
        catch (error) { throw new Error(t('stylist.custom_translate_failed', { error: String(error?.message || error) })) }
        if (request.mode === 'plan') planning = { mode: request.mode, plan: await api.stylistPlan(plan) }
        else planning = { mode: request.mode, series: await api.stylistRegenerateSeries(plan, request.index) }
      }
      return { id, status: 'completed', params: JSON.stringify(request), result: JSON.stringify({ planning }) }
    } catch (error) {
      return { id, status: 'failed', error: String(error?.message || error) }
    }
  })()
  planningJobs.set(id, result)
  return id
})
shared.GetLatestStylistPlanning.mockResolvedValue(null)
shared.ConsumeStylistPlanning.mockImplementation(async id => { planningJobs.delete(id) })
shared.GetQueueJobResult.mockImplementation(async id => planningJobs.get(id))
export default shared
