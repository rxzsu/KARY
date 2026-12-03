<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'

const emit = defineEmits<{ (e: 'done'): void }>()
const store = useCore()

// 0 — тёмный экран, 1 — тонкая линия, 2 — линия уходит вглубь и становится куполом,
// 3 — название, 4 — форма.
const phase = ref(0)
const value = ref('')
const ageKey = ref('')
const showAge = ref(false)
const loading = ref(false)
const error = ref('')
let timers: number[] = []

onMounted(() => {
  timers.push(window.setTimeout(() => (phase.value = 1), 900))
  timers.push(window.setTimeout(() => (phase.value = 2), 1500))
  timers.push(window.setTimeout(() => (phase.value = 3), 2600))
  timers.push(window.setTimeout(() => (phase.value = 4), 3400))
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
  <div class="absolute inset-0 z-50 overflow-hidden bg-[#040406]">
    <motion.div
      v-if="phase >= 2"
      class="pointer-events-none absolute inset-0"
      style="background: radial-gradient(ellipse 60% 38% at 50% 58%, rgba(226, 226, 240, 0.1), transparent 72%)"
      :initial="{ opacity: 0, scale: 0.9 }"
      :animate="{ opacity: 1, scale: 1 }"
      :transition="{ duration: 1.8, ease: [0.16, 1, 0.3, 1] }"
    />

    <p
      class="absolute left-10 top-8 whitespace-nowrap text-left text-[10px] uppercase tracking-[0.34em] text-white/40"
    >
      KARY · sing-box client
    </p>

    <!-- тонкая линия перед появлением купола -->
    <div class="pointer-events-none absolute left-1/2 top-[48%] -translate-x-1/2">
      <motion.div
        class="h-px w-[180px] bg-white/80"
        :initial="{ scaleX: 0, opacity: 0 }"
        :animate="{ scaleX: phase >= 2 ? 0 : 1, opacity: phase >= 2 ? 0 : 1 }"
        :transition="{ duration: phase >= 2 ? 0.7 : 0.9, ease: [0.16, 1, 0.3, 1] }"
      />
    </div>

    <!-- купол: серебристый градиент и светящийся край -->
    <motion.svg
      v-if="phase >= 2"
      class="pointer-events-none absolute inset-0 h-full w-full"
      viewBox="0 0 1000 700"
      preserveAspectRatio="none"
      :initial="{ scale: 0.52, y: 90, opacity: 0 }"
      :animate="{ scale: 1, y: 0, opacity: 1 }"
      :transition="{ duration: 1.8, ease: [0.16, 1, 0.3, 1] }"
    >
      <defs>
        <linearGradient id="kary-dome-fill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#d6d6df" stop-opacity="0" />
          <stop offset="18%" stop-color="#d6d6df" stop-opacity="0.14" />
          <stop offset="42%" stop-color="#54545f" stop-opacity="0.05" />
          <stop offset="100%" stop-color="#040406" stop-opacity="1" />
        </linearGradient>
        <filter id="kary-dome-glow" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="6" />
        </filter>
      </defs>

      <motion.path
        d="M -100 420 A 700 300 0 0 1 1100 420 L 1100 700 L -100 700 Z"
        fill="url(#kary-dome-fill)"
        :initial="{ opacity: 0 }"
        :animate="{ opacity: phase >= 3 ? 0.75 : 0.3 }"
        :transition="{ duration: 1.6, delay: 0.15, ease: [0.16, 1, 0.3, 1] }"
      />
      <motion.path
        d="M -100 420 A 700 300 0 0 1 1100 420"
        fill="none"
        stroke="white"
        stroke-width="9"
        stroke-linecap="round"
        filter="url(#kary-dome-glow)"
        :initial="{ pathLength: 0, opacity: 0 }"
        :animate="{ pathLength: 1, opacity: phase >= 3 ? 0.28 : 0.75 }"
        :transition="{ duration: 1.7, delay: 0.12, ease: [0.16, 1, 0.3, 1] }"
      />
      <motion.path
        d="M -100 420 A 700 300 0 0 1 1100 420"
        fill="none"
        stroke="white"
        stroke-width="1.4"
        stroke-linecap="round"
        :initial="{ pathLength: 0, opacity: 0 }"
        :animate="{ pathLength: 1, opacity: phase >= 3 ? 0.5 : 0.9 }"
        :transition="{ duration: 1.7, delay: 0.12, ease: [0.16, 1, 0.3, 1] }"
      />
    </motion.svg>

    <!-- вертикальный блик в центре купола -->
    <div v-if="phase >= 2 && phase < 4" class="pointer-events-none absolute left-1/2 top-[22%] -translate-x-1/2">
      <motion.div
        class="h-[170px] w-px bg-gradient-to-b from-transparent via-white/80 to-transparent blur-[2px]"
        :initial="{ opacity: 0, scaleY: 0 }"
        :animate="{ opacity: phase >= 3 ? 0 : 0.6, scaleY: 1 }"
        :transition="{ duration: 1.2, ease: [0.16, 1, 0.3, 1] }"
      />
    </div>

    <div class="relative grid h-full place-items-center px-8">
      <div class="flex w-full max-w-[520px] flex-col items-center">
        <motion.div
          v-if="phase >= 3"
          class="text-center"
          :initial="{ opacity: 0, y: 90, filter: 'blur(16px)' }"
          :animate="{ opacity: 1, y: 0, filter: 'blur(0px)' }"
          :transition="{ duration: 1.4, ease: [0.16, 1, 0.3, 1] }"
        >
          <h1
            class="kary-float bg-gradient-to-b from-white via-white to-white/50 bg-clip-text text-[46px] font-light tracking-[0.5em] text-transparent drop-shadow-[0_0_28px_rgba(255,255,255,0.12)]"
          >
            KARY
          </h1>
        </motion.div>

        <motion.div
          v-if="phase >= 4"
          class="mt-12 w-full"
          :initial="{ opacity: 0, y: 36 }"
          :animate="{ opacity: 1, y: 0 }"
          :transition="{ duration: 1.1, ease: [0.16, 1, 0.3, 1] }"
        >
          <p class="text-center text-[13px] text-white/85">Добавь сабку</p>
          <p class="mt-1 text-center text-[12px] text-white/40">ключ или ссылка на подписку</p>

          <form class="mt-5" @submit.prevent="submit">
            <input
              v-model="value"
              type="text"
              class="w-full rounded-xl border border-white/10 bg-[#08080c]/80 px-4 py-3 text-[13px] text-white/90 outline-none transition-colors placeholder:text-white/25 focus:border-white/40"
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
                class="mt-2 w-full rounded-xl border border-white/10 bg-[#08080c]/80 px-4 py-2.5 text-[12px] text-white/90 outline-none focus:border-white/40"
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
                class="rounded-xl bg-white/90 px-6 py-2.5 text-[12.5px] font-medium text-[#040406] transition-colors hover:bg-white disabled:opacity-50"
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

<style scoped>
@keyframes kary-float {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-5px);
  }
}

.kary-float {
  animation: kary-float 6s ease-in-out infinite;
}
</style>
