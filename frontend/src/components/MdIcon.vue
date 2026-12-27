<script setup lang="ts">
import { computed } from 'vue'
import { MD_ICONS, MD_ICONS_FILLED } from './mdIcons'

const props = defineProps<{
  name: string
  size?: number
  filled?: boolean
}>()

const body = computed(() => {
  if (props.filled && MD_ICONS_FILLED[props.name]) {
    return MD_ICONS_FILLED[props.name]
  }
  return MD_ICONS[props.name] ?? ''
})
</script>

<template>
  <svg
    class="md-icon"
    viewBox="0 0 24 24"
    :width="size ?? 20"
    :height="size ?? 20"
    fill="currentColor"
    aria-hidden="true"
    v-html="body"
  />
</template>

<style scoped>
.md-icon {
  display: inline-block;
  vertical-align: middle;
  flex-shrink: 0;
  user-select: none;
}
</style>
