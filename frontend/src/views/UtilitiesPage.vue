<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from '../components/MdModal.vue'
import MdIcon from '../components/MdIcon.vue'
import HostsModal from '../components/HostsModal.vue'
import BsodModal from '../components/BsodModal.vue'
import {
  GetHibernateStatus, EnableHibernate, DisableHibernate,
  GetFastStartupStatus, EnableFastStartup, DisableFastStartup,
  GetPhotoViewerStatus, EnablePhotoViewer, DisablePhotoViewer,
  UninstallEdge, InstallEdge, GetWebView2Version, InstallWebView2,
  GetSafeBootMode, SetSafeBoot, RebootSystem, RebootToBios,
  FlushDnsCache, ResetWinsock, OpenSystemTool, RebuildIconCache,
  GetUtcTimeStatus, SetUtcTime,
  AnalyzeWinSxS, CleanWinSxS,
  ListRestorePoints, CreateRestorePoint, OpenSystemRestoreUI,
  ResetWindowsUpdateCache, ResetStoreCache,
} from '../../wailsjs/go/main/App'

import { useNotify } from '../composables/useNotify'
import { useBackendToggle } from '../composables/useBackendToggle'
import { backgroundTaskState, runBackgroundTask, useTaskRunning } from '../composables/useBackgroundTasks'

const { t: i18n } = useI18n()
const notify = useNotify()

const { value: hibernate, refresh: refreshHibernate, onUpdate: onHibernate, busy: hibernateBusy } = useBackendToggle(
  GetHibernateStatus, v => (v ? EnableHibernate() : DisableHibernate()), () => i18n('util.hibernate'),
)
const { value: fastStartup, refresh: refreshFastStartup, onUpdate: onFastStartup, busy: fastStartupBusy } = useBackendToggle(
  GetFastStartupStatus, v => (v ? EnableFastStartup() : DisableFastStartup()), () => i18n('util.fastStartup'),
)
const { value: photoViewer, refresh: refreshPhotoViewer, onUpdate: onPhotoViewer, busy: photoViewerBusy } = useBackendToggle(
  GetPhotoViewerStatus, v => (v ? EnablePhotoViewer() : DisablePhotoViewer()), () => i18n('util.photoViewer'),
)
const { value: utcTime, refresh: refreshUtcTime, onUpdate: onUtcTime, busy: utcTimeBusy } = useBackendToggle(
  GetUtcTimeStatus, SetUtcTime, () => i18n('util.utcTime'),
)

const webviewVer = ref('')
const currentBootMode = ref('normal')
const showBootConfirm = ref(false)
const pendingBootMode = ref('')
const pendingBootTitle = ref('')
const pendingBootDesc = ref('')

const winsxsAnalyzing = useTaskRunning('winsxs-analyze')
const winsxsCleaning = useTaskRunning('winsxs-clean')
const winsxsBusy = useTaskRunning(['winsxs-analyze', 'winsxs-clean'])
const winsxsInfo = computed(() => backgroundTaskState.winsxsInfo)
const iconCacheRebuilding = useTaskRunning('rebuild-icon-cache')
const wuCacheResetting = useTaskRunning('reset-wu-cache')
const storeCacheResetting = useTaskRunning('reset-store-cache')
const edgeBusy = useTaskRunning(['uninstall-edge', 'install-edge'])
const webviewBusy = useTaskRunning('install-webview2')
const showHostsModal = ref(false)
const showBsodModal = ref(false)

interface RestorePointItem {
  sequenceNumber: number
  description: string
  creationTime: string
  type: number
  isWinKit: boolean
}
const restoreCreating = useTaskRunning('create-restore-point')
const showRestoreModal = ref(false)
const restoreLoading = ref(false)
const restorePoints = ref<RestorePointItem[]>([])

async function loadRestorePoints() {
  restoreLoading.value = true
  try {
    const raw = await ListRestorePoints()
    const list: RestorePointItem[] = JSON.parse(raw) || []
    restorePoints.value = Array.isArray(list) ? list : []
  } catch {
    restorePoints.value = []
  } finally {
    restoreLoading.value = false
  }
}

