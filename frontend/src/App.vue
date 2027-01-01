<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router'
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from './components/MdIcon.vue'
import MdToastContainer from './components/MdToastContainer.vue'
import { initThemeColor, applyThemeColor } from './composables/useThemeColor'
import { explorerRestartPrompt } from './composables/useExplorerRestartPrompt'
import { useNotify } from './composables/useNotify'
import GlobalSearch from './components/GlobalSearch.vue'
import { RestartExplorer, EnsureInitialRestorePoint, TakePendingWinkitFile } from '../wailsjs/go/main/App'
import { EventsOn } from '../wailsjs/runtime/runtime'

const iconMap: Record<string, string> = {
  home: 'home',
  security: 'shield',
  performance: 'bolt',
  personalization: 'palette',
  utilities: 'build',
  updates: 'system_update_alt',
  appx: 'deployed_code',
  startup: 'monitoring',
  contextMenu: 'menu',
  workflow: 'layers',
}

const router = useRouter()
const route = useRoute()
const { t: i18n } = useI18n()
const notify = useNotify()

const isDark = ref(true)

const explorerRestartPending = explorerRestartPrompt.pending
const explorerRestartError = explorerRestartPrompt.error
const restartBusy = ref(false)
const restarting = ref(false)

async function restartExplorer() {
  if (restartBusy.value) return false
  restartBusy.value = true
  restarting.value = true
  try {
    const msg = await RestartExplorer()
    if (msg) {
      explorerRestartPrompt.fail(msg)
      return false
    }
    return true
  } catch (e) {
    explorerRestartPrompt.fail(String(e))
    return false
  } finally {
    restartBusy.value = false
    restarting.value = false
  }
}

async function confirmExplorerRestart() {
  if (await restartExplorer()) {
    explorerRestartPrompt.dismiss()
  }
}

function applyTheme(dark: boolean) {
  document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light')
  applyThemeColor(dark)
}

function toggleTheme() {
  isDark.value = !isDark.value
  localStorage.setItem('winkit_theme', isDark.value ? 'dark' : 'light')
  applyTheme(isDark.value)
  initThemeColor(isDark.value)
}

onMounted(() => {
  const savedTheme = localStorage.getItem('winkit_theme')
  const mq = window.matchMedia('(prefers-color-scheme: dark)')
  if (savedTheme === 'dark' || savedTheme === 'light') {
    isDark.value = savedTheme === 'dark'
  } else {
    isDark.value = mq.matches
  }
  applyTheme(isDark.value)
  initThemeColor(isDark.value)
  mq.addEventListener('change', e => {
    if (!localStorage.getItem('winkit_theme')) {
      isDark.value = e.matches
      applyTheme(e.matches)
    }
  })

  // 首次启动时后台异步创建一个 WinKit 系统还原点（不阻塞 UI）
  EnsureInitialRestorePoint()
    .then(raw => {
      try {
        const res = JSON.parse(raw)
        if (res?.status === 'created') {
          notify.create({
            title: i18n('util.restorePointTitle'),
            description: i18n('util.restorePointAutoCreated'),
            type: 'success',
            duration: 6000,
          })
        }
      } catch {
        // ignore
      }
    })
    .catch(() => {})

  // 命令行启动传入 .winkit 文件时，自动跳转到自动化页面并执行
  TakePendingWinkitFile()
    .then((decoded: string) => {
      if (decoded) {
        sessionStorage.setItem('winkit_autorun_workflow', decoded)
        if (route.path !== '/workflow') void router.push('/workflow')
      }
    })
    .catch(() => {})

  EventsOn('winkit:run-workflow', (decoded: string) => {
    if (decoded) {
      sessionStorage.setItem('winkit_autorun_workflow', decoded)
      if (route.path !== '/workflow') void router.push('/workflow')
    }
  })
})

const navItems = computed(() => [
  { path: '/', name: 'home', label: i18n('nav.home') },
  { path: '/security', name: 'security', label: i18n('nav.security') },
  { path: '/performance', name: 'performance', label: i18n('nav.performance') },
  { path: '/personalization', name: 'personalization', label: i18n('nav.personalization') },
  { path: '/utilities', name: 'utilities', label: i18n('nav.utilities') },
  { path: '/updates', name: 'updates', label: i18n('nav.updates') },
  { path: '/appx', name: 'appx', label: i18n('nav.appx') },
  { path: '/startup', name: 'startup', label: i18n('nav.startup') },
  { path: '/context-menu', name: 'contextMenu', label: i18n('nav.contextMenu') },
  { path: '/workflow', name: 'workflow', label: i18n('nav.workflow') },
])

