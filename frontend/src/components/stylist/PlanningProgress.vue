<script setup>
import { computed } from 'vue'
import { Loader } from 'lucide-vue-next'
import { planningProgressText } from '../../planningProgress.js'
const props = defineProps({ progress: { type: Object, default: null } })
const text = computed(() => planningProgressText(props.progress))
</script>

<template>
  <div v-if="text" class="planning-progress form-hint" role="status" data-testid="stylist-planning-progress">
    <Loader :size="14" class="spin" aria-hidden="true" />
    <span>{{ text }}</span>
  </div>
</template>

<style scoped>
.planning-progress { display: flex; align-items: flex-start; gap: var(--sp-2); margin: var(--sp-2) 0; overflow-wrap: anywhere; }
.planning-progress svg { flex-shrink: 0; }
</style>
