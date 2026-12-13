<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import AppIcon from '../AppIcon.vue'
import { logPool, type LogLine } from './data'

type Row = LogLine & { time: string; id: number }

const box = ref<HTMLElement | null>(null)
const level = ref<'all' | 'info' | 'warn' | 'error'>('all')
let seq = 0

const clock = (offset = 0) => {
  const d = new Date(Date.now() - offset * 1000)
  return [d.getHours(), d.getMinutes(), d.getSeconds()].map((n) => String(n).padStart(2, '0')).join(':')
}

const rows = ref<Row[]>(logPool.slice(0, 7).map((line, i) => ({ ...line, time: clock((6 - i) * 3), id: seq++ })))

let timer: ReturnType<typeof setInterval> | undefined

function push() {
  const next = logPool[Math.floor(Math.random() * logPool.length)]
  rows.value = [...rows.value, { ...next, time: clock(), id: seq++ }]
  if (rows.value.length > 26) rows.value = rows.value.slice(-26)
  void nextTick(() => {
    if (box.value) box.value.scrollTop = box.value.scrollHeight
  })
}

onMounted(() => {
  timer = setInterval(push, 1700)
})
onBeforeUnmount(() => clearInterval(timer))

const tone = (l: string) =>
  l === 'error' ? 'text-rose-500' : l === 'warn' ? 'text-[#c07a00]' : l === 'debug' ? 'text-black/30 dark:text-white/35' : 'text-[#6e6e73] dark:text-[#98989d]'

const levels = ['all', 'info', 'warn', 'error'] as const
</script>

<template>
  <div class="relative z-10 flex h-full flex-col px-4 pt-4 pb-16 sm:px-6">
    <div class="mx-auto flex w-full max-w-[560px] flex-col">
      <div class="flex items-start justify-between gap-2">
        <div>
          <h3 class="text-[12.5px] font-semibold tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7]">Логи ядра</h3>
          <p class="mt-0.5 font-mono text-[9px] text-[#6e6e73] dark:text-[#98989d]">sing-box 1.14.8 · {{ rows.length }} строк</p>
        </div>
        <div class="flex items-center gap-1.5">
          <span class="flex items-center gap-1 rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2 py-1 text-[9px] text-[#6e6e73] dark:text-[#98989d]">
            <AppIcon name="download" :size="9" />
            скачать
          </span>
          <div class="relative flex gap-0.5 rounded-md bg-[#ededf1] dark:bg-[#2c2c2e] p-0.5">
            <button
              v-for="l in levels"
              :key="l"
              class="relative z-10 rounded px-1.5 py-0.5 text-[9px] font-medium transition-colors"
              :class="level === l ? 'text-[#1d1d1f] dark:text-[#f5f5f7]' : 'text-[#6e6e73] dark:text-[#98989d]'"
              @click="level = l"
            >
              <motion.span
                v-if="level === l"
                layout-id="mock-log-pill"
                class="absolute inset-0 -z-10 rounded bg-white dark:bg-[#141417] shadow-[0_1px_3px_rgba(0,0,0,0.1)]"
                :transition="{ type: 'spring', stiffness: 420, damping: 24 }"
              />
              {{ l === 'all' ? 'все' : l }}
            </button>
          </div>
        </div>
      </div>

      <div
        ref="box"
        class="mt-2.5 flex-1 overflow-hidden rounded-lg border border-black/[0.06] dark:border-white/[0.1] bg-[#f5f5f7] dark:bg-[#1c1c1e] p-2.5 font-mono text-[9px] leading-[1.6]"
      >
        <div
          v-for="row in rows.filter((r) => level === 'all' || r.level === level)"
          :key="row.id"
          class="flex gap-2"
        >
          <span class="shrink-0 text-black/25 dark:text-white/30">{{ row.time }}</span>
          <span class="w-8 shrink-0 uppercase" :class="tone(row.level)">{{ row.level }}</span>
          <span class="truncate text-[#3a3a3f] dark:text-[#d1d1d6]">{{ row.text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
