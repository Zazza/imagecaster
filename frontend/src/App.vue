<script setup>
import TitleBar from './components/TitleBar.vue'
import { ref, computed, watch, onMounted, onUnmounted, nextTick, provide } from 'vue'
import { WindowSetSystemDefaultTheme } from './wailsjs/runtime/runtime'
import { Sparkles, Sliders, SlidersHorizontal, Settings, Package, Images, RotateCcw, FolderOpen, Sun, Moon, ChevronsLeft, ChevronsRight, UserRound } from 'lucide-vue-next'
import { api } from './api.js'
import { t, setLocale, locale } from './i18n/index.js'
import UnifiedPresetsPage from './components/UnifiedPresetsPage.vue'
import UnifiedGeneratePage from './components/UnifiedGeneratePage.vue'
import PostProcessPage from './components/PostProcessPage.vue'
import SettingsPage from './components/SettingsPage.vue'
import CatalogPage from './components/CatalogPage.vue'
import PeoplePage from './components/PeoplePage.vue'
import StylistPage from './components/StylistPage.vue'
import { Shirt } from 'lucide-vue-next'
import GalleryPage from './components/GalleryPage.vue'
import AppFooter from './components/AppFooter.vue'
import FileBrowserPage from './components/FileBrowserPage.vue'
import WelcomeModal from './components/WelcomeModal.vue'
import ServerCheckModal from './components/ServerCheckModal.vue'
import LLMSetupModal from './components/LLMSetupModal.vue'
import { serverState, checkServer } from './serverState.js'
import { WELCOME_KEY, welcomeClosed, isFreshInstall, startupTab } from './welcome.js'
import { RELEASE_NOTES } from './releaseNotes.js'
import { loadDefaultPlan } from './modelDownloads.js'

const page = ref('generate')
const APP_VERSION = RELEASE_NOTES[0]?.version || ''
const welcome = ref(null)
const showServerCheck = ref(false)
const llmSetup = ref(null)

async function checkLLMSetup() {
  try {
    const setup = await api.getLLMSetup()
    if (setup?.needed) llmSetup.value = setup
  } catch (e) {
    console.warn('getLLMSetup', e)
  }
}

async function startup() {
  if (await checkServer() === 'ok') {
    await initWelcome()
    checkLLMSetup()
    return
  }
  showServerCheck.value = true
}

async function onServerReady() {
  showServerCheck.value = false
  await initWelcome()
  checkLLMSetup()
}

function onServerCheckClose() {
  showServerCheck.value = false
  serverState.dismissed = true
  initWelcome()
}

function readWelcome() {
  try { return JSON.parse(localStorage.getItem(WELCOME_KEY) || 'null') } catch (e) { console.warn('App.readWelcome:', e); return null }
}

function closeWelcome(dontShow) {
  try {
    localStorage.setItem(WELCOME_KEY, JSON.stringify(welcomeClosed(readWelcome(), APP_VERSION, dontShow)))
  } catch (e) {
    console.warn('welcome state not saved', e)
  }
  welcome.value = null
}

function welcomeToSettings(dontShow) {
  closeWelcome(dontShow)
  onNavigate({ page: 'settings', tab: 'connection' })
}

async function checkFreshInstall() {
  try {
    const models = await api.getServerModels('sd')
    if ((models || []).length !== 0) return false
  } catch (e) {
    console.warn('App.checkFreshInstall:', e)
    return false
  }
  return isFreshInstall(await loadDefaultPlan(), 0)
}

async function initWelcome() {
  const state = readWelcome()
  const tab = startupTab(state, APP_VERSION, false)
  if (tab) {
    welcome.value = tab
    return
  }
  if (await checkFreshInstall()) welcome.value = startupTab(state, APP_VERSION, true)
}
const resetKey = ref(0)
const confirmReset = ref(false)
const resetting = ref(false)
const isResetting = ref(false)
let resetTimer = null

const settingsTab = ref('')
const settingsKey = ref(0)
const postprocessSection = ref('')
const initialImage = ref('')
const theme = ref('dark')
const SIDEBAR_KEY = 'imagecaster_sidebar'
const sidebarCollapsed = ref((() => { try { return localStorage.getItem(SIDEBAR_KEY) === '1' } catch (e) { console.warn('sidebar state', e); return false } })())
function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
  try { localStorage.setItem(SIDEBAR_KEY, sidebarCollapsed.value ? '1' : '0') } catch (e) { console.warn('sidebar state', e) }
}

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  document.documentElement.setAttribute('data-theme', theme.value)
  api.updateSettings({ theme: theme.value }).catch(e => console.warn('App.toggleTheme:', e))
}