async function openRestoreList() {
  showRestoreModal.value = true
  await loadRestorePoints()
}

async function onCreateRestorePoint() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'create-restore-point',
    title: i18n('util.restorePointCreatingTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => CreateRestorePoint(i18n('util.restorePointDefaultName')),
  })
  if (skipped) return
  if (error) {
    notify.create({
      title: i18n('util.restorePointFailed'),
      description: (error as any)?.message || 'Error',
      type: 'error',
      duration: 6000,
    })
    return
  }
  try {
    const res = JSON.parse(result || '{}')
    if (res?.ok) {
      notify.create({
        title: i18n('util.restorePointCreated'),
        description: res.description || i18n('util.restorePointDefaultName'),
        type: 'success',
        duration: 5000,
      })
      if (showRestoreModal.value) {
        await loadRestorePoints()
      }
    } else {
      notify.create({
        title: i18n('util.restorePointFailed'),
        description: res?.error || i18n('common.updateFailedDesc'),
        type: 'error',
        duration: 6000,
      })
    }
  } catch (e: any) {
    notify.create({
      title: i18n('util.restorePointFailed'),
      description: e?.message || 'Error',
      type: 'error',
      duration: 6000,
    })
  }
}

async function onOpenSystemRestore() {
  const ok = await OpenSystemRestoreUI()
  if (!ok) {
    notify.create({ title: i18n('common.updateFailed'), description: i18n('common.updateFailedDesc'), type: 'error', duration: 4000 })
  }
}

async function onAnalyzeWinSxS() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'winsxs-analyze',
    conflictKeys: ['winsxs-clean'],
    title: i18n('util.winsxsAnalyzingTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => AnalyzeWinSxS(),
  })
  if (skipped) return
  if (error) {
    notify.create({ title: i18n('util.winsxsAnalyzeFailed'), description: String(error), type: 'error', duration: 5000 })
    return
  }
  try {
    const parsed = JSON.parse(result || '{}')
    backgroundTaskState.winsxsInfo = parsed
    if (parsed?.error) {
      notify.create({ title: i18n('util.winsxsAnalyzeFailed'), description: parsed.error, type: 'error', duration: 5000 })
    } else {
      notify.create({
        title: i18n('util.winsxsAnalyzeDone'),
        description: i18n('util.winsxsResult', {
          size: parsed.actualSize || '-',
          reclaimable: parsed.reclaimable || '0',
          rec: parsed.recommended ? i18n('util.yes') : i18n('util.no'),
        }),
        type: 'success',
        duration: 6000,
      })
    }
  } catch (e: any) {
    notify.create({ title: i18n('util.winsxsAnalyzeFailed'), description: e?.message || 'Error', type: 'error', duration: 5000 })
  }
}

async function onCleanWinSxS() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'winsxs-clean',
    conflictKeys: ['winsxs-analyze'],
    title: i18n('util.winsxsCleaningTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => CleanWinSxS(),
  })
  if (skipped) return
  if (error) {
    notify.create({ title: i18n('util.winsxsCleanFailed'), description: String(error), type: 'error', duration: 6000 })
    return
  }
  if (result === 'ok') {
    notify.create({ title: i18n('util.winsxsCleanDone'), type: 'success', duration: 5000 })
    await onAnalyzeWinSxS()
  } else {
    notify.create({ title: i18n('util.winsxsCleanFailed'), description: result || '', type: 'error', duration: 6000 })
  }
}

async function refreshBootMode() {
  try {
    currentBootMode.value = (await GetSafeBootMode()) || 'normal'
  } catch {
    currentBootMode.value = 'normal'
  }
}

onMounted(async () => {
  await Promise.all([refreshHibernate(), refreshFastStartup(), refreshPhotoViewer(), refreshUtcTime(), refreshBootMode()])
  webviewVer.value = await GetWebView2Version()
})

async function onUninstallEdge() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'uninstall-edge',
    conflictKeys: ['install-edge'],
    title: i18n('util.uninstallEdgeTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => UninstallEdge(),
  })
  if (skipped) return
  notify.create({
    title: i18n('util.uninstallEdge'),
    description: error ? i18n('common.updateFailedDesc') : (result || ''),
    type: error ? 'error' : 'info',
    duration: 10000,
  })
}

