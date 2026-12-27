<script setup lang="ts">
import { notifyState, dismissNotify } from '../composables/useNotify'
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
    <div class="md-toast-stack" aria-live="polite">
      <TransitionGroup name="md-toast">
        <div
          v-for="item in notifyState.items"
          :key="item.id"
          class="md-toast"
          :class="`md-toast--${item.type || 'info'}`"
        >
          <MdIcon :name="iconFor(item.type)" :size="20" class="md-toast-icon" />
          <div class="md-toast-body">
            <div class="md-toast-title">{{ item.title }}</div>
            <div v-if="item.description" class="md-toast-desc">{{ item.description }}</div>
          </div>
          <button class="md-toast-close" @click="dismissNotify(item.id)" aria-label="Close">
            <MdIcon name="close" :size="16" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.md-toast-stack {
  position: fixed;
  top: 72px;
  right: 20px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-width: 380px;
  pointer-events: none;
}

.md-toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 16px;
  background: var(--md-sys-color-surface-container-high);
  border: 1px solid var(--md-sys-color-outline-variant);
  box-shadow: var(--md-elevation-3);
  color: var(--md-sys-color-on-surface);
  min-width: 280px;
}

.md-toast-icon {
  margin-top: 1px;
  color: var(--md-sys-color-primary);
}
.md-toast--error .md-toast-icon {
  color: var(--md-sys-color-error);
}
.md-toast--warning .md-toast-icon {
  color: #f59e0b;
}
.md-toast--success .md-toast-icon {
  color: #22c55e;
}

.md-toast-body {
  flex: 1;
  min-width: 0;
}

.md-toast-title {
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.4;
}

.md-toast-desc {
  margin-top: 3px;
  font-size: 12.5px;
  color: var(--md-sys-color-on-surface-variant);
  line-height: 1.45;
  word-break: break-word;
}

.md-toast-close {
  border: none;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  cursor: pointer;
  padding: 2px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.md-toast-close:hover {
  background: var(--md-sys-color-surface-container-highest);
  color: var(--md-sys-color-on-surface);
}

.md-toast-enter-active,
.md-toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.md-toast-enter-from,
.md-toast-leave-to {
  opacity: 0;
  transform: translateX(20px);
}
</style>
