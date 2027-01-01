<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import {
  GetUltimatePerformanceStatus, EnableUltimatePerformance, DisableUltimatePerformance,
  GetCStateStatus, EnableCState, DisableCState,
  GetSuperfetchStatus, EnableSuperfetch, DisableSuperfetch,
  GetFullscreenOptimizationStatus, EnableFullscreenOptimization, DisableFullscreenOptimization,
  GetWindowedOptimizationStatus, EnableWindowedOptimization, DisableWindowedOptimization,
  GetMpoStatus, EnableMpo, DisableMpo,
  GetMemoryCompressionStatus, EnableMemoryCompression, DisableMemoryCompression,
  ClearShaderCache,
  RemoveGameBar, RestoreGameBar,
  GetBackgroundAppsDisabledStatus, SetBackgroundAppsDisabled,
  GetHagsStatus, SetHags, ClearTempFiles,
  GetDisableMouseAccelStatus, SetDisableMouseAccel,
  GetPreventSleepStatus, SetPreventSleep,
  GetDisableStickyKeysStatus, SetDisableStickyKeys,
  GetLongPathsStatus, SetLongPaths,
  GetDisablePowerThrottlingStatus, SetDisablePowerThrottling,
  GetDisableStartupDelayStatus, SetDisableStartupDelay,
  HasAmdGpu, GetDisableAmdUlpsStatus, SetDisableAmdUlps,
} from '../../wailsjs/go/main/App'

import { useNotify } from '../composables/useNotify'
import { useBackendToggle } from '../composables/useBackendToggle'
import { runBackgroundTask, useTaskRunning } from '../composables/useBackgroundTasks'
import WaitModal from '../components/WaitModal.vue'

const { t: i18n } = useI18n()
const notify = useNotify()
const showModal = ref(false)
const modalText = ref('')
const hasAmdGpu = ref(false)

const { value: reviPlan, refresh: refreshReviPlan, onUpdate: onPowerPlan, busy: reviPlanBusy } = useBackendToggle(
  GetUltimatePerformanceStatus,
  v => (v ? EnableUltimatePerformance() : DisableUltimatePerformance()),
  () => i18n('perf.powerPlan'),
)
const { value: cstate, refresh: refreshCState, onUpdate: onCState, busy: cstateBusy } = useBackendToggle(
  GetCStateStatus,
  v => (v ? EnableCState() : DisableCState()),
  () => i18n('perf.cState'),
)
const { value: superfetch, refresh: refreshSuperfetch, onUpdate: onSuperfetch, busy: superfetchBusy } = useBackendToggle(
  GetSuperfetchStatus,
  v => (v ? EnableSuperfetch() : DisableSuperfetch()),
  () => i18n('perf.superfetch'),
)
const { value: memCompress, refresh: refreshMemCompress, onUpdate: onMemCompress, busy: memCompressBusy } = useBackendToggle(
  GetMemoryCompressionStatus,
  v => (v ? EnableMemoryCompression() : DisableMemoryCompression()),
  () => i18n('perf.memCompress'),
  () => notify.create({ title: i18n('perf.memCompress'), description: i18n('perf.restartRequired'), duration: 6000 }),
)
const { value: fullscreen, refresh: refreshFullscreen, onUpdate: onFullscreen, busy: fullscreenBusy } = useBackendToggle(
  GetFullscreenOptimizationStatus,
  v => (v ? EnableFullscreenOptimization() : DisableFullscreenOptimization()),
  () => i18n('perf.fullscreen'),
)
const { value: windowOpt, refresh: refreshWindowOpt, onUpdate: onWindowed, busy: windowOptBusy } = useBackendToggle(
  GetWindowedOptimizationStatus,
  v => (v ? EnableWindowedOptimization() : DisableWindowedOptimization()),
  () => i18n('perf.windowed'),
)
const { value: mpo, refresh: refreshMpo, onUpdate: onMpo, busy: mpoBusy } = useBackendToggle(
  GetMpoStatus,
  v => (v ? EnableMpo() : DisableMpo()),
  () => i18n('perf.mpo'),
)
const { value: bgAppsDisabled, refresh: refreshBgApps, onUpdate: onBgApps, busy: bgAppsBusy } = useBackendToggle(
  GetBackgroundAppsDisabledStatus,
  SetBackgroundAppsDisabled,
  () => i18n('perf.bgApps'),
)
const { value: hags, refresh: refreshHags, onUpdate: onHags, busy: hagsBusy } = useBackendToggle(
  GetHagsStatus,
  SetHags,
  () => i18n('perf.hags'),
  () => notify.create({ title: i18n('perf.hags'), description: i18n('perf.restartRequired'), duration: 6000 }),
)
const { value: disableMouseAccel, refresh: refreshMouseAccel, onUpdate: onMouseAccel, busy: mouseAccelBusy } = useBackendToggle(
  GetDisableMouseAccelStatus,
  SetDisableMouseAccel,
  () => i18n('perf.disableMouseAccel'),
)
const { value: preventSleep, refresh: refreshPreventSleep, onUpdate: onPreventSleep, busy: preventSleepBusy } = useBackendToggle(
  GetPreventSleepStatus,
  SetPreventSleep,
  () => i18n('perf.preventSleep'),
)
const { value: disableStickyKeys, refresh: refreshStickyKeys, onUpdate: onStickyKeys, busy: stickyKeysBusy } = useBackendToggle(
  GetDisableStickyKeysStatus,
  SetDisableStickyKeys,
  () => i18n('perf.disableStickyKeys'),
)
const { value: longPaths, refresh: refreshLongPaths, onUpdate: onLongPaths, busy: longPathsBusy } = useBackendToggle(
  GetLongPathsStatus,
  SetLongPaths,
  () => i18n('perf.longPaths'),
)
const { value: powerThrottling, refresh: refreshPowerThrottling, onUpdate: onPowerThrottling, busy: powerThrottlingBusy } = useBackendToggle(
  GetDisablePowerThrottlingStatus,
  SetDisablePowerThrottling,
  () => i18n('perf.powerThrottling'),
)
const { value: disableStartupDelay, refresh: refreshStartupDelay, onUpdate: onStartupDelay, busy: startupDelayBusy } = useBackendToggle(
  GetDisableStartupDelayStatus,
  SetDisableStartupDelay,
  () => i18n('perf.disableStartupDelay'),
)
const { value: amdUlps, refresh: refreshAmdUlps, onUpdate: onAmdUlps, busy: amdUlpsBusy } = useBackendToggle(
  GetDisableAmdUlpsStatus,
  SetDisableAmdUlps,
  () => i18n('perf.amdUlps'),
  () => notify.create({ title: i18n('perf.amdUlps'), description: i18n('perf.restartRequired'), duration: 6000 }),
)