async function onInstallEdge() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'install-edge',
    conflictKeys: ['uninstall-edge'],
    title: i18n('util.installEdgeTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => InstallEdge(),
  })
  if (skipped) return
  notify.create({
    title: i18n('util.installEdge'),
    description: error ? i18n('common.updateFailedDesc') : (result || ''),
    type: error ? 'error' : 'info',
    duration: 10000,
  })
}

async function onInstallWebView2() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'install-webview2',
    title: i18n('util.installWebView2Task'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => InstallWebView2(),
  })
  if (skipped) return
  notify.create({
    title: 'WebView2',
    description: error ? i18n('common.updateFailedDesc') : (result || ''),
    type: error ? 'error' : 'info',
    duration: 8000,
  })
  webviewVer.value = await GetWebView2Version()
}

async function onFlushDns() {
  const ok = await FlushDnsCache()
  notify.create({
    title: i18n('util.flushDns'),
    description: ok ? i18n('util.flushDnsSuccess') : i18n('common.updateFailedDesc'),
    type: ok ? 'success' : 'error',
    duration: 4000,
  })
}

async function onResetWinsock() {
  const ok = await ResetWinsock()
  notify.create({
    title: i18n('util.resetWinsock'),
    description: ok ? i18n('util.resetWinsockSuccess') : i18n('common.updateFailedDesc'),
    type: ok ? 'success' : 'error',
    duration: 6000,
  })
}

async function onRebuildIconCache() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'rebuild-icon-cache',
    title: i18n('util.rebuildIconCacheTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => RebuildIconCache(),
  })
  if (skipped) return
  const ok = !error && Boolean(result)
  notify.create({
    title: i18n('util.rebuildIconCache'),
    description: ok ? i18n('util.rebuildIconCacheSuccess') : i18n('common.updateFailedDesc'),
    type: ok ? 'success' : 'error',
    duration: 5000,
  })
}

async function onResetWuCache() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'reset-wu-cache',
    title: i18n('util.resetWuCacheTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => ResetWindowsUpdateCache(),
  })
  if (skipped) return
  const ok = !error && (() => { try { return JSON.parse(result || '{}')?.ok } catch { return false } })()
  notify.create({
    title: i18n('util.resetWuCache'),
    description: ok ? i18n('util.resetWuCacheSuccess') : i18n('common.updateFailedDesc'),
    type: ok ? 'success' : 'error',
    duration: 5000,
  })
}

async function onResetStoreCache() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'reset-store-cache',
    title: i18n('util.resetStoreCacheTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => ResetStoreCache(),
  })
  if (skipped) return
  const ok = !error && Boolean(result)
  notify.create({
    title: i18n('util.resetStoreCache'),
    description: ok ? i18n('util.resetStoreCacheSuccess') : i18n('common.updateFailedDesc'),
    type: ok ? 'success' : 'error',
    duration: 5000,
  })
}

async function onOpenTool(tool: string) {
  const ok = await OpenSystemTool(tool)
  if (!ok) {
    notify.create({ title: i18n('common.updateFailed'), description: i18n('common.updateFailedDesc'), type: 'error', duration: 4000 })
  }
}

function onBootClick(mode: string) {
  if (mode !== 'bios' && mode === currentBootMode.value) {
    notify.create({
      title: i18n('util.bootOptions'),
      description: i18n('util.bootAlreadyCurrent'),
      duration: 3000,
    })
    return
  }
  pendingBootMode.value = mode
  const map: Record<string, [string, string]> = {
    minimal: [i18n('util.bootSafe'), i18n('util.saveWork')],
    network: [i18n('util.bootSafeNet'), i18n('util.saveWork')],
    normal: [i18n('util.bootNormal'), i18n('util.saveWork')],
    bios: [i18n('util.bootBios'), i18n('util.biosDesc')],
  }
  ;[pendingBootTitle.value, pendingBootDesc.value] = map[mode]
  showBootConfirm.value = true
}

