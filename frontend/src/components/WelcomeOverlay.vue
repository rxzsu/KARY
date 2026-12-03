<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'

const emit = defineEmits<{ (e: 'done'): void }>()
const store = useCore()

const phase = ref(0)
const value = ref('')
const ageKey = ref('')
const showAge = ref(false)
const loading = ref(false)
const error = ref('')
let timers: number[] = []

onMounted(() => {
  timers.push(window.setTimeout(() => (phase.value = 1), 620))
  timers.push(window.setTimeout(() => (phase.value = 2), 1080))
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
  <div class="absolute inset-0 z-50 grid place-items-center overflow-hidden bg-base">
    <div class="pointer-events-none absolute h-[520px] w-[520px] rounded-full glow-brand opacity-40" />

    <div class="relative flex w-full max-w-[520px] flex-col items-center px-8">
      <motion.div
        class="h-px w-[360px] max-w-full bg-gradient-to-r from-transparent via-white to-transparent"
        :initial="{ scaleX: 0, opacity: 0 }"
        :animate="{ scaleX: 1, opacity: phase >= 1 ? 0.28 : 1 }"
        :transition="{ duration: phase >= 1 ? 0.9 : 0.7, ease: [0.16, 1, 0.3, 1] }"
      />

      <motion.div
        v-if="phase >= 1"
        class="-mt-5 text-center"
        :initial="{ opacity: 0, y: 18, filter: 'blur(10px)' }"
        :animate="{ opacity: 1, y: 0, filter: 'blur(0px)' }"
        :transition="{ duration: 0.8, ease: [0.16, 1, 0.3, 1] }"
      >
        <h1 class="text-gradient text-[42px] font-semibold tracking-[0.42em]">KARY</h1>
        <p class="mt-1 text-[12px] uppercase tracking-[0.28em] text-muted/70">sing-box client</p>
      </motion.div>

      <motion.div
        v-if="phase >= 2"
        class="mt-10 w-full"
        :initial="{ opacity: 0, y: 16 }"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: 0.6, ease: [0.16, 1, 0.3, 1] }"
      >
        <p class="text-center text-[13px] text-white/80">Добро пожаловать</p>
        <p class="mt-1 text-center text-[12px] text-muted">
          вставь ключ или ссылку на подписку — или продолжи без неё
        </p>

        <form class="mt-5" @submit.prevent="submit">
          <input
            v-model="value"
            type="text"
            class="w-full rounded-xl border border-line bg-panel/80 px-4 py-3 text-[13px] text-white/90 outline-none transition-colors placeholder:text-muted/50 focus:border-brand/60"
            placeholder="https://… · happ://crypt… · vless://…"
            autocomplete="off"
            spellcheck="false"
          />

          <button
            type="button"
            class="mt-2 text-[11.5px] text-muted transition-colors hover:text-lilac"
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
              class="mt-2 w-full rounded-xl border border-line bg-panel/80 px-4 py-2.5 text-[12px] text-white/90 outline-none focus:border-brand/60"
              placeholder="AGE-SECRET-KEY-1…"
              autocomplete="off"
              spellcheck="false"
            />
          </motion.div>

          <p v-if="error" class="mt-3 text-center text-[12px] text-red-400">{{ error }}</p>

          <div class="mt-5 flex items-center justify-center gap-3">
            <button
              type="button"
              class="rounded-xl border border-line px-5 py-2.5 text-[12.5px] text-muted transition-colors hover:border-brand/50 hover:text-white disabled:opacity-50"
              :disabled="loading"
              @click="finish"
            >
              Потом
            </button>
            <button
              type="submit"
              class="brand-gradient rounded-xl px-6 py-2.5 text-[12.5px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-50"
              :disabled="loading"
            >
              {{ loading ? 'Импорт…' : 'Добавить' }}
            </button>
          </div>
        </form>
      </motion.div>
    </div>
  </div>
</template>
