<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from '../components/MdModal.vue'
import MdIcon from '../components/MdIcon.vue'
import {
  GetPauseUpdatesStatus,
  EnablePauseUpdates,
  DisablePauseUpdates,
  GetVisibilityStatus,
  EnableVisibility,
  DisableVisibility,
  GetDriverUpdatesStatus,
  EnableDriverUpdates,
  DisableDriverUpdates,
  GetUpdateChannel,
  SetUpdateChannel,
  UpdateCertificates,
  UpdateKGL,
  GetDisableDeliveryOptStatus,
  SetDisableDeliveryOpt,
  GetNoAutoRebootStatus,
  SetNoAutoReboot,
  GetLockFeatureUpdateStatus,
  SetLockFeatureUpdate,
} from '../../wailsjs/go/main/App'

import { useNotify } from '../composables/useNotify'
import { useBackendToggle } from '../composables/useBackendToggle'
import { runBackgroundTask, useTaskRunning } from '../composables/useBackgroundTasks'

const { t: i18n } = useI18n()
const notify = useNotify()
const channel = ref('retail')
const showChannelConfirm = ref(false)
const pendingChannel = ref('')

const { value: pauseUpdates, refresh: refreshPauseUpdates, onUpdate: onPauseChange, busy: pauseUpdatesBusy } = useBackendToggle(
  GetPauseUpdatesStatus, v => (v ? EnablePauseUpdates() : DisablePauseUpdates()), () => i18n('upd.pause'),
)
const { value: visibility, refresh: refreshVisibility, onUpdate: onVisibilityChange, busy: visibilityBusy } = useBackendToggle(
  GetVisibilityStatus, v => (v ? EnableVisibility() : DisableVisibility()), () => i18n('upd.hidePage'),
)
const { value: drivers, refresh: refreshDrivers, onUpdate: onDriversChange, busy: driversBusy } = useBackendToggle(
  GetDriverUpdatesStatus, v => (v ? EnableDriverUpdates() : DisableDriverUpdates()), () => i18n('upd.drivers'),
)
const { value: disableDeliveryOpt, refresh: refreshDeliveryOpt, onUpdate: onDeliveryOptChange, busy: deliveryOptBusy } = useBackendToggle(
  GetDisableDeliveryOptStatus, SetDisableDeliveryOpt, () => i18n('upd.deliveryOpt'),
)
const { value: noAutoReboot, refresh: refreshNoAutoReboot, onUpdate: onNoAutoRebootChange, busy: noAutoRebootBusy } = useBackendToggle(
  GetNoAutoRebootStatus, SetNoAutoReboot, () => i18n('upd.noAutoReboot'),
)
const { value: lockFeatureUpdate, refresh: refreshLockFeatureUpdate, onUpdate: onLockFeatureUpdate, busy: lockFeatureUpdateBusy } = useBackendToggle(
  GetLockFeatureUpdateStatus, SetLockFeatureUpdate, () => i18n('upd.lockFeatureUpdate'),
)

const channelOptions = computed(() => [
  { label: i18n('upd.exitInsider'), value: 'retail' },
  { label: 'Release Preview', value: 'ReleasePreview' },
  { label: i18n('upd.beta'), value: 'Beta' },
  { label: i18n('upd.dev'), value: 'Dev' },
  { label: i18n('upd.canary'), value: 'Canary' },
])

onMounted(async () => {
  await Promise.all([
    refreshPauseUpdates(),
    refreshVisibility(),
    refreshDrivers(),
    refreshDeliveryOpt(),
    refreshNoAutoReboot(),
    refreshLockFeatureUpdate(),
  ])
  channel.value = await GetUpdateChannel()
})

const certsBusy = useTaskRunning('update-certs')
const kglBusy = useTaskRunning('update-kgl')

async function doCerts() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'update-certs',
    title: i18n('upd.certsTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => UpdateCertificates(),
  })
  if (skipped) return
  notify.create({
    title: i18n('upd.certsTitle'),
    description: error ? i18n('common.updateFailedDesc') : (result || ''),
    type: error ? 'error' : 'info',
    duration: 5000,
  })
}

async function doKGL() {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'update-kgl',
    title: i18n('upd.kglTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: () => UpdateKGL(),
  })
  if (skipped) return
  notify.create({
    title: i18n('upd.kglTitle'),
    description: error ? i18n('common.updateFailedDesc') : (result || ''),
    type: error ? 'error' : 'info',
    duration: 5000,
  })
}

async function onChannelChange(v: string) {
  pendingChannel.value = v
  showChannelConfirm.value = true
}