async function resetAll() {
  if (resetting.value) return
  if (!confirmReset.value) {
    confirmReset.value = true
    resetTimer = setTimeout(() => { confirmReset.value = false }, 3000)
    return
  }
  clearTimeout(resetTimer)
  confirmReset.value = false
  resetting.value = true
  isResetting.value = true
  try {
    await api.updateSettings({
      gen_preset_id: '',
      gen_type_id: '',
      gen_description: '',
      gen_negative: '',
      gen_extra_prompt: '',
      gen_extra_negative: '',
      gen_mode: 'preset',
      gen_compound_preset_id: '',
      gen_resolution_id: '',
      gen_hires_profile_id: '',
      gen_count: '',
      gen_person: '',
      gen_person_lora: 'true',
      gen_face_swap: 'false',
      fi_preset_id: '',
      fi_compound_preset_id: '',
      fi_gen_mode: 'preset',
      fi_denoising: '0.5',
      fi_extra_negative: '',
      object_op: 'remove',
      object_brush: '',
      fi_quality_mode: 'false',
      fi_preserve_identity: 'true',
      fi_count: '',
      fi_hires_profile_id: '',
      edit_instruction: '',
      edit_quality_mode: 'false',
      edit_resolution_id: '',
      edit_style_preset_id: '',
      edit_style_tags: 'false',
      edit_look_mode: 'effects',
      test_prompt: '',
      test_negative: '',
      test_mode: 'preset',
      test_sampler: '',
      test_schedule_type: '',
      test_steps: '',
      test_cfg_scale: '',
      test_width: '',
      test_height: '',
      test_resolution_id: '',
      test_hires_profile_id: '',
    })
    resetKey.value++
    await nextTick()
  } catch (e) {
    console.error('Reset failed:', e)
  } finally {
    isResetting.value = false
    resetting.value = false
  }
}

provide('navigate', target => onNavigate(target))

function onNavigate(target) {
  if (target.page === 'settings' && target.tab) {
    settingsTab.value = target.tab
  } else if (target.page === 'postprocess') {
    if (target.section) postprocessSection.value = target.section
    if (target.image) initialImage.value = target.image
  }
  page.value = target.page
  if (target.page === 'settings') {
    setTimeout(() => { settingsTab.value = '' }, 100)
  } else if (target.page === 'postprocess') {
    setTimeout(() => { postprocessSection.value = '' }, 100)
  }
}

const currentPage = computed(() => {
  switch (page.value) {
    case 'generate': return UnifiedGeneratePage
    case 'postprocess': return PostProcessPage
    case 'presets': return UnifiedPresetsPage
    case 'settings': return SettingsPage
    case 'browser': return FileBrowserPage
    default: return UnifiedGeneratePage
  }
})

watch(locale, (l) => {
  Promise.resolve(api.updateSettings({ ui_locale: l })).catch((e) => console.warn('save ui_locale:', e))
}, { immediate: true })

onMounted(async () => {
  WindowSetSystemDefaultTheme()
  try {
    const s = await api.getSettings()
    if (s?.theme) {
      theme.value = s.theme
      document.documentElement.setAttribute('data-theme', s.theme)
    }
  } catch (e) {
    console.warn('App.onMounted:', e)
  }
  startup()
  window.addEventListener('beforeunload', () => {
    api.saveWindowLayout(0).catch(e => console.warn('App.onMounted:', e))
  })
})

onUnmounted(() => {
  clearTimeout(resetTimer)
})
</script>

