<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import MdModal from '../components/MdModal.vue'
import { useNotify } from '../composables/useNotify'
import { ListAllStartupItems, ToggleStartupItem, DeleteStartupItem, OpenTargetLocation } from '../../wailsjs/go/main/App'

const { t: i18n } = useI18n()
const notify = useNotify()

type StartupSource = 'registry' | 'folder' | 'task' | 'service' | 'uwp' | 'advanced'

interface StartupItem {
  id: string
  name: string
  source: StartupSource
  location: string
  command: string
  enabled: boolean
  isSystem: boolean
  canDisable: boolean
  canDelete: boolean
  hive?: string
  regSubPath?: string
  approvedKey?: string
  taskPath?: string
}

const loading = ref(false)
const searchText = ref('')
const sourceFilter = ref<string>('all')
const hideSystem = ref(true)
const items = ref<StartupItem[]>([])
const busyId = ref<string | null>(null)
const deleteTarget = ref<StartupItem | null>(null)
const showDeleteModal = ref(false)

const sources = ['all', 'registry', 'folder', 'task', 'service', 'uwp', 'advanced'] as const

const sourceIconMap: Record<StartupSource, string> = {
  registry: 'database',
  folder: 'folder_open',
  task: 'monitoring',
  service: 'dns',
  uwp: 'widgets',
  advanced: 'shield',
}

const filteredItems = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  return items.value.filter(item => {
    if (hideSystem.value && item.isSystem) return false
    if (sourceFilter.value !== 'all' && item.source !== sourceFilter.value) return false
    if (!q) return true
    return (
      item.name.toLowerCase().includes(q) ||
      item.location.toLowerCase().includes(q) ||
      item.command.toLowerCase().includes(q)
    )
  })
})

function sourceCount(src: string) {
  return items.value.filter(item => {
    if (hideSystem.value && item.isSystem) return false
    return src === 'all' || item.source === src
  }).length
}

function showLocation(item: StartupItem): boolean {
  const loc = (item.location || '').trim()
  if (!loc) return false
  const name = (item.name || '').trim().toLowerCase()
  const locLow = loc.toLowerCase()
  if (locLow === name || name.includes(locLow)) return false
  return true
}

function showCommand(item: StartupItem): boolean {
  const cmd = (item.command || '').trim()
  if (!cmd) return false
  const loc = (item.location || '').trim().toLowerCase()
  const name = (item.name || '').trim().toLowerCase()
  const cmdLow = cmd.toLowerCase()
  if (cmdLow === loc || cmdLow === name) return false
  return true
}

function selectSource(src: string, ev: Event) {
  sourceFilter.value = src
  const target = ev.currentTarget as any
  if (target && !target.selected) {
    target.selected = true
  }
}