async function confirmChannel() {
  showChannelConfirm.value = false
  const ok = await SetUpdateChannel(pendingChannel.value)
  channel.value = await GetUpdateChannel()
  if (!ok) {
    notify.create({
      title: i18n('common.updateFailed'),
      description: `${i18n('upd.channel')}：${i18n('common.updateFailedDesc')}`,
      type: 'error',
      duration: 6000,
    })
  }
}

async function cancelChannel() {
  showChannelConfirm.value = false
  channel.value = await GetUpdateChannel()
}
</script>

<template>
  <div class="page">
    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('upd.components') }}</span></div>
      <div class="setting-row">
        <MdIcon name="verified" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('upd.certs') }}</div><div class="row-desc">{{ i18n('upd.certsDesc') }}</div></div>
        <md-filled-tonal-button :disabled="certsBusy" @click="doCerts">
          {{ certsBusy ? i18n('common.running') : i18n('upd.update') }}
        </md-filled-tonal-button>
      </div>
      <div class="setting-row">
        <MdIcon name="menu_book" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('upd.kgl') }}</div><div class="row-desc">{{ i18n('upd.kglDesc') }}</div></div>
        <md-filled-tonal-button :disabled="kglBusy" @click="doKGL">
          {{ kglBusy ? i18n('common.running') : i18n('upd.update') }}
        </md-filled-tonal-button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat"><span class="header-title">{{ i18n('upd.windowsUpdate') }}</span></div>
      <div class="setting-row">
        <MdIcon name="pause_circle" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('upd.pause') }}</div><div class="row-desc">{{ i18n('upd.pauseDesc') }}</div></div>
        <md-switch :selected="pauseUpdates" :disabled="pauseUpdatesBusy" @change="onPauseChange(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="visibility_off" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('upd.hidePage') }}</div><div class="row-desc">{{ i18n('upd.hidePageDesc') }}</div></div>
        <md-switch :selected="visibility" :disabled="visibilityBusy" @change="onVisibilityChange(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="local_shipping" :size="20" class="row-icon" />
        <div><div class="row-label">{{ i18n('upd.drivers') }}</div><div class="row-desc">{{ i18n('upd.driversDesc') }}</div></div>
        <md-switch :selected="drivers" :disabled="driversBusy" @change="onDriversChange(($event.target as any).selected)" />
      </div>
      <div v-if="!pauseUpdates" class="setting-row">
        <MdIcon name="public" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('upd.deliveryOpt') }}</div>
          <div class="row-desc">{{ i18n('upd.deliveryOptDesc') }}</div>
        </div>
        <md-switch :selected="disableDeliveryOpt" :disabled="deliveryOptBusy" @change="onDeliveryOptChange(($event.target as any).selected)" />
      </div>
      <div v-if="!pauseUpdates" class="setting-row">
        <MdIcon name="pause_circle" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('upd.noAutoReboot') }}</div>
          <div class="row-desc">{{ i18n('upd.noAutoRebootDesc') }}</div>
        </div>
        <md-switch :selected="noAutoReboot" :disabled="noAutoRebootBusy" @change="onNoAutoRebootChange(($event.target as any).selected)" />
      </div>
      <div v-if="!pauseUpdates" class="setting-row">
        <MdIcon name="lock" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('upd.lockFeatureUpdate') }}</div>
          <div class="row-desc">{{ i18n('upd.lockFeatureUpdateDesc') }}</div>
        </div>
        <md-switch :selected="lockFeatureUpdate" :disabled="lockFeatureUpdateBusy" @change="onLockFeatureUpdate(($event.target as any).selected)" />
      </div>
      <div v-if="!pauseUpdates" class="setting-row">
        <MdIcon name="rss_feed" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('upd.channel') }}</div>
          <div class="row-desc">{{ i18n('upd.channelDesc') }}</div>
        </div>
        <md-outlined-select :value="channel" style="min-width:170px" @change="onChannelChange(($event.target as any).value)">
          <md-select-option v-for="opt in channelOptions" :key="opt.value" :value="opt.value">
            <div slot="headline">{{ opt.label }}</div>
          </md-select-option>
        </md-outlined-select>
      </div>
    </div>

    <MdModal
      v-model:show="showChannelConfirm"
      :title="i18n('upd.channel')"
      width="560px"
      :mask-closable="false"
      closable
      @close="cancelChannel"
    >
      <p>{{ i18n('upd.channelConfirm') }}</p>
      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 8px;">
          <md-text-button @click="cancelChannel">{{ i18n('home.cancel') }}</md-text-button>
          <md-filled-button @click="confirmChannel">{{ i18n('upd.update') }}</md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>