<template>
  <div class="app">
    <TitleBar />
    <div class="app-body">
    <aside class="sidebar" :class="{ collapsed: sidebarCollapsed }">
      <div class="sidebar-logo" :title="t('welcome.tab_about')" @click="welcome = 'about'">
        <img src="./assets/logo.png" alt="logo" class="logo-img" /> <span class="sidebar-label">{{ t('app.title') }}</span>
      </div>
      <nav class="sidebar-nav">
        <a class="sidebar-link" :class="{ active: page === 'generate' }" @click="page = 'generate'" :title="t('app.nav_generate')">
          <Sparkles :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_generate') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'stylist' }" @click="page = 'stylist'" :title="t('app.nav_stylist')" data-testid="nav-stylist">
          <Shirt :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_stylist') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'postprocess' }" @click="page = 'postprocess'" :title="t('app.nav_postprocess')">
          <SlidersHorizontal :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_postprocess') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'gallery' }" @click="page = 'gallery'" :title="t('app.nav_gallery')">
          <Images :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_gallery') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'browser' }" @click="page = 'browser'" :title="t('app.nav_my_images')">
          <FolderOpen :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_my_images') }}</span>
        </a>
        <div class="sidebar-divider"></div>
        <a class="sidebar-link" :class="{ active: page === 'presets' }" @click="page = 'presets'" :title="t('app.nav_styles')">
          <Sliders :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_styles') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'catalog' }" @click="page = 'catalog'" :title="t('app.nav_catalog')">
          <Package :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_catalog') }}</span>
        </a>
        <a class="sidebar-link" :class="{ active: page === 'people' }" @click="page = 'people'" :title="t('app.nav_people')" data-testid="nav-people">
          <UserRound :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_people') }}</span>
        </a>
        <div class="sidebar-divider"></div>
        <a class="sidebar-link" :class="{ active: page === 'settings' }" @click="page = 'settings'" :title="t('app.nav_settings')">
          <Settings :size="16" class="icon" /> <span class="sidebar-label">{{ t('app.nav_settings') }}</span>
        </a>
      </nav>
      <div class="sidebar-footer">
        <button class="sidebar-theme-btn sidebar-collapse-btn" :title="sidebarCollapsed ? t('app.sidebar_expand') : t('app.sidebar_collapse')" :aria-label="sidebarCollapsed ? t('app.sidebar_expand') : t('app.sidebar_collapse')" @click="toggleSidebar">
          <ChevronsRight v-if="sidebarCollapsed" :size="14" class="icon" />
          <ChevronsLeft v-else :size="14" class="icon" />
        </button>
        <button class="sidebar-theme-btn" @click="toggleTheme" :title="theme === 'dark' ? t('app.theme_light') : t('app.theme_dark')">
          <Sun v-if="theme === 'dark'" :size="14" class="icon" />
          <Moon v-else :size="14" class="icon" />
        </button>
        <button class="sidebar-theme-btn" @click="setLocale(locale === 'ru' ? 'en' : 'ru')" :title="locale === 'ru' ? 'English' : 'Русский'">
          {{ locale === 'ru' ? 'EN' : 'RU' }}
        </button>
        <button class="sidebar-reset-btn" :class="{ confirm: confirmReset }" :title="confirmReset ? t('app.confirm') : t('app.reset_all')" @click="resetAll">
          <RotateCcw :size="14" class="icon" /> <span class="sidebar-label">{{ confirmReset ? t('app.confirm') : t('app.reset_all') }}</span>
        </button>
      </div>
    </aside>
    <div class="app-col">
    <div v-if="serverState.state && serverState.state !== 'ok' && !showServerCheck" class="server-banner">
      <span>{{ serverState.state === 'outdated' ? t({ old_version: 'server.banner_outdated' }[serverState.reason] || 'server.banner_incompatible') : t('server.banner_offline') }}</span>
      <button class="btn btn-secondary btn-sm" @click="showServerCheck = true">{{ t('server.banner_fix') }}</button>
    </div>
    <main class="main">
      <SettingsPage :key="settingsKey" v-show="page === 'settings'" :active="page === 'settings'" :initial-tab="settingsTab" @navigate="onNavigate" />
      <CatalogPage v-show="page === 'catalog'" :active="page === 'catalog'" />
      <PeoplePage v-if="page === 'people'" />
      <template v-if="page !== 'settings' && page !== 'catalog' && page !== 'people'">
        <UnifiedGeneratePage v-if="page === 'generate'" :key="resetKey" :resetting="isResetting" @navigate="onNavigate" />
        <StylistPage v-else-if="page === 'stylist'" @navigate="onNavigate" />
        <PostProcessPage v-else-if="page === 'postprocess'" :initial-section="postprocessSection" :initial-image="initialImage" @clear-initial-image="initialImage = ''" />
        <FileBrowserPage v-else-if="page === 'browser'" @navigate="onNavigate" />
        <GalleryPage v-else-if="page === 'gallery'" @navigate="onNavigate" />
        <component v-else :is="currentPage" />
      </template>
    </main>
    <AppFooter @navigate="onNavigate" />
    </div>
    </div>
    <ServerCheckModal v-if="showServerCheck" @ready="onServerReady" @close="onServerCheckClose" />
    <WelcomeModal v-if="welcome && !showServerCheck" :tab="welcome" @close="closeWelcome" @settings="welcomeToSettings" />
    <LLMSetupModal v-if="llmSetup && !welcome && !showServerCheck" :setup="llmSetup" @close="llmSetup = null; settingsKey++" />
  </div>
</template>
