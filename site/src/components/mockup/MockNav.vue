<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from '../AppIcon.vue'

export type MockTab = 'home' | 'servers' | 'logs' | 'settings'

defineProps<{ active: MockTab }>()
const emit = defineEmits<{ (e: 'select', tab: MockTab): void }>()

const items: { id: MockTab; label: string; icon: string }[] = [
  { id: 'home', label: 'Главная', icon: 'home' },
  { id: 'servers', label: 'Серверы', icon: 'server' },
  { id: 'logs', label: 'Логи', icon: 'terminal' },
  { id: 'settings', label: 'Настройки', icon: 'gear' },
]
</script>

<template>
  <nav
    class="absolute bottom-3 left-1/2 z-30 flex max-w-[calc(100%-24px)] -translate-x-1/2 items-center gap-0.5 rounded-full border border-black/[0.05] dark:border-white/[0.08] bg-[#f0f0f4]/90 dark:bg-[#2c2c2e]/90 p-1 shadow-[0_8px_28px_-16px_rgba(0,0,0,0.35)] backdrop-blur-xl"
  >
    <button
      v-for="item in items"
      :key="item.id"
      class="relative z-10 flex items-center gap-1 rounded-full px-2 py-1.5 text-[9.5px] font-medium transition-colors duration-200 active:scale-95 sm:gap-1.5 sm:px-3 sm:text-[10.5px]"
      :class="
        active === item.id
          ? 'text-[#1d1d1f] dark:text-[#f5f5f7]'
          : 'text-[#6e6e73] dark:text-[#98989d] hover:text-[#1d1d1f] dark:hover:text-[#f5f5f7]'
      "
      @click="emit('select', item.id)"
    >
      <motion.span
        v-if="active === item.id"
        layout-id="mock-tab-pill"
        class="absolute inset-0 -z-10 rounded-full bg-white dark:bg-[#141417] shadow-[0_1px_4px_rgba(0,0,0,0.12)]"
        :transition="{ type: 'spring', stiffness: 480, damping: 26, mass: 0.7 }"
      />
      <AppIcon :name="item.icon" :size="12" :stroke-width="1.7" class="shrink-0" />
      <span>{{ item.label }}</span>
    </button>
  </nav>
</template>
