<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import MdIcon from '../components/MdIcon.vue'
import {
  WORKFLOW_BLOCKS,
  WORKFLOW_TEMPLATES,
  type BlockCategory,
  type WorkflowBlockDef,
  type WorkflowStep,
} from '../data/workflowCatalog'
import {
  CreateRestorePoint,
  DecodeWinkitBase64,
  SaveWinkitFileDialog,
  LoadBuiltinPreset,
  OpenWinkitFileDialog,
  RestartExplorer,
  TakePendingWinkitFile,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { useNotify } from '../composables/useNotify'
import { runBackgroundTask, updateBackgroundTask, useTaskRunning } from '../composables/useBackgroundTasks'

const { t: i18n } = useI18n()
const notify = useNotify()

type StepRunState = 'idle' | 'running' | 'done' | 'skipped' | 'error'

const STORAGE_KEY = 'winkit_workflow_steps'
const categories: Array<'all' | BlockCategory> = ['all', 'security', 'performance', 'personalization', 'updates', 'utilities']
const catFilter = ref<'all' | BlockCategory>('all')
const search = ref('')
const steps = ref<WorkflowStep[]>([])
const autoRestorePoint = ref(true)
const currentStatusMap = ref<Record<string, boolean | undefined>>({})
const runStates = ref<Record<string, StepRunState>>({})
const currentActionText = ref('')
const dragIndex = ref<number | null>(null)
const dragOverIndex = ref<number | null>(null)
const highlightedUid = ref<string | null>(null)
let highlightTimer: ReturnType<typeof setTimeout> | null = null
const running = useTaskRunning('workflow-run')
let uidSeq = 1

const blockMap = new Map<string, WorkflowBlockDef>(WORKFLOW_BLOCKS.map(b => [b.id, b]))

const filteredBlocks = computed(() => {
  const q = search.value.trim().toLowerCase()
  return WORKFLOW_BLOCKS.filter(b => {
    if (catFilter.value !== 'all' && b.category !== catFilter.value) return false
    if (!q) return true
    return i18n(b.labelKey).toLowerCase().includes(q) || b.id.includes(q)
  })
})

function saveLocal() {
  // 仅保留当前会话内存态，关闭软件后自动恢复为空队列，避免残留
}

function loadLocal() {
  localStorage.removeItem(STORAGE_KEY)
}

async function refreshPreviewStatus() {
  const toggles = new Set(
    steps.value.map(s => blockMap.get(s.blockId)).filter((b): b is WorkflowBlockDef => Boolean(b?.getStatus)),
  )
  await Promise.all(
    Array.from(toggles).map(async b => {
      try {
        currentStatusMap.value[b.id] = await b.getStatus!()
      } catch {
        currentStatusMap.value[b.id] = undefined
      }
    }),
  )
}

async function applyDecodedWorkflow(decodedJson: string, showToast = true) {
  const parsed = JSON.parse(decodedJson)
  const arr = parsed?.steps
  if (!Array.isArray(arr)) throw new Error('Invalid format')
  if (typeof parsed?.autoRestorePoint === 'boolean') {
    autoRestorePoint.value = parsed.autoRestorePoint
  }
  const imported: WorkflowStep[] = []
  for (const item of arr) {
    const def = blockMap.get(item?.blockId)
    if (!def) continue
    imported.push({
      uid: `s_${uidSeq++}`,
      blockId: def.id,
      enabled: item.enabled !== false,
      target: def.kind === 'toggle' ? Boolean(item.target) : true,
    })
  }
  steps.value = imported
  runStates.value = {}
  saveLocal()
  await refreshPreviewStatus()
  if (showToast) {
    notify.create({
      title: i18n('workflow.importSuccess'),
      description: i18n('workflow.importPreviewHint', { count: imported.length }),
      type: 'success',
      duration: 5000,
    })
  }
}

async function loadAndAutoRun(decoded: string) {
  await applyDecodedWorkflow(decoded, false)
  await runWorkflow()
}

onMounted(async () => {
  loadLocal()
  const autorun = sessionStorage.getItem('winkit_autorun_workflow') || (await TakePendingWinkitFile().catch(() => ''))
  if (autorun) {
    sessionStorage.removeItem('winkit_autorun_workflow')
    void loadAndAutoRun(autorun).catch(() => {})
  } else {
    void refreshPreviewStatus()
  }
  EventsOn('winkit:run-workflow', (decoded: string) => {
    if (decoded) {
      sessionStorage.removeItem('winkit_autorun_workflow')
      void loadAndAutoRun(decoded).catch(() => {})
    }
  })
})

function addBlock(b: WorkflowBlockDef) {
  const existing = steps.value.find(s => s.blockId === b.id)
  if (existing) {
    if (highlightTimer) clearTimeout(highlightTimer)
    highlightedUid.value = existing.uid
    document.getElementById(`wf-step-${existing.uid}`)?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
    highlightTimer = setTimeout(() => {
      if (highlightedUid.value === existing.uid) highlightedUid.value = null
    }, 1500)
    return
  }
  steps.value.push({
    uid: `s_${uidSeq++}`,
    blockId: b.id,
    enabled: true,
    target: b.kind === 'toggle' ? (b.defaultTarget ?? true) : true,
  })
  saveLocal()
  if (b.getStatus && currentStatusMap.value[b.id] === undefined) {
    void b.getStatus().then(v => { currentStatusMap.value[b.id] = v }).catch(() => {})
  }
}

function removeStep(uid: string) {
  steps.value = steps.value.filter(s => s.uid !== uid)
  saveLocal()
}

function onDragStart(idx: number, ev: DragEvent) {
  if (running.value) return
  dragIndex.value = idx
  if (ev.dataTransfer) {
    ev.dataTransfer.effectAllowed = 'move'
    ev.dataTransfer.setData('text/plain', String(idx))
  }
}

function onDragOver(idx: number) {
  if (running.value || dragIndex.value === null) return
  dragOverIndex.value = idx
}

function onDrop(targetIdx: number) {
  if (running.value || dragIndex.value === null) return
  const from = dragIndex.value
  dragIndex.value = null
  dragOverIndex.value = null
  if (from === targetIdx || from < 0 || from >= steps.value.length) return
  const arr = [...steps.value]
  const [moved] = arr.splice(from, 1)
  arr.splice(targetIdx, 0, moved)
  steps.value = arr
  saveLocal()
}

function onDragEnd() {
  dragIndex.value = null
  dragOverIndex.value = null
}

async function loadTemplate(tplId: string) {
  const decoded = await LoadBuiltinPreset(tplId).catch(() => '')
  if (!decoded) return
  await applyDecodedWorkflow(decoded, false).catch(() => {})
}

async function saveWinkitFile() {
  const payload = {
    magic: 'WINKIT_WORKFLOW',
    formatVersion: 1,
    app: 'WinKit',
    exportedAt: new Date().toISOString(),
    autoRestorePoint: autoRestorePoint.value,
    steps: steps.value.map(({ blockId, enabled, target }) => ({ blockId, enabled, target })),
  }
  const res = await SaveWinkitFileDialog(JSON.stringify(payload))
  if (!res) return
  if (res.startsWith('err:')) {
    notify.create({ title: i18n('workflow.saveFailed'), description: res.slice(4), type: 'error', duration: 5000 })
    return
  }
  notify.create({ title: i18n('workflow.saveSuccess'), description: res, type: 'success', duration: 4000 })
}

async function triggerImport() {
  try {
    const res = await OpenWinkitFileDialog()
    if (!res) return
    if (res.startsWith('err:')) {
      notify.create({ title: i18n('workflow.importFailed'), description: res.slice(4), type: 'error', duration: 4000 })
      return
    }
    await applyDecodedWorkflow(res, true)
  } catch {
    notify.create({ title: i18n('workflow.importFailed'), type: 'error', duration: 4000 })
  }
}

function importWinkitFile(file: File) {
  const reader = new FileReader()
  reader.onload = async () => {
    try {
      const buf = new Uint8Array(reader.result as ArrayBuffer)
      let bin = ''
      for (let i = 0; i < buf.length; i++) bin += String.fromCharCode(buf[i])
      const decoded = await DecodeWinkitBase64(btoa(bin))
      if (!decoded) throw new Error('Invalid .winkit')
      await applyDecodedWorkflow(decoded, true)
    } catch {
      notify.create({ title: i18n('workflow.importFailed'), type: 'error', duration: 4000 })
    }
  }
  reader.readAsArrayBuffer(file)
}

function onCanvasDrop(ev: DragEvent) {
  if (running.value) return
  const file = ev.dataTransfer?.files?.[0]
  if (file) {
    importWinkitFile(file)
  }
}

function diffLabel(step: WorkflowStep): 'change' | 'same' | 'action' {
  const def = blockMap.get(step.blockId)
  if (!def || def.kind === 'action') return 'action'
  const cur = currentStatusMap.value[def.id]
  if (cur === undefined) return 'change'
  return cur === step.target ? 'same' : 'change'
}

async function runWorkflow() {
  const active = steps.value.filter(s => s.enabled)
  if (active.length === 0) return

  runStates.value = {}
  for (const s of steps.value) {
    runStates.value[s.uid] = s.enabled ? 'idle' : 'skipped'
  }

  let okCount = 0
  let skipCount = 0
  let failCount = 0
  let needExplorerRestart = false

  const { skipped } = await runBackgroundTask({
    key: 'workflow-run',
    title: i18n('workflow.runningTask'),
    description: i18n('common.bgTaskRunningHint'),
    run: async () => {
      if (autoRestorePoint.value) {
        currentActionText.value = i18n('workflow.creatingRestore')
        updateBackgroundTask('workflow-run', { description: i18n('workflow.creatingRestore') })
        await CreateRestorePoint('WinKit 任务编排前还原点').catch(() => {})
      }
      for (let i = 0; i < active.length; i++) {
        const step = active[i]
        const def = blockMap.get(step.blockId)
        if (!def) continue
        const stepName = i18n(def.labelKey)
        const progressText = i18n('workflow.runningStepDetail', {
          current: i + 1,
          total: active.length,
          name: stepName,
        })
        currentActionText.value = progressText
        updateBackgroundTask('workflow-run', { description: progressText })
        runStates.value[step.uid] = 'running'
        document.getElementById(`wf-step-${step.uid}`)?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
        try {
          if (def.kind === 'toggle' && def.getStatus && def.setStatus) {
            const cur = await def.getStatus()
            currentStatusMap.value[def.id] = cur
            if (cur === step.target) {
              runStates.value[step.uid] = 'skipped'
              skipCount++
              continue
            }
            const ok = await def.setStatus(step.target)
            if (ok) {
              currentStatusMap.value[def.id] = step.target
              runStates.value[step.uid] = 'done'
              okCount++
              if (def.needsExplorerRestart) needExplorerRestart = true
            } else {
              runStates.value[step.uid] = 'error'
              failCount++
            }
          } else if (def.kind === 'action' && def.runAction) {
            const ok = await def.runAction()
            runStates.value[step.uid] = ok ? 'done' : 'error'
            if (ok) okCount++
            else failCount++
          }
        } catch {
          runStates.value[step.uid] = 'error'
          failCount++
        }
        await new Promise(resolve => setTimeout(resolve, 200))
      }
    },
  })

  if (skipped) return
  currentActionText.value = ''
  notify.create({
    title: i18n('workflow.runComplete'),
    description: i18n('workflow.runSummary', { done: okCount, skipped: skipCount, failed: failCount }),
    type: failCount > 0 ? 'warning' : 'success',
    duration: 6000,
  })
  if (needExplorerRestart) {
    await RestartExplorer().catch(() => {})
  }
}
</script>

<template>
  <div class="page wf-grid">
    <!-- Left: Block Library -->
    <section class="wf-panel wf-col">
      <div class="wf-panel-head">
        <span class="header-title">{{ i18n('workflow.libraryTitle') }}</span>
      </div>
      <div class="wf-search-wrap">
        <div class="wf-search-pill">
          <MdIcon name="search" :size="18" class="wf-search-icon" />
          <input
            v-model="search"
            type="text"
            class="wf-search-input"
            :placeholder="i18n('workflow.searchPlaceholder')"
          />
          <button v-if="search" class="wf-search-clear" @click="search = ''" :aria-label="i18n('home.cancel')">
            <MdIcon name="close" :size="16" />
          </button>
        </div>
      </div>
      <div class="wf-chip-scroll">
        <md-chip-set class="wf-chip-set">
          <md-filter-chip
            v-for="c in categories"
            :key="c"
            :selected="catFilter === c"
            :label="i18n(`workflow.cat_${c}`)"
            @click="(e: Event) => { e.preventDefault(); catFilter = c }"
          />
        </md-chip-set>
      </div>
      <div class="wf-scroll wf-lib-list">
        <div v-for="b in filteredBlocks" :key="b.id" class="wf-lib-row">
          <div class="wf-lib-title">{{ i18n(b.labelKey) }}</div>
          <span class="wf-badge">{{ i18n(`workflow.cat_${b.category}`) }}</span>
          <md-icon-button :disabled="running" :title="i18n('workflow.addStep')" @click="addBlock(b)">
            <MdIcon name="add" :size="18" />
          </md-icon-button>
        </div>
      </div>
    </section>

    <!-- Right: Orchestration Canvas & Preview -->
    <section class="wf-panel wf-col" @dragover.prevent @drop.prevent="onCanvasDrop">
      <div class="wf-panel-head wf-canvas-head">
        <span class="header-title">{{ i18n('workflow.canvasTitle') }} ({{ steps.length }})</span>
        <div class="wf-toolbar">
          <md-text-button :disabled="running" @click="triggerImport">{{ i18n('workflow.import') }}</md-text-button>
          <md-text-button :disabled="steps.length === 0" @click="saveWinkitFile">{{ i18n('workflow.export') }}</md-text-button>
          <md-text-button :disabled="running || steps.length === 0" @click="steps = []; saveLocal()">{{ i18n('workflow.clear') }}</md-text-button>
        </div>
      </div>

      <div class="wf-tpl-row">
        <span class="wf-tpl-label">{{ i18n('workflow.templates') }}</span>
        <div class="wf-tpl-chips">
          <md-outlined-button v-for="tpl in WORKFLOW_TEMPLATES" :key="tpl.id" :disabled="running" @click="loadTemplate(tpl.id)">
            {{ i18n(tpl.nameKey) }}
          </md-outlined-button>
        </div>
      </div>

      <div class="wf-opt-wrap">
        <div
          class="wf-opt-pill"
          role="button"
          tabindex="0"
          @click="!running && (autoRestorePoint = !autoRestorePoint, saveLocal())"
          @keydown.enter.space.prevent="!running && (autoRestorePoint = !autoRestorePoint, saveLocal())"
        >
          <span class="wf-opt-title">{{ i18n('workflow.autoRestore') }}</span>
          <md-switch :selected="autoRestorePoint" :disabled="running" @click.stop @change="autoRestorePoint = ($event.target as any).selected; saveLocal()" />
        </div>
      </div>

      <div v-if="running && currentActionText" class="wf-live-bar">
        <md-circular-progress indeterminate class="wf-live-spinner" />
        <span class="wf-live-text">{{ currentActionText }}</span>
      </div>

      <div v-if="steps.length === 0" class="wf-empty-box">
        <MdIcon name="layers" :size="40" class="wf-empty-icon" />
        <div class="wf-empty-title">{{ i18n('workflow.empty') }}</div>
        <div class="wf-empty-hint">{{ i18n('workflow.emptyHint') }}</div>
      </div>
      <div v-else class="wf-scroll wf-steps-list">
        <div
          v-for="(s, idx) in steps"
          :key="s.uid"
          :id="`wf-step-${s.uid}`"
          class="wf-step-row"
          :class="{
            'wf-step-off': !s.enabled,
            'wf-step-row--running': runStates[s.uid] === 'running',
            'wf-step-row--highlight': highlightedUid === s.uid,
            'wf-step-row--drag': !running,
            'wf-step-row--over': dragOverIndex === idx && dragIndex !== idx,
          }"
          :draggable="!running"
          @dragstart="onDragStart(idx, $event)"
          @dragover.prevent="onDragOver(idx)"
          @drop.prevent="onDrop(idx)"
          @dragend="onDragEnd"
        >
          <MdIcon name="menu" :size="16" class="wf-drag-handle" />
          <input type="checkbox" v-model="s.enabled" :disabled="running" class="wf-check" @change="saveLocal" />
          <span class="wf-idx">{{ idx + 1 }}</span>
          <div class="wf-step-body">
            <div class="row-label">{{ i18n(blockMap.get(s.blockId)?.labelKey || '') }}</div>
            <div class="wf-step-meta">
              <span v-if="diffLabel(s) === 'change'" class="wf-diff wf-diff--change">{{ i18n('workflow.willChange') }}</span>
              <span v-else-if="diffLabel(s) === 'same'" class="wf-diff wf-diff--same">{{ i18n('workflow.alreadyTarget') }}</span>
              <span v-else class="wf-diff wf-diff--action">{{ i18n('workflow.actionStep') }}</span>

              <span v-if="runStates[s.uid] === 'running'" class="wf-st wf-st--run">
                <md-circular-progress indeterminate class="wf-step-spinner" />
                {{ i18n('common.running') }}
              </span>
              <span v-else-if="runStates[s.uid] === 'done'" class="wf-st wf-st--ok">{{ i18n('workflow.stepDone') }}</span>
              <span v-else-if="runStates[s.uid] === 'skipped'" class="wf-st wf-st--skip">{{ i18n('workflow.stepSkipped') }}</span>
              <span v-else-if="runStates[s.uid] === 'error'" class="wf-st wf-st--err">{{ i18n('workflow.stepFailed') }}</span>
            </div>
          </div>

          <md-text-button
            v-if="blockMap.get(s.blockId)?.kind === 'toggle'"
            :disabled="running"
            @click="s.target = !s.target; saveLocal()"
          >
            {{ s.target ? i18n('workflow.targetOn') : i18n('workflow.targetOff') }}
          </md-text-button>

          <div class="wf-step-ops">
            <md-icon-button :disabled="running" @click="removeStep(s.uid)">
              <MdIcon name="delete" :size="16" />
            </md-icon-button>
          </div>
        </div>
      </div>

      <div class="wf-footer">
        <md-outlined-button :disabled="running || steps.length === 0" @click="refreshPreviewStatus">
          {{ i18n('workflow.refreshPreview') }}
        </md-outlined-button>
        <md-filled-button :disabled="running || steps.filter(s => s.enabled).length === 0" @click="runWorkflow">
          {{ running ? i18n('common.running') : i18n('workflow.runAll') }}
        </md-filled-button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.wf-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
  gap: 18px;
  align-items: stretch;
}

