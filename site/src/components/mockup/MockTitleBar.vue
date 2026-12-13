<script setup lang="ts">
import FlagIcon from './FlagIcon.vue'
import type { Server } from './data'

defineProps<{
  running: boolean
  connecting?: boolean
  server: Server
  speed: string
  dragging?: boolean
}>()

const emit = defineEmits<{
  (e: 'dragstart', event: PointerEvent): void
  (e: 'dragmove', event: PointerEvent): void
  (e: 'dragend'): void
  (e: 'minimize'): void
  (e: 'maximize'): void
  (e: 'close'): void
}>()
</script>

<template>
  <div
    class="grid h-11 shrink-0 grid-cols-[1fr_auto_1fr] items-center border-b border-black/[0.06] bg-[#f5f5f7] pr-2 pl-4 select-none dark:border-white/[0.08] dark:bg-[#1c1c1e]"
    :class="dragging ? 'cursor-grabbing' : 'cursor-grab'"
    @pointerdown="emit('dragstart', $event)"
    @pointermove="emit('dragmove', $event)"
    @pointerup="emit('dragend')"
    @pointercancel="emit('dragend')"
  >
    <span class="text-[10px] font-semibold tracking-[0.2em] text-brand">KARY</span>

    <div
      class="flex items-center justify-center gap-1.5 rounded-full border px-3 py-1 text-[10px] transition-all duration-500"
      :class="running ? 'border-[#34c759]/25 bg-[#34c759]/[0.08] text-brand' : 'border-black/[0.07] bg-white text-muted dark:border-white/10 dark:bg-[#2c2c2e]'"
    >
      <span class="size-1.5 rounded-full transition-colors" :class="running ? 'bg-[#34c759]' : 'bg-black/20 dark:bg-white/25'" />
      <template v-if="running">
        <span class="w-3.5 overflow-hidden rounded-[2px]"><FlagIcon :code="server.code" /></span>
        <span class="max-w-[130px] truncate font-medium">{{ server.name }}</span>
        <span class="text-black/20 dark:text-white/25">·</span>
        <span class="font-mono text-[9.5px] text-[#248a3d] dark:text-[#30d158]">↓ {{ speed }}</span>
      </template>
      <span v-else>Отключено</span>
    </div>

    <div class="flex items-center gap-1 justify-self-end">
      <button
        class="grid size-6 place-items-center rounded-full text-black/35 transition-colors hover:bg-black/[0.05] hover:text-brand dark:text-white/60 dark:hover:bg-white/12"
        title="Свернуть"
        aria-label="Свернуть окно"
        @pointerdown.stop
        @click.stop="emit('minimize')"
      >
        <svg width="9" height="9" viewBox="0 0 11 11" fill="none">
          <path d="M2 5.5h7" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
        </svg>
      </button>
      <button
        class="grid size-6 place-items-center rounded-full text-black/35 transition-colors hover:bg-black/[0.05] hover:text-brand dark:text-white/60 dark:hover:bg-white/12"
        title="Развернуть"
        aria-label="Развернуть окно"
        @pointerdown.stop
        @click.stop="emit('maximize')"
      >
        <svg width="9" height="9" viewBox="0 0 11 11" fill="none">
          <rect x="2.2" y="2.2" width="6.6" height="6.6" rx="1.4" stroke="currentColor" stroke-width="1.3" />
        </svg>
      </button>
      <button
        class="grid size-6 place-items-center rounded-full text-black/35 transition-colors hover:bg-rose-500/10 hover:text-rose-500 dark:text-white/60"
        title="Закрыть"
        aria-label="Закрыть окно"
        @pointerdown.stop
        @click.stop="emit('close')"
      >
        <svg width="9" height="9" viewBox="0 0 11 11" fill="none">
          <path d="M2.5 2.5l6 6M8.5 2.5l-6 6" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </div>
</template>
