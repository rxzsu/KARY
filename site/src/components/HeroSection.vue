<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'

const ease = [0.22, 1, 0.36, 1] as const

const chips = [
  '3x-ui',
  'Marzban',
  'Remnawave',
  'Clash',
  'mihomo',
  'Happ',
  'age',
  'VLESS',
  'VMess',
  'Trojan',
  'Shadowsocks',
  'Hysteria2',
  'Reality',
  'gRPC',
  'WS',
  'TUN',
  'DoH',
  'Fake IP',
  'GEOIP',
  'GEOSITE',
]
</script>

<template>
  <section id="top" class="relative overflow-hidden pt-32 pb-12 sm:pt-40 sm:pb-16">
    <div class="relative mx-auto w-full max-w-[1024px] px-5 text-center sm:px-6">
      <motion.p
        class="text-[13px] font-medium text-accent"
        :initial="{ opacity: 0, y: 8 }"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: 0.6, ease }"
      >
        sing-box внутри. Windows и Android.
      </motion.p>

      <h1
        class="mx-auto mt-5 max-w-[880px] text-[42px] leading-[1.03] font-semibold tracking-[-0.04em] sm:text-[68px] lg:text-[80px]"
      >
        <motion.span
          class="block text-brand"
          :initial="{ opacity: 0, y: 20 }"
          :animate="{ opacity: 1, y: 0 }"
          :transition="{ duration: 0.75, delay: 0.05, ease }"
        >
          Тихий клиент
        </motion.span>
        <motion.span
          class="block text-muted"
          :initial="{ opacity: 0, y: 20 }"
          :animate="{ opacity: 1, y: 0 }"
          :transition="{ duration: 0.75, delay: 0.13, ease }"
        >
          для быстрого интернета
        </motion.span>
      </h1>

      <motion.p
        class="mx-auto mt-7 max-w-[580px] text-[17px] leading-[1.5] text-muted sm:text-[20px]"
        :initial="{ opacity: 0, y: 14 }"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: 0.75, delay: 0.22, ease }"
      >
        Подписки в любом формате, TUN и системный прокси, свои правила маршрутизации
        и живая диагностика — в одном минималистичном окне.
      </motion.p>

      <motion.div
        class="mt-9 flex flex-wrap items-center justify-center gap-x-6 gap-y-3"
        :initial="{ opacity: 0, y: 12 }"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: 0.75, delay: 0.3, ease }"
      >
        <a
          href="#download"
          class="inline-flex items-center gap-2 rounded-full bg-accent px-5 py-2.5 text-[15px] font-medium text-white transition-all hover:bg-[#0077ed] active:scale-[0.98]"
        >
          <AppIcon name="windows" :size="15" />
          Скачать для Windows
        </a>
        <a
          href="#interface"
          class="group inline-flex items-center gap-1 text-[15px] text-accent transition-colors hover:text-[#0077ed]"
        >
          Посмотреть интерфейс
          <AppIcon name="chevronRight" :size="13" :stroke-width="2" class="transition-transform group-hover:translate-x-0.5" />
        </a>
      </motion.div>

      <motion.p
        class="mt-10 flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-[12.5px] text-muted"
        :initial="{ opacity: 0 }"
        :animate="{ opacity: 1 }"
        :transition="{ duration: 0.9, delay: 0.4 }"
      >
        <span>sing-box 1.14</span>
        <span class="text-black/15 dark:text-white/20">·</span>
        <span>6 форматов подписок</span>
        <span class="text-black/15 dark:text-white/20">·</span>
        <span>0 телеметрии</span>
      </motion.p>
    </div>

    <div class="marquee-mask relative mt-14 overflow-hidden sm:mt-16">
      <div class="marquee flex w-max gap-2">
        <span
          v-for="(chip, i) in [...chips, ...chips]"
          :key="`${chip}-${i}`"
          class="rounded-full bg-black/[0.045] dark:bg-white/[0.08] px-3 py-1.5 text-[12px] whitespace-nowrap text-muted"
        >
          {{ chip }}
        </span>
      </div>
    </div>
  </section>
</template>
