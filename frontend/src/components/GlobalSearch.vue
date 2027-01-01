<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import MdIcon from './MdIcon.vue'
import { searchIndex, type SearchEntry } from '../searchIndex'
import { useNotify } from '../composables/useNotify'
import { setThemeColor, applyThemeColor } from '../composables/useThemeColor'
import { backgroundTaskState, runBackgroundTask } from '../composables/useBackgroundTasks'
import {
  RestartExplorer,
  FlushDnsCache,
  ResetWinsock,
  ClearTempFiles,
  ClearShaderCache,
  RebuildIconCache,
  ResetWindowsUpdateCache,
  ResetStoreCache,
  AnalyzeWinSxS,
  CleanWinSxS,
  CreateRestorePoint,
  OpenSystemRestoreUI,
  OpenSystemTool,
  OpenLogDir,
} from '../../wailsjs/go/main/App'

const { t: i18n } = useI18n()
const router = useRouter()
const route = useRoute()
const notify = useNotify()

interface CommandEntry {
  kind: 'cmd'
  id: string
  cmd: string
  descKey: string
  keywords: string
  run: () => Promise<void> | void
}

type PaletteItem =
  | { kind: 'nav'; entry: SearchEntry }
  | CommandEntry

function setDarkMode(dark: boolean) {
  localStorage.setItem('winkit_theme', dark ? 'dark' : 'light')
  document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light')
  applyThemeColor(dark)
  notify.create({ title: dark ? 'Dark Theme' : 'Light Theme', duration: 2500 })
}

