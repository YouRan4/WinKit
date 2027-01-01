<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from '../components/MdModal.vue'
import MdIcon from '../components/MdIcon.vue'
import {
  GetUacStatus, EnableUac, DisableUac,
  GetCoreServicesDisabled, DisableCoreServices, EnableCoreServices,
  GetTamperProtectionStatus, GetRealtimeProtectionEnabled, OpenWindowsSecurity,
  GetVbsStatus, EnableVbs, DisableVbs,
  GetMemoryIntegrityStatus, EnableMemoryIntegrity, DisableMemoryIntegrity,
  ListIfeoEntries, AddIfeoEntry, RemoveIfeoEntry, GetRunningProcesses,
  GetCopilotDisabledStatus, SetCopilotDisabled,
  GetTelemetryPolicyDisabledStatus, SetTelemetryPolicyDisabled,
  GetDisableAdsStatus, SetDisableAds,
  GetUacNoDimStatus, SetUacNoDim,
  HasUcpdService, GetUcpdStatus, SetUcpdEnabled,
  GetPreventDeviceEncryptionStatus, SetPreventDeviceEncryption,
  ListBitLockerVolumes, DisableBitLockerVolume,
} from '../../wailsjs/go/main/App'
import WaitModal from '../components/WaitModal.vue'
import { useNotify } from '../composables/useNotify'
import { useBackendToggle } from '../composables/useBackendToggle'
import { runBackgroundTask, useTaskRunning } from '../composables/useBackgroundTasks'

const { t: i18n } = useI18n()
const notify = useNotify()

const showModal = ref(false)
const modalText = ref('')
const showDefenderWarn = ref(false)

const { value: uac, refresh: refreshUac, onUpdate: onUac, busy: uacBusy } = useBackendToggle(
  GetUacStatus, v => (v ? EnableUac() : DisableUac()), () => i18n('sec.uac'),
)
const { value: vbs, refresh: refreshVbs, onUpdate: onVbs, busy: vbsBusy } = useBackendToggle(
  GetVbsStatus, v => (v ? EnableVbs() : DisableVbs()), () => i18n('sec.vbs'),
)
const { value: memIntegrity, refresh: refreshMemIntegrity, onUpdate: onMemIntegrity, busy: memIntegrityBusy } = useBackendToggle(
  GetMemoryIntegrityStatus,
  v => (v ? EnableMemoryIntegrity() : DisableMemoryIntegrity()),
  () => i18n('sec.memIntegrity'),
)
const coreServicesDisabled = ref(false)

// IFEO
interface IfeoEntry {
  name: string
  debugger: string
  globalFlag: number
}

const ifeoEntries = ref<IfeoEntry[]>([])
const ifeoSearch = ref('')
const ifeoLoading = ref(false)
const showAddModal = ref(false)
const showDeleteModal = ref(false)
const newExeName = ref('')
const newDebugger = ref('')
const deleteTarget = ref('')
const expandIfeo = ref(false)
const runningProcesses = ref<string[]>([])

const blockedProcesses = [
  'csrss.exe', 'smss.exe', 'lsass.exe', 'services.exe',
  'wininit.exe', 'winlogon.exe', 'svchost.exe', 'dwm.exe',
  'conhost.exe', 'fontdrvhost.exe', 'runtimebroker.exe',
  'sihost.exe', 'shellexperiencehost.exe', 'startmenuexperiencehost.exe',
  'searchui.exe', 'searchindexer.exe', 'msmpeng.exe', 'taskhostw.exe',
  'ntoskrnl.exe', 'hal.dll', 'bootvid.dll', 'win32k.sys',
]

const telemetryProcesses = [
  'AggregatorHost.exe', 'BCILauncher.exe', 'BGAUpsell.exe',
  'BingChatInstaller.exe', 'CompatTelRunner.exe', 'DeviceCensus.exe',
  'FeatureLoader.exe'
]

