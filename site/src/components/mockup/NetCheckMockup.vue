<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import AppIcon from '../AppIcon.vue'
import FlagIcon from './FlagIcon.vue'

const root = ref<HTMLElement | null>(null)
const shown = ref(false)
const download = ref(0)
const upload = ref(0)
const jitter = ref(0)

let observer: IntersectionObserver | undefined
let frame = 0

function animateTo(target: number, duration = 1400) {
  const start = performance.now()
  const step = (now: number) => {
    const t = Math.min(1, (now - start) / duration)
    const eased = 1 - Math.pow(1 - t, 3)
    download.value = target * eased
    upload.value = 24.6 * eased
    jitter.value = 4 * eased
    if (t < 1) frame = requestAnimationFrame(step)
  }
  frame = requestAnimationFrame(step)
}

onMounted(() => {
  observer = new IntersectionObserver(
    (entries) => {
      if (entries[0]?.isIntersecting && !shown.value) {
        shown.value = true
        animateTo(104.8)
      }
    },
    { threshold: 0.35 },
  )
  if (root.value) observer.observe(root.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(frame)
})
</script>

<template>
  <div ref="root" class="relative overflow-hidden rounded-[22px] bg-white dark:bg-[#141417] p-4">
    <div class="relative flex items-start justify-between">
      <div>
        <div class="flex items-center gap-2">
          <h3 class="text-[14px] font-semibold tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7]">Проверка сети</h3>
          <span class="rounded-full bg-[#34c759]/[0.12] px-2 py-0.5 text-[9.5px] font-medium text-[#248a3d]">Через VPN</span>
        </div>
        <p class="mt-1 text-[11px] text-[#6e6e73] dark:text-[#98989d]">Внешний адрес и реальная скорость канала</p>
      </div>
      <span class="grid size-7 place-items-center rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-[#f5f5f7] dark:bg-[#1c1c1e] text-[#6e6e73] dark:text-[#98989d]">
        <AppIcon name="close" :size="10" :stroke-width="1.6" />
      </span>
    </div>

    <!-- IP -->
    <div class="relative mt-4 rounded-2xl border border-black/[0.06] dark:border-white/[0.1] bg-[#f5f5f7] dark:bg-[#1c1c1e] p-3.5">
      <div class="flex items-center justify-between">
        <span class="text-[9px] font-semibold tracking-[0.16em] text-[#6e6e73] dark:text-[#98989d] uppercase">Внешний IP</span>
        <span class="rounded-full border border-black/[0.07] dark:border-white/[0.12] bg-white dark:bg-[#141417] px-2.5 py-0.5 text-[10px] font-medium text-[#1d1d1f] dark:text-[#f5f5f7]">
          Проверить
        </span>
      </div>
      <div class="mt-3 flex items-center gap-3">
        <span class="w-8 overflow-hidden rounded-[5px] ring-1 ring-black/10"><FlagIcon code="nl" /></span>
        <div class="min-w-0">
          <div class="font-mono text-[15px] tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7]">185.42.118.7</div>
          <div class="truncate text-[11px] text-[#3a3a3f] dark:text-[#d1d1d6]">Нидерланды, Амстердам</div>
          <div class="truncate text-[10px] text-[#6e6e73] dark:text-[#98989d]">AS-RELIABLE-HOSTING · ip-api</div>
        </div>
      </div>
    </div>

    <!-- спидтест -->
    <div class="relative mt-2.5 rounded-2xl border border-black/[0.06] dark:border-white/[0.1] bg-[#f5f5f7] dark:bg-[#1c1c1e] p-3.5">
      <div class="flex items-center justify-between">
        <span class="text-[9px] font-semibold tracking-[0.16em] text-[#6e6e73] dark:text-[#98989d] uppercase">Скорость соединения</span>
        <span class="rounded-full bg-accent px-3 py-0.5 text-[10px] font-semibold text-white">Замерить</span>
      </div>

      <div class="relative mt-1 flex items-center justify-center">
        <svg class="h-[128px] w-[200px] overflow-visible" viewBox="0 0 200 124" aria-hidden="true">
          <defs>
            <linearGradient id="net-arc" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stop-color="#5ac8fa" />
              <stop offset="55%" stop-color="#34c759" />
              <stop offset="100%" stop-color="#30d158" />
            </linearGradient>
          </defs>
          <path d="M 16 106 A 88 88 0 1 1 184 106" fill="none" stroke="rgba(0,0,0,0.06)" stroke-width="1.5" stroke-dasharray="2 8" />
          <path d="M 24 104 A 80 80 0 1 1 176 104" fill="none" stroke="rgba(0,0,0,0.07)" stroke-width="8" stroke-linecap="round" />
          <motion.path
            d="M 24 104 A 80 80 0 1 1 176 104"
            fill="none"
            stroke="url(#net-arc)"
            stroke-width="8"
            stroke-linecap="round"
            :initial="{ pathLength: 0 }"
            :animate="shown ? { pathLength: 0.53 } : { pathLength: 0 }"
            :transition="{ duration: 1.5, delay: 0.25, ease: [0.22, 1, 0.36, 1] }"
          />
        </svg>
        <div class="absolute bottom-2 flex flex-col items-center">
          <span class="font-mono text-[28px] leading-none font-semibold tracking-tight text-[#1d1d1f] dark:text-[#f5f5f7] tabular-nums">
            {{ download.toFixed(1) }}
          </span>
          <span class="mt-1 text-[8.5px] font-medium tracking-wider text-[#6e6e73] dark:text-[#98989d] uppercase">Загрузка · Мбит/с</span>
        </div>
      </div>

      <div class="mt-2 grid grid-cols-2 gap-2">
        <div class="rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-white dark:bg-[#141417] px-2.5 py-2">
          <div class="text-[8.5px] font-semibold tracking-[0.14em] text-[#6e6e73] dark:text-[#98989d] uppercase">Выгрузка</div>
          <div class="mt-1 flex items-baseline gap-1">
            <span class="font-mono text-[15px] font-semibold text-[#1d1d1f] dark:text-[#f5f5f7] tabular-nums">{{ upload.toFixed(1) }}</span>
            <span class="text-[9px] text-[#6e6e73] dark:text-[#98989d]">Мбит/с</span>
          </div>
        </div>
        <div class="rounded-xl border border-black/[0.05] dark:border-white/[0.08] bg-white dark:bg-[#141417] px-2.5 py-2">
          <div class="text-[8.5px] font-semibold tracking-[0.14em] text-[#6e6e73] dark:text-[#98989d] uppercase">Джиттер</div>
          <div class="mt-1 flex items-baseline gap-1">
            <span class="font-mono text-[15px] font-semibold text-[#1d1d1f] dark:text-[#f5f5f7] tabular-nums">{{ jitter.toFixed(1) }}</span>
            <span class="text-[9px] text-[#6e6e73] dark:text-[#98989d]">мс</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
