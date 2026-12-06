<script setup lang="ts">
import { ref } from 'vue'
import { motion } from 'motion-v'
import { useCore, type Tab } from '../stores/core'

const store = useCore()
const tabTransition = ref({ type: 'spring', stiffness: 500, damping: 26, mass: 0.7 })

const items: { id: Tab; label: string; path: string }[] = [
  { id: 'home', label: 'Главная', path: 'M3 9.5 10 3l7 6.5V17a1 1 0 0 1-1 1h-4v-5H8v5H4a1 1 0 0 1-1-1z' },
  { id: 'servers', label: 'Серверы', path: 'M4 5h12v4H4zM4 11h12v4H4zM6 7h.01M6 13h.01' },
  { id: 'logs', label: 'Логи', path: 'M4 4h12v12H4zM6.5 8l1.8 1.8L6.5 11.6M10 12h3.5' },
  { id: 'settings', label: 'Настройки', path: 'M10 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5zM3.5 10c0-.5.05-1 .15-1.45L2 7.3l1.4-2.4 1.85.7A6.6 6.6 0 0 1 7.5 4.2L7.9 2h4.2l.4 2.2c.8.3 1.55.75 2.25 1.4l1.85-.7L18 7.3l-1.65 1.25c.1.45.15.95.15 1.45s-.05 1-.15 1.45L18 12.7l-1.4 2.4-1.85-.7c-.7.65-1.45 1.1-2.25 1.4L12.1 18H7.9l-.4-2.2a6.6 6.6 0 0 1-2.25-1.4l-1.85.7L2 12.7l1.65-1.25A6.4 6.4 0 0 1 3.5 10z' },
]

function selectTab(id: Tab) {
  const from = items.findIndex((item) => item.id === store.tab)
  const to = items.findIndex((item) => item.id === id)
  tabTransition.value = Math.abs(to - from) > 1
    ? { type: 'spring', stiffness: 340, damping: 17, mass: 0.85 }
    : { type: 'spring', stiffness: 500, damping: 26, mass: 0.7 }
  store.tab = id
}
</script>

<template>
  <nav class="fixed bottom-4 left-1/2 z-30 flex max-w-[calc(100vw-24px)] -translate-x-1/2 items-center gap-0.5 rounded-full bg-white/[0.04] p-1 backdrop-blur-xl sm:gap-1">
    <button
      v-for="item in items"
      :key="item.id"
      class="relative z-10 flex items-center gap-1.5 rounded-full px-3 py-2 text-[11px] font-medium transition-colors duration-200 active:scale-95 sm:gap-2 sm:px-4 sm:text-[12px]"
      :class="
        store.tab === item.id
          ? 'text-[#050506]'
          : 'text-white/60 hover:bg-white/[0.07] hover:text-white'
      "
      @click="selectTab(item.id)"
    >
      <motion.span
        v-if="store.tab === item.id"
        layout-id="bottom-tab-active-pill"
        class="absolute inset-0 -z-10 rounded-full bg-white shadow-sm"
        :transition="tabTransition"
      />
      <svg width="15" height="15" viewBox="0 0 20 20" fill="none" class="shrink-0">
        <path :d="item.path" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" stroke-linecap="round" />
      </svg>
      <span>{{ item.label }}</span>
    </button>
  </nav>
</template>