const commands: CommandEntry[] = [
  {
    kind: 'cmd', id: 'restart-explorer', cmd: 'restart explorer', descKey: 'cmd.restartExplorer', keywords: 'explorer shell',
    run: async () => {
      const msg = await RestartExplorer()
      notify.create({ title: 'restart explorer', description: msg || i18n('cmd.restartExplorer'), type: msg ? 'error' : 'success', duration: 3500 })
    },
  },
  {
    kind: 'cmd', id: 'flush-dns', cmd: 'flush dns', descKey: 'cmd.flushDns', keywords: 'network ipconfig cache',
    run: async () => {
      const ok = await FlushDnsCache()
      notify.create({ title: 'flush dns', description: ok ? i18n('util.flushDnsSuccess') : i18n('common.updateFailedDesc'), type: ok ? 'success' : 'error', duration: 3500 })
    },
  },
  {
    kind: 'cmd', id: 'reset-winsock', cmd: 'reset winsock', descKey: 'cmd.resetWinsock', keywords: 'network netsh',
    run: async () => {
      const ok = await ResetWinsock()
      notify.create({ title: 'reset winsock', description: ok ? i18n('util.resetWinsockSuccess') : i18n('common.updateFailedDesc'), type: ok ? 'success' : 'error', duration: 5000 })
    },
  },
  {
    kind: 'cmd', id: 'clean-temp', cmd: 'clean temp', descKey: 'cmd.cleanTemp', keywords: 'clear cache disk 临时文件',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'clear-temp-files',
        title: i18n('perf.clearTempTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => ClearTempFiles(),
      })
      if (skipped) return
      notify.create({
        title: i18n('perf.clearTempTitle'),
        description: error ? i18n('common.updateFailedDesc') : (result || ''),
        type: error ? 'error' : 'success',
        duration: 5000,
      })
    },
  },
  {
    kind: 'cmd', id: 'clean-shader', cmd: 'clean shader', descKey: 'cmd.cleanShader', keywords: 'gpu nvidia amd cache 着色器',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'clear-shader-cache',
        title: i18n('perf.clearShaderTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => ClearShaderCache(),
      })
      if (skipped) return
      notify.create({
        title: i18n('perf.shaderCache'),
        description: error ? i18n('common.updateFailedDesc') : (result || ''),
        type: error ? 'error' : 'success',
        duration: 5000,
      })
    },
  },
  {
    kind: 'cmd', id: 'rebuild-icons', cmd: 'rebuild icon cache', descKey: 'cmd.rebuildIconCache', keywords: 'thumb explorer 图标缓存',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'rebuild-icon-cache',
        title: i18n('util.rebuildIconCacheTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => RebuildIconCache(),
      })
      if (skipped) return
      const ok = !error && Boolean(result)
      notify.create({ title: i18n('util.rebuildIconCache'), description: ok ? i18n('util.rebuildIconCacheSuccess') : i18n('common.updateFailedDesc'), type: ok ? 'success' : 'error', duration: 4000 })
    },
  },
  {
    kind: 'cmd', id: 'reset-wu-cache', cmd: 'reset update cache', descKey: 'cmd.resetWuCache', keywords: 'windows update softwaredistribution 更新缓存',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'reset-wu-cache',
        title: i18n('util.resetWuCacheTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => ResetWindowsUpdateCache(),
      })
      if (skipped) return
      const ok = !error && (() => { try { return JSON.parse(result || '{}')?.ok } catch { return false } })()
      notify.create({ title: i18n('util.resetWuCache'), description: ok ? i18n('util.resetWuCacheSuccess') : i18n('common.updateFailedDesc'), type: ok ? 'success' : 'error', duration: 5000 })
    },
  },
  {
    kind: 'cmd', id: 'reset-store-cache', cmd: 'reset store cache', descKey: 'cmd.resetStoreCache', keywords: 'wsreset microsoft store 商店缓存',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'reset-store-cache',
        title: i18n('util.resetStoreCacheTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => ResetStoreCache(),
      })
      if (skipped) return
      const ok = !error && Boolean(result)
      notify.create({ title: i18n('util.resetStoreCache'), description: ok ? i18n('util.resetStoreCacheSuccess') : i18n('common.updateFailedDesc'), type: ok ? 'success' : 'error', duration: 5000 })
    },
  },
  {
    kind: 'cmd', id: 'analyze-winsxs', cmd: 'analyze winsxs', descKey: 'cmd.analyzeWinSxS', keywords: 'dism component store 分析',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'winsxs-analyze',
        conflictKeys: ['winsxs-clean'],
        title: i18n('util.winsxsAnalyzingTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => AnalyzeWinSxS(),
      })
      if (skipped) return
      try {
        const parsed = error ? { error: String(error) } : JSON.parse(result || '{}')
        backgroundTaskState.winsxsInfo = parsed
        if (parsed?.error) {
          notify.create({ title: i18n('util.winsxsAnalyzeFailed'), description: parsed.error, type: 'error', duration: 5000 })
        } else {
          notify.create({
            title: i18n('util.winsxsAnalyzeDone'),
            description: i18n('util.winsxsResult', { size: parsed.actualSize || '-', reclaimable: parsed.reclaimable || '0', rec: parsed.recommended ? i18n('util.yes') : i18n('util.no') }),
            type: 'success',
            duration: 6000,
          })
        }
      } catch {
        notify.create({ title: i18n('util.winsxsAnalyzeFailed'), type: 'error', duration: 5000 })
      }
    },
  },
  {
    kind: 'cmd', id: 'clean-winsxs', cmd: 'clean winsxs', descKey: 'cmd.cleanWinSxS', keywords: 'dism component store 清理',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'winsxs-clean',
        conflictKeys: ['winsxs-analyze'],
        title: i18n('util.winsxsCleaningTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => CleanWinSxS(),
      })
      if (skipped) return
      const ok = !error && result === 'ok'
      notify.create({ title: ok ? i18n('util.winsxsCleanDone') : i18n('util.winsxsCleanFailed'), description: ok ? '' : (error ? String(error) : (result || '')), type: ok ? 'success' : 'error', duration: 5000 })
    },
  },
  {
    kind: 'cmd', id: 'create-restore-point', cmd: 'create restore point', descKey: 'cmd.createRestorePoint', keywords: 'backup snapshot 还原点',
    run: async () => {
      const { skipped, result, error } = await runBackgroundTask({
        key: 'create-restore-point',
        title: i18n('util.restorePointCreatingTask'),
        description: i18n('common.bgTaskRunningHint'),
        run: () => CreateRestorePoint(i18n('util.restorePointDefaultName')),
      })
      if (skipped) return
      const res = !error ? (() => { try { return JSON.parse(result || '{}') } catch { return {} } })() : { ok: false, error: String(error) }
      notify.create({
        title: res?.ok ? i18n('util.restorePointCreated') : i18n('util.restorePointFailed'),
        description: res?.ok ? (res.description || i18n('util.restorePointDefaultName')) : (res?.error || i18n('common.updateFailedDesc')),
        type: res?.ok ? 'success' : 'error',
        duration: 5000,
      })
    },
  },
  {
    kind: 'cmd', id: 'open-system-restore', cmd: 'open system restore', descKey: 'cmd.openSystemRestore', keywords: 'rstrui 还原向导',
    run: () => { void OpenSystemRestoreUI() },
  },
  { kind: 'cmd', id: 'open-hosts', cmd: 'open hosts', descKey: 'cmd.openHosts', keywords: 'notepad network', run: () => { void OpenSystemTool('hosts') } },
  { kind: 'cmd', id: 'open-regedit', cmd: 'open regedit', descKey: 'cmd.openRegedit', keywords: 'registry', run: () => { void OpenSystemTool('regedit') } },
  { kind: 'cmd', id: 'open-devmgmt', cmd: 'open devmgmt', descKey: 'cmd.openDevmgmt', keywords: 'driver hardware', run: () => { void OpenSystemTool('devmgmt') } },
  { kind: 'cmd', id: 'open-services', cmd: 'open services', descKey: 'cmd.openServices', keywords: 'msc', run: () => { void OpenSystemTool('services') } },
  { kind: 'cmd', id: 'open-gpedit', cmd: 'open gpedit', descKey: 'cmd.openGpedit', keywords: 'policy', run: () => { void OpenSystemTool('gpedit') } },
  { kind: 'cmd', id: 'open-sysdm', cmd: 'open sysdm', descKey: 'cmd.openSysdm', keywords: 'env path', run: () => { void OpenSystemTool('sysdm') } },
  { kind: 'cmd', id: 'open-logs', cmd: 'open logs', descKey: 'cmd.openLogs', keywords: 'log dir', run: () => { void OpenLogDir() } },
  { kind: 'cmd', id: 'theme-dark', cmd: 'theme dark', descKey: 'cmd.themeDark', keywords: 'color mode', run: () => setDarkMode(true) },
  { kind: 'cmd', id: 'theme-light', cmd: 'theme light', descKey: 'cmd.themeLight', keywords: 'color mode', run: () => setDarkMode(false) },
  { kind: 'cmd', id: 'theme-system', cmd: 'theme system', descKey: 'cmd.themeSystem', keywords: 'color accent', run: () => { void setThemeColor('system') } },
  { kind: 'cmd', id: 'theme-blue', cmd: 'theme blue', descKey: 'cmd.themeBlue', keywords: 'color accent', run: () => { void setThemeColor('blue') } },
  { kind: 'cmd', id: 'theme-green', cmd: 'theme green', descKey: 'cmd.themeGreen', keywords: 'color accent', run: () => { void setThemeColor('green') } },
  { kind: 'cmd', id: 'theme-purple', cmd: 'theme purple', descKey: 'cmd.themePurple', keywords: 'color accent', run: () => { void setThemeColor('purple') } },
  { kind: 'cmd', id: 'theme-amber', cmd: 'theme amber', descKey: 'cmd.themeAmber', keywords: 'color accent', run: () => { void setThemeColor('amber') } },
]

