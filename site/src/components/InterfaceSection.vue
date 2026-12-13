<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import AppMockup from './mockup/AppMockup.vue'
import NetCheckMockup from './mockup/NetCheckMockup.vue'
import { fadeUp } from '../lib/motion'

const details = [
  { icon: 'monitor', text: 'Frameless-окно, тема следует за сайтом' },
  { icon: 'layers', text: 'Трей с меню и запуск свёрнутым при автозапуске' },
  { icon: 'copy', text: 'Кастомное контекстное меню вместо системного' },
]
</script>

<template>
  <section id="interface" class="relative py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <motion.div v-bind="fadeUp()" class="mx-auto max-w-[640px] text-center">
        <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">
          Одно окно. <span class="text-muted">Ничего не отвлекает.</span>
        </h2>
        <p class="mx-auto mt-4 max-w-[520px] text-[16px] leading-relaxed text-muted">
          Макет собран на CSS по реальным компонентам: нажмите вкладку внизу, орб или тумблеры —
          всё живое.
        </p>
      </motion.div>

      <motion.div
        id="mockup"
        v-bind="fadeUp(0.06, 26)"
        class="wallpaper relative mt-12 overflow-hidden rounded-[32px] border border-black/[0.06] p-5 shadow-[0_2px_8px_rgba(0,0,0,0.04),0_40px_80px_-50px_rgba(0,0,0,0.35)] dark:border-white/[0.1] sm:p-8"
      >
        <div class="relative z-10">
          <AppMockup />
        </div>
      </motion.div>

      <p class="mt-3 flex items-center justify-center gap-2 text-[12px] text-muted">
        <span class="size-1.5 animate-pulse rounded-full bg-[#34c759]" />
        тяните окно за шапку · вкладки, орб и тумблеры кликабельны
      </p>

      <div class="mt-8 grid items-start gap-4 sm:grid-cols-[1.15fr_0.85fr]">
        <motion.div v-bind="fadeUp(0.1, 22)" class="panel overflow-hidden rounded-[26px] p-1.5">
          <NetCheckMockup />
        </motion.div>

        <motion.div v-bind="fadeUp(0.16, 22)" class="panel rounded-[26px] p-6">
          <p class="text-[13px] font-medium tracking-[0.01em] text-muted">Детали</p>
          <ul class="mt-4 space-y-3">
            <li v-for="item in details" :key="item.text" class="flex items-start gap-3 text-[14px] leading-snug text-brand">
              <AppIcon :name="item.icon" :size="15" class="mt-0.5 shrink-0 text-accent" />
              {{ item.text }}
            </li>
          </ul>
        </motion.div>
      </div>
    </div>
  </section>
</template>
