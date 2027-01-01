<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from './MdModal.vue'
import MdIcon from './MdIcon.vue'
import { AnalyzeBsodLogs, OpenTargetLocation } from '../../wailsjs/go/main/App'
import { useNotify } from '../composables/useNotify'

interface BsodRecord {
  id: string
  source: string
  filePath?: string
  fileName?: string
  fileSize?: string
  timestamp: string
  bugCheckCode: string
  bugCheckName: string
  faultModule: string
  parameters?: string[]
  loadedDrivers?: string[]
  rawMessage?: string
}

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ (e: 'update:show', v: boolean): void }>()

const { t: i18n } = useI18n()
const notify = useNotify()
const loading = ref(false)
const records = ref<BsodRecord[]>([])

async function load() {
  loading.value = true
  try {
    const raw = await AnalyzeBsodLogs()
    const list = JSON.parse(raw)
    records.value = Array.isArray(list) ? list : []
  } catch {
    records.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.show, v => { if (v) load() })

function copyRecord(r: BsodRecord) {
  const lines = [
    `Time: ${r.timestamp}`,
    `BugCheck: ${r.bugCheckCode || '-'}${r.bugCheckName ? ` (${r.bugCheckName})` : ''}`,
    `Fault Module: ${r.faultModule || '-'}`,
  ]
  if (r.parameters?.length) lines.push(`Parameters: ${r.parameters.join(', ')}`)
  if (r.loadedDrivers?.length) lines.push(`Loaded Drivers: ${r.loadedDrivers.join(', ')}`)
  if (r.rawMessage) lines.push(`Detail: ${r.rawMessage}`)
  navigator.clipboard.writeText(lines.join('\n')).then(() => {
    notify.create({ title: i18n('home.copied'), description: r.bugCheckCode || r.timestamp, duration: 2500 })
  })
}
</script>

<template>
  <MdModal :show="show" :title="i18n('util.bsodTitle')" width="660px" closable @update:show="emit('update:show', $event)">
    <div v-if="loading" class="bsod-state">
      <md-circular-progress indeterminate style="--md-circular-progress-size: 22px" />
      <span>{{ i18n('common.loading') }}</span>
    </div>
    <div v-else-if="records.length === 0" class="bsod-state">
      <span>{{ i18n('util.bsodEmpty') }}</span>
    </div>
    <div v-else class="bsod-list">
      <div v-for="r in records" :key="r.id" class="bsod-card">
        <div class="bsod-head">
          <div class="bsod-title-wrap">
            <span class="bsod-code">{{ r.bugCheckCode || 'BugCheck' }}</span>
            <span v-if="r.bugCheckName" class="bsod-name">{{ r.bugCheckName }}</span>
            <span class="bsod-tag">{{ r.source === 'minidump' ? (r.fileSize || 'DMP') : 'EventLog' }}</span>
          </div>
          <span class="bsod-time">{{ r.timestamp }}</span>
        </div>

        <div v-if="r.faultModule" class="bsod-meta">
          <span class="bsod-k">{{ i18n('util.bsodModule') }}:</span>
          <span class="bsod-mono">{{ r.faultModule }}</span>
        </div>
        <div v-if="r.parameters?.length" class="bsod-meta">
          <span class="bsod-k">{{ i18n('util.bsodParams') }}:</span>
          <span class="bsod-mono">{{ r.parameters.join(', ') }}</span>
        </div>
        <div v-if="r.loadedDrivers?.length" class="bsod-meta">
          <span class="bsod-k">{{ i18n('util.bsodDrivers') }}:</span>
          <span class="bsod-mono">{{ r.loadedDrivers.join(', ') }}</span>
        </div>
        <div v-if="r.rawMessage && !r.faultModule" class="bsod-raw">{{ r.rawMessage }}</div>

        <div class="bsod-actions">
          <md-text-button v-if="r.filePath" @click="OpenTargetLocation(r.filePath)">
            <MdIcon slot="icon" name="folder_open" :size="16" />
            {{ i18n('common.openLocation') }}
          </md-text-button>
          <md-filled-tonal-button @click="copyRecord(r)">
            <MdIcon slot="icon" name="content_copy" :size="16" />
            {{ i18n('util.bsodCopy') }}
          </md-filled-tonal-button>
        </div>
      </div>
    </div>
    <template #footer>
      <div class="bsod-footer">
        <md-outlined-button :disabled="loading" @click="load">{{ i18n('common.refresh') }}</md-outlined-button>
        <md-text-button @click="emit('update:show', false)">{{ i18n('home.cancel') }}</md-text-button>
      </div>
    </template>
  </MdModal>
</template>

<style scoped>
.bsod-state { display: flex; align-items: center; justify-content: center; gap: 10px; padding: 36px 16px; color: var(--md-sys-color-on-surface-variant); font-size: 13.5px; }
.bsod-list { max-height: 420px; overflow-y: auto; display: flex; flex-direction: column; gap: 10px; padding-right: 4px; }
.bsod-card { padding: 14px 16px; border-radius: 16px; background: var(--md-sys-color-surface-container-low); border: 1px solid var(--md-sys-color-outline-variant); display: flex; flex-direction: column; gap: 6px; }
.bsod-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.bsod-title-wrap { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.bsod-code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13.5px; font-weight: 600; color: var(--md-sys-color-error); }
.bsod-name { font-size: 13px; font-weight: 500; color: var(--md-sys-color-on-surface); }
.bsod-tag { font-size: 11px; padding: 1px 8px; border-radius: 9999px; background: var(--md-sys-color-secondary-container); color: var(--md-sys-color-on-secondary-container); }
.bsod-time { font-size: 12px; color: var(--md-sys-color-on-surface-variant); font-variant-numeric: tabular-nums; }
.bsod-meta { font-size: 12.5px; line-height: 1.45; color: var(--md-sys-color-on-surface-variant); word-break: break-all; }
.bsod-k { margin-right: 6px; font-weight: 500; color: var(--md-sys-color-on-surface); }
.bsod-mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px; }
.bsod-raw { font-size: 12px; color: var(--md-sys-color-on-surface-variant); line-height: 1.45; }
.bsod-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }
.bsod-footer { display: flex; justify-content: space-between; width: 100%; }
</style>
