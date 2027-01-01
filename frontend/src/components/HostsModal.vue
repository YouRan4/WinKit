<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from './MdModal.vue'
import MdIcon from './MdIcon.vue'
import { GetHostsData, SaveHostsEntries, OpenSystemTool } from '../../wailsjs/go/main/App'
import { useNotify } from '../composables/useNotify'

interface HostEntry {
  id: number
  group: string
  ip: string
  domain: string
  comment: string
  enabled: boolean
}

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ (e: 'update:show', v: boolean): void }>()

const { t: i18n } = useI18n()
const notify = useNotify()

const loading = ref(false)
const saving = ref(false)
const entries = ref<HostEntry[]>([])
const activeGroup = ref('ALL')
const newIp = ref('127.0.0.1')
const newDomain = ref('')
const newGroup = ref('')
let nextId = 1

const groups = computed(() => {
  const set = new Set<string>()
  for (const e of entries.value) set.add(e.group || 'Default')
  return Array.from(set)
})

const filtered = computed(() =>
  activeGroup.value === 'ALL'
    ? entries.value
    : entries.value.filter(e => (e.group || 'Default') === activeGroup.value),
)

async function load() {
  loading.value = true
  try {
    const raw = await GetHostsData()
    const data = JSON.parse(raw)
    entries.value = Array.isArray(data?.entries) ? data.entries : []
    nextId = entries.value.reduce((m, e) => Math.max(m, e.id || 0), 0) + 1
    activeGroup.value = 'ALL'
  } catch {
    entries.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.show, v => { if (v) load() })

function selectGroup(g: string, ev: Event) {
  ev.preventDefault()
  activeGroup.value = g
}

function toggleGroupAll(enable: boolean) {
  for (const e of filtered.value) e.enabled = enable
}

function addEntry() {
  const ip = newIp.value.trim()
  const domain = newDomain.value.trim()
  if (!ip || !domain) return
  const group = newGroup.value.trim() || (activeGroup.value !== 'ALL' ? activeGroup.value : 'Default')
  entries.value.push({ id: nextId++, group, ip, domain, comment: '', enabled: true })
  newDomain.value = ''
}

function removeEntry(id: number) {
  entries.value = entries.value.filter(e => e.id !== id)
}

async function save() {
  if (saving.value) return
  saving.value = true
  try {
    const raw = await SaveHostsEntries(JSON.stringify(entries.value))
    const res = JSON.parse(raw || '{}')
    if (res?.ok) {
      notify.create({ title: i18n('util.hostsSaved'), description: i18n('util.hostsSavedDesc'), type: 'success', duration: 4000 })
      emit('update:show', false)
    } else {
      notify.create({ title: i18n('util.hostsSaveFailed'), description: res?.error || '', type: 'error', duration: 6000 })
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <MdModal :show="show" :title="i18n('util.hostsTitle')" width="680px" closable @update:show="emit('update:show', $event)">
    <div class="hosts-wrap">
      <div v-if="groups.length > 0" class="hosts-toolbar">
        <md-chip-set class="hosts-chips">
          <md-filter-chip
            :selected="activeGroup === 'ALL'"
            :label="`${i18n('startup.source_all')} (${entries.length})`"
            @click="selectGroup('ALL', $event)"
          />
          <md-filter-chip
            v-for="g in groups"
            :key="g"
            :selected="activeGroup === g"
            :label="g"
            @click="selectGroup(g, $event)"
          />
        </md-chip-set>
        <div v-if="filtered.length > 0" class="hosts-batch">
          <md-text-button @click="toggleGroupAll(true)">{{ i18n('util.hostsEnableAll') }}</md-text-button>
          <md-text-button @click="toggleGroupAll(false)">{{ i18n('util.hostsDisableAll') }}</md-text-button>
        </div>
      </div>

      <div class="hosts-add-row">
        <input v-model="newIp" class="md-input hosts-ip" :placeholder="i18n('util.hostsIpPlaceholder')" />
        <input v-model="newDomain" class="md-input hosts-domain" :placeholder="i18n('util.hostsDomainPlaceholder')" @keyup.enter="addEntry" />
        <input v-model="newGroup" class="md-input hosts-group" :placeholder="i18n('util.hostsGroupPlaceholder')" @keyup.enter="addEntry" />
        <md-filled-tonal-button @click="addEntry">
          <MdIcon slot="icon" name="add" :size="18" />
          {{ i18n('sec.ifeoAdd') }}
        </md-filled-tonal-button>
      </div>

      <div v-if="loading" class="hosts-state">
        <md-circular-progress indeterminate style="--md-circular-progress-size: 22px" />
        <span>{{ i18n('common.loading') }}</span>
      </div>
      <div v-else-if="filtered.length === 0" class="hosts-state">
        <span>{{ i18n('util.hostsEmpty') }}</span>
      </div>
      <div v-else class="hosts-list">
        <div v-for="item in filtered" :key="item.id" class="hosts-row" :class="{ disabled: !item.enabled }">
          <span class="hosts-col-ip">{{ item.ip }}</span>
          <span class="hosts-col-domain" :title="item.domain">{{ item.domain }}</span>
          <span class="hosts-tag">{{ item.group }}</span>
          <md-icon-button class="hosts-del" :title="i18n('common.delete')" @click="removeEntry(item.id)">
            <MdIcon name="delete" :size="18" />
          </md-icon-button>
          <md-switch :selected="item.enabled" @change="item.enabled = ($event.target as any).selected" />
        </div>
      </div>
    </div>

    <template #footer>
      <div class="hosts-footer">
        <md-text-button @click="OpenSystemTool('hosts')">{{ i18n('util.hostsOpenNotepad') }}</md-text-button>
        <div class="hosts-footer-right">
          <md-text-button @click="emit('update:show', false)">{{ i18n('home.cancel') }}</md-text-button>
          <md-filled-button :disabled="saving" @click="save">
            {{ saving ? i18n('common.running') : i18n('util.hostsSave') }}
          </md-filled-button>
        </div>
      </div>
    </template>
  </MdModal>
</template>

<style scoped>
.hosts-wrap { display: flex; flex-direction: column; gap: 12px; }
.hosts-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
.hosts-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.hosts-batch { display: flex; gap: 2px; }
.hosts-add-row { display: flex; align-items: center; gap: 8px; }
.md-input {
  height: 38px;
  padding: 0 12px;
  border-radius: 12px;
  border: 1px solid var(--md-sys-color-outline-variant);
  background: var(--md-sys-color-surface-container-low);
  color: var(--md-sys-color-on-surface);
  font-size: 13px;
  outline: none;
}
.md-input:focus { border-color: var(--md-sys-color-primary); }
.hosts-ip { width: 124px; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
.hosts-domain { flex: 1; min-width: 140px; }
.hosts-group { width: 112px; }
.hosts-state { display: flex; align-items: center; justify-content: center; gap: 10px; padding: 28px; color: var(--md-sys-color-on-surface-variant); font-size: 13px; }
.hosts-list { max-height: 340px; overflow-y: auto; display: flex; flex-direction: column; gap: 6px; padding-right: 2px; }
.hosts-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 14px;
  background: var(--md-sys-color-surface-container-low);
}
.hosts-row.disabled .hosts-col-ip,
.hosts-row.disabled .hosts-col-domain { opacity: 0.5; text-decoration: line-through; }
.hosts-col-ip { width: 124px; flex-shrink: 0; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12.5px; color: var(--md-sys-color-primary); }
.hosts-col-domain { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.hosts-tag { font-size: 11px; padding: 2px 8px; border-radius: 9999px; background: var(--md-sys-color-secondary-container); color: var(--md-sys-color-on-secondary-container); }
.hosts-del { opacity: 0; transition: opacity 0.15s ease; --md-icon-button-hover-icon-color: var(--md-sys-color-error); }
.hosts-row:hover .hosts-del, .hosts-row:focus-within .hosts-del { opacity: 1; }
.hosts-footer { display: flex; justify-content: space-between; align-items: center; width: 100%; }
.hosts-footer-right { display: flex; gap: 8px; }
</style>
