<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import { fadeScale, fadeUp } from '../lib/motion'

const steps = [
  {
    icon: 'layers',
    title: 'Импорт подписки',
    text: 'Ссылка, base64-список, Clash YAML, Xray JSON, happ://crypt или age-файл. Клиент сам определяет формат и собирает список узлов с пингом.',
  },
  {
    icon: 'bolt',
    title: 'Одно нажатие',
    text: 'Генерируется config.json, стартует ядро, поднимается mixed-порт или TUN. Системный прокси включается вместе с туннелем.',
  },
  {
    icon: 'route',
    title: 'Трафик по правилам',
    text: 'Маршрутизация по доменам, IP, процессам и гео-базам. Узел меняется на лету, счётчики и логи идут в интерфейс.',
  },
]

const flow = ['подписка', 'config.json', 'sing-box', 'Clash API', 'UI']
</script>

<template>
  <section id="how" class="relative bg-panel-2/60 dark:bg-[#0b0b0d] py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <motion.div v-bind="fadeUp()" class="max-w-[560px]">
        <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">
          От ссылки до туннеля — <span class="text-muted">три шага</span>
        </h2>
      </motion.div>

      <div class="mt-12 grid gap-4 md:grid-cols-3">
        <motion.div v-for="(step, i) in steps" :key="step.title" v-bind="fadeScale(i * 0.07)" class="panel rounded-[26px] p-6">
          <div class="flex items-center justify-between">
            <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
              <AppIcon :name="step.icon" :size="19" />
            </span>
            <span class="text-[13px] font-medium text-black/15 dark:text-white/20">0{{ i + 1 }}</span>
          </div>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">{{ step.title }}</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">{{ step.text }}</p>
        </motion.div>
      </div>

      <motion.div v-bind="fadeUp(0.1)" class="panel mt-4 rounded-[26px] px-6 py-5">
        <div class="flex flex-wrap items-center gap-x-2.5 gap-y-2">
          <span class="mr-1 text-[12px] text-muted">Путь трафика</span>
          <template v-for="(node, i) in flow" :key="node">
            <span
              class="rounded-lg bg-panel-2 px-2.5 py-1.5 font-mono text-[11.5px]"
              :class="node === 'sing-box' ? 'text-accent' : 'text-brand'"
            >
              {{ node }}
            </span>
            <AppIcon v-if="i < flow.length - 1" name="arrow" :size="12" :stroke-width="1.8" class="text-black/20 dark:text-white/25" />
          </template>
        </div>
        <p class="mt-3 text-[13px] leading-relaxed text-muted">
          Ядро выбирается в CI, проверяется по SHA-256 и встраивается в бинарник — при первом
          запуске оно распаковывается в профиль пользователя.
        </p>
      </motion.div>
    </div>
  </section>
</template>
