<script setup lang="ts">
defineProps<{ show: boolean; text: string }>()
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="show" class="wait-overlay">
        <div class="wait-modal">
          <md-circular-progress indeterminate />
          <div class="wait-text">{{ text }}</div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.wait-overlay {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: rgba(0, 0, 0, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  backdrop-filter: blur(6px);
}

.wait-modal {
  background: var(--md-sys-color-surface-container-high);
  border: 1px solid var(--md-sys-color-outline-variant);
  border-radius: 28px;
  padding: 40px 52px;
  text-align: center;
  box-shadow: var(--md-elevation-3);
  min-width: 300px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.wait-text {
  font-family: var(--md-ref-typeface-brand);
  font-size: 15px;
  font-weight: 500;
  color: var(--md-sys-color-on-surface);
}

.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.22s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
</style>