const telemetryDebuggerPath = '%windir%\\system32\\taskkill.exe'
const telemetryPolicyDisabled = ref(false)

// 开关状态由 AllowTelemetry 策略/DiagTrack 服务 + 7 个 IFEO 条目共同推导；
// 全部生效才算已禁用，部分成功如实显示为未启用
const telemetryBlocked = computed(() => {
  const entries = ifeoEntries.value ?? []
  const ifeoAll = telemetryProcesses.every(p => entries.some(e => e.name.toLowerCase() === p.toLowerCase()))
  return telemetryPolicyDisabled.value && ifeoAll
})

const filteredIfeo = computed(() => {
  const entries = ifeoEntries.value ?? []
  if (!ifeoSearch.value) return entries
  const q = ifeoSearch.value.toLowerCase()
  return entries.filter(e =>
    e.name.toLowerCase().includes(q) ||
    e.debugger.toLowerCase().includes(q)
  )
})

const { value: copilotDisabled, refresh: refreshCopilot, onUpdate: onCopilot, busy: copilotBusy } = useBackendToggle(
  GetCopilotDisabledStatus,
  SetCopilotDisabled,
  () => i18n('sec.copilotTitle'),
)
const { value: adsDisabled, refresh: refreshAds, onUpdate: onAds, busy: adsBusy } = useBackendToggle(
  GetDisableAdsStatus,
  SetDisableAds,
  () => i18n('sec.adsTitle'),
)
const { value: uacNoDim, refresh: refreshUacNoDim, onUpdate: onUacNoDim, busy: uacNoDimBusy } = useBackendToggle(
  GetUacNoDimStatus,
  SetUacNoDim,
  () => i18n('sec.uacNoDim'),
)
const hasUcpd = ref(false)
const { value: ucpdEnabled, refresh: refreshUcpd, onUpdate: onUcpd, busy: ucpdBusy } = useBackendToggle(
  GetUcpdStatus,
  SetUcpdEnabled,
  () => i18n('sec.ucpd'),
  () => notify.create({ title: i18n('sec.notifyTitle'), description: i18n('perf.restartRequired'), duration: 4000 }),
)
const { value: preventBitLocker, refresh: refreshPreventBitLocker, onUpdate: onPreventBitLocker, busy: preventBitLockerBusy } = useBackendToggle(
  GetPreventDeviceEncryptionStatus,
  SetPreventDeviceEncryption,
  () => i18n('sec.bitlockerPrevent'),
)

interface BitLockerVolume {
  mountPoint: string
  volumeStatus: string
  protectionStatus: string
  encryptionPercent: number
  encrypted: boolean
}
const bitlockerVolumes = ref<BitLockerVolume[]>([])
const bitlockerLoading = ref(false)
const bitlockerDecrypting = useTaskRunning('bitlocker-decrypt')

async function loadBitLockerVolumes() {
  bitlockerLoading.value = true
  try {
    const raw = await ListBitLockerVolumes()
    const parsed = JSON.parse(raw)
    bitlockerVolumes.value = Array.isArray(parsed) ? parsed : []
  } catch {
    bitlockerVolumes.value = []
  } finally {
    bitlockerLoading.value = false
  }
}

async function onDisableBitLocker(mp: string) {
  const { skipped, result, error } = await runBackgroundTask({
    key: 'bitlocker-decrypt',
    title: i18n('sec.bitlockerDecryptTask', { drive: mp }),
    description: i18n('common.bgTaskRunningHint'),
    run: () => DisableBitLockerVolume(mp),
  })
  if (skipped) return
  try {
    const res = error ? { ok: false, error: String(error) } : JSON.parse(result || '{}')
    if (res?.ok) {
      notify.create({
        title: i18n('sec.bitlockerTitle'),
        description: i18n('sec.bitlockerDecryptStarted', { drive: mp }),
        type: 'success',
        duration: 6000,
      })
      await loadBitLockerVolumes()
    } else {
      notify.create({
        title: i18n('sec.bitlockerTitle'),
        description: res?.error || i18n('common.updateFailedDesc'),
        type: 'error',
        duration: 6000,
      })
    }
  } catch {
    notify.create({ title: i18n('sec.bitlockerTitle'), description: i18n('common.updateFailedDesc'), type: 'error', duration: 6000 })
  }
}