async function confirmBoot(rebootNow: boolean) {
  showBootConfirm.value = false
  if (pendingBootMode.value === 'bios') {
    if (!(await RebootToBios())) {
      notify.create({
        title: i18n('common.updateFailed'),
        description: i18n('util.biosUefiOnly'),
        type: 'error',
        duration: 7000,
      })
    }
    return
  }
  const ok = await SetSafeBoot(pendingBootMode.value)
  if (!ok) {
    notify.create({
      title: i18n('common.updateFailed'),
      description: `${i18n('util.bootOptions')}：${i18n('common.updateFailedDesc')}`,
      type: 'error',
      duration: 8000,
    })
    return
  }
  await refreshBootMode()
  if (rebootNow) {
    await RebootSystem()
  } else {
    notify.create({
      title: pendingBootTitle.value,
      description: i18n('util.bootApplySuccess'),
      type: 'success',
      duration: 5000,
    })
  }
}
</script>

<template>
  <div class="page">
    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('util.powerManagement') }}</span></div>
      <div class="setting-row">
        <MdIcon name="bedtime" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('util.hibernate') }}</div><div class="row-desc">{{ i18n('util.hibernateDesc') }}</div></div>
        <md-switch :selected="hibernate" :disabled="hibernateBusy" @change="onHibernate(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="bolt" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('util.fastStartup') }}</div><div class="row-desc">{{ i18n('util.fastStartupDesc') }}</div></div>
        <md-switch :selected="fastStartup" :disabled="fastStartupBusy" @change="onFastStartup(($event.target as any).selected)" />
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('util.apps') }}</span></div>
      <div class="setting-row">
        <MdIcon name="image" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('util.photoViewer') }}</div><div class="row-desc">{{ i18n('util.photoViewerDesc') }}</div></div>
        <md-switch :selected="photoViewer" :disabled="photoViewerBusy" @change="onPhotoViewer(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="public" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('util.edgeLabel') }}</div><div class="row-desc">{{ i18n('util.edgeDesc') }}</div></div>
        <div class="row-actions">
          <md-outlined-button :disabled="edgeBusy" @click="onUninstallEdge">{{ i18n('util.uninstall') }}</md-outlined-button>
          <md-filled-tonal-button :disabled="edgeBusy" @click="onInstallEdge">{{ i18n('util.installEdge') }}</md-filled-tonal-button>
        </div>
      </div>
      <div class="setting-row">
        <MdIcon name="download" :size="20" class="row-icon" />
        <div><div class="row-label">WebView2</div><div class="row-desc">{{ i18n('util.currentVersion') }} {{ webviewVer }}</div></div>
        <md-filled-tonal-button :disabled="webviewBusy" @click="onInstallWebView2">
          {{ webviewBusy ? i18n('common.running') : i18n('util.install') }}
        </md-filled-tonal-button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('util.bootOptions') }}</span>
      </div>
      <div class="boot-grid setting-row">
        <button
          class="boot-tile"
          :class="{ 'boot-tile--active': currentBootMode === 'minimal' }"
          @click="onBootClick('minimal')"
        >
          <md-ripple />
          <MdIcon name="shield" :size="20" class="boot-tile-icon" />
          <div class="boot-tile-body">
            <div class="boot-tile-head">
              <span class="boot-tile-title">{{ i18n('util.bootSafe') }}</span>
              <span v-if="currentBootMode === 'minimal'" class="boot-badge">{{ i18n('util.bootCurrent') }}</span>
            </div>
            <div class="boot-tile-desc">{{ i18n('util.bootSafeDesc') }}</div>
          </div>
        </button>

        <button
          class="boot-tile"
          :class="{ 'boot-tile--active': currentBootMode === 'network' }"
          @click="onBootClick('network')"
        >
          <md-ripple />
          <MdIcon name="public" :size="20" class="boot-tile-icon" />
          <div class="boot-tile-body">
            <div class="boot-tile-head">
              <span class="boot-tile-title">{{ i18n('util.bootSafeNet') }}</span>
              <span v-if="currentBootMode === 'network'" class="boot-badge">{{ i18n('util.bootCurrent') }}</span>
            </div>
            <div class="boot-tile-desc">{{ i18n('util.bootSafeNetDesc') }}</div>
          </div>
        </button>

        <button
          class="boot-tile"
          :class="{ 'boot-tile--active': currentBootMode === 'normal' }"
          @click="onBootClick('normal')"
        >
          <md-ripple />
          <MdIcon name="check_circle" :size="20" class="boot-tile-icon" />
          <div class="boot-tile-body">
            <div class="boot-tile-head">
              <span class="boot-tile-title">{{ i18n('util.bootNormal') }}</span>
              <span v-if="currentBootMode === 'normal'" class="boot-badge">{{ i18n('util.bootCurrent') }}</span>
            </div>
            <div class="boot-tile-desc">{{ i18n('util.bootNormalDesc') }}</div>
          </div>
        </button>

        <button class="boot-tile" @click="onBootClick('bios')">
          <md-ripple />
          <MdIcon name="memory" :size="20" class="boot-tile-icon" />
          <div class="boot-tile-body">
            <div class="boot-tile-head">
              <span class="boot-tile-title">{{ i18n('util.bootBios') }}</span>
            </div>
            <div class="boot-tile-desc">{{ i18n('util.bootBiosDesc') }}</div>
          </div>
        </button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('util.networkTools') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="dns" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.hostsTitle') }}</div>
          <div class="row-desc">{{ i18n('util.hostsDesc') }}</div>
        </div>
        <md-filled-tonal-button @click="showHostsModal = true">{{ i18n('util.hostsManageBtn') }}</md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="dns" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.flushDns') }}</div>
          <div class="row-desc">{{ i18n('util.flushDnsDesc') }}</div>
        </div>
        <md-filled-tonal-button @click="onFlushDns">{{ i18n('util.runAction') }}</md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="refresh" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.resetWinsock') }}</div>
          <div class="row-desc">{{ i18n('util.resetWinsockDesc') }}</div>
        </div>
        <md-filled-tonal-button @click="onResetWinsock">{{ i18n('util.runAction') }}</md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="image" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.rebuildIconCache') }}</div>
          <div class="row-desc">{{ i18n('util.rebuildIconCacheDesc') }}</div>
        </div>
        <md-filled-tonal-button :disabled="iconCacheRebuilding" @click="onRebuildIconCache">
          {{ iconCacheRebuilding ? i18n('common.running') : i18n('util.runAction') }}
        </md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="system_update_alt" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.resetWuCache') }}</div>
          <div class="row-desc">{{ i18n('util.resetWuCacheDesc') }}</div>
        </div>
        <md-filled-tonal-button :disabled="wuCacheResetting" @click="onResetWuCache">
          {{ wuCacheResetting ? i18n('common.running') : i18n('util.runAction') }}
        </md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="deployed_code" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.resetStoreCache') }}</div>
          <div class="row-desc">{{ i18n('util.resetStoreCacheDesc') }}</div>
        </div>
        <md-filled-tonal-button :disabled="storeCacheResetting" @click="onResetStoreCache">
          {{ storeCacheResetting ? i18n('common.running') : i18n('util.runAction') }}
        </md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="bug_report" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.bsodTitle') }}</div>
          <div class="row-desc">{{ i18n('util.bsodDesc') }}</div>
        </div>
        <md-filled-tonal-button @click="showBsodModal = true">{{ i18n('util.bsodAnalyzeBtn') }}</md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="language" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.utcTime') }}</div>
          <div class="row-desc">{{ i18n('util.utcTimeDesc') }}</div>
        </div>
        <md-switch :selected="utcTime" :disabled="utcTimeBusy" @change="onUtcTime(($event.target as any).selected)" />
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('util.restorePointSection') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="verified_user" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.restorePointTitle') }}</div>
          <div class="row-desc">{{ i18n('util.restorePointDesc') }}</div>
        </div>
        <div class="row-actions">
          <md-outlined-button @click="openRestoreList">{{ i18n('util.restorePointView') }}</md-outlined-button>
          <md-outlined-button @click="onOpenSystemRestore">{{ i18n('util.restorePointOpenWizard') }}</md-outlined-button>
          <md-filled-tonal-button :disabled="restoreCreating" @click="onCreateRestorePoint">
            {{ restoreCreating ? i18n('util.restorePointCreating') : i18n('util.restorePointCreate') }}
          </md-filled-tonal-button>
        </div>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('util.deepCleanup') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="hard_drive" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('util.winsxsTitle') }}</div>
          <div class="row-desc">
            <template v-if="winsxsInfo && !winsxsInfo.error">
              {{ i18n('util.winsxsResult', { size: winsxsInfo.actualSize || '-', reclaimable: winsxsInfo.reclaimable || '0', rec: winsxsInfo.recommended ? i18n('util.yes') : i18n('util.no') }) }}
            </template>
            <template v-else>{{ i18n('util.winsxsDesc') }}</template>
          </div>
        </div>
        <div class="row-actions">
          <md-outlined-button :disabled="winsxsBusy" @click="onAnalyzeWinSxS">
            {{ winsxsAnalyzing ? i18n('util.winsxsAnalyzingBtn') : i18n('util.winsxsAnalyze') }}
          </md-outlined-button>
          <md-filled-tonal-button :disabled="winsxsBusy" @click="onCleanWinSxS">
            {{ winsxsCleaning ? i18n('util.winsxsCleaningBtn') : i18n('util.winsxsClean') }}
          </md-filled-tonal-button>
        </div>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('util.quickTools') }}</span>
      </div>
      <div class="setting-row quick-tools-grid">
        <md-filled-tonal-button @click="onOpenTool('hosts')">{{ i18n('util.toolHosts') }}</md-filled-tonal-button>
        <md-filled-tonal-button @click="onOpenTool('devmgmt')">{{ i18n('util.toolDevmgmt') }}</md-filled-tonal-button>
        <md-filled-tonal-button @click="onOpenTool('services')">{{ i18n('util.toolServices') }}</md-filled-tonal-button>
        <md-filled-tonal-button @click="onOpenTool('gpedit')">{{ i18n('util.toolGpedit') }}</md-filled-tonal-button>
        <md-filled-tonal-button @click="onOpenTool('regedit')">{{ i18n('util.toolRegedit') }}</md-filled-tonal-button>
        <md-filled-tonal-button @click="onOpenTool('sysdm')">{{ i18n('util.toolSysdm') }}</md-filled-tonal-button>
      </div>
    </div>

    <HostsModal v-model:show="showHostsModal" />
    <BsodModal v-model:show="showBsodModal" />

    <MdModal
      v-model:show="showRestoreModal"
      :title="i18n('util.restorePointListTitle')"
      width="620px"
      closable
      @close="showRestoreModal = false"
    >
      <div v-if="restoreLoading" class="drv-state">
        <md-circular-progress indeterminate style="--md-circular-progress-size: 22px" />
        <span>{{ i18n('common.loading') }}</span>
      </div>
      <div v-else-if="restorePoints.length === 0" class="drv-state">
        <span>{{ i18n('util.restorePointEmpty') }}</span>
      </div>
      <div v-else class="drv-list">
        <div
          v-for="pt in restorePoints"
          :key="pt.sequenceNumber"
          class="drv-card"
        >
          <div class="drv-info">
            <div class="drv-title-line">
              <span class="drv-name">{{ pt.description }}</span>
              <span class="drv-pub">#{{ pt.sequenceNumber }}</span>
              <span v-if="pt.isWinKit" class="rp-winkit-badge">{{ i18n('util.restorePointWinKitTag') }}</span>
            </div>
            <div class="drv-meta">{{ pt.creationTime }}</div>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="drv-footer">
          <md-outlined-button @click="onOpenSystemRestore">{{ i18n('util.restorePointOpenWizard') }}</md-outlined-button>
          <div class="drv-footer-btns">
            <md-text-button @click="showRestoreModal = false">{{ i18n('home.cancel') }}</md-text-button>
            <md-filled-button :disabled="restoreCreating" @click="onCreateRestorePoint">
              {{ restoreCreating ? i18n('util.restorePointCreating') : i18n('util.restorePointCreate') }}
            </md-filled-button>
          </div>
        </div>
      </template>
    </MdModal>

    <MdModal
      v-model:show="showBootConfirm"
      :title="pendingBootTitle"
      width="500px"
      :mask-closable="false"
      closable
      @close="showBootConfirm = false"
    >
      <p>{{ pendingBootDesc }}</p>
      <p v-if="pendingBootMode === 'minimal' || pendingBootMode === 'network'" class="boot-modal-note">
        {{ i18n('util.safeModeExitNote') }}
      </p>
      <p v-if="pendingBootMode === 'minimal' || pendingBootMode === 'network'" class="boot-modal-warn">
        {{ i18n('util.bitlockerNote') }}
      </p>
      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 8px; flex-wrap: wrap;">
          <md-text-button @click="showBootConfirm = false">{{ i18n('home.cancel') }}</md-text-button>
          <md-outlined-button v-if="pendingBootMode !== 'bios'" @click="confirmBoot(false)">
            {{ i18n('util.bootApplyOnly') }}
          </md-outlined-button>
          <md-filled-button @click="confirmBoot(true)">
            {{ pendingBootMode === 'bios' ? i18n('util.confirmBiosReboot') : i18n('util.confirmReboot') }}
          </md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>