const open = ref(false)
const query = ref('')
const activeIndex = ref(0)
const inputEl = ref<HTMLInputElement | null>(null)

function haystack(e: SearchEntry): string {
  return [i18n(e.label), e.desc ? i18n(e.desc) : '', i18n(e.group), i18n(e.page)]
    .join(' ')
    .toLowerCase()
}

const results = computed<PaletteItem[]>(() => {
  const raw = query.value.trim().toLowerCase()
  const cmdOnly = raw.startsWith('>')
  const q = cmdOnly ? raw.slice(1).trim() : raw

  const matchedCmds: PaletteItem[] = commands.filter(c =>
    !q || c.cmd.includes(q) || i18n(c.descKey).toLowerCase().includes(q) || c.keywords.includes(q),
  )

  if (cmdOnly) {
    return matchedCmds.slice(0, 10)
  }
  if (!q) {
    return [
      ...commands.slice(0, 4),
      ...searchIndex.slice(0, 5).map(entry => ({ kind: 'nav' as const, entry })),
    ]
  }
  const matchedNav: PaletteItem[] = searchIndex
    .filter(e => haystack(e).includes(q))
    .map(entry => ({ kind: 'nav' as const, entry }))

  return [...matchedCmds, ...matchedNav].slice(0, 10)
})

