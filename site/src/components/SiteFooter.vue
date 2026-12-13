<script setup lang="ts">
import AppIcon from './AppIcon.vue'

const year = new Date().getFullYear()

type FooterLink = { label: string; href: string; external?: boolean }

const columns: { title: string; links: FooterLink[] }[] = [
  {
    title: 'Продукт',
    links: [
      { label: 'Возможности', href: '#features' },
      { label: 'Как работает', href: '#how' },
      { label: 'Форматы подписок', href: '#formats' },
      { label: 'Скачать', href: '#download' },
    ],
  },
  {
    title: 'Ресурсы',
    links: [
      { label: 'GitHub', href: 'https://github.com/rxzsu/KARY', external: true },
      { label: 'Релизы', href: 'https://github.com/rxzsu/KARY/releases', external: true },
      { label: 'sing-box', href: 'https://sing-box.sagernet.org', external: true },
    ],
  },
]
</script>

<template>
  <footer class="border-t border-line/70 bg-panel-2/50 dark:bg-[#0b0b0d] py-12">
    <div class="mx-auto w-full max-w-[1024px] px-5 sm:px-6">
      <div class="grid gap-10 sm:grid-cols-[1.4fr_1fr_1fr]">
        <div>
          <div class="flex items-center gap-2">
            <img src="/logo.png" alt="KARY" width="24" height="24" class="size-6 rounded-[6px]" />
            <span class="text-[13.5px] font-semibold tracking-[0.06em] text-brand">KARY</span>
          </div>
          <p class="mt-4 max-w-[300px] text-[13px] leading-relaxed text-muted">
            Клиент для прокси и VPN на ядре sing-box. Не ведёт логи трафика и не отправляет
            статистику.
          </p>
        </div>

        <div v-for="column in columns" :key="column.title">
          <p class="text-[12px] font-medium text-muted">{{ column.title }}</p>
          <ul class="mt-3.5 space-y-2.5">
            <li v-for="link in column.links" :key="link.label">
              <a
                :href="link.href"
                :target="link.external ? '_blank' : undefined"
                :rel="link.external ? 'noreferrer' : undefined"
                class="text-[13px] text-brand/80 transition-colors hover:text-accent"
              >
                {{ link.label }}
              </a>
            </li>
          </ul>
        </div>
      </div>

      <div class="mt-10 flex flex-wrap items-center justify-between gap-3 border-t border-line/70 pt-6">
        <p class="text-[12px] text-muted">© {{ year }} KARY</p>
        <p class="flex items-center gap-1.5 text-[12px] text-muted">
          <AppIcon name="shield" :size="12" />
          без телеметрии
        </p>
      </div>
    </div>
  </footer>
</template>
