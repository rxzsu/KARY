<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { fmtUptime } from '../lib/format'

const props = defineProps<{ startedAt: number; running: boolean }>()

const now = ref(Date.now())
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => (now.value = Date.now()), 1000)
})
onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

const text = computed(() => (props.running ? fmtUptime(props.startedAt, now.value) : '—'))
</script>

<template>
  <span class="tabular-nums">{{ text }}</span>
</template>
