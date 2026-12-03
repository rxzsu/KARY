<script setup lang="ts">
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()

function minimise() {
  CoreService.WindowMinimise()
}
function maximise() {
  CoreService.WindowToggleMaximise()
}
function close() {
  CoreService.WindowClose()
}
</script>

<template>
  <header class="drag h-11 shrink-0 flex items-center justify-between pl-3 pr-1 border-b border-line/70 bg-panel/60">
    <div class="flex items-center gap-2.5">
      <img src="/logo.png" alt="KARY" class="h-6 w-6 rounded-[7px]" draggable="false" />
      <span class="text-[13px] font-semibold tracking-[0.18em] text-white/90">KARY</span>
      <span
        class="ml-1 flex items-center gap-1.5 text-[11px] text-muted"
        :class="{ 'text-emerald-400': store.running }"
      >
        <span
          class="h-1.5 w-1.5 rounded-full"
          :class="store.running ? 'bg-emerald-400' : store.connecting ? 'bg-amber-400 animate-pulse' : 'bg-muted/50'"
        />
        {{ store.running ? 'защищено' : store.connecting ? 'подключение' : 'выключено' }}
      </span>
    </div>

    <div class="no-drag flex items-center">
      <button
        class="h-9 w-11 grid place-items-center text-muted hover:text-white hover:bg-white/5 transition-colors"
        title="Свернуть"
        @click="minimise"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <path d="M2 5.5h7" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
        </svg>
      </button>
      <button
        class="h-9 w-11 grid place-items-center text-muted hover:text-white hover:bg-white/5 transition-colors"
        title="Развернуть"
        @click="maximise"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <rect x="2.2" y="2.2" width="6.6" height="6.6" rx="1.2" stroke="currentColor" stroke-width="1.2" />
        </svg>
      </button>
      <button
        class="h-9 w-11 grid place-items-center text-muted hover:text-white hover:bg-rose-500/80 transition-colors"
        title="Закрыть"
        @click="close"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <path d="M2.5 2.5l6 6M8.5 2.5l-6 6" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </header>
</template>