async function loadItems() {
  loading.value = true
  try {
    const raw = await ListAllStartupItems()
    items.value = JSON.parse(raw) || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function toggleItem(item: StartupItem, next: boolean) {
  if (!item.canDisable || busyId.value) return
  if (item.enabled === next) return
  busyId.value = item.id
  try {
    const ok = await ToggleStartupItem(JSON.stringify(item), next)
    if (ok) {
      item.enabled = next
      notify.create({
        title: next ? i18n('startup.enabledSuccess') : i18n('startup.disabledSuccess'),
        description: item.name,
        duration: 3000,
      })
    } else {
      notify.create({
        title: i18n('startup.toggleFailed'),
        description: item.name,
        type: 'error',
        duration: 5000,
      })
    }
  } catch (e: any) {
    notify.create({
      title: i18n('startup.toggleFailed'),
      description: e?.message || item.name,
      type: 'error',
      duration: 5000,
    })
  } finally {
    busyId.value = null
  }
}

function canLocate(item: StartupItem): boolean {
  const s = (item.command || item.location || '').trim()
  return s.includes(':\\') || s.includes('%')
}

async function locateItem(item: StartupItem) {
  const ok = await OpenTargetLocation(item.command || item.location || '')
  if (!ok) {
    notify.create({ title: i18n('common.locateFailed'), description: item.command || item.location, type: 'warning', duration: 3500 })
  }
}

function askDelete(item: StartupItem) {
  deleteTarget.value = item
  showDeleteModal.value = true
}

async function confirmDelete() {
  if (!deleteTarget.value) return
  const target = deleteTarget.value
  showDeleteModal.value = false
  busyId.value = target.id
  try {
    const ok = await DeleteStartupItem(JSON.stringify(target))
    if (ok) {
      items.value = items.value.filter(i => i.id !== target.id)
      notify.create({
        title: i18n('startup.deleteSuccess'),
        description: target.name,
        duration: 3500,
      })
    } else {
      notify.create({
        title: i18n('startup.deleteFailed'),
        description: target.name,
        type: 'error',
        duration: 5000,
      })
    }
  } catch (e: any) {
    notify.create({
      title: i18n('startup.deleteFailed'),
      description: e?.message || target.name,
      type: 'error',
      duration: 5000,
    })
  } finally {
    busyId.value = null
    deleteTarget.value = null
  }
}

onMounted(loadItems)
</script>

<template>
  <div class="page">
    <div class="setting-card compact-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('startup.title') }}</span>
      </div>

      <div class="setting-row compact-row search-action-row">
        <md-outlined-text-field
          class="flex-search"
          :value="searchText"
          :placeholder="i18n('startup.searchPlaceholder')"
          @input="searchText = ($event.target as any).value"
        >
          <MdIcon slot="leading-icon" name="search" :size="20" />
          <md-icon-button
            v-if="searchText"
            slot="trailing-icon"
            @click="searchText = ''"
            :aria-label="i18n('home.cancel')"
          >
            <MdIcon name="close" :size="18" />
          </md-icon-button>
        </md-outlined-text-field>

        <md-filled-tonal-button :disabled="loading" @click="loadItems">
          <MdIcon slot="icon" name="refresh" :size="18" :class="{ spinning: loading }" />
          {{ i18n('common.refresh') }}
        </md-filled-tonal-button>
      </div>

      <div class="setting-row compact-row chip-row">
        <md-chip-set class="full-chip-set">
          <md-filter-chip
            v-for="src in sources"
            :key="src"
            :selected="sourceFilter === src"
            :label="`${i18n('startup.source_' + src)} (${sourceCount(src)})`"
            @click="selectSource(src, $event)"
          />
        </md-chip-set>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat list-header">
        <div class="list-header-left">
          <span class="header-title">{{ i18n(`startup.source_${sourceFilter}`) }}</span>
          <span class="count-chip">{{ filteredItems.length }}</span>
        </div>
        <div class="hide-sys-toggle">
          <span class="hide-sys-label">{{ i18n('startup.hideSystem') }}</span>
          <md-switch
            :selected="hideSystem"
            @change="hideSystem = ($event.target as any).selected"
          />
        </div>
      </div>

      <div v-if="loading" class="setting-row state-row">
        <md-circular-progress indeterminate style="--md-circular-progress-size: 22px" />
        <span>{{ i18n('common.loading') }}</span>
      </div>

      <div v-else-if="filteredItems.length === 0" class="setting-row state-row">
        <span>{{ i18n('startup.empty') }}</span>
      </div>

      <template v-else>
        <div
          v-for="item in filteredItems"
          :key="item.id"
          class="setting-row item-row"
          :class="{ 'row-disabled': !item.enabled }"
        >
          <MdIcon :name="sourceIconMap[item.source] || 'bolt'" :size="20" class="row-icon" />
          <div class="item-body">
            <div class="title-line">
              <span class="row-label item-title">{{ item.name }}</span>
              <span class="tonal-badge">{{ i18n(`startup.source_${item.source}`) }}</span>
              <span v-if="item.isSystem" class="tonal-badge tonal-badge--tertiary">
                {{ i18n('startup.systemTag') }}
              </span>
            </div>
            <div v-if="showLocation(item)" class="row-desc subtle-meta truncate" :title="item.location">
              {{ item.location }}
            </div>
            <div v-if="showCommand(item)" class="row-desc mono-path truncate" :title="item.command">
              {{ item.command }}
            </div>
          </div>

          <div class="row-actions item-actions">
            <div class="hover-slot">
              <md-icon-button
                v-if="canLocate(item)"
                class="locate-icon-btn"
                :title="i18n('common.openLocation')"
                @click="locateItem(item)"
              >
                <MdIcon name="folder_open" :size="18" />
              </md-icon-button>
            </div>
            <div class="del-slot">
              <md-icon-button
                v-if="item.canDelete"
                class="danger-icon-btn"
                :disabled="busyId === item.id"
                :title="i18n('common.delete')"
                @click="askDelete(item)"
              >
                <MdIcon name="delete" :size="18" />
              </md-icon-button>
            </div>
            <div class="switch-slot">
              <md-switch
                v-if="item.canDisable"
                :selected="item.enabled"
                :disabled="busyId === item.id"
                @change="toggleItem(item, ($event.target as any).selected)"
              />
            </div>
          </div>
        </div>
      </template>
    </div>

    <MdModal
      v-model:show="showDeleteModal"
      :title="i18n('startup.deleteConfirmTitle')"
      width="440px"
    >
      <div class="modal-desc">
        {{ i18n('startup.deleteConfirmDesc', { name: deleteTarget?.name || '' }) }}
      </div>
      <div v-if="deleteTarget" class="modal-target-box">
        <div class="modal-target-name">{{ deleteTarget.name }}</div>
        <div class="modal-target-sub">{{ deleteTarget.command || deleteTarget.location }}</div>
      </div>
      <template #footer>
        <div class="modal-footer-actions">
          <md-text-button @click="showDeleteModal = false">{{ i18n('home.cancel') }}</md-text-button>
          <md-filled-button @click="confirmDelete">{{ i18n('common.delete') }}</md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>

<style scoped>
.compact-card {
  margin-bottom: 16px;
}

.compact-row {
  padding: 12px 16px;
  gap: 12px;
}

.search-action-row {
  align-items: center;
}

.flex-search {
  flex: 1;
  min-width: 0;
}

.chip-row {
  padding-top: 10px;
  padding-bottom: 10px;
}

.full-chip-set {
  width: 100%;
}

.list-header {
  justify-content: space-between;
  padding-bottom: 8px;
}

.list-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hide-sys-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.hide-sys-label {
  font-size: 12.5px;
  color: var(--md-sys-color-on-surface-variant);
  user-select: none;
}

.count-chip {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 10px;
  border-radius: 9999px;
  background: var(--md-sys-color-secondary-container);
  color: var(--md-sys-color-on-secondary-container);
}

.state-row {
  justify-content: center;
  gap: 12px;
  padding: 36px 20px;
  color: var(--md-sys-color-on-surface-variant);
  font-size: 13.5px;
}

.item-row {
  padding: 12px 18px;
}

.item-body {
  flex: 1;
  min-width: 0;
}

.title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.row-disabled .item-title {
  opacity: 0.55;
  text-decoration: line-through;
}

.row-disabled .row-icon {
  opacity: 0.5;
}

.tonal-badge {
  font-size: 11px;
  font-weight: 500;
  padding: 1px 8px;
  border-radius: 9999px;
  background: var(--md-sys-color-secondary-container);
  color: var(--md-sys-color-on-secondary-container);
  line-height: 1.4;
}

.tonal-badge--tertiary {
  background: var(--md-sys-color-tertiary-container);
  color: var(--md-sys-color-tertiary);
}

.truncate {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.subtle-meta {
  font-size: 12px;
  color: var(--md-sys-color-on-surface-variant);
  opacity: 0.85;
}

.mono-path {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  color: var(--md-sys-color-on-surface-variant);
  opacity: 0.72;
}

.item-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.hover-slot,
.del-slot {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.switch-slot {
  width: 46px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.locate-icon-btn {
  opacity: 0;
  transition: opacity 0.15s ease;
  --md-icon-button-icon-color: var(--md-sys-color-on-surface-variant);
}

.danger-icon-btn {
  opacity: 0;
  transition: opacity 0.15s ease;
  --md-icon-button-icon-color: var(--md-sys-color-on-surface-variant);
  --md-icon-button-hover-icon-color: var(--md-sys-color-error);
  --md-icon-button-focus-icon-color: var(--md-sys-color-error);
  --md-icon-button-pressed-icon-color: var(--md-sys-color-error);
}

.item-row:hover .locate-icon-btn,
.item-row:focus-within .locate-icon-btn,
.item-row:hover .danger-icon-btn,
.item-row:focus-within .danger-icon-btn {
  opacity: 1;
}

.modal-desc {
  margin-bottom: 12px;
  font-size: 13.5px;
  line-height: 1.55;
  color: var(--md-sys-color-on-surface-variant);
}

.modal-target-box {
  padding: 12px 14px;
  border-radius: 14px;
  background: var(--md-sys-color-surface-container-low);
  border: 1px solid var(--md-sys-color-outline-variant);
}

.modal-target-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}

.modal-target-sub {
  margin-top: 4px;
  font-size: 12px;
  color: var(--md-sys-color-on-surface-variant);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  word-break: break-all;
}

.modal-footer-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.spinning {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
