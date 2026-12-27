<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import MdIcon from './MdIcon.vue'

const props = withDefaults(defineProps<{
  show: boolean
  title?: string
  width?: string
  maskClosable?: boolean
  closable?: boolean
}>(), {
  width: '460px',
  maskClosable: true,
  closable: true,
})

const emit = defineEmits<{
  (e: 'update:show', v: boolean): void
  (e: 'close'): void
}>()

function close() {
  if (!props.closable) return
  emit('update:show', false)
  emit('close')
}

function onMaskClick() {
  if (props.maskClosable) close()
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.show && props.closable) {
    close()
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <Teleport to="body">
    <Transition name="md-modal">
      <div v-if="show" class="md-modal-mask" @click.self="onMaskClick">
        <div class="md-modal-card" :style="{ width, maxWidth: '90vw' }">
          <div v-if="title || closable" class="md-modal-header">
            <h3 class="md-modal-title">{{ title }}</h3>
            <button v-if="closable" class="md-modal-close" @click="close" aria-label="Close">
              <MdIcon name="close" :size="18" />
            </button>
          </div>
          <div class="md-modal-body">
            <slot />
          </div>
          <div v-if="$slots.footer" class="md-modal-footer">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.md-modal-mask {
  position: fixed;
  inset: 0;
  z-index: 9000;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.md-modal-card {
  background: var(--md-sys-color-surface-container-high);
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 28px;
  box-shadow: var(--md-elevation-3);
  color: var(--md-sys-color-on-surface);
  display: flex;
  flex-direction: column;
  max-height: 85vh;
  overflow: hidden;
}

.md-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 22px 24px 12px;
}

.md-modal-title {
  font-family: var(--md-ref-typeface-brand);
  font-size: 18px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
  line-height: 1.35;
}

.md-modal-close {
  border: none;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  cursor: pointer;
  width: 32px;
  height: 32px;
  border-radius: 9999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.15s ease;
}
.md-modal-close:hover {
  background: var(--md-sys-color-surface-container-highest);
  color: var(--md-sys-color-on-surface);
}

.md-modal-body {
  padding: 4px 24px 20px;
  overflow-y: auto;
  font-size: 14px;
  line-height: 1.6;
  color: var(--md-sys-color-on-surface);
}

.md-modal-footer {
  padding: 0 24px 20px;
}

.md-modal-enter-active,
.md-modal-leave-active {
  transition: opacity 0.18s ease;
}
.md-modal-enter-active .md-modal-card,
.md-modal-leave-active .md-modal-card {
  transition: transform 0.18s ease;
}
.md-modal-enter-from,
.md-modal-leave-to {
  opacity: 0;
}
.md-modal-enter-from .md-modal-card,
.md-modal-leave-to .md-modal-card {
  transform: scale(0.95);
}
</style>
