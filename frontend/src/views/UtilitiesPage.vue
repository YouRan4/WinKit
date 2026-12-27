<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from '../components/MdModal.vue'
import MdIcon from '../components/MdIcon.vue'
import {
  GetHibernateStatus, EnableHibernate, DisableHibernate,
  GetFastStartupStatus, EnableFastStartup, DisableFastStartup,
  GetPhotoViewerStatus, EnablePhotoViewer, DisablePhotoViewer,
  UninstallEdge, InstallEdge, GetWebView2Version, InstallWebView2,
  GetSafeBootMode, SetSafeBoot, RebootSystem, RebootToBios,
  FlushDnsCache, ResetWinsock, OpenSystemTool, RebuildIconCache,
  GetUtcTimeStatus, SetUtcTime,
} from '../../wailsjs/go/main/App'

import { useNotify } from '../composables/useNotify'
import { useBackendToggle } from '../composables/useBackendToggle'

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
  const msg = await UninstallEdge()
  notify.create({ title: i18n('util.uninstallEdge'), description: msg, duration: 10000 })
}

async function onInstallEdge() {
  const n = notify.create({ title: i18n('util.installEdge'), description: i18n('util.downloading'), duration: 0 })
  const msg = await InstallEdge()
  n.destroy()
  notify.create({ title: i18n('util.installEdge'), description: msg, duration: 10000 })
}

async function onInstallWebView2() {
  const n = notify.create({ title: 'WebView2', description: i18n('util.downloading'), duration: 0 })
  const msg = await InstallWebView2()
  n.destroy()
  notify.create({ title: 'WebView2', description: msg, duration: 8000 })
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
  const ok = await RebuildIconCache()
  notify.create({
    title: i18n('util.rebuildIconCache'),
    description: ok ? i18n('util.rebuildIconCacheSuccess') : i18n('common.updateFailedDesc'),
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
          <md-outlined-button @click="onUninstallEdge">{{ i18n('util.uninstall') }}</md-outlined-button>
          <md-filled-tonal-button @click="onInstallEdge">{{ i18n('util.installEdge') }}</md-filled-tonal-button>
        </div>
      </div>
      <div class="setting-row">
        <MdIcon name="download" :size="20" class="row-icon" />
        <div><div class="row-label">WebView2</div><div class="row-desc">{{ i18n('util.currentVersion') }} {{ webviewVer }}</div></div>
        <md-filled-tonal-button @click="onInstallWebView2">{{ i18n('util.install') }}</md-filled-tonal-button>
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
        <md-filled-tonal-button @click="onRebuildIconCache">{{ i18n('util.runAction') }}</md-filled-tonal-button>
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
</style>
