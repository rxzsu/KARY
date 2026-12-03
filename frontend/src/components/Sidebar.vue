<script setup lang="ts">
import { useCore, type Tab } from '../stores/core'

const store = useCore()

const items: { id: Tab; label: string; path: string }[] = [
  { id: 'home', label: 'Главная', path: 'M3 9.5 10 3l7 6.5V17a1 1 0 0 1-1 1h-4v-5H8v5H4a1 1 0 0 1-1-1z' },
  { id: 'servers', label: 'Серверы', path: 'M4 5h12v4H4zM4 11h12v4H4zM6 7h.01M6 13h.01' },
  { id: 'logs', label: 'Логи', path: 'M4 4h12v12H4zM6.5 8l1.8 1.8L6.5 11.6M10 12h3.5' },
  { id: 'settings', label: 'Настройки', path: 'M10 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5zM3.5 10c0-.5.05-1 .15-1.45L2 7.3l1.4-2.4 1.85.7A6.6 6.6 0 0 1 7.5 4.2L7.9 2h4.2l.4 2.2c.8.3 1.55.75 2.25 1.4l1.85-.7L18 7.3l-1.65 1.25c.1.45.15.95.15 1.45s-.05 1-.15 1.45L18 12.7l-1.4 2.4-1.85-.7c-.7.65-1.45 1.1-2.25 1.4L12.1 18H7.9l-.4-2.2a6.6 6.6 0 0 1-2.25-1.4l-1.85.7L2 12.7l1.65-1.25A6.4 6.4 0 0 1 3.5 10z' },
]
</script>

<template>
  <aside class="w-[196px] shrink-0 border-r border-line/70 bg-panel/40 flex flex-col py-3 px-2.5">
    <nav class="flex flex-col gap-0.5">
      <button
        v-for="item in items"
        :key="item.id"
        class="group relative flex items-center gap-2.5 rounded-lg px-3 py-2.5 text-[13px] transition-colors"
        :class="store.tab === item.id ? 'text-white bg-white/[0.07]' : 'text-muted hover:text-white/90 hover:bg-white/[0.04]'"
        @click="store.tab = item.id"
      >
        <span
          v-if="store.tab === item.id"
          class="absolute left-0 top-1/2 h-5 w-[2px] -translate-y-1/2 rounded-r brand-gradient"
        />
        <svg width="18" height="18" viewBox="0 0 20 20" fill="none" class="shrink-0">
          <path :d="item.path" stroke="currentColor" stroke-width="1.35" stroke-linejoin="round" stroke-linecap="round" />
        </svg>
        {{ item.label }}
      </button>
    </nav>

    <div class="mt-auto px-2 pt-3 text-[11px] leading-relaxed text-muted/70">
      <div class="flex items-center justify-between">
        <span>ядро</span>
        <span class="text-white/50">sing-box {{ store.state.coreVersion }}</span>
      </div>
      <div class="flex items-center justify-between">
        <span>порт</span>
        <span class="text-white/50">{{ store.state.mixedPort }}</span>
      </div>
    </div>
  </aside>
</template>