async function show() {
  open.value = true
  query.value = ''
  activeIndex.value = 0
  await nextTick()
  inputEl.value?.focus()
}

function hide() {
  open.value = false
}

function move(step: number) {
  const n = results.value.length
  if (!n) return
  activeIndex.value = (activeIndex.value + step + n) % n
}

async function select(item: PaletteItem) {
  hide()
  if (item.kind === 'cmd') {
    await item.run()
    return
  }
  const e = item.entry
  if (route.path !== e.path) await router.push(e.path)
  flashRow(i18n(e.label))
}

function flashRow(text: string) {
  const deadline = Date.now() + 2000
  const tick = () => {
    const hit = Array.from(document.querySelectorAll<HTMLElement>('.row-label'))
      .filter(el => (el.textContent || '').trim().startsWith(text))
      .find(el => !el.closest('.page-leave-active, .page-leave-to'))
    if (hit) {
      hit.scrollIntoView({ block: 'center', behavior: 'smooth' })
      hit.classList.add('search-hit')
      setTimeout(() => hit.classList.remove('search-hit'), 1800)
      return
    }
    if (Date.now() < deadline) requestAnimationFrame(tick)
  }
  requestAnimationFrame(tick)
}

function onKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    open.value ? hide() : show()
    return
  }
  if (!open.value) return
  if (e.key === 'Escape') { e.preventDefault(); hide() }
  else if (e.key === 'ArrowDown') { e.preventDefault(); move(1) }
  else if (e.key === 'ArrowUp') { e.preventDefault(); move(-1) }
  else if (e.key === 'Enter') {
    e.preventDefault()
    const hit = results.value[activeIndex.value]
    if (hit) select(hit)
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <button class="md-search-pill" @click="show">
    <md-ripple />
    <MdIcon name="search" :size="18" class="pill-icon" />
    <span class="pill-placeholder">{{ i18n('common.searchPlaceholder') }}</span>
    <kbd class="pill-kbd">Ctrl K</kbd>
  </button>

  <Teleport to="body">
    <Transition name="gs">
      <div v-if="open" class="gs-mask" @click.self="hide">
        <div class="gs-panel">
          <div class="gs-input-wrap">
            <MdIcon name="search" :size="20" class="gs-input-icon" />
            <input
              ref="inputEl"
              v-model="query"
              class="gs-input"
              :placeholder="i18n('common.searchPlaceholder')"
              @input="activeIndex = 0"
            />
          </div>
          <div v-if="results.length" class="gs-list">
            <button
              v-for="(r, i) in results"
              :key="r.kind === 'cmd' ? r.id : r.entry.path + r.entry.label"
              class="gs-item"
              :class="{ 'gs-item--active': i === activeIndex }"
              @click="select(r)"
              @mouseenter="activeIndex = i"
            >
              <template v-if="r.kind === 'cmd'">
                <span class="gs-cmd-wrap">
                  <span class="gs-cmd-badge">CMD</span>
                  <span class="gs-label gs-cmd-text">{{ r.cmd }}</span>
                </span>
                <span class="gs-meta">{{ i18n(r.descKey) }}</span>
              </template>
              <template v-else>
                <span class="gs-label">{{ i18n(r.entry.label) }}</span>
                <span class="gs-meta">{{ i18n(r.entry.page) }} · {{ i18n(r.entry.group) }}</span>
              </template>
            </button>
          </div>
          <div v-else class="gs-empty">{{ i18n('common.searchEmpty') }}</div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.md-search-pill {
  position: relative;
  width: 100%;
  height: 40px;
  padding: 0 12px 0 16px;
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container-low);
  color: var(--md-sys-color-on-surface-variant);
  font-family: inherit;
  font-size: 13.5px;
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  overflow: hidden;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.md-search-pill:hover {
  background: var(--md-sys-color-surface-container-high);
  border-color: var(--md-sys-color-outline);
}

.pill-icon {
  flex-shrink: 0;
  color: var(--md-sys-color-on-surface-variant);
}

.gs-cmd-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.gs-cmd-badge {
  font-size: 10px;
  font-weight: 700;
  padding: 2px 6px;
  border-radius: 6px;
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
  letter-spacing: 0.04em;
}

.gs-cmd-text {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.pill-placeholder {
  flex: 1;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.pill-kbd {
  flex-shrink: 0;
  font-family: inherit;
  font-size: 11px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container);
  border: 1px solid var(--md-sys-color-outline-variant);
  color: var(--md-sys-color-on-surface-variant);
}

.gs-mask {
  position: fixed;
  inset: 0;
  z-index: 9500;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(6px);
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding-top: 12vh;
}

.gs-panel {
  width: 580px;
  max-width: calc(100vw - 48px);
  background: var(--md-sys-color-surface-container-high);
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 28px;
  box-shadow: var(--md-elevation-3);
  overflow: hidden;
}

.gs-input-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 20px;
  border-bottom: 1px solid var(--md-sys-color-outline-variant);
}

.gs-input-icon {
  color: var(--md-sys-color-primary);
  flex-shrink: 0;
}

.gs-input {
  width: 100%;
  box-sizing: border-box;
  padding: 16px 0;
  font-size: 15px;
  font-family: inherit;
  color: var(--md-sys-color-on-surface);
  background: transparent;
  border: none;
  outline: none;
}

.gs-input::placeholder {
  color: var(--md-sys-color-on-surface-variant);
}

.gs-list {
  max-height: 340px;
  overflow-y: auto;
  padding: 8px;
}

.gs-item {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 16px;
  border: none;
  border-radius: 14px;
  cursor: pointer;
  background: transparent;
  color: var(--md-sys-color-on-surface);
  font-family: inherit;
  font-size: 14px;
  text-align: left;
  transition: background-color 0.12s ease;
}

.gs-item--active {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
}

.gs-label {
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.gs-meta {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--md-sys-color-on-surface-variant);
}

.gs-item--active .gs-meta {
  color: var(--md-sys-color-on-primary-container);
  opacity: 0.8;
}

.gs-empty {
  padding: 24px;
  font-size: 14px;
  color: var(--md-sys-color-on-surface-variant);
  text-align: center;
}

.gs-enter-active,
.gs-leave-active {
  transition: opacity 0.18s ease;
}
.gs-enter-active .gs-panel,
.gs-leave-active .gs-panel {
  transition: transform 0.2s cubic-bezier(0.2, 0, 0, 1), opacity 0.18s ease;
}
.gs-enter-from,
.gs-leave-to {
  opacity: 0;
}
.gs-enter-from .gs-panel,
.gs-leave-to .gs-panel {
  transform: translateY(-12px) scale(0.97);
  opacity: 0;
}
</style>