<style scoped>
.warning-text {
  font-size: 12px;
  color: var(--md-sys-color-warning);
  margin-left: auto;
}
.boot-grid {
  display: grid !important;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px !important;
  padding: 16px !important;
}

.boot-grid:hover {
  background: var(--md-sys-color-surface-container) !important;
}

.boot-tile {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 16px;
  border: 1px solid var(--md-sys-color-outline-variant);
  background: var(--md-sys-color-surface-container-low);
  color: var(--md-sys-color-on-surface);
  text-align: left;
  font-family: inherit;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.boot-tile:hover {
  background: var(--md-sys-color-surface-container-high);
  border-color: var(--md-sys-color-outline);
}

.boot-tile--active {
  border-color: var(--md-sys-color-primary);
  background: var(--md-sys-color-secondary-container);
}

.boot-tile-icon {
  margin-top: 2px;
  color: var(--md-sys-color-primary);
}

.boot-tile-body {
  flex: 1;
  min-width: 0;
}

.boot-tile-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.boot-tile-title {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--md-sys-color-on-surface);
}

.boot-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 1px 8px;
  border-radius: 9999px;
  background: var(--md-sys-color-primary);
  color: var(--md-sys-color-on-primary);
}

.boot-tile-desc {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--md-sys-color-on-surface-variant);
}