const tempCleaning = useTaskRunning('clear-temp-files')
const shaderCleaning = useTaskRunning('clear-shader-cache')

async function onClearTempFiles() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'clear-temp-files',
    title: i18n('perf.clearTempTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => ClearTempFiles(),
  })
  if (skipped) return
  if (error) {
    showUpdateFailed(i18n('perf.clearTempTitle'))
    return
  }
  notify.create({ title: i18n('perf.clearTempTitle'), description: result || '', type: 'success', duration: 5000 })
}

onMounted(async () => {
  await Promise.all([
    refreshReviPlan(),
    refreshCState(),
    refreshSuperfetch(),
    refreshMemCompress(),
    refreshFullscreen(),
    refreshWindowOpt(),
    refreshMpo(),
    refreshBgApps(),
    refreshHags(),
    refreshMouseAccel(),
    refreshPreventSleep(),
    refreshStickyKeys(),
    refreshLongPaths(),
    refreshPowerThrottling(),
    refreshStartupDelay(),
  ])
  try {
    hasAmdGpu.value = await HasAmdGpu()
    if (hasAmdGpu.value) {
      await refreshAmdUlps()
    }
  } catch {
    hasAmdGpu.value = false
  }
})

function showUpdateFailed(title: string) {
  notify.create({
    title,
    description: i18n('common.updateFailedDesc'),
    type: 'error',
    duration: 6000,
  })
}

async function onClearShaderCache() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'clear-shader-cache',
    title: i18n('perf.clearShaderTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => ClearShaderCache(),
  })
  if (skipped) return
  if (error) {
    showUpdateFailed(i18n('perf.shaderCache'))
    return
  }
  notify.create({ title: i18n('perf.shaderCache'), description: result || '', type: 'success', duration: 5000 })
}

async function onRemoveGameBar() {
  modalText.value = i18n('perf.removingGameBar')
  showModal.value = true
  try {
    const ok = await RemoveGameBar()
    if (ok) {
      notify.create({ title: i18n('perf.gameBar'), description: i18n('perf.gameBarRemoved'), duration: 5000 })
    } else {
      showUpdateFailed(i18n('perf.gameBar'))
    }
  } finally {
    showModal.value = false
  }
}

async function onRestoreGameBar() {
  modalText.value = i18n('perf.restoringGameBar')
  showModal.value = true
  try {
    const ok = await RestoreGameBar()
    if (ok) {
      notify.create({ title: i18n('perf.gameBar'), description: i18n('perf.gameBarRestored'), duration: 5000 })
    } else {
      showUpdateFailed(i18n('perf.gameBar'))
    }
  } finally {
    showModal.value = false
  }
}
</script>

