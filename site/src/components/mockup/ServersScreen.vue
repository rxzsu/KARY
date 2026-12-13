<script setup lang="ts">
import AppIcon from '../AppIcon.vue'
import FlagIcon from './FlagIcon.vue'
import type { Server } from './data'

defineProps<{ nodes: Server[]; active: string }>()
const emit = defineEmits<{ (e: 'select', code: string): void }>()

const delayTone = (ping: number) => (ping < 50 ? 'text-[#248a3d]' : ping < 150 ? 'text-[#c07a00]' : 'text-rose-500')
</script>

<template>
  <div class="relative z-10 h-full overflow-hidden px-4 pt-4 pb-16 sm:px-6">
    <div class="mx-auto w-full max-w-[560px]">
      <div class="flex items-start justify-between gap-2">
        <div class="min-w-0">
          <h3 class="text-[12.5px] font-semibold text-[#1d1d1f] dark:text-[#f5f5f7]">Серверы</h3>
          <p class="mt-0.5 text-[9.5px] text-[#6e6e73] dark:text-[#98989d]">Nordlink · 6 узлов · 2 правила</p>
          <div class="mt-1.5 flex items-center gap-2">
            <div class="h-0.5 w-32 overflow-hidden rounded-full bg-black/[0.08] dark:bg-white/[0.12]">
              <div class="h-full w-[32%] rounded-full bg-black/50 dark:bg-white/50" />
            </div>
            <span class="font-mono text-[9px] text-[#6e6e73] dark:text-[#98989d]">64.2 / 200 ГБ</span>
          </div>
        </div>
        <div class="flex shrink-0 gap-1.5">
          <span class="rounded-md border border-rose-500/25 px-2 py-1 text-[9.5px] text-rose-500">Удалить</span>
          <span class="rounded-md border border-black/[0.08] px-2 py-1 text-[9.5px] text-[#6e6e73] dark:text-[#98989d]">Пинг</span>
          <span class="rounded-md bg-accent px-2.5 py-1 text-[9.5px] font-semibold text-white">Добавить</span>
        </div>
      </div>

      <!-- провайдер -->
      <div class="mt-3 flex items-start gap-2.5 rounded-xl border border-black/[0.06] dark:border-white/[0.1] bg-[#f5f5f7] dark:bg-[#1c1c1e] p-2.5">
        <span class="grid size-8 shrink-0 place-items-center rounded-lg border border-black/[0.06] dark:border-white/[0.1] bg-white dark:bg-[#141417] text-[11px] font-semibold text-[#1d1d1f] dark:text-[#f5f5f7]">
          N
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2">
            <span class="text-[10.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">Nordlink</span>
            <span class="text-[9px] text-[#6e6e73] dark:text-[#98989d]">nordlink.io</span>
          </div>
          <p class="mt-0.5 text-[9px] leading-relaxed text-[#6e6e73] dark:text-[#98989d]">Стабильные узлы в Европе, 6 локаций</p>
          <div class="mt-1.5 flex items-center justify-between text-[8.5px] text-[#6e6e73] dark:text-[#98989d]">
            <span>Осталось 135.8 ГБ из 200 ГБ</span>
            <span>до 14.01.2027</span>
          </div>
          <div class="mt-1 h-0.5 overflow-hidden rounded-full bg-black/[0.08] dark:bg-white/[0.12]">
            <div class="h-full w-[32%] rounded-full bg-black/50 dark:bg-white/50" />
          </div>
        </div>
      </div>

      <!-- поиск -->
      <div class="mt-3 flex items-center gap-1.5">
        <div class="flex flex-1 items-center gap-1.5 rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2 py-1.5">
          <AppIcon name="search" :size="10" class="text-black/25 dark:text-white/30" />
          <span class="text-[9.5px] text-[#6e6e73] dark:text-[#98989d]">Поиск по имени или адресу</span>
        </div>
        <span class="rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2 py-1.5 text-[9px] text-[#6e6e73] dark:text-[#98989d]">По списку</span>
        <span class="grid size-6 place-items-center rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] text-[#6e6e73] dark:text-[#98989d]">
          <AppIcon name="refresh" :size="10" />
        </span>
      </div>

      <!-- список -->
      <ul class="mt-2 space-y-1">
        <li
          v-for="node in nodes"
          :key="node.code"
          class="flex items-center gap-2 rounded-xl border pr-2 transition-colors"
          :class="node.code === active ? 'border-black/[0.12] bg-white dark:bg-[#141417] shadow-[0_1px_4px_rgba(0,0,0,0.07)]' : 'border-black/[0.05] dark:border-white/[0.08] bg-white/60 dark:bg-white/[0.04]'"
        >
          <button class="flex min-w-0 flex-1 items-center gap-2 px-2.5 py-1.5 text-left" @click="emit('select', node.code)">
            <span class="w-4 shrink-0 overflow-hidden rounded-[3px]"><FlagIcon :code="node.code" /></span>
            <span class="truncate text-[10.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">{{ node.name }}</span>
            <span class="shrink-0 rounded-full border border-black/[0.06] dark:border-white/[0.1] bg-[#f0f0f4] dark:bg-[#2c2c2e] px-1.5 py-0.5 text-[8px] text-[#6e6e73] dark:text-[#98989d]">
              {{ node.proto }}
            </span>
            <span class="ml-auto shrink-0 font-mono text-[9.5px]" :class="delayTone(node.ping)">{{ node.ping }} мс</span>
          </button>
          <span class="text-[11px]" :class="node.favorite ? 'text-[#ffb800]' : 'text-black/20 dark:text-white/25'">
            {{ node.favorite ? '★' : '☆' }}
          </span>
          <AppIcon name="eye" :size="10" class="text-black/25 dark:text-white/30" />
        </li>
      </ul>
    </div>
  </div>
</template>
