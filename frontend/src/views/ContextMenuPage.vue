<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import { useNotify } from '../composables/useNotify'
import { explorerRestartPrompt } from '../composables/useExplorerRestartPrompt'
import { ListContextMenuItems, SetContextMenuItemEnabled, OpenTargetLocation } from '../../wailsjs/go/main/App'

const { t: i18n } = useI18n()
const notify = useNotify()

type MenuScope = 'file' | 'directory' | 'background' | 'drive'

interface ContextMenuItem {
  id: string
  name: string
  scope: MenuScope
  kind: 'shell' | 'shellex'
  regPath: string
  command: string
  enabled: boolean
  isSystem: boolean
}

const loading = ref(false)
const searchText = ref('')
const scopeFilter = ref<string>('all')
const hideSystem = ref(true)
const items = ref<ContextMenuItem[]>([])
const busyId = ref<string | null>(null)

const scopes = ['all', 'file', 'directory', 'background', 'drive'] as const

const scopeIconMap: Record<MenuScope, string> = {
  file: 'menu_book',
  directory: 'folder_open',
  background: 'desktop_windows',
  drive: 'hard_drive',
}

const filteredItems = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  return items.value.filter(item => {
    if (hideSystem.value && item.isSystem) return false
    if (scopeFilter.value !== 'all' && item.scope !== scopeFilter.value) return false
    if (!q) return true
    return (
      item.name.toLowerCase().includes(q) ||
      item.regPath.toLowerCase().includes(q) ||
      item.command.toLowerCase().includes(q)
    )
  })
})

function scopeCount(sc: string) {
  return items.value.filter(item => {
    if (hideSystem.value && item.isSystem) return false
    return sc === 'all' || item.scope === sc
  }).length
}

function showCommand(item: ContextMenuItem): boolean {
  const cmd = (item.command || '').trim()
  if (!cmd) return false
  if (cmd.toLowerCase() === (item.regPath || '').trim().toLowerCase()) return false
  if (cmd.toLowerCase() === (item.name || '').trim().toLowerCase()) return false
  return true
}

function selectScope(sc: string, ev: Event) {
  scopeFilter.value = sc
  const target = ev.currentTarget as any
  if (target && !target.selected) {
    target.selected = true
  }
}

async function loadItems() {
  loading.value = true
  try {
    const raw = await ListContextMenuItems()
    items.value = JSON.parse(raw) || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function toggleItem(item: ContextMenuItem, next: boolean) {
  if (busyId.value) return
  if (item.enabled === next) return
  busyId.value = item.id
  try {
    const ok = await SetContextMenuItemEnabled(item.kind, item.regPath, item.command, next)
    if (ok) {
      item.enabled = next
      notify.create({
        title: next ? i18n('contextMenu.enabledSuccess') : i18n('contextMenu.disabledSuccess'),
        description: item.name,
        duration: 3000,
      })
      if (item.kind === 'shellex') {
        explorerRestartPrompt.show()
      }
    } else {
      notify.create({
        title: i18n('contextMenu.toggleFailed'),
        description: item.name,
        type: 'error',
        duration: 5000,
      })
    }
  } catch (e: any) {
    notify.create({
      title: i18n('contextMenu.toggleFailed'),
      description: e?.message || item.name,
      type: 'error',
      duration: 5000,
    })
  } finally {
    busyId.value = null
  }
}

function canLocate(item: ContextMenuItem): boolean {
  const s = (item.command || '').trim()
  return s.includes(':\\') || s.includes('%')
}

async function locateItem(item: ContextMenuItem) {
  const ok = await OpenTargetLocation(item.command || '')
  if (!ok) {
    notify.create({ title: i18n('common.locateFailed'), description: item.command, type: 'warning', duration: 3500 })
  }
}

onMounted(loadItems)
</script>

<template>
  <div class="page">
    <div class="setting-card compact-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('contextMenu.title') }}</span>
      </div>

      <div class="setting-row compact-row search-action-row">
        <md-outlined-text-field
          class="flex-search"
          :value="searchText"
          :placeholder="i18n('contextMenu.searchPlaceholder')"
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
            v-for="sc in scopes"
            :key="sc"
            :selected="scopeFilter === sc"
            :label="`${i18n('contextMenu.scope_' + sc)} (${scopeCount(sc)})`"
            @click="selectScope(sc, $event)"
          />
        </md-chip-set>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-card-header setting-card-header--flat list-header">
        <div class="list-header-left">
          <span class="header-title">{{ i18n(`contextMenu.scope_${scopeFilter}`) }}</span>
          <span class="count-chip">{{ filteredItems.length }}</span>
        </div>
        <div class="hide-sys-toggle">
          <span class="hide-sys-label">{{ i18n('contextMenu.hideSystem') }}</span>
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
        <span>{{ i18n('contextMenu.empty') }}</span>
      </div>

      <template v-else>
        <div
          v-for="item in filteredItems"
          :key="item.id"
          class="setting-row item-row"
          :class="{ 'row-disabled': !item.enabled }"
        >
          <MdIcon :name="scopeIconMap[item.scope] || 'menu'" :size="20" class="row-icon" />
          <div class="item-body">
            <div class="title-line">
              <span class="row-label item-title">{{ item.name }}</span>
              <span class="tonal-badge">{{ i18n(`contextMenu.scope_${item.scope}`) }}</span>
              <span class="tonal-badge tonal-badge--primary">{{ item.kind }}</span>
              <span v-if="item.isSystem" class="tonal-badge tonal-badge--tertiary">
                {{ i18n('contextMenu.systemTag') }}
              </span>
            </div>
            <div class="row-desc subtle-meta truncate" :title="item.regPath">{{ item.regPath }}</div>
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
            <md-switch
              :selected="item.enabled"
              :disabled="busyId === item.id"
              @change="toggleItem(item, ($event.target as any).selected)"
            />
          </div>
        </div>
      </template>
    </div>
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

.tonal-badge--primary {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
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

.hover-slot {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.locate-icon-btn {
  opacity: 0;
  transition: opacity 0.15s ease;
  --md-icon-button-icon-color: var(--md-sys-color-on-surface-variant);
}

.item-row:hover .locate-icon-btn,
.item-row:focus-within .locate-icon-btn {
  opacity: 1;
}

.spinning {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
