<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { motion } from 'motion-v'
import AppIcon from './AppIcon.vue'
import ThemeToggle from './ThemeToggle.vue'

const links = [
  { href: '#features', label: 'Возможности' },
  { href: '#how', label: 'Как работает' },
  { href: '#formats', label: 'Форматы' },
  { href: '#stack', label: 'Стек' },
]

const scrolled = ref(false)
const open = ref(false)

const onScroll = () => {
  scrolled.value = window.scrollY > 8
}

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
})
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<template>
  <header class="fixed inset-x-0 top-0 z-50">
    <div
      class="transition-all duration-300"
      :class="scrolled ? 'border-b border-black/[0.06] dark:border-white/10 bg-white/72 dark:bg-black/70 backdrop-blur-xl' : 'border-b border-transparent'"
    >
      <nav class="mx-auto flex h-12 w-full max-w-[1024px] items-center justify-between px-5 sm:h-14 sm:px-6">
        <a href="#top" class="group flex items-center gap-2">
          <img src="/logo.png" alt="KARY" width="26" height="26" class="size-[26px] rounded-[7px]" />
          <span class="text-[14px] font-semibold tracking-[0.06em] text-brand">KARY</span>
        </a>

        <div class="hidden items-center gap-7 md:flex">
          <a
            v-for="link in links"
            :key="link.href"
            :href="link.href"
            class="text-[12.5px] text-muted transition-colors hover:text-brand"
          >
            {{ link.label }}
          </a>
        </div>

        <div class="flex items-center gap-3">
          <ThemeToggle class="hidden sm:flex" />
          <a
            href="https://github.com/rxzsu/KARY"
            target="_blank"
            rel="noreferrer"
            class="hidden size-7 place-items-center rounded-full text-muted transition-colors hover:text-brand sm:grid"
            aria-label="GitHub"
          >
            <AppIcon name="github" :size="16" />
          </a>
          <a
            href="#download"
            class="hidden rounded-full bg-accent px-3.5 py-1.5 text-[12.5px] font-medium text-white transition-all hover:bg-[#0077ed] active:scale-[0.98] sm:block"
          >
            Скачать
          </a>
          <button
            class="grid size-8 place-items-center rounded-full text-brand md:hidden"
            :aria-expanded="open"
            aria-label="Меню"
            @click="open = !open"
          >
            <AppIcon :name="open ? 'close' : 'menu'" :size="18" />
          </button>
        </div>
      </nav>
    </div>

    <motion.div
      v-if="open"
      class="overflow-hidden border-b border-black/[0.06] dark:border-white/10 bg-white/95 dark:bg-[#1c1c1e]/95 backdrop-blur-xl md:hidden"
      :initial="{ height: 0, opacity: 0 }"
      :animate="{ height: 'auto', opacity: 1 }"
      :exit="{ height: 0, opacity: 0 }"
      :transition="{ duration: 0.28, ease: [0.22, 1, 0.36, 1] }"
    >
      <div class="mx-auto flex max-w-[1024px] flex-col px-5 py-3">
        <a
          v-for="link in links"
          :key="link.href"
          :href="link.href"
          class="rounded-xl px-2 py-2.5 text-[15px] text-brand transition-colors hover:bg-black/[0.04]"
          @click="open = false"
        >
          {{ link.label }}
        </a>
        <a
          href="#download"
          class="mt-2 rounded-full bg-accent px-4 py-2.5 text-center text-[14px] font-medium text-white"
          @click="open = false"
        >
          Скачать для Windows
        </a>
        <div class="mt-4 flex items-center justify-between border-t border-line/70 pt-3">
          <span class="text-[13px] text-muted">Тема</span>
          <ThemeToggle />
        </div>
      </div>
    </motion.div>
  </header>
</template>
