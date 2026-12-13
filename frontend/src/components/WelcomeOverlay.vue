<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'

const emit = defineEmits<{ (e: 'done'): void }>()
const store = useCore()

// 0 — старт, 1 — орбита и заголовок, 2 — форма
const phase = ref(0)
const letters = ['K', 'A', 'R', 'Y']
const value = ref('')
const ageKey = ref('')
const showAge = ref(false)
const loading = ref(false)
const error = ref('')
let timers: number[] = []

onMounted(() => {
  timers.push(window.setTimeout(() => (phase.value = 1), 150))
  timers.push(window.setTimeout(() => (phase.value = 2), 1800))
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
    <!-- iOS ambient glow -->
    <motion.div
      v-if="phase >= 1"
      class="pointer-events-none absolute inset-0"
      style="
        background: radial-gradient(ellipse 60% 36% at 50% 44%, rgba(255, 255, 255, 0.08), transparent 72%);
      "
      :initial="{ opacity: 0, scale: 1.15 }"
      :animate="{ opacity: [0, 1, 0.75, 1], scale: 1 }"
      :transition="{
        opacity: { duration: 8, repeat: Infinity, repeatType: 'reverse', ease: 'easeInOut' },
        scale: { duration: 2.8, ease: [0.16, 1, 0.3, 1] },
      }"
    />

    <motion.p
      v-if="phase >= 1"
      class="absolute left-10 top-8 whitespace-nowrap text-left text-[10px] uppercase tracking-[0.34em] text-white/40"
      :initial="{ opacity: 0, y: -6 }"
      :animate="{ opacity: 1, y: 0 }"
      :transition="{ duration: 0.9, delay: 0.15, ease: [0.16, 1, 0.3, 1] }"
    >
      KARY · sing-box client
    </motion.p>

    <!-- плавная линия, которая появляется и мягко отдаляется -->
    <motion.div
      v-if="phase >= 1"
      class="pointer-events-none absolute inset-x-0 top-[44%] flex justify-center"
      :initial="{ opacity: 0, scale: 1.35, y: 18 }"
      :animate="{ opacity: [0, 1, 0.55], scale: 0.82, y: -12 }"
      :transition="{
        duration: 3.4,
        ease: [0.16, 1, 0.3, 1],
      }"
    >
      <motion.div
        class="relative h-[1.5px] w-[72%] max-w-[680px] origin-center rounded-full bg-gradient-to-r from-transparent via-white/80 to-transparent"
        :initial="{ scaleX: 0 }"
        :animate="{ scaleX: 1 }"
        :transition="{ duration: 1.8, ease: [0.16, 1, 0.3, 1] }"
      >
        <div
          class="absolute inset-0 -top-[3px] h-[7px] rounded-full bg-gradient-to-r from-transparent via-white/35 to-transparent blur-[6px]"
        />
      </motion.div>
    </motion.div>

    <div class="relative grid h-full place-items-center px-8">
      <div class="flex w-full max-w-[520px] flex-col items-center">
        <motion.div
          v-if="phase >= 1"
          class="text-center"
          :initial="{ opacity: 0, scale: 1.08, filter: 'blur(12px)' }"
          :animate="{ opacity: 1, scale: 1, filter: 'blur(0px)' }"
          :transition="{ duration: 1.6, delay: 0.35, ease: [0.16, 1, 0.3, 1] }"
        >
          <h1
            class="pl-[0.45em] bg-gradient-to-b from-white via-white to-white/50 bg-clip-text text-[48px] font-light tracking-[0.45em] text-transparent drop-shadow-[0_0_24px_rgba(255,255,255,0.14)]"
          >
            KARY
          </h1>
        </motion.div>

        <motion.div
          class="mt-10 w-full rounded-[22px] border border-white/[0.1] bg-white/[0.03] p-6 shadow-[0_24px_60px_rgba(0,0,0,0.45)] backdrop-blur-2xl"
          :class="phase >= 2 ? 'pointer-events-auto' : 'pointer-events-none'"
          :initial="{ opacity: 0, y: 28, scale: 0.96 }"
          :animate="phase >= 2 ? { opacity: 1, y: 0, scale: 1 } : { opacity: 0, y: 28, scale: 0.96 }"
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
  0%,
  100% {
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
