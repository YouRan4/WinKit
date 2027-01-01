<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import MdModal from '../components/MdModal.vue'
import MdIcon from '../components/MdIcon.vue'
import WaitModal from '../components/WaitModal.vue'
import { useNotify } from '../composables/useNotify'
import { ListAppxPackages, UninstallAppx } from '../../wailsjs/go/main/App'

const { t: i18n } = useI18n()
const notify = useNotify()

const showModal = ref(false)
const modalText = ref('')
const loading = ref(false)
const searchText = ref('')

interface AppxPackage {
  Name: string
  PackageFullName: string
  Version: string
  DisplayName: string
  Type: string
  NonRemovable?: boolean
}

const packages = ref<AppxPackage[]>([])
const showUninstallModal = ref(false)
const uninstallTarget = ref<AppxPackage | null>(null)
const expandUserApps = ref(true)
const expandSystemApps = ref(false)

const filteredUserApps = computed(() => {
  const list = packages.value.filter(p => p.Type === 'user')
  if (!searchText.value) return list
  const q = searchText.value.toLowerCase()
  return list.filter(p =>
    p.Name.toLowerCase().includes(q) ||
    p.DisplayName.toLowerCase().includes(q) ||
    p.PackageFullName.toLowerCase().includes(q)
  )
})

const filteredSystemApps = computed(() => {
  const list = packages.value.filter(p => p.Type === 'system')
  if (!searchText.value) return list
  const q = searchText.value.toLowerCase()
  return list.filter(p =>
    p.Name.toLowerCase().includes(q) ||
    p.DisplayName.toLowerCase().includes(q) ||
    p.PackageFullName.toLowerCase().includes(q)
  )
})

watch(searchText, val => {
  if (val.trim()) {
    if (filteredUserApps.value.length > 0) expandUserApps.value = true
    if (filteredSystemApps.value.length > 0) expandSystemApps.value = true
  }
})

onMounted(async () => {
  await loadPackages()
})

async function loadPackages() {
  loading.value = true
  try {
    const result = await ListAppxPackages()
    packages.value = JSON.parse(result)
  } catch {
    packages.value = []
  } finally {
    loading.value = false
  }
}

function confirmUninstall(pkg: AppxPackage) {
  uninstallTarget.value = pkg
  showUninstallModal.value = true
}

async function doUninstall() {
  if (!uninstallTarget.value) return
  showUninstallModal.value = false

  modalText.value = i18n('appx.uninstalling')
  showModal.value = true

  try {
    const ok = await UninstallAppx(uninstallTarget.value.PackageFullName)
    if (ok) {
      packages.value = packages.value.filter(p => p.PackageFullName !== uninstallTarget.value!.PackageFullName)
      notify.create({ title: i18n('appx.uninstallSuccess'), description: uninstallTarget.value.DisplayName, duration: 4000 })
    } else {
      notify.create({ title: i18n('appx.uninstallFailed'), description: uninstallTarget.value.DisplayName, duration: 6000 })
    }
  } catch (e: any) {
    notify.create({ title: i18n('appx.uninstallFailed'), description: e?.message || 'Error', duration: 6000 })
  } finally {
    showModal.value = false
    uninstallTarget.value = null
  }
}
</script>