onMounted(async () => {
  await Promise.all([
    refreshUac(),
    refreshUacNoDim(),
    refreshVbs(),
    refreshMemIntegrity(),
    refreshCopilot(),
    refreshAds(),
    refreshPreventBitLocker(),
    loadBitLockerVolumes(),
    GetTelemetryPolicyDisabledStatus().then(v => { telemetryPolicyDisabled.value = v }).catch(() => {}),
    HasUcpdService().then(async v => {
      hasUcpd.value = v
      if (v) await refreshUcpd()
    }).catch(() => { hasUcpd.value = false }),
  ])
  coreServicesDisabled.value = await GetCoreServicesDisabled()
  await loadIfeoEntries()
})

async function onDisableDefender() {
  // 检测实时保护与篡改保护是否都已关闭
  const tpOn = await GetTamperProtectionStatus()
  const rtOn = await GetRealtimeProtectionEnabled()
  if (tpOn || rtOn) {
    showDefenderWarn.value = true // 弹窗提示，结束执行
    return
  }

  // 均已关闭：执行禁用（实时保护 + 核心服务）
  modalText.value = i18n('sec.operating')
  showModal.value = true
  try {
    const ok = await DisableCoreServices()
    coreServicesDisabled.value = await GetCoreServicesDisabled()
    notify.create({ title: i18n('sec.notifyTitle'), description: ok ? i18n('sec.defenderDisabled') : i18n('sec.defenderFail'), duration: 4000 })
  } finally {
    showModal.value = false
  }
}

async function onEnableDefender() {
  modalText.value = i18n('sec.operating')
  showModal.value = true
  try {
    const ok = await EnableCoreServices()
    coreServicesDisabled.value = await GetCoreServicesDisabled()
    notify.create({ title: i18n('sec.notifyTitle'), description: ok ? i18n('sec.defenderEnabled') : i18n('sec.defenderFail'), duration: 4000 })
  } finally {
    showModal.value = false
  }
}

// IFEO functions
async function loadIfeoEntries() {
  ifeoLoading.value = true
  try {
    const result = await ListIfeoEntries()
    const parsed = JSON.parse(result)
    ifeoEntries.value = Array.isArray(parsed) ? parsed : []
  } catch {
    ifeoEntries.value = []
  } finally {
    ifeoLoading.value = false
  }
}

async function loadRunningProcesses() {
  try {
    const result = await GetRunningProcesses()
    const procs = JSON.parse(result) as string[]
    runningProcesses.value = procs.map(p => p.toLowerCase().endsWith('.exe') ? p : p + '.exe')
  } catch {
    runningProcesses.value = []
  }
}

async function addIfeoEntry() {
  let exeName = newExeName.value.trim()
  if (exeName && !exeName.toLowerCase().endsWith('.exe')) {
    exeName = exeName + '.exe'
  }
  const debuggerPath = newDebugger.value.trim()

  if (!exeName || !debuggerPath) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoEmptyInput'), duration: 4000 })
    return
  }

  if (!exeName.toLowerCase().endsWith('.exe')) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoInvalidExe'), duration: 4000 })
    return
  }

  if (/[\/:;*?<>|]/.test(exeName)) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoInvalidChars'), duration: 4000 })
    return
  }

  const exeNameLower = exeName.toLowerCase()
  if (blockedProcesses.includes(exeNameLower)) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoBlockedProcess'), duration: 6000 })
    return
  }

  const dbgLower = debuggerPath.toLowerCase()
  if (!dbgLower.includes(':\\') && !dbgLower.includes('%')) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoInvalidAbsPath'), duration: 4000 })
    return
  }
  if (dbgLower.startsWith('\\\\')) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoUncPath'), duration: 4000 })
    return
  }
  if (dbgLower.includes('..')) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoPathTraversal'), duration: 4000 })
    return
  }

  const ok = await AddIfeoEntry(exeName, debuggerPath)
  if (ok) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoAddSuccess'), duration: 4000 })
    showAddModal.value = false
    newExeName.value = ''
    newDebugger.value = ''
    await loadIfeoEntries()
  } else {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoAddFailed'), duration: 6000 })
  }
}

