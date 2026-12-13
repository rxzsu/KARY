<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from '../AppIcon.vue'
import FlagIcon from './FlagIcon.vue'
import type { Server } from './data'

defineProps<{
  running: boolean
  connecting: boolean
  tun: boolean
  server: Server
  nodes: Server[]
  down: string
  up: string
  uptime: string
}>()

const emit = defineEmits<{
  (e: 'toggle'): void
  (e: 'mode', tun: boolean): void
  (e: 'select-node', tag: string): void
}>()

const delayTone = (ping: number) => (ping < 50 ? 'text-[#248a3d]' : ping < 150 ? 'text-[#c07a00]' : 'text-rose-500')
</script>

<template>
  <div class="relative z-10 grid h-full grid-cols-1 gap-4 px-4 pt-4 pb-20 sm:px-5 md:grid-cols-[1fr_252px]">
    <div class="flex min-h-0 flex-col justify-between">
      <!-- режим + узел -->
      <div class="flex items-center justify-between gap-2">
        <div class="relative flex items-center gap-0.5 rounded-full border border-black/[0.06] dark:border-white/[0.1] bg-[#f0f0f4] dark:bg-[#2c2c2e] p-0.5">
          <button
            v-for="mode in [
              { id: false, label: 'Прокси' },
              { id: true, label: 'TUN' },
            ]"
            :key="String(mode.id)"
            class="relative z-10 rounded-full px-2.5 py-1 text-[10px] font-medium transition-colors"
            :class="
              tun === mode.id
                ? 'text-[#1d1d1f] dark:text-[#f5f5f7]'
                : 'text-[#6e6e73] dark:text-[#98989d] hover:text-[#1d1d1f] dark:hover:text-[#f5f5f7]'
            "
            @click="emit('mode', mode.id)"
          >
            <motion.span
              v-if="tun === mode.id"
              layout-id="mock-mode-pill"
              class="absolute inset-0 -z-10 rounded-full bg-white dark:bg-[#141417] shadow-[0_1px_3px_rgba(0,0,0,0.12)]"
              :transition="{ type: 'spring', stiffness: 420, damping: 24, mass: 0.9 }"
            />
            {{ mode.label }}
          </button>
        </div>

        <div class="flex items-center gap-1.5">
          <div class="flex items-center gap-1.5 rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2.5 py-1 text-[10px] text-[#1d1d1f] dark:text-[#f5f5f7] shadow-[0_1px_2px_rgba(0,0,0,0.03)]">
            <span class="w-3.5 overflow-hidden rounded-[2px]"><FlagIcon :code="server.code" /></span>
            <span class="truncate">{{ server.name }} · <span :class="delayTone(server.ping)">{{ server.ping }} мс</span></span>
          </div>
          <span class="grid size-6 place-items-center rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] text-[#6e6e73] dark:text-[#98989d]">
            <AppIcon name="layers" :size="11" />
          </span>
        </div>
      </div>

      <!-- орб -->
      <div class="flex flex-1 flex-col items-center justify-center py-2 sm:py-3">
        <div
          class="relative flex items-center justify-center rounded-full p-2 transition-all duration-500"
          :class="
            running
              ? 'bg-[#34c759]/[0.08] shadow-[0_0_50px_rgba(52,199,89,0.16)] ring-1 ring-[#34c759]/20'
              : 'bg-[#f5f5f7] dark:bg-[#1c1c1e] ring-1 ring-black/[0.05]'
          "
        >
          <div v-if="connecting" class="connecting-orbit pointer-events-none absolute inset-[-6px] rounded-full" aria-hidden="true" />
          <button
            class="group relative flex h-[116px] w-[116px] flex-col items-center justify-center rounded-full border bg-gradient-to-b transition-all duration-300 active:scale-[0.96] sm:h-[136px] sm:w-[136px]"
            :class="
              running
                ? 'border-[#34c759]/40 from-[#34c759] to-[#28a745] text-white shadow-[inset_0_1px_1px_rgba(255,255,255,0.4),0_10px_30px_-12px_rgba(52,199,89,0.7)]'
                : 'border-black/10 dark:border-white/20 from-white to-[#f5f5f7] dark:from-[#3a3a3c] dark:to-[#2c2c2e] text-[#1d1d1f] dark:text-[#f5f5f7] shadow-[inset_0_1px_1px_rgba(255,255,255,0.9)]'
            "
            :aria-pressed="running"
            aria-label="Переключить подключение"
            @click="emit('toggle')"
          >
            <AppIcon
              name="power"
              :size="22"
              :stroke-width="1.7"
              class="mb-1.5 transition-transform duration-300 group-hover:scale-105 sm:mb-2"
            />
            <span class="text-[11.5px] font-semibold tracking-tight sm:text-[12.5px]">
              {{ connecting ? 'Подключение…' : running ? 'Отключить' : 'Подключить' }}
            </span>
          </button>
        </div>
        <p class="mt-2 text-[10px] text-[#6e6e73] dark:text-[#98989d]">
          {{ running ? 'Связь с VPN-сервером есть' : 'Туннель не поднят' }}
        </p>
      </div>

      <!-- метрики -->
      <div class="mx-auto grid w-full max-w-[420px] grid-cols-3 gap-2">
        <div class="rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-[#f5f5f7] dark:bg-[#1c1c1e] px-2.5 py-2">
          <div class="text-[8.5px] font-medium tracking-[0.12em] text-[#6e6e73] dark:text-[#98989d] uppercase">Приём</div>
          <div class="mt-0.5 font-mono text-[12px] text-[#1d1d1f] dark:text-[#f5f5f7]">{{ running ? down : '0 КБ/с' }}</div>
        </div>
        <div class="rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-[#f5f5f7] dark:bg-[#1c1c1e] px-2.5 py-2">
          <div class="text-[8.5px] font-medium tracking-[0.12em] text-[#6e6e73] dark:text-[#98989d] uppercase">Отдача</div>
          <div class="mt-0.5 font-mono text-[12px] text-[#1d1d1f] dark:text-[#f5f5f7]">{{ running ? up : '0 КБ/с' }}</div>
        </div>
        <div class="rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-[#f5f5f7] dark:bg-[#1c1c1e] px-2.5 py-2">
          <div class="text-[8.5px] font-medium tracking-[0.12em] text-[#6e6e73] dark:text-[#98989d] uppercase">Сессия</div>
          <div class="mt-0.5 font-mono text-[12px] text-[#1d1d1f] dark:text-[#f5f5f7]">{{ running ? uptime : '—' }}</div>
        </div>
      </div>

      <div class="mx-auto mt-2 flex w-full max-w-[420px] items-center justify-between gap-2 rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-[#f5f5f7] dark:bg-[#1c1c1e] px-3 py-2">
        <div class="flex min-w-0 items-center gap-2">
          <span class="w-4 overflow-hidden rounded-[2px]"><FlagIcon code="nl" /></span>
          <div class="min-w-0">
            <div class="truncate text-[10.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">185.42.118.7 · Нидерланды</div>
            <div class="truncate text-[9px] text-[#6e6e73] dark:text-[#98989d]">AS-RELIABLE-HOSTING</div>
          </div>
        </div>
        <span class="shrink-0 rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2.5 py-0.5 text-[9.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">
          Открыть
        </span>
      </div>
    </div>

    <!-- локации -->
    <aside class="hidden min-h-0 flex-col rounded-2xl border border-black/[0.06] dark:border-white/[0.1] bg-[#f5f5f7] dark:bg-[#1c1c1e] p-3 md:flex">
      <div class="flex items-center justify-between px-0.5 pb-2">
        <h3 class="text-[11px] font-semibold tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7]">Локации</h3>
        <div class="flex items-center gap-1 text-[#6e6e73] dark:text-[#98989d]">
          <span class="grid size-5 place-items-center rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417]">
            <AppIcon name="refresh" :size="9" />
          </span>
          <span class="grid size-5 place-items-center rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417]">
            <AppIcon name="bolt" :size="9" />
          </span>
          <span class="grid size-5 place-items-center rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417]">
            <AppIcon name="star" :size="9" />
          </span>
          <span class="ml-0.5 text-[9.5px]">Все (6)</span>
        </div>
      </div>

      <!-- провайдер -->
      <div class="mb-1.5 flex items-start gap-2 rounded-xl border border-black/[0.06] dark:border-white/[0.1] bg-white dark:bg-[#141417] p-2">
        <span class="grid size-7 shrink-0 place-items-center rounded-lg border border-black/[0.06] dark:border-white/[0.1] bg-[#f0f0f4] dark:bg-[#2c2c2e] text-[10px] font-semibold text-[#1d1d1f] dark:text-[#f5f5f7]">
          N
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-1.5">
            <span class="truncate text-[10px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">Nordlink</span>
            <span class="truncate text-[9px] text-[#6e6e73] dark:text-[#98989d]">nordlink.io</span>
          </div>
          <p class="mt-0.5 truncate text-[9px] text-[#6e6e73] dark:text-[#98989d]">Стабильные узлы в Европе, 6 локаций</p>
          <div class="mt-1.5 flex items-center justify-between text-[8.5px] text-[#6e6e73] dark:text-[#98989d]">
            <span>Осталось 135.8 ГБ</span>
            <span>до 14.01.2027</span>
          </div>
          <div class="mt-1 h-0.5 overflow-hidden rounded-full bg-black/[0.08] dark:bg-white/[0.12]">
            <div class="h-full w-[32%] rounded-full bg-black/50 dark:bg-white/50" />
          </div>
        </div>
      </div>

      <div class="relative min-h-0 flex-1 space-y-1 overflow-hidden">
        <button
          v-for="node in nodes.slice(0, 4)"
          :key="node.code"
          class="flex w-full items-center justify-between rounded-xl px-2 py-1.5 text-left transition-all duration-200"
          :class="
            node.code === server.code
              ? 'bg-white dark:bg-[#141417] text-[#1d1d1f] dark:text-[#f5f5f7] shadow-[0_1px_4px_rgba(0,0,0,0.08)]'
              : 'text-[#3a3a3f] dark:text-[#d1d1d6] hover:bg-white/70 dark:hover:bg-white/[0.06]'
          "
          @click="emit('select-node', node.code)"
        >
          <div class="flex min-w-0 items-center gap-2">
            <span class="w-4 shrink-0 overflow-hidden rounded-[2px]"><FlagIcon :code="node.code" /></span>
            <div class="min-w-0">
              <div class="truncate text-[10.5px] font-medium">{{ node.name }}</div>
              <div class="mt-0.5 inline-flex rounded-full border border-black/[0.06] dark:border-white/[0.1] bg-[#f0f0f4] dark:bg-[#2c2c2e] px-1.5 py-0.5 text-[8px] text-[#6e6e73] dark:text-[#98989d]">
                {{ node.proto }}
              </div>
            </div>
          </div>
          <span class="shrink-0 font-mono text-[9.5px]" :class="delayTone(node.ping)">{{ node.ping }}</span>
        </button>
        <div class="pointer-events-none absolute inset-x-0 bottom-0 h-6 bg-gradient-to-t from-[#f5f5f7] dark:from-[#1c1c1e] to-transparent" />
      </div>
    </aside>
  </div>
</template>