const activeName = computed(() => (route.name as string) || 'home')
const currentTitle = computed(() => {
  const found = navItems.value.find(item => item.name === activeName.value)
  return found ? found.label : 'WinKit'
})

function navigate(path: string) {
  if (route.path === path) return
  router.push(path).catch(() => {})
}

function wm() { (window as any).runtime?.WindowMinimise() }
function wq() { (window as any).runtime?.Quit() }

async function reExplorer() {
  await restartExplorer()
}
</script>

<template>
  <div class="md-shell">
    <MdToastContainer />
          <!-- Left Material 3 Navigation Drawer -->
          <aside class="md-drawer">
            <div class="drawer-brand" style="--wails-draggable: drag">
              <div class="brand-badge">
                <img src="./assets/logo.png" class="brand-logo" alt="WinKit" />
              </div>
              <span class="brand-title">WinKit</span>
            </div>

            <nav class="drawer-nav">
              <button
                v-for="item in navItems"
                :key="item.name"
                class="drawer-item"
                :class="{ active: activeName === item.name }"
                @click="navigate(item.path)"
              >
                <md-ripple />
                <MdIcon :name="iconMap[item.name]" :size="20" :filled="activeName === item.name" class="drawer-item-icon" />
                <span class="drawer-item-label">{{ item.label }}</span>
              </button>
            </nav>

            <div class="drawer-footer">
              <button class="drawer-action" @click="reExplorer" :title="i18n('nav.restartExplorer')">
                <md-ripple />
                <MdIcon name="refresh" :size="18" :class="{ spinning: restarting }" />
                <span>{{ i18n('nav.restartExplorer') }}</span>
              </button>
              <button class="drawer-icon-btn" @click="toggleTheme" :title="isDark ? 'Light Mode' : 'Dark Mode'">
                <md-ripple />
                <MdIcon :name="isDark ? 'light_mode' : 'dark_mode'" :size="20" />
              </button>
            </div>
          </aside>

          <!-- Right Main Workspace -->
          <div class="md-main">
            <!-- Top App Bar -->
            <header class="md-topbar" style="--wails-draggable: drag">
              <div class="topbar-left">
                <h1 class="topbar-title">{{ currentTitle }}</h1>
              </div>

              <div class="topbar-center" style="--wails-draggable: no-drag">
                <GlobalSearch />
              </div>

              <div class="topbar-right" style="--wails-draggable: no-drag">
                <button class="win-btn" @click="wm" aria-label="Minimize">
                  <MdIcon name="remove" :size="18" />
                </button>
                <button class="win-btn win-btn--close" @click="wq" aria-label="Close">
                  <MdIcon name="close" :size="18" />
                </button>
              </div>
            </header>

            <!-- Scrollable Content Canvas -->
            <main class="md-content">
              <router-view v-slot="{ Component }">
                <transition name="page" mode="out-in">
                  <component :is="Component" />
                </transition>
              </router-view>
            </main>
          </div>

          <!-- Material 3 Snackbar for Explorer Restart -->
          <Transition name="snackbar">
            <div v-if="explorerRestartPending" class="md-snackbar">
              <span class="snackbar-text" :class="{ 'snackbar-text--error': explorerRestartError }">
                {{
                  explorerRestartError
                    ? i18n('common.explorerRestartFailed', { err: String(explorerRestartError) })
                    : restarting
                      ? i18n('common.explorerRestarting')
                      : i18n('common.explorerRestartHint')
                }}
              </span>
              <div class="snackbar-actions">
                <button class="snackbar-btn snackbar-btn--primary" :disabled="restarting" @click="confirmExplorerRestart">
                  {{ i18n('common.yes') }}
                </button>
                <button class="snackbar-btn" @click="explorerRestartPrompt.dismiss()">
                  {{ i18n('common.no') }}
                </button>
              </div>
            </div>
    </Transition>
  </div>
</template>

<style scoped>
.md-shell {
  height: 100vh;
  display: flex;
  background: var(--md-sys-color-surface);
  color: var(--md-sys-color-on-surface);
  overflow: hidden;
}

