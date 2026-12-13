<script setup lang="ts">
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import { fadeUp } from '../lib/motion'

const formats = [
  { name: '3x-ui', kind: 'base64', text: 'Список vless / vmess / trojan / ss и заголовок subscription-userinfo.' },
  { name: 'Marzban', kind: 'base64', text: 'Тот же список плюс profile-title для названия профиля.' },
  { name: 'Remnawave', kind: 'base64 · JSON', text: 'Ссылки в base64 и Xray JSON: объект, массив или outbounds.' },
  { name: 'Clash / mihomo', kind: 'YAML', text: 'proxies, proxy-groups и rules — правила конвертируются в маршруты sing-box.' },
  { name: 'Happ', kind: 'crypt1–5', text: 'happ://crypt…crypt5: RSA PKCS#1 v1.5 и ChaCha20-Poly1305.' },
  { name: 'age', kind: 'armor', text: 'ASCII-armored файл и ключ AGE-SECRET-KEY; ключ шифруется через DPAPI.' },
]
</script>

<template>
  <section id="formats" class="relative py-20 sm:py-28">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <div class="grid gap-10 lg:grid-cols-[0.9fr_1.1fr] lg:gap-16">
        <motion.div v-bind="fadeUp()" class="lg:sticky lg:top-24 lg:self-start">
          <h2 class="text-[30px] leading-[1.08] font-semibold tracking-[-0.03em] sm:text-[44px]">
            Понимает то,<br />
            <span class="text-muted">что вы уже используете</span>
          </h2>
          <p class="mt-4 max-w-[380px] text-[16px] leading-relaxed text-muted">
            Не нужно конвертировать подписку вручную. Вставьте ссылку — KARY определит формат
            и покажет узлы с задержкой.
          </p>

          <div class="panel mt-8 rounded-[22px] p-5">
            <div class="flex items-center gap-2 text-[14px] font-medium text-brand">
              <AppIcon name="lock" :size="15" class="text-accent" />
              Ключ age не хранится открытым текстом
            </div>
            <p class="mt-2 text-[13px] leading-relaxed text-muted">
              На Windows он шифруется через DPAPI текущего пользователя — файл профилей
              бесполезен на другой машине.
            </p>
          </div>
        </motion.div>

        <div>
          <motion.div
            v-for="(format, i) in formats"
            :key="format.name"
            v-bind="fadeUp(i * 0.04, 14)"
            class="group flex items-start gap-4 border-b border-line/80 py-5 first:border-t"
          >
            <span class="mt-0.5 text-[12px] font-medium text-black/20 dark:text-white/25">{{ String(i + 1).padStart(2, '0') }}</span>
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1">
                <h3 class="text-[15px] font-semibold text-brand">{{ format.name }}</h3>
                <span class="rounded-md bg-panel-2 px-1.5 py-0.5 font-mono text-[10px] text-muted">{{ format.kind }}</span>
              </div>
              <p class="mt-1.5 text-[13.5px] leading-relaxed text-muted">{{ format.text }}</p>
            </div>
          </motion.div>

          <motion.p v-bind="fadeUp(0.1, 12)" class="mt-6 flex items-start gap-2 text-[13px] leading-relaxed text-muted">
            <AppIcon name="close" :size="13" class="mt-0.5 shrink-0 text-black/25 dark:text-white/30" />
            WireGuard-конфиги и транспорт xhttp пока не поддерживаются — их нет в sing-box.
          </motion.p>
        </div>
      </div>
    </div>
  </section>
</template>
