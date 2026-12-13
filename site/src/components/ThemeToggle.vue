<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { motion } from 'motion-v'

type Theme = 'dark' | 'white'

const options: { id: Theme; label: string }[] = [
  { id: 'dark', label: 'Тёмная' },
  { id: 'white', label: 'Белая' },
]

const theme = ref<Theme>('white')
const box = ref<HTMLElement | null>(null)

function apply(next: Theme) {
  document.documentElement.dataset.theme = next
  localStorage.setItem('kary-theme', next)
}

function set(next: Theme) {
  if (theme.value === next) return
  theme.value = next

  const doc = document as Document & { startViewTransition?: (cb: () => void) => void }
  if (!doc.startViewTransition) {
    apply(next)
    return
  }

  const rect = box.value?.getBoundingClientRect()
  if (rect) {
    document.documentElement.style.setProperty('--tx', `${rect.left + rect.width / 2}px`)
    document.documentElement.style.setProperty('--ty', `${rect.top + rect.height / 2}px`)
  }
  doc.startViewTransition(() => apply(next))
}

onMounted(() => {
  const saved = localStorage.getItem('kary-theme')
  if (saved === 'dark' || saved === 'white') {
    theme.value = saved
    apply(saved)
  }
})
</script>

<template>
  <div
    ref="box"
    class="relative flex items-center gap-0.5 rounded-full bg-black/[0.05] p-0.5 dark:bg-white/[0.08]"
    role="group"
    aria-label="Тема сайта"
  >
    <button
      v-for="option in options"
      :key="option.id"
      class="relative z-10 rounded-full px-2.5 py-1 text-[11.5px] font-medium transition-colors"
      :class="theme === option.id ? 'text-brand' : 'text-muted hover:text-brand'"
      :aria-pressed="theme === option.id"
      @click="set(option.id)"
    >
      <motion.span
        v-if="theme === option.id"
        layout-id="theme-pill"
        class="absolute inset-0 -z-10 rounded-full bg-white shadow-[0_1px_3px_rgba(0,0,0,0.12)] dark:bg-[#3a3a3c]"
        :transition="{ type: 'spring', stiffness: 420, damping: 28 }"
      />
      {{ option.label }}
    </button>
  </div>
</template>