.wf-panel {
  background: var(--md-sys-color-surface-container, #1D2026);
  border: none;
  border-radius: 16px;
  overflow: hidden;
  min-width: 0;
}

.wf-col {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 120px);
}

.wf-panel-head {
  padding: 16px 20px 10px;
  flex-shrink: 0;
}

.wf-canvas-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.wf-search-wrap {
  padding: 4px 16px 10px;
  flex-shrink: 0;
}

.wf-search-pill {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 14px;
  border-radius: 9999px;
  background: var(--md-sys-color-surface-container-high, #282A31);
}

.wf-search-icon {
  color: var(--md-sys-color-on-surface-variant);
  flex-shrink: 0;
}

.wf-search-input {
  flex: 1;
  min-width: 0;
  border: none;
  background: transparent;
  color: var(--md-sys-color-on-surface);
  font-family: inherit;
  font-size: 13.5px;
  outline: none;
}

.wf-search-input::placeholder {
  color: var(--md-sys-color-on-surface-variant);
}

.wf-search-clear {
  border: none;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border-radius: 9999px;
}

.wf-search-clear:hover {
  background: rgba(255, 255, 255, 0.08);
}

.wf-chip-scroll {
  padding: 2px 16px 12px;
  overflow-x: auto;
  scrollbar-width: none;
  flex-shrink: 0;
  -webkit-mask-image: linear-gradient(to right, #000 90%, transparent 100%);
  mask-image: linear-gradient(to right, #000 90%, transparent 100%);
}

.wf-chip-scroll::-webkit-scrollbar {
  display: none;
}

.wf-chip-set {
  display: flex;
  flex-wrap: nowrap;
  width: max-content;
}

.wf-scroll {
  overflow-y: auto;
  flex: 1;
  min-height: 0;
}

.wf-lib-list {
  padding: 4px 8px 12px;
}

.wf-lib-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 12px;
  transition: background-color 0.14s ease;
}

.wf-lib-row:hover {
  background: rgba(255, 255, 255, 0.08);
}

.wf-lib-title {
  flex: 1;
  min-width: 0;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.wf-badge {
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 9999px;
  background: var(--md-sys-color-secondary-container);
  color: var(--md-sys-color-on-secondary-container);
}

.wf-toolbar {
  display: flex;
  gap: 2px;
}

.wf-tpl-row {
  display: flex;
  align-items: center;
  padding: 6px 20px 10px;
  gap: 10px;
  flex-wrap: wrap;
  flex-shrink: 0;
}

.wf-tpl-label {
  font-size: 12.5px;
  color: var(--md-sys-color-on-surface-variant);
}

.wf-tpl-chips {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.wf-opt-wrap {
  padding: 4px 16px 10px;
  flex-shrink: 0;
}

.wf-opt-pill {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 16px;
  border-radius: 12px;
  background: var(--md-sys-color-surface-container-high, #282A31);
  cursor: pointer;
  transition: background-color 0.14s ease;
}

.wf-opt-pill:hover {
  background: rgba(255, 255, 255, 0.08);
}

.wf-opt-title {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}

.wf-empty-box {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 32px 24px;
  text-align: center;
  gap: 8px;
}

.wf-empty-icon {
  color: var(--md-sys-color-on-surface-variant);
  opacity: 0.45;
  margin-bottom: 4px;
}

.wf-empty-title {
  font-size: 14.5px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}

.wf-empty-hint {
  font-size: 12.5px;
  color: var(--md-sys-color-on-surface-variant);
  opacity: 0.78;
  max-width: 320px;
  line-height: 1.5;
}

.wf-steps-list {
  padding: 4px 12px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.wf-step-row {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  gap: 10px;
  border-radius: 12px;
  background: var(--md-sys-color-surface-container-high, #282A31);
  transition: background-color 0.24s cubic-bezier(0.2, 0, 0, 1), transform 0.2s cubic-bezier(0.2, 0, 0, 1);
}

.wf-step-row:hover {
  background: rgba(255, 255, 255, 0.08);
}

.wf-step-row--running {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
  box-shadow: inset 0 0 0 1.5px var(--md-sys-color-primary);
}

.wf-step-row--running:hover {
  background: var(--md-sys-color-primary-container);
}

.wf-step-row--highlight {
  background: var(--md-sys-color-tertiary-container);
  color: var(--md-sys-color-on-tertiary-container, var(--md-sys-color-on-surface));
  transform: scale(1.01);
}

.wf-step-row--highlight:hover {
  background: var(--md-sys-color-tertiary-container);
}

.wf-step-row--drag {
  cursor: grab;
}

.wf-step-row--drag:active {
  cursor: grabbing;
}

.wf-step-row--over {
  box-shadow: inset 0 2px 0 0 var(--md-sys-color-primary);
}

.wf-drag-handle {
  color: var(--md-sys-color-on-surface-variant);
  opacity: 0.45;
  flex-shrink: 0;
}

.wf-live-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 16px 8px;
  padding: 8px 14px;
  border-radius: 12px;
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
  font-size: 12.5px;
  font-weight: 500;
  flex-shrink: 0;
}

.wf-live-spinner {
  --md-circular-progress-size: 16px;
  --md-circular-progress-active-indicator-width: 12;
  flex-shrink: 0;
}

.wf-live-text {
  flex: 1;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.wf-step-spinner {
  --md-circular-progress-size: 13px;
  --md-circular-progress-active-indicator-width: 12;
  vertical-align: middle;
}

.wf-step-off {
  opacity: 0.5;
}

.wf-check {
  width: 16px;
  height: 16px;
  accent-color: var(--md-sys-color-primary);
  cursor: pointer;
}

.wf-idx {
  width: 20px;
  text-align: center;
  font-size: 12px;
  font-weight: 600;
  color: var(--md-sys-color-on-surface-variant);
}

.wf-step-body {
  flex: 1;
  min-width: 0;
}

.wf-step-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 2px;
  flex-wrap: wrap;
}

.wf-diff {
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 9999px;
}

.wf-diff--change {
  background: var(--md-sys-color-primary-container);
  color: var(--md-sys-color-on-primary-container);
}

.wf-diff--same {
  background: var(--md-sys-color-surface-container);
  color: var(--md-sys-color-on-surface-variant);
}

.wf-diff--action {
  background: var(--md-sys-color-tertiary-container);
  color: var(--md-sys-color-tertiary);
}

.wf-st {
  font-size: 11.5px;
  font-weight: 500;
}

.wf-st--run {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--md-sys-color-primary);
}
.wf-st--ok { color: #22c55e; }
.wf-st--skip { color: var(--md-sys-color-on-surface-variant); }
.wf-st--err { color: var(--md-sys-color-error); }

.wf-step-ops {
  display: flex;
  align-items: center;
}

.wf-footer {
  flex-shrink: 0;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 12px 20px;
  background: var(--md-sys-color-surface-container, #1D2026);
}
</style>
