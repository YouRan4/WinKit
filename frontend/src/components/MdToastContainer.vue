<script setup lang="ts">
import { notifyState, dismissNotify } from '../composables/useNotify'
import { backgroundTaskState } from '../composables/useBackgroundTasks'
import MdIcon from './MdIcon.vue'

function iconFor(type?: string) {
  if (type === 'error') return 'error'
  if (type === 'warning') return 'warning'
  if (type === 'success') return 'check_circle'
  return 'info'
}
</script>

<template>
  <Teleport to="body">
    <!-- 顶部右侧：MD3 Snackbar 普通消息通知 -->
    <div class="md-toast-stack" aria-live="polite">
      <TransitionGroup name="md-snackbar">
        <div
          v-for="item in notifyState.items"
          :key="item.id"
          class="md-snackbar-toast"
          :class="`md-snackbar-toast--${item.type || 'info'}`"
        >
          <MdIcon :name="iconFor(item.type)" :size="18" class="md-snackbar-icon" />
          <div class="md-snackbar-body">
            <div class="md-snackbar-title">{{ item.title }}</div>
            <div v-if="item.description" class="md-snackbar-desc">{{ item.description }}</div>
          </div>
          <button class="md-snackbar-close" @click="dismissNotify(item.id)" aria-label="Close">
            <MdIcon name="close" :size="16" />
          </button>
        </div>
      </TransitionGroup>
    </div>

    <!-- 右下角：MD3 后台分析/清理常驻任务状态卡（跨页面持久化，不可手动关闭） -->
    <div v-if="backgroundTaskState.tasks.length > 0" class="md-task-dock" aria-live="polite">
      <TransitionGroup name="md-task">
        <div
          v-for="task in backgroundTaskState.tasks"
          :key="'task-' + task.key"
          class="md-task-card"
        >
          <md-circular-progress indeterminate class="md-task-spinner" />
          <div class="md-task-body">
            <div class="md-task-title">{{ task.title }}</div>
            <div v-if="task.description" class="md-task-desc">{{ task.description }}</div>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
/* ==========================================================================
   MD3 Snackbar Stack (Top-Right)
   ========================================================================== */
.md-toast-stack {
  position: fixed;
  top: 72px;
  right: 24px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 380px;
  pointer-events: none;
}

.md-snackbar-toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 288px;
  padding: 12px 12px 12px 16px;
  border-radius: 12px;
  background: var(--md-sys-color-inverse-surface);
  color: var(--md-sys-color-inverse-on-surface);
  box-shadow: var(--md-elevation-3);
  font-family: var(--md-ref-typeface-plain);
}

.md-snackbar-icon {
  margin-top: 1px;
  flex-shrink: 0;
  color: var(--md-sys-color-inverse-primary);
}

.md-snackbar-toast--error {
  background: var(--md-sys-color-error-container);
  color: var(--md-sys-color-on-error-container);
}
.md-snackbar-toast--error .md-snackbar-icon {
  color: var(--md-sys-color-error);
}

.md-snackbar-toast--warning {
  background: var(--md-sys-color-warning-container);
  color: var(--md-sys-color-warning);
}
.md-snackbar-toast--warning .md-snackbar-icon {
  color: var(--md-sys-color-warning);
}

.md-snackbar-body {
  flex: 1;
  min-width: 0;
}

.md-snackbar-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.4;
}

.md-snackbar-desc {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.45;
  opacity: 0.85;
  word-break: break-word;
}

.md-snackbar-close {
  border: none;
  background: transparent;
  color: currentColor;
  opacity: 0.72;
  cursor: pointer;
  width: 28px;
  height: 28px;
  margin: -3px -2px -3px 0;
  border-radius: 9999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.md-snackbar-close:hover {
  background: rgba(127, 127, 127, 0.18);
  opacity: 1;
}

.md-snackbar-enter-active,
.md-snackbar-leave-active {
  transition: opacity 0.2s cubic-bezier(0.2, 0, 0, 1), transform 0.22s cubic-bezier(0.2, 0, 0, 1);
}
.md-snackbar-enter-from,
.md-snackbar-leave-to {
  opacity: 0;
  transform: translateY(-8px) scale(0.98);
}

/* ==========================================================================
   MD3 Persistent Background Task Dock (Bottom-Right)
   ========================================================================== */
.md-task-dock {
  position: fixed;
  right: 24px;
  bottom: 24px;
  z-index: 9998;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 10px;
  max-width: 360px;
  pointer-events: none;
}

.md-task-card {
  pointer-events: auto;
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 280px;
  padding: 14px 18px;
  border-radius: 16px;
  background: var(--md-sys-color-secondary-container);
  color: var(--md-sys-color-on-secondary-container);
  box-shadow: var(--md-elevation-3);
  font-family: var(--md-ref-typeface-plain);
}

.md-task-spinner {
  --md-circular-progress-size: 22px;
  --md-circular-progress-active-indicator-width: 11;
  --md-circular-progress-active-indicator-color: var(--md-sys-color-primary);
  flex-shrink: 0;
}

.md-task-body {
  flex: 1;
  min-width: 0;
}

.md-task-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.35;
}

.md-task-desc {
  margin-top: 2px;
  font-size: 12px;
  line-height: 1.4;
  opacity: 0.8;
  word-break: break-word;
}

.md-task-enter-active,
.md-task-leave-active {
  transition: opacity 0.22s cubic-bezier(0.2, 0, 0, 1), transform 0.24s cubic-bezier(0.2, 0, 0, 1);
}
.md-task-enter-from,
.md-task-leave-to {
  opacity: 0;
  transform: translateY(14px) scale(0.97);
}
</style>
