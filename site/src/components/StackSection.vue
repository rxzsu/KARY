<script setup lang="ts">
import { motion } from 'motion-v'
import { fadeScale, fadeUp } from '../lib/motion'

const layers = [
  { title: 'Оболочка', items: ['Wails v3', 'Go', 'WebView2', 'frameless'] },
  { title: 'Ядро', items: ['sing-box', 'Clash API', 'REST + WS', 'go:embed'] },
  { title: 'Интерфейс', items: ['Vue 3', 'Vite 8', 'TypeScript', 'Tailwind 4', 'Pinia', 'motion-v'] },
  { title: 'Сборка', items: ['bun', 'wails3', 'NSIS', 'MSIX', 'GitHub Actions'] },
]
</script>

<template>
  <section id="stack" class="relative bg-panel-2/60 dark:bg-[#0b0b0d] py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <div class="flex flex-wrap items-end justify-between gap-6">
        <motion.div v-bind="fadeUp()" class="max-w-[540px]">
          <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">
            Тонкая оболочка,<br />
            <span class="text-muted">серьёзное ядро</span>
          </h2>
        </motion.div>
        <motion.p v-bind="fadeUp(0.06)" class="max-w-[320px] text-[15px] leading-relaxed text-muted">
          Go держит процесс и системные вызовы, веб-слой отвечает за интерфейс. Ядро
          обновляется независимо от приложения.
        </motion.p>
      </div>

      <div class="mt-11 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <motion.div v-for="(layer, i) in layers" :key="layer.title" v-bind="fadeScale(i * 0.06)" class="panel rounded-[22px] p-5">
          <p class="text-[12px] font-medium text-muted">{{ layer.title }}</p>
          <div class="mt-3 flex flex-wrap gap-1.5">
            <span v-for="item in layer.items" :key="item" class="rounded-md bg-panel-2 px-2 py-1 text-[11.5px] text-brand">
              {{ item }}
            </span>
          </div>
        </motion.div>
      </div>

      <motion.div v-bind="fadeUp(0.08)" class="panel mt-4 grid gap-6 rounded-[26px] p-6 sm:grid-cols-3">
        <div>
          <p class="text-[12px] font-medium text-muted">Версии</p>
          <p class="mt-2 text-[13.5px] leading-relaxed text-muted">
            Версия приложения и ядра приходят линкеру из CI — локальная сборка всегда
            помечена как dev.
          </p>
        </div>
        <div>
          <p class="text-[12px] font-medium text-muted">Правила</p>
          <p class="mt-2 text-[13.5px] leading-relaxed text-muted">
            GEOIP и GEOSITE живут во внешних rule-set, которые кэшируются локально
            и перепроверяются по ETag.
          </p>
        </div>
        <div>
          <p class="text-[12px] font-medium text-muted">Тесты</p>
          <p class="mt-2 text-[13.5px] leading-relaxed text-muted">
            Парсеры, валидация конфига через sing-box check и e2e жизненного цикла ядра
            с реальным процессом.
          </p>
        </div>
      </motion.div>
    </div>
  </section>
</template>
