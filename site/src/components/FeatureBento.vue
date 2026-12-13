<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import { fadeScale, fadeUp } from '../lib/motion'

const rules = ['DOMAIN-SUFFIX', 'IP-CIDR', 'PROCESS-NAME', 'GEOIP', 'GEOSITE', 'MATCH']

const logs = [
  { time: '18:42:07', text: 'sing-box started, mixed → 127.0.0.1:2080' },
  { time: '18:42:07', text: 'selector → Amsterdam · VLESS' },
  { time: '18:42:08', text: 'route: geoip-ru → direct' },
  { time: '18:42:09', text: 'system proxy enabled' },
]
</script>

<template>
  <section id="features" class="relative py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <motion.div v-bind="fadeUp()" class="max-w-[640px]">
        <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">
          Всё, что нужно от клиента.<br class="hidden sm:block" />
          <span class="text-muted">Ничего лишнего.</span>
        </h2>
        <p class="mt-4 max-w-[520px] text-[16px] leading-relaxed text-muted">
          Ядро, маршрутизация и диагностика собраны в одном окне — без десятков вкладок
          и конфигов в блокноте.
        </p>
      </motion.div>

      <div class="mt-12 grid gap-4 md:grid-cols-3">
        <!-- ядро -->
        <motion.article v-bind="fadeScale(0)" class="panel panel-hover rounded-[26px] p-6 md:col-span-2 sm:p-7">
          <div class="flex items-start justify-between gap-4">
            <div>
              <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
                <AppIcon name="cpu" :size="19" />
              </span>
              <h3 class="mt-4 text-[19px] font-semibold tracking-[-0.01em] text-brand">Ядро sing-box как sidecar</h3>
              <p class="mt-2 max-w-[420px] text-[14px] leading-relaxed text-muted">
                Ядро живёт отдельным процессом и управляется через Clash API. Переключение узла,
                замер задержки и поток трафика — без перезапуска туннеля.
              </p>
            </div>
            <span class="hidden shrink-0 rounded-full bg-panel-2 px-2.5 py-1 text-[11px] text-muted sm:block">
              REST + WS
            </span>
          </div>

          <div class="mt-6 overflow-hidden rounded-2xl border border-line bg-panel-2/70">
            <div class="flex items-center gap-1.5 border-b border-line/70 px-4 py-2.5">
              <span class="size-2 rounded-full bg-black/10" />
              <span class="size-2 rounded-full bg-black/10" />
              <span class="size-2 rounded-full bg-black/10" />
              <span class="ml-2 text-[11px] text-muted">kary · core.log</span>
            </div>
            <div class="space-y-1.5 px-4 py-3.5 font-mono text-[11.5px] leading-relaxed">
              <p v-for="line in logs" :key="line.time" class="flex gap-3">
                <span class="shrink-0 text-black/25 dark:text-white/30">{{ line.time }}</span>
                <span class="truncate text-muted">{{ line.text }}</span>
              </p>
            </div>
          </div>
        </motion.article>

        <!-- tun -->
        <motion.article v-bind="fadeScale(0.05)" class="panel panel-hover flex flex-col rounded-[26px] p-6">
          <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
            <AppIcon name="shield" :size="19" />
          </span>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">TUN и системный прокси</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">
            Весь трафик или только приложения. Без прав администратора клиент сам откатывается
            на mixed-прокси и предупреждает в логах.
          </p>
          <div class="mt-auto flex items-center gap-2 rounded-xl bg-panel-2 px-3 py-2">
            <span class="size-1.5 rounded-full bg-[#34c759]" />
            <span class="text-[12px] text-brand">kill switch</span>
            <span class="ml-auto text-[11px] text-muted">вкл</span>
          </div>
        </motion.article>

        <!-- правила -->
        <motion.article v-bind="fadeScale(0.1)" class="panel panel-hover rounded-[26px] p-6">
          <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
            <AppIcon name="route" :size="19" />
          </span>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">Свои правила</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">
            Домены, IP и CIDR, процессы, порты. Пресеты, drag&drop порядок и выбор процесса
            из запущенных.
          </p>
          <div class="mt-4 flex flex-wrap gap-1.5">
            <span v-for="rule in rules" :key="rule" class="rounded-md bg-panel-2 px-1.5 py-1 font-mono text-[10px] text-muted">
              {{ rule }}
            </span>
          </div>
        </motion.article>

        <!-- dns -->
        <motion.article v-bind="fadeScale(0.15)" class="panel panel-hover rounded-[26px] p-6">
          <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
            <AppIcon name="globe" :size="19" />
          </span>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">DNS под контролем</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">
            Системный, DoH, DoT или свой сервер. Fake IP и split-DNS для доменов, которым
            прокси не нужен.
          </p>
          <div class="mt-4 flex flex-wrap gap-1.5">
            <span v-for="mode in ['system', 'DoH', 'DoT', 'Fake IP']" :key="mode" class="rounded-md bg-panel-2 px-1.5 py-1 font-mono text-[10px] text-muted">
              {{ mode }}
            </span>
          </div>
        </motion.article>

        <!-- подписки -->
        <motion.article v-bind="fadeScale(0.2)" class="panel panel-hover rounded-[26px] p-6">
          <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
            <AppIcon name="layers" :size="19" />
          </span>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">Подписки и лимиты</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">
            Ссылка, base64-список или конфиг. Лимит трафика, срок действия и интервал
            обновления берутся из заголовков подписки.
          </p>
          <div class="mt-4">
            <div class="flex items-center justify-between text-[11px] text-muted">
              <span>64.2 / 200 ГБ</span>
              <span>32%</span>
            </div>
            <div class="mt-1.5 h-1 overflow-hidden rounded-full bg-black/[0.07] dark:bg-white/[0.1]">
              <motion.div
                class="h-full rounded-full bg-accent"
                :initial="{ width: 0 }"
                :while-in-view="{ width: '32%' }"
                :in-view-options="{ once: true }"
                :transition="{ duration: 1, delay: 0.3, ease: [0.22, 1, 0.36, 1] }"
              />
            </div>
          </div>
        </motion.article>

        <!-- диагностика -->
        <motion.article v-bind="fadeScale(0.25)" class="panel panel-hover rounded-[26px] p-6 md:col-span-2 sm:p-7">
          <div class="flex flex-col gap-6 sm:flex-row sm:items-start sm:justify-between">
            <div class="max-w-[380px]">
              <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
                <AppIcon name="activity" :size="19" />
              </span>
              <h3 class="mt-4 text-[19px] font-semibold tracking-[-0.01em] text-brand">Диагностика в реальном времени</h3>
              <p class="mt-2 text-[14px] leading-relaxed text-muted">
                Проверка внешнего IP через три сервиса с фолбэком, спидтест до Cloudflare,
                джиттер и логи ядра — всё внутри приложения.
              </p>
              <div class="mt-4 flex flex-wrap gap-1.5">
                <span
                  v-for="tag in ['ip-api', 'ipwho.is', 'ipinfo', 'speed.cloudflare']"
                  :key="tag"
                  class="rounded-md bg-panel-2 px-1.5 py-1 font-mono text-[10px] text-muted"
                >
                  {{ tag }}
                </span>
              </div>
            </div>

            <div class="flex-1 rounded-2xl bg-panel-2/70 p-4">
              <div class="flex items-baseline justify-between">
                <span class="text-[11px] text-muted">Загрузка</span>
                <span class="text-[22px] font-semibold tracking-[-0.02em] text-brand">
                  104.8<span class="ml-1 text-[11px] font-normal text-muted">Мбит/с</span>
                </span>
              </div>
              <svg viewBox="0 0 220 56" class="mt-3 h-14 w-full" preserveAspectRatio="none" aria-hidden="true">
                <path
                  d="M0 40 L18 34 L34 37 L52 22 L70 27 L88 15 L106 24 L124 12 L142 19 L160 9 L178 16 L196 7 L220 11"
                  fill="none"
                  stroke="#0071e3"
                  stroke-width="1.8"
                  stroke-linecap="round"
                />
              </svg>
              <div class="mt-1 flex justify-between text-[11px] text-muted">
                <span>↑ 24.6</span>
                <span>джиттер 4 мс</span>
              </div>
            </div>
          </div>
        </motion.article>

        <!-- обновления -->
        <motion.article v-bind="fadeScale(0.3)" class="panel panel-hover rounded-[26px] p-6">
          <span class="grid size-10 place-items-center rounded-2xl bg-accent/[0.08] text-accent">
            <AppIcon name="refresh" :size="19" />
          </span>
          <h3 class="mt-4 text-[17px] font-semibold tracking-[-0.01em] text-brand">Обновления с проверкой</h3>
          <p class="mt-2 text-[14px] leading-relaxed text-muted">
            Бета-канал через GitHub Releases: прогресс загрузки и сверка SHA-256 инсталлятора
            перед запуском.
          </p>
          <div class="mt-4 flex items-center gap-2.5">
            <div class="h-1 flex-1 overflow-hidden rounded-full bg-black/[0.07] dark:bg-white/[0.1]">
              <div class="h-full w-[72%] rounded-full bg-accent" />
            </div>
            <span class="text-[11px] text-muted">72%</span>
          </div>
        </motion.article>
      </div>
    </div>
  </section>
</template>
