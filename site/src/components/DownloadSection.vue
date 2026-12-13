<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import { fadeScale, fadeUp } from '../lib/motion'

const releases = 'https://github.com/rxzsu/KARY/releases'

/** свечение карточки следует за курсором */
function followPointer(event: MouseEvent) {
  const card = event.currentTarget as HTMLElement
  const rect = card.getBoundingClientRect()
  card.style.setProperty('--mx', `${event.clientX - rect.left}px`)
  card.style.setProperty('--my', `${event.clientY - rect.top}px`)
}
</script>

<template>
  <section id="download" class="relative py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <motion.div v-bind="fadeUp()" class="mx-auto max-w-[600px] text-center">
        <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">Поставьте и забудьте</h2>
        <p class="mx-auto mt-4 max-w-[480px] text-[16px] leading-relaxed text-muted">
          Инсталлятор для Windows, APK для Android в бета-канале. Обновления приходят
          из GitHub Releases с проверкой контрольной суммы.
        </p>
      </motion.div>

      <div class="mx-auto mt-12 grid max-w-[880px] gap-4 sm:grid-cols-2">
        <motion.a
          v-bind="fadeScale(0)"
          :href="releases"
          target="_blank"
          rel="noreferrer"
          class="panel panel-hover group relative overflow-hidden rounded-[26px] p-7"
          @mousemove="followPointer"
        >
          <span
            class="pointer-events-none absolute inset-0 opacity-0 transition-opacity duration-500 ease-out group-hover:opacity-100"
            style="background: radial-gradient(280px circle at var(--mx, 85%) var(--my, 50%), rgba(0, 113, 227, 0.24), transparent 68%)"
          />
          <div class="relative flex items-start justify-between">
            <span class="grid size-11 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
              <AppIcon name="windows" :size="22" />
            </span>
            <span class="rounded-full bg-[#e8f7ee] dark:bg-[#34c759]/20 px-2.5 py-1 text-[11px] font-medium text-[#1a7f37] dark:text-[#30d158]">Основная платформа</span>
          </div>
          <h3 class="relative mt-5 text-[21px] font-semibold tracking-[-0.02em] text-brand">Windows</h3>
          <p class="relative mt-1 text-[13.5px] text-muted">Windows 10 / 11 · x64 · NSIS или MSIX</p>
          <span class="relative mt-5 inline-flex items-center gap-1.5 text-[14px] text-accent">
            Перейти к релизам
            <AppIcon name="chevronRight" :size="13" :stroke-width="2" class="transition-transform duration-300 group-hover:translate-x-0.5" />
          </span>
        </motion.a>

        <motion.a
          v-bind="fadeScale(0.06)"
          :href="releases"
          target="_blank"
          rel="noreferrer"
          class="panel panel-hover group relative overflow-hidden rounded-[26px] p-7"
          @mousemove="followPointer"
        >
          <span
            class="pointer-events-none absolute inset-0 opacity-0 transition-opacity duration-500 ease-out group-hover:opacity-100"
            style="background: radial-gradient(280px circle at var(--mx, 85%) var(--my, 50%), rgba(52, 199, 89, 0.22), transparent 68%)"
          />
          <div class="relative flex items-start justify-between">
            <span class="grid size-11 place-items-center rounded-2xl bg-panel-2 text-brand">
              <AppIcon name="android" :size="22" />
            </span>
            <span class="rounded-full bg-panel-2 px-2.5 py-1 text-[11px] font-medium text-muted">Бета</span>
          </div>
          <h3 class="relative mt-5 text-[21px] font-semibold tracking-[-0.02em] text-brand">Android</h3>
          <p class="relative mt-1 text-[13.5px] text-muted">APK в prerelease · WebView + VpnService</p>
          <span class="relative mt-5 inline-flex items-center gap-1.5 text-[14px] text-accent">
            Смотреть бета-сборку
            <AppIcon name="chevronRight" :size="13" :stroke-width="2" class="transition-transform duration-300 group-hover:translate-x-0.5" />
          </span>
        </motion.a>
      </div>

      <motion.div
        v-bind="fadeUp(0.1)"
        class="mx-auto mt-4 flex max-w-[880px] flex-wrap items-center justify-between gap-3 rounded-[20px] bg-panel-2/70 px-5 py-4"
      >
        <p class="text-[13px] text-muted">Исходники, issues и список изменений — в репозитории.</p>
        <a
          :href="releases"
          target="_blank"
          rel="noreferrer"
          class="inline-flex items-center gap-2 rounded-full bg-white dark:bg-[#2c2c2e] px-3.5 py-2 text-[12.5px] font-medium text-brand shadow-[0_1px_2px_rgba(0,0,0,0.06)] transition-colors hover:bg-white/80 dark:hover:bg-[#3a3a3c]"
        >
          <AppIcon name="github" :size="14" />
          rxzsu/KARY
        </a>
      </motion.div>
    </div>
  </section>
</template>