.boot-modal-note {
  margin-top: 10px;
  font-size: 13px;
  color: var(--md-sys-color-on-surface-variant);
}

.boot-modal-warn {
  margin-top: 10px;
  padding: 10px 12px;
  border-radius: 12px;
  font-size: 12.5px;
  line-height: 1.5;
  background: var(--md-sys-color-surface-container-low);
  border: 1px solid var(--md-sys-color-outline-variant);
  color: var(--md-sys-color-on-surface-variant);
}

.quick-tools-grid {
  display: grid !important;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px !important;
  padding: 16px !important;
}

.quick-tools-grid:hover {
  background: var(--md-sys-color-surface-container) !important;
}

.drv-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 32px 16px;
  font-size: 13.5px;
  color: var(--md-sys-color-on-surface-variant);
}

.drv-list {
  max-height: 380px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 4px;
}

.drv-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 12px 16px;
  border-radius: 16px;
  background: var(--md-sys-color-surface-container-low);
  border: 1px solid var(--md-sys-color-outline-variant);
}

.drv-info {
  min-width: 0;
  flex: 1;
}

.drv-title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.drv-name {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}

.drv-pub {
  font-size: 11.5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: var(--md-sys-color-on-surface-variant);
}

.rp-winkit-badge {
  font-size: 11px;
  font-weight: 500;
  padding: 1px 8px;
  border-radius: 9999px;
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
}

.drv-meta {
  font-size: 12px;
  color: var(--md-sys-color-on-surface-variant);
  margin-top: 3px;
}

.drv-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  width: 100%;
}

.drv-footer-btns {
  display: flex;
  gap: 8px;
}
</style>