function confirmDeleteIfeo(name: string) {
  deleteTarget.value = name
  showDeleteModal.value = true
}

async function doDeleteIfeo() {
  if (!deleteTarget.value) return
  showDeleteModal.value = false
  const ok = await RemoveIfeoEntry(deleteTarget.value)
  if (ok) {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoDeleteSuccess'), duration: 4000 })
    await loadIfeoEntries()
  } else {
    notify.create({ title: i18n('sec.notifyTitle'), description: i18n('sec.ifeoDeleteFailed'), duration: 6000 })
  }
}

async function onTelemetryToggle(v: boolean) {
  modalText.value = i18n('sec.operating')
  showModal.value = true
  try {
    const [policyOk, ...results] = await Promise.all([
      SetTelemetryPolicyDisabled(v),
      ...telemetryProcesses.map(proc =>
        v ? AddIfeoEntry(proc, telemetryDebuggerPath) : RemoveIfeoEntry(proc)
      ),
    ])
    const failed = results.filter(r => !r).length + (policyOk ? 0 : 1)
    const total = telemetryProcesses.length + 1
    telemetryPolicyDisabled.value = await GetTelemetryPolicyDisabledStatus()
    await loadIfeoEntries()
    if (failed > 0) {
      notify.create({
        title: i18n('common.updateFailed'),
        description: `${i18n('sec.telemetryTitle')}：${failed}/${total}`,
        type: 'error',
        duration: 6000,
      })
      return
    }
    notify.create({
      title: i18n('sec.notifyTitle'),
      description: v ? i18n('sec.telemetryEnabled') : i18n('sec.telemetryDisabled'),
      duration: 4000
    })
  } catch (e: any) {
    notify.create({ title: i18n('sec.notifyTitle'), description: e?.message || 'Error', duration: 6000 })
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
        <span class="header-title">{{ i18n('sec.defenderModule') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="shield" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.defenderTitle') }}</div>
          <div class="row-desc">{{ coreServicesDisabled ? i18n('sec.defenderStatusDisabled') : i18n('sec.defenderStatusEnabled') }}</div>
        </div>
        <div class="row-actions">
          <md-outlined-button :disabled="coreServicesDisabled" @click="onDisableDefender">
            {{ i18n('sec.defenderDisableBtn') }}
          </md-outlined-button>
          <md-filled-tonal-button :disabled="!coreServicesDisabled" @click="onEnableDefender">
            {{ i18n('sec.defenderEnableBtn') }}
          </md-filled-tonal-button>
        </div>
      </div>
      <div class="setting-row">
        <MdIcon name="shield" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.defenderTpTitle') }}</div>
        </div>
        <md-filled-tonal-button @click="OpenWindowsSecurity()">{{ i18n('sec.defenderTpBtn') }}</md-filled-tonal-button>
      </div>
      <div class="setting-row defender-note-row">
        <div class="defender-note">
          <div>{{ i18n('sec.defenderNote') }}</div>
          <div>1. {{ i18n('sec.defenderStep1') }}</div>
          <div>2. {{ i18n('sec.defenderStep2') }}</div>
          <div>3. {{ i18n('sec.defenderStep3') }}</div>
        </div>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('sec.systemProtection') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="lock" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.uac') }}</div>
          <div class="row-desc">{{ i18n('sec.uacDesc') }}</div>
        </div>
        <md-switch :selected="uac" :disabled="uacBusy" @change="onUac(($event.target as any).selected)" />
      </div>
      <div v-if="uac" class="setting-row">
        <MdIcon name="light_mode" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.uacNoDim') }}</div>
          <div class="row-desc">{{ i18n('sec.uacNoDimDesc') }}</div>
        </div>
        <md-switch :selected="uacNoDim" :disabled="uacNoDimBusy" @change="onUacNoDim(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="dns" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.vbs') }}</div>
          <div class="row-desc">{{ i18n('sec.vbsDesc') }}</div>
        </div>
        <md-switch :selected="vbs" :disabled="vbsBusy" @change="onVbs(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="hard_drive" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.memIntegrity') }}</div>
          <div class="row-desc">{{ i18n('sec.memIntegrityDesc') }}</div>
        </div>
        <md-switch :selected="memIntegrity" :disabled="memIntegrityBusy" @change="onMemIntegrity(($event.target as any).selected)" />
      </div>
      <div v-if="hasUcpd" class="setting-row">
        <MdIcon name="shield" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.ucpd') }}</div>
          <div class="row-desc">{{ i18n('sec.ucpdDesc') }}</div>
        </div>
        <md-switch :selected="ucpdEnabled" :disabled="ucpdBusy" @change="onUcpd(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="lock" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.bitlockerPrevent') }}</div>
          <div class="row-desc">{{ i18n('sec.bitlockerPreventDesc') }}</div>
        </div>
        <md-switch :selected="preventBitLocker" :disabled="preventBitLockerBusy" @change="onPreventBitLocker(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="hard_drive" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.bitlockerTitle') }}</div>
          <div v-if="bitlockerLoading" class="row-desc">{{ i18n('common.loading') }}</div>
          <div v-else-if="bitlockerVolumes.length === 0" class="row-desc">{{ i18n('sec.bitlockerEmpty') }}</div>
          <div v-else class="bl-vols">
            <div v-for="v in bitlockerVolumes" :key="v.mountPoint" class="bl-pill" :class="{ 'bl-pill--enc': v.encrypted }">
              <span class="bl-drive">{{ v.mountPoint }}</span>
              <span>{{ v.encrypted ? i18n('sec.bitlockerEncrypted', { pct: v.encryptionPercent }) : i18n('sec.bitlockerDecrypted') }}</span>
              <md-text-button
                v-if="v.encrypted"
                class="bl-off-btn"
                :disabled="bitlockerDecrypting"
                @click="onDisableBitLocker(v.mountPoint)"
              >
                {{ i18n('sec.bitlockerOff') }}
              </md-text-button>
            </div>
          </div>
        </div>
        <md-icon-button :disabled="bitlockerLoading" :title="i18n('common.refresh')" @click="loadBitLockerVolumes">
          <MdIcon name="refresh" :size="18" />
        </md-icon-button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('sec.privacy') }}</span>
      </div>
      <div class="setting-row">
        <MdIcon name="warning" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.telemetryTitle') }}</div>
          <div class="row-desc">{{ i18n('sec.telemetryDesc') }}</div>
        </div>
        <md-switch :selected="telemetryBlocked" :disabled="showModal" @change="onTelemetryToggle(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="remove_moderator" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.copilotTitle') }}</div>
          <div class="row-desc">{{ i18n('sec.copilotDesc') }}</div>
        </div>
        <md-switch :selected="copilotDisabled" :disabled="copilotBusy" @change="onCopilot(($event.target as any).selected)" />
      </div>
      <div class="setting-row">
        <MdIcon name="visibility_off" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.adsTitle') }}</div>
          <div class="row-desc">{{ i18n('sec.adsDesc') }}</div>
        </div>
        <md-switch :selected="adsDisabled" :disabled="adsBusy" @change="onAds(($event.target as any).selected)" />
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('sec.ifeoTitle') }}</span>
      </div>
      <div class="setting-row" style="cursor:pointer" @click="expandIfeo = !expandIfeo">
        <MdIcon name="bug_report" :size="20" class="row-icon" />
        <div>
          <div class="row-label">{{ i18n('sec.ifeoTitle') }}</div>
          <div class="row-desc">{{ i18n('sec.ifeoDesc') }}</div>
        </div>
        <div class="row-actions">
          <span class="count-chip">{{ ifeoEntries.length }}</span>
          <span class="expand-arrow" :class="{ open: expandIfeo }">▶</span>
        </div>
      </div>
      <template v-if="expandIfeo">
        <div class="setting-row">
          <md-outlined-text-field
            style="flex: 1"
            :value="ifeoSearch"
            :placeholder="i18n('sec.ifeoSearch')"
            @input="ifeoSearch = ($event.target as any).value"
          >
            <MdIcon slot="leading-icon" name="search" :size="20" />
          </md-outlined-text-field>
          <div class="row-actions">
            <md-outlined-button :disabled="ifeoLoading" @click.stop="loadIfeoEntries">
              <MdIcon slot="icon" name="refresh" :size="18" />
            </md-outlined-button>
            <md-filled-tonal-button @click.stop="newExeName = ''; newDebugger = ''; loadRunningProcesses(); showAddModal = true">
              <MdIcon slot="icon" name="add" :size="18" />
              {{ i18n('sec.ifeoAdd') }}
            </md-filled-tonal-button>
          </div>
        </div>
        <div class="ifeo-scroll">
          <div v-for="entry in filteredIfeo" :key="entry.name" class="setting-row">
            <div style="flex:1; min-width:0">
              <div class="row-label">{{ entry.name }}</div>
              <div class="row-desc" style="font-family:monospace; font-size:11.5px">
                {{ entry.debugger || 'GlobalFlag: ' + entry.globalFlag }}
              </div>
            </div>
            <md-outlined-button class="danger-btn" @click.stop="confirmDeleteIfeo(entry.name)">
              <MdIcon slot="icon" name="delete" :size="18" />
            </md-outlined-button>
          </div>
        </div>
        <div v-if="!ifeoLoading && filteredIfeo.length === 0" class="setting-row" style="justify-content:center; color:var(--md-sys-color-on-surface-variant)">
          {{ i18n('sec.ifeoNoResults') }}
        </div>
      </template>
    </div>

    <MdModal v-model:show="showAddModal" :title="i18n('sec.ifeoAddTitle')" width="480px">
      <div class="ifeo-warning">
        ⚠️ {{ i18n('sec.ifeoWarning') }}
      </div>
      <div style="display:flex; flex-direction:column; gap:14px">
        <div>
          <div style="font-size:12px; color:var(--md-sys-color-on-surface-variant); margin-bottom:6px">{{ i18n('sec.ifeoExeName') }}</div>
          <input
            v-model="newExeName"
            list="ifeo-running-procs"
            class="md-native-input"
            :placeholder="i18n('sec.ifeoExePlaceholder')"
          />
          <datalist id="ifeo-running-procs">
            <option v-for="p in runningProcesses" :key="p" :value="p" />
          </datalist>
        </div>
        <div>
          <div style="font-size:12px; color:var(--md-sys-color-on-surface-variant); margin-bottom:6px">{{ i18n('sec.ifeoDebugger') }}</div>
          <md-outlined-text-field
            style="width: 100%"
            :value="newDebugger"
            :placeholder="i18n('sec.ifeoDebuggerPlaceholder')"
            @input="newDebugger = ($event.target as any).value"
          />
        </div>
      </div>
      <template #footer>
        <div style="display:flex; justify-content:flex-end; gap:8px">
          <md-text-button @click="showAddModal = false">{{ i18n('sec.ifeoCancel') }}</md-text-button>
          <md-filled-button @click="addIfeoEntry">{{ i18n('sec.ifeoConfirm') }}</md-filled-button>
        </div>
      </template>
    </MdModal>

    <MdModal v-model:show="showDeleteModal" :title="i18n('sec.ifeoDeleteConfirm')" width="440px">
      <div style="margin-bottom:12px; color:var(--md-sys-color-on-surface-variant)">
        {{ i18n('sec.ifeoDeleteDesc') }}
      </div>
      <div v-if="deleteTarget" style="padding:10px 14px; background:var(--md-sys-color-surface-container-low); border-radius:12px">
        <div style="font-weight:500; font-family:monospace">{{ deleteTarget }}</div>
      </div>
      <template #footer>
        <div style="display:flex; justify-content:flex-end; gap:8px">
          <md-text-button @click="showDeleteModal = false">{{ i18n('sec.ifeoCancel') }}</md-text-button>
          <md-filled-button @click="doDeleteIfeo">{{ i18n('sec.ifeoConfirm') }}</md-filled-button>
        </div>
      </template>
    </MdModal>

    <MdModal
      v-model:show="showDefenderWarn"
      :title="i18n('sec.defenderWarnTitle')"
      width="440px"
      :mask-closable="false"
      closable
      @close="showDefenderWarn = false"
    >
      <p style="color: var(--md-sys-color-on-surface-variant); line-height: 1.8;">{{ i18n('sec.defenderWarnDesc') }}</p>
      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 8px;">
          <md-filled-button @click="showDefenderWarn = false">{{ i18n('sec.defenderOkBtn') }}</md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>