<template>
  <div class="page">
    <WaitModal :show="showModal" :text="modalText" />

    <div class="setting-card appx-top-card">
      <div class="setting-card-header setting-card-header--flat">
        <span class="header-title">{{ i18n('appx.title') }}</span>
      </div>
      <div class="setting-row appx-search-row">
        <md-outlined-text-field
          class="appx-search-input"
          :value="searchText"
          :placeholder="i18n('appx.search')"
          @input="searchText = ($event.target as any).value"
        >
          <MdIcon slot="leading-icon" name="search" :size="20" />
          <md-icon-button
            v-if="searchText"
            slot="trailing-icon"
            @click="searchText = ''"
            :aria-label="i18n('appx.cancel')"
          >
            <MdIcon name="close" :size="18" />
          </md-icon-button>
        </md-outlined-text-field>
        <md-filled-tonal-button :disabled="loading" @click="loadPackages">
          <MdIcon slot="icon" name="refresh" :size="18" :class="{ spinning: loading }" />
          {{ i18n('appx.refresh') }}
        </md-filled-tonal-button>
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-row" style="cursor:pointer" @click="expandUserApps = !expandUserApps">
        <span class="row-label" style="font-size:15px">{{ i18n('appx.userApps') }}</span>
        <span style="flex:1"></span>
        <span class="count-chip">{{ filteredUserApps.length }}</span>
        <span class="expand-arrow" :class="{ open: expandUserApps }">▶</span>
      </div>
      <div v-if="expandUserApps && loading" class="setting-row" style="justify-content:center; gap:10px; color:var(--md-sys-color-on-surface-variant)">
        <md-circular-progress indeterminate style="--md-circular-progress-size: 20px" />
        <span>{{ i18n('appx.loading') }}</span>
      </div>
      <div v-if="expandUserApps && !loading" class="appx-scroll">
        <div v-for="pkg in filteredUserApps" :key="pkg.PackageFullName" class="setting-row appx-item-row">
          <div style="flex:1; min-width:0">
            <div class="row-label truncate">{{ pkg.DisplayName }}</div>
            <div
              v-if="pkg.Name.toLowerCase() !== pkg.DisplayName.toLowerCase()"
              class="row-desc appx-mono truncate"
              :title="pkg.Name"
            >{{ pkg.Name }}</div>
          </div>
          <div class="pkg-ver">{{ pkg.Version }}</div>
          <md-outlined-button :disabled="pkg.NonRemovable" @click.stop="confirmUninstall(pkg)">
            {{ i18n('appx.uninstall') }}
          </md-outlined-button>
        </div>
      </div>
      <div v-if="expandUserApps && !loading && filteredUserApps.length === 0" class="setting-row" style="justify-content:center; color:var(--md-sys-color-on-surface-variant)">
        {{ i18n('appx.noResults') }}
      </div>
    </div>

    <div class="setting-card">
      <div class="setting-row" style="cursor:pointer" @click="expandSystemApps = !expandSystemApps">
        <span class="row-label" style="font-size:15px">{{ i18n('appx.systemApps') }}</span>
        <span style="flex:1"></span>
        <span class="count-chip">{{ filteredSystemApps.length }}</span>
        <span class="expand-arrow" :class="{ open: expandSystemApps }">▶</span>
      </div>
      <div v-if="expandSystemApps && loading" class="setting-row" style="justify-content:center; gap:10px; color:var(--md-sys-color-on-surface-variant)">
        <md-circular-progress indeterminate style="--md-circular-progress-size: 20px" />
        <span>{{ i18n('appx.loading') }}</span>
      </div>
      <div v-if="expandSystemApps && !loading" class="appx-scroll">
        <div v-for="pkg in filteredSystemApps" :key="pkg.PackageFullName" class="setting-row appx-item-row">
          <div style="flex:1; min-width:0">
            <div class="row-label truncate">{{ pkg.DisplayName }}</div>
            <div
              v-if="pkg.Name.toLowerCase() !== pkg.DisplayName.toLowerCase()"
              class="row-desc appx-mono truncate"
              :title="pkg.Name"
            >{{ pkg.Name }}</div>
          </div>
          <div class="pkg-ver">{{ pkg.Version }}</div>
          <md-outlined-button :disabled="pkg.NonRemovable" @click.stop="confirmUninstall(pkg)">
            {{ i18n('appx.uninstall') }}
          </md-outlined-button>
        </div>
      </div>
      <div v-if="expandSystemApps && !loading && filteredSystemApps.length === 0" class="setting-row" style="justify-content:center; color:var(--md-sys-color-on-surface-variant)">
        {{ i18n('appx.noResults') }}
      </div>
    </div>

    <MdModal v-model:show="showUninstallModal" :title="i18n('appx.uninstallConfirm')" width="440px">
      <div style="margin-bottom:12px; color:var(--md-sys-color-on-surface-variant)">
        {{ i18n('appx.uninstallDesc') }}
      </div>
      <div v-if="uninstallTarget" style="padding:10px 14px; background:var(--md-sys-color-surface-container-low); border-radius:12px">
        <div style="font-weight:500">{{ uninstallTarget.DisplayName }}</div>
        <div style="font-size:12px; color:var(--md-sys-color-on-surface-variant); font-family:monospace">{{ uninstallTarget.Name }}</div>
      </div>
      <template #footer>
        <div style="display:flex; justify-content:flex-end; gap:8px">
          <md-text-button @click="showUninstallModal = false">{{ i18n('appx.cancel') }}</md-text-button>
          <md-filled-button @click="doUninstall">{{ i18n('appx.confirm') }}</md-filled-button>
        </div>
      </template>
    </MdModal>
  </div>
</template>

<style scoped>
.appx-top-card {
  margin-bottom: 16px;
}
.appx-search-row {
  padding: 12px 16px;
  gap: 12px;
}
.appx-search-input {
  flex: 1;
  min-width: 0;
}
.appx-item-row {
  padding: 12px 18px;
}
.appx-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  opacity: 0.72;
}
.truncate {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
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
.appx-scroll {
  max-height: 40vh;
  overflow-y: auto;
}
.pkg-ver {
  flex-shrink: 0;
  width: 96px;
  text-align: right;
  font-size: 12px;
  color: var(--md-sys-color-on-surface-variant);
}
.spinning {
  animation: spin 0.9s linear infinite;
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