<template>
  <div class="page">
    <WaitModal :show="showModal" :text="modalText" />

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('perf.powerPlan') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="bolt" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.ultimatePerf') }}</div>
          <div class="row-desc">{{ i18n('perf.ultimatePerfDesc') }}</div>
        </div>
        <md-switch :selected="reviPlan" :disabled="reviPlanBusy" @change="onPowerPlan(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="memory" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.cState') }}</div>
          <div class="row-desc">{{ i18n('perf.cStateDesc') }}</div>
        </div>
        <md-switch :selected="cstate" :disabled="cstateBusy" @change="onCState(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="bedtime" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.preventSleep') }}</div>
          <div class="row-desc">{{ i18n('perf.preventSleepDesc') }}</div>
        </div>
        <md-switch :selected="preventSleep" :disabled="preventSleepBusy" @change="onPreventSleep(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="bolt" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.powerThrottling') }}</div>
          <div class="row-desc">{{ i18n('perf.powerThrottlingDesc') }}</div>
        </div>
        <md-switch :selected="powerThrottling" :disabled="powerThrottlingBusy" @change="onPowerThrottling(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="bolt" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.disableStartupDelay') }}</div>
          <div class="row-desc">{{ i18n('perf.disableStartupDelayDesc') }}</div>
        </div>
        <md-switch :selected="disableStartupDelay" :disabled="startupDelayBusy" @change="onStartupDelay(($event.target as any).selected)" />
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('perf.memory') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="database" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.superfetch') }}</div>
          <div class="row-desc">{{ i18n('perf.superfetchDesc') }}</div>
        </div>
        <md-switch :selected="superfetch" :disabled="superfetchBusy" @change="onSuperfetch(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="compress" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.memCompress') }}</div>
          <div class="row-desc">{{ i18n('perf.memCompressDesc') }}</div>
        </div>
        <md-switch :selected="memCompress" :disabled="memCompressBusy" @change="onMemCompress(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="widgets" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.bgApps') }}</div>
          <div class="row-desc">{{ i18n('perf.bgAppsDesc') }}</div>
        </div>
        <md-switch :selected="bgAppsDisabled" :disabled="bgAppsBusy" @change="onBgApps(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="cleaning_services" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.clearTemp') }}</div>
          <div class="row-desc">{{ i18n('perf.clearTempDesc') }}</div>
        </div>
        <md-filled-tonal-button :disabled="tempCleaning" @click="onClearTempFiles">
          {{ tempCleaning ? i18n('common.cleaning') : i18n('perf.clear') }}
        </md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="folder_open" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.longPaths') }}</div>
          <div class="row-desc">{{ i18n('perf.longPathsDesc') }}</div>
        </div>
        <md-switch :selected="longPaths" :disabled="longPathsBusy" @change="onLongPaths(($event.target as any).selected)" />
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('perf.display') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="desktop_windows" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.fullscreen') }}</div>
          <div class="row-desc">{{ i18n('perf.fullscreenDesc') }}</div>
        </div>
        <md-switch :selected="fullscreen" :disabled="fullscreenBusy" @change="onFullscreen(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="web_asset" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.windowed') }}</div>
          <div class="row-desc">{{ i18n('perf.windowedDesc') }}</div>
        </div>
        <md-switch :selected="windowOpt" :disabled="windowOptBusy" @change="onWindowed(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="layers" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.mpo') }}</div>
          <div class="row-desc">{{ i18n('perf.mpoDesc') }}</div>
        </div>
        <md-switch :selected="mpo" :disabled="mpoBusy" @change="onMpo(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="bolt" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.hags') }}</div>
          <div class="row-desc">{{ i18n('perf.hagsDesc') }}</div>
        </div>
        <md-switch :selected="hags" :disabled="hagsBusy" @change="onHags(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="sports_esports" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.disableMouseAccel') }}</div>
          <div class="row-desc">{{ i18n('perf.disableMouseAccelDesc') }}</div>
        </div>
        <md-switch :selected="disableMouseAccel" :disabled="mouseAccelBusy" @change="onMouseAccel(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="warning" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.disableStickyKeys') }}</div>
          <div class="row-desc">{{ i18n('perf.disableStickyKeysDesc') }}</div>
        </div>
        <md-switch :selected="disableStickyKeys" :disabled="stickyKeysBusy" @change="onStickyKeys(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="cleaning_services" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.clearShader') }}</div>
          <div class="row-desc">{{ i18n('perf.clearShaderDesc') }}</div>
        </div>
        <md-filled-tonal-button :disabled="shaderCleaning" @click="onClearShaderCache">
          {{ shaderCleaning ? i18n('common.cleaning') : i18n('perf.clear') }}
        </md-filled-tonal-button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('perf.xboxServices') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="sports_esports" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.gameBar') }}</div>
          <div class="row-desc">{{ i18n('perf.gameBarDesc') }}</div>
        </div>
        <div class="row-actions">
          <md-outlined-button @click="onRemoveGameBar">{{ i18n('perf.uninstall') }}</md-outlined-button>
          <md-filled-tonal-button @click="onRestoreGameBar">{{ i18n('perf.install') }}</md-filled-tonal-button>
        </div>
      </div>
    </div>

    <div v-if="hasAmdGpu" class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('perf.experimental') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="bug_report" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('perf.amdUlps') }}</div>
          <div class="row-desc">{{ i18n('perf.amdUlpsDesc') }}</div>
        </div>
        <md-switch :selected="amdUlps" :disabled="amdUlpsBusy" @change="onAmdUlps(($event.target as any).selected)" />
      </div>
    </div>
  </div>
</template>