<style scoped>
.defender-note-row:hover {
  background: var(--md-sys-color-surface-container);
}
.defender-note {
  font-size: 12.5px;
  color: var(--md-sys-color-on-surface-variant);
  line-height: 1.75;
}
.dns-info-grid {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.dns-info-item {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
}
.dns-k {
  color: var(--md-sys-color-on-surface-variant);
}
.dns-v {
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}
.count-chip {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 10px;
  border-radius: 9999px;
  background: var(--md-sys-color-secondary-container);
  color: var(--md-sys-color-on-secondary-container);
}
.expand-arrow {
  font-size: 11px;
  color: var(--md-sys-color-on-surface-variant);
  transition: transform 0.2s ease;
}
.expand-arrow.open {
  transform: rotate(90deg);
}
.ifeo-scroll {
  max-height: 40vh;
  overflow-y: auto;
}
.ifeo-warning {
  margin-bottom: 14px;
  padding: 12px 14px;
  background: var(--md-sys-color-warning-container);
  color: var(--md-sys-color-warning);
  border-radius: 14px;
  font-size: 13px;
  line-height: 1.5;
}
.danger-btn {
  --md-outlined-button-label-text-color: var(--md-sys-color-error);
  --md-outlined-button-outline-color: var(--md-sys-color-error);
}
.md-native-input {
  width: 100%;
  height: 44px;
  padding: 0 14px;
  border-radius: 12px;
  border: 1px solid var(--md-sys-color-outline);
  background: transparent;
  color: var(--md-sys-color-on-surface);
  font-family: inherit;
  font-size: 14px;
  outline: none;
  transition: border-color 0.15s ease;
}
.md-native-input:focus {
  border-color: var(--md-sys-color-primary);
  border-width: 2px;
  padding: 0 13px;
}
.bl-vols {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
}
.bl-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 9999px;
  font-size: 12px;
  background: var(--md-sys-color-surface-container-high);
  color: var(--md-sys-color-on-surface-variant);
}
.bl-pill--enc {
  background: var(--md-sys-color-warning-container);
  color: var(--md-sys-color-warning);
}
.bl-drive {
  font-weight: 600;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.bl-off-btn {
  --md-text-button-container-height: 24px;
  --md-text-button-label-text-size: 12px;
}
</style>