/* Navigation Drawer */
.md-drawer {
  width: 248px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--md-sys-color-surface-container-low);
  border-right: 1px solid var(--md-sys-color-outline-variant);
  padding: 12px 12px 16px;
  user-select: none;
}

.drawer-brand {
  height: 52px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px;
  margin-bottom: 12px;
}

.brand-badge {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: transparent;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.brand-logo {
  width: 34px;
  height: 34px;
  object-fit: contain;
}

.brand-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 19px;
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--md-sys-color-on-surface);
}

.drawer-nav {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow-y: auto;
}

.drawer-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  height: 46px;
  padding: 0 18px;
  border: none;
  border-radius: 9999px;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  font-family: var(--md-ref-typeface-brand);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  text-align: left;
  overflow: hidden;
  transition: background-color 0.18s ease, color 0.18s ease;
}

.drawer-item:hover {
  background: var(--md-state-hover);
  color: var(--md-sys-color-on-surface);
}

.drawer-item.active {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
  font-weight: 600;
}

.drawer-item-icon {
  flex-shrink: 0;
}

.drawer-item-label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.drawer-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 12px;
  margin-top: 8px;
  border-top: 1px solid var(--md-sys-color-outline-variant);
}

.drawer-action {
  position: relative;
  flex: 1;
  height: 40px;
  padding: 0 14px;
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container);
  color: var(--md-sys-color-on-surface-variant);
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  overflow: hidden;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.drawer-action:hover {
  background: var(--md-sys-color-surface-container-high);
  color: var(--md-sys-color-on-surface);
}

.drawer-action span {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.drawer-icon-btn {
  position: relative;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container);
  color: var(--md-sys-color-on-surface-variant);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  overflow: hidden;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.drawer-icon-btn:hover {
  background: var(--md-sys-color-surface-container-high);
  color: var(--md-sys-color-primary);
}

.spinning {
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Main Workspace */
.md-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--md-sys-color-surface);
}

/* Top App Bar */
.md-topbar {
  height: 64px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px 0 32px;
  gap: 20px;
  user-select: none;
  background: var(--md-sys-color-surface);
}

.topbar-left {
  display: flex;
  align-items: center;
  min-width: 120px;
}

.topbar-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 22px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
  letter-spacing: -0.01em;
}

.topbar-center {
  flex: 1;
  max-width: 460px;
  display: flex;
  justify-content: center;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 4px;
}

.win-btn {
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 9999px;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.win-btn:hover {
  background: var(--md-state-hover);
  color: var(--md-sys-color-on-surface);
}

.win-btn--close:hover {
  background: var(--md-sys-color-error);
  color: var(--md-sys-color-on-error);
}

/* Content Area */
.md-content {
  flex: 1;
  overflow-y: auto;
  padding: 12px 32px 32px;
}

/* Material 3 Snackbar */
.md-snackbar {
  position: fixed;
  left: 50%;
  bottom: 24px;
  transform: translateX(-50%);
  z-index: 9000;
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 12px 16px 12px 22px;
  border-radius: 14px;
  background: var(--md-sys-color-inverse-surface);
  color: var(--md-sys-color-inverse-on-surface);
  box-shadow: var(--md-elevation-3);
}

.snackbar-text {
  font-size: 13.5px;
  line-height: 1.4;
}

.snackbar-text--error {
  color: var(--md-sys-color-error);
}

.snackbar-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.snackbar-btn {
  border: none;
  background: transparent;
  color: var(--md-sys-color-inverse-on-surface);
  font-family: var(--md-ref-typeface-brand);
  font-size: 13px;
  font-weight: 600;
  padding: 6px 12px;
  border-radius: 9999px;
  cursor: pointer;
  opacity: 0.85;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.snackbar-btn:hover {
  background: rgba(255, 255, 255, 0.12);
  opacity: 1;
}

.snackbar-btn--primary {
  color: var(--md-sys-color-inverse-primary);
  opacity: 1;
}

.snackbar-btn:disabled {
  opacity: 0.5;
  cursor: default;
}

.snackbar-enter-active,
.snackbar-leave-active {
  transition: opacity 0.2s ease, transform 0.22s cubic-bezier(0.2, 0, 0, 1);
}
.snackbar-enter-from,
.snackbar-leave-to {
  opacity: 0;
  transform: translate(-50%, 16px);
}
</style>
