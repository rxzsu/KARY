<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'

const emit = defineEmits<{ (e: 'done'): void }>()
const store = useCore()

// 0 — тёмный экран, 1 — тонкая линия, 2 — линия уходит вглубь и становится аркой,
// 3 — название, 4 — форма.
const phase = ref(0)
const value = ref('')
const ageKey = ref('')
const showAge = ref(false)
const loading = ref(false)
const error = ref('')
let timers: number[] = []

onMounted(() => {
  timers.push(window.setTimeout(() => (phase.value = 1), 620))
  timers.push(window.setTimeout(() => (phase.value = 2), 950))
  timers.push(window.setTimeout(() => (phase.value = 3), 1650))
  timers.push(window.setTimeout(() => (phase.value = 4), 2150))
})

onBeforeUnmount(() => {
  for (const t of timers) window.clearTimeout(t)
})

function finish() {
  emit('done')
}

async function submit() {
  const input = value.value.trim()
  if (!input) {
    error.value = 'вставь ключ или ссылку на подписку'
    return
  }
  error.value = ''
  loading.value = true
  try {
    await store.importSubscription(input, '', ageKey.value.trim())
    finish()
  } catch (e: any) {
    error.value = String(e?.message ?? e)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="absolute inset-0 z-50 overflow-hidden bg-[#050507]">
    <div
      class="pointer-events-none absolute inset-0"
      style="background: radial-gradient(ellipse at 50% 76%, #15151d 0%, #050507 62%)"
    />

    <!-- тонкая линия, которая появляется первой -->
    <div class="pointer-events-none absolute bottom-[16%] left-1/2 -translate-x-1/2">
      <motion.div
        class="h-px w-[120px] bg-white"
        :initial="{ scaleX: 0, opacity: 0 }"
        :animate="{ scaleX: phase >= 2 ? 0 : 1, opacity: phase >= 2 ? 0 : 1 }"
        :transition="{ duration: phase >= 2 ? 0.45 : 0.55, ease: [0.16, 1, 0.3, 1] }"
      />
    </div>

    <!-- линия уходит вдаль, растёт и замыкается в полукруг -->
    <div
      v-if="phase >= 2"
      class="pointer-events-none absolute bottom-[14%] left-1/2 h-[58%] w-[860px] max-w-[110vw] -translate-x-1/2"
    >
      <motion.svg
        class="h-full w-full"
        viewBox="0 0 820 420"
        fill="none"
        preserveAspectRatio="xMidYMax meet"
        :initial="{ scale: 0.55, y: 56, opacity: 0 }"
        :animate="{ scale: 1, y: 0, opacity: 1 }"
        :transition="{ duration: 1.05, ease: [0.16, 1, 0.3, 1] }"
      >
        <defs>
          <filter id="kary-arc-glow" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="7" />
          </filter>
        </defs>
        <motion.path
          d="M 40 400 A 370 370 0 0 1 780 400"
          stroke="white"
          stroke-width="8"
          stroke-linecap="round"
          filter="url(#kary-arc-glow)"
          :initial="{ pathLength: 0, opacity: 0 }"
          :animate="{ pathLength: 1, opacity: 0.24 }"
          :transition="{ duration: 0.95, delay: 0.08, ease: [0.16, 1, 0.3, 1] }"
        />
        <motion.path
          d="M 40 400 A 370 370 0 0 1 780 400"
          stroke="white"
          stroke-width="1.6"
          stroke-linecap="round"
          :initial="{ pathLength: 0, opacity: 0 }"
          :animate="{ pathLength: 1, opacity: phase >= 3 ? 0.55 : 1 }"
          :transition="{ duration: 0.95, delay: 0.08, ease: [0.16, 1, 0.3, 1] }"
        />
      </motion.svg>
    </div>

    <div class="relative grid h-full place-items-center px-8">
      <div class="flex w-full max-w-[520px] flex-col items-center">
        <motion.div
          v-if="phase >= 3"
          class="text-center"
          :initial="{ opacity: 0, y: 72, filter: 'blur(12px)' }"
          :animate="{ opacity: 1, y: 0, filter: 'blur(0px)' }"
          :transition="{ duration: 0.9, ease: [0.16, 1, 0.3, 1] }"
        >
          <h1
            class="bg-gradient-to-b from-white via-white to-white/40 bg-clip-text text-[44px] font-semibold tracking-[0.44em] text-transparent"
          >
            KARY
          </h1>
          <p class="mt-1 text-[11px] uppercase tracking-[0.3em] text-white/30">sing-box client</p>
        </motion.div>

        <motion.div
          v-if="phase >= 4"
          class="mt-10 w-full"
          :initial="{ opacity: 0, y: 28 }"
          :animate="{ opacity: 1, y: 0 }"
          :transition="{ duration: 0.7, ease: [0.16, 1, 0.3, 1] }"
        >
          <p class="text-center text-[13px] text-white/85">Добро пожаловать</p>
          <p class="mt-1 text-center text-[12px] text-white/40">
            добавь сабку — ключ или ссылку на подписку
          </p>

          <form class="mt-5" @submit.prevent="submit">
            <input
              v-model="value"
              type="text"
              class="w-full rounded-xl border border-white/10 bg-[#0b0b10]/90 px-4 py-3 text-[13px] text-white/90 outline-none transition-colors placeholder:text-white/25 focus:border-white/40"
              placeholder="https://… · happ://crypt… · vless://…"
              autocomplete="off"
              spellcheck="false"
            />

            <button
              type="button"
              class="mt-2 text-[11.5px] text-white/35 transition-colors hover:text-white/80"
              @click="showAge = !showAge"
            >
              {{ showAge ? 'скрыть поле age' : 'использовать ключ age' }}
            </button>

            <motion.div
              v-if="showAge"
              :initial="{ opacity: 0, y: -6 }"
              :animate="{ opacity: 1, y: 0 }"
              :transition="{ duration: 0.25 }"
            >
              <input
                v-model="ageKey"
                type="text"
                class="mt-2 w-full rounded-xl border border-white/10 bg-[#0b0b10]/90 px-4 py-2.5 text-[12px] text-white/90 outline-none focus:border-white/40"
                placeholder="AGE-SECRET-KEY-1…"
                autocomplete="off"
                spellcheck="false"
              />
            </motion.div>

            <p v-if="error" class="mt-3 text-center text-[12px] text-red-400">{{ error }}</p>

            <div class="mt-5 flex items-center justify-center gap-3">
              <button
                type="button"
                class="rounded-xl border border-white/12 px-5 py-2.5 text-[12.5px] text-white/55 transition-colors hover:border-white/30 hover:text-white disabled:opacity-50"
                :disabled="loading"
                @click="finish"
              >
                Потом
              </button>
              <button
                type="submit"
                class="rounded-xl bg-white/90 px-6 py-2.5 text-[12.5px] font-medium text-[#050507] transition-colors hover:bg-white disabled:opacity-50"
                :disabled="loading"
              >
                {{ loading ? 'Импорт…' : 'Добавить' }}
              </button>
            </div>
          </form>
        </motion.div>
      </div>
    </div>
  </div>
</template>
