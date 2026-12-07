<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'
import { fmtClock } from '../lib/format'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()
const box = ref<HTMLElement | null>(null)
const autoscroll = ref(true)
const level = ref<'all' | 'error' | 'warn' | 'info'>('all')
const exportMessage = ref('')
const exporting = ref(false)

async function exportLogs() {
  if (exporting.value) return
  exporting.value = true
  exportMessage.value = ''
  try {
    const path = await CoreService.ExportLogs()
    if (path) exportMessage.value = 'Логи сохранены'
  } catch (e: any) {
    exportMessage.value = String(e?.message ?? 'Не удалось сохранить логи')
  } finally {
    exporting.value = false
    setTimeout(() => {
      exportMessage.value = ''
    }, 3500)
  }
}

const visible = computed(() => {
  if (level.value === 'all') return store.logs
  return store.logs.filter((l) => l.level === level.value)
})

watch(
  () => store.logs.length,
  async () => {
    if (!autoscroll.value) return
    await nextTick()
    if (box.value) box.value.scrollTop = box.value.scrollHeight
  },
)

const tone = (l: string) =>
  l === 'error' ? 'text-rose-400' : l === 'warn' ? 'text-amber-400' : l === 'debug' ? 'text-muted/60' : 'text-white/70'
</script>

<template>
  <section class="flex h-full flex-col px-8 pt-6 pb-24">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-[17px] font-semibold tracking-tight text-white/95">Логи ядра</h1>
        <p class="mt-0.5 text-[12px] text-white/45">
          sing-box {{ store.state.coreVersion }} · {{ store.logs.length }} строк
        </p>
      </div>
      <div class="flex items-center gap-2">
        <span v-if="exportMessage" class="text-[11px] text-white/55">{{ exportMessage }}</span>
        <button
          type="button"
          class="flex items-center gap-1.5 rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-1.5 text-[11.5px] font-medium text-white/75 transition hover:bg-white/[0.06] hover:text-white disabled:opacity-40"
          :disabled="exporting"
          @click="exportLogs"
        >
          <svg width="13" height="13" viewBox="0 0 16 16" fill="none" aria-hidden="true">
            <path
              d="M8 2.5v7m0 0 2.5-2.5M8 9.5 5.5 7M3 10.5v2A1.5 1.5 0 0 0 4.5 14h7a1.5 1.5 0 0 0 1.5-1.5v-2"
              stroke="currentColor"
              stroke-width="1.3"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
          {{ exporting ? 'сохранение…' : 'скачать логи' }}
        </button>
        <div class="relative flex gap-1 rounded-xl bg-black/40 p-1">
          <button
            v-for="l in ['all', 'info', 'warn', 'error'] as const"
            :key="l"
            class="relative z-10 rounded-lg px-2.5 py-1 text-[11.5px] font-medium transition-colors"
            :class="level === l ? 'text-[#050506]' : 'text-white/55 hover:text-white'"
            @click="level = l"
          >
            <motion.span
              v-if="level === l"
              layout-id="logs-level-pill"
              class="absolute inset-0 -z-10 rounded-lg bg-white shadow-sm"
              :transition="{ type: 'spring', stiffness: 420, damping: 24, mass: 0.9 }"
            />
            {{ l === 'all' ? 'все' : l }}
          </button>
        </div>
        <button
          type="button"
          class="flex items-center gap-2 rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-1.5 text-[11.5px] font-medium text-white/75 transition hover:bg-white/[0.06] hover:text-white"
          @click="autoscroll = !autoscroll"
        >
          <span
            class="flex h-4 w-4 items-center justify-center rounded-[5px] border transition-colors"
            :class="
              autoscroll ? 'border-white bg-white text-[#050506]' : 'border-white/25 bg-black/40 text-transparent'
            "
          >
            <svg width="10" height="10" viewBox="0 0 12 12" fill="none">
              <path
                d="M2.5 6.2 5 8.7 9.5 3.5"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </span>
          <span>автоскролл</span>
        </button>
      </div>
    </div>

    <div
      ref="box"
      class="mt-4 flex-1 overflow-y-auto rounded-xl border border-line/70 bg-black/40 p-3 font-mono text-[11.5px] leading-[1.55]"
    >
      <p v-if="!visible.length" class="text-muted/50">Пока тихо. Запусти соединение, чтобы увидеть трафик ядра.</p>
      <div v-for="(l, i) in visible" :key="i" class="flex gap-2.5">
        <span class="shrink-0 text-muted/40">{{ fmtClock(l.time) }}</span>
        <span class="w-10 shrink-0 uppercase" :class="tone(l.level)">{{ l.level }}</span>
        <span class="whitespace-pre-wrap break-all text-white/75">{{ l.message }}</span>
      </div>
    </div>
  </section>
</template>
