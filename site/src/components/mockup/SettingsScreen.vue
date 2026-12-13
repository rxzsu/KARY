<script setup lang="ts">
import { ref } from 'vue'
import { motion } from 'motion-v'
import AppIcon from '../AppIcon.vue'
import { settingsGroups } from './data'

const rows = ref(settingsGroups[0].rows.map((row) => ({ ...row })))
const saved = ref(false)

function toggle(index: number) {
  rows.value[index].on = !rows.value[index].on
  saved.value = false
}

function save() {
  saved.value = true
  setTimeout(() => (saved.value = false), 2200)
}
</script>

<template>
  <div class="relative z-10 h-full overflow-hidden px-4 pt-4 pb-16 sm:px-6">
    <div class="mx-auto w-full max-w-[520px]">
      <div class="flex items-center justify-between gap-2">
        <div>
          <h3 class="text-[12.5px] font-semibold tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7]">Настройки</h3>
          <p class="mt-0.5 text-[9.5px] text-[#6e6e73] dark:text-[#98989d]">сеть · dns · автозапуск</p>
        </div>
        <button
          class="flex items-center gap-1 rounded-full px-3 py-1 text-[9.5px] font-semibold transition-all duration-300 active:scale-[0.97]"
          :class="saved ? 'bg-[#34c759] text-white' : 'bg-accent text-white'"
          @click="save"
        >
          <svg v-if="saved" width="10" height="10" viewBox="0 0 16 16" fill="none">
            <motion.path
              d="M3 8.5 6.5 12 13 4.5"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              :initial="{ pathLength: 0 }"
              :animate="{ pathLength: 1 }"
              :transition="{ duration: 0.35, ease: 'easeOut' }"
            />
          </svg>
          {{ saved ? 'Сохранено' : 'Сохранить' }}
        </button>
      </div>

      <div class="mt-2.5 mb-1 px-1 text-[9px] font-medium text-[#6e6e73] dark:text-[#98989d]">Сеть</div>
      <div class="divide-y divide-black/[0.05] dark:divide-white/[0.08] overflow-hidden rounded-xl border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417]">
        <div
          v-for="(row, i) in rows"
          :key="row.label"
          class="flex items-center justify-between gap-3 px-3 py-2.5 transition-colors hover:bg-[#f5f5f7] dark:hover:bg-white/[0.03]"
        >
          <div class="min-w-0">
            <div class="text-[10.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">{{ row.label }}</div>
            <div class="mt-0.5 truncate text-[9px] text-[#6e6e73] dark:text-[#98989d]">{{ row.hint }}</div>
          </div>
          <button
            class="relative h-5 w-9 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
            :class="row.on ? (row.tone === 'rose' ? 'bg-rose-500' : 'bg-[#34c759]') : 'bg-black/15'"
            :aria-pressed="row.on"
            @click="toggle(i)"
          >
            <span
              class="absolute top-0.5 size-4 rounded-full bg-white dark:bg-[#141417] shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
              :class="row.on ? 'left-[18px]' : 'left-0.5'"
            />
          </button>
        </div>
      </div>

      <div class="mt-2 rounded-xl border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] p-3">
        <div class="flex items-center justify-between">
          <span class="text-[10.5px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">DNS</span>
          <span class="text-[8.5px] text-[#6e6e73] dark:text-[#98989d]">после сохранения</span>
        </div>
        <div class="mt-2 flex gap-1.5">
          <span class="flex items-center gap-1 rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-[#f5f5f7] dark:bg-[#1c1c1e] px-2 py-1 text-[9px] text-[#1d1d1f] dark:text-[#f5f5f7]">
            DoH
            <AppIcon name="chevronRight" :size="8" class="rotate-90 text-[#6e6e73] dark:text-[#98989d]" />
          </span>
          <span class="flex-1 rounded-md border border-black/[0.07] dark:border-white/[0.12] bg-[#fafafa] dark:bg-[#1c1c1e] px-2 py-1 font-mono text-[9px] text-[#6e6e73] dark:text-[#98989d]">
            cloudflare-dns.com
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
