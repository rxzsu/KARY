<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useCore } from '../stores/core'
import { fmtClock } from '../lib/format'

const store = useCore()
const box = ref<HTMLElement | null>(null)
const autoscroll = ref(true)
const level = ref<'all' | 'error' | 'warn' | 'info'>('all')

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
  <section class="flex h-full flex-col px-8 py-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-[15px] font-semibold text-white/90">Логи ядра</h1>
        <p class="mt-0.5 text-[12px] text-muted">sing-box {{ store.state.coreVersion }} · {{ store.logs.length }} строк</p>
      </div>
      <div class="flex items-center gap-2">
        <div class="flex gap-1 rounded-lg bg-white/[0.04] p-1">
          <button
            v-for="l in (['all', 'info', 'warn', 'error'] as const)"
            :key="l"
            class="rounded-md px-2.5 py-1 text-[11px] transition-colors"
            :class="level === l ? 'bg-white/10 text-white' : 'text-muted hover:text-white/80'"
            @click="level = l"
          >
            {{ l === 'all' ? 'все' : l }}
          </button>
        </div>
        <label class="flex cursor-pointer items-center gap-1.5 text-[11px] text-muted">
          <input v-model="autoscroll" type="checkbox" class="accent-[#7c5cf5]" />
          автоскролл
        </label>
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
