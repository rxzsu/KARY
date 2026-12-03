<script setup lang="ts">
import { ref } from 'vue'
import { useCore } from '../stores/core'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const store = useCore()
const mode = ref<'link' | 'paste'>('link')
const link = ref('')
const name = ref('')
const text = ref('')
const ageKey = ref('')
const showAdvanced = ref(false)
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  loading.value = true
  try {
    if (mode.value === 'link') {
      if (!link.value.trim()) throw new Error('вставь ссылку на подписку')
      await store.importSubscription(link.value.trim(), name.value.trim(), ageKey.value.trim())
    } else {
      if (!text.value.trim()) throw new Error('вставь ссылки vless:// vmess:// trojan:// ss://')
      await store.importLinks(text.value.trim(), name.value.trim(), ageKey.value.trim())
    }
    link.value = ''
    text.value = ''
    name.value = ''
    ageKey.value = ''
    emit('close')
  } catch (e: any) {
    error.value = String(e?.message ?? e)
  } finally {
    loading.value = false
  }
}

function close() {
  if (!loading.value) emit('close')
}
</script>

<template>
  <Transition name="fade">
    <div
      v-if="props.open"
      class="absolute inset-0 z-40 grid place-items-center bg-black/60 backdrop-blur-sm"
      @click.self="close"
    >
      <div class="w-[460px] rounded-2xl border border-line bg-panel p-5 shadow-2xl">
        <div class="flex items-start justify-between">
          <div>
            <h2 class="text-[15px] font-semibold text-white/90">Добавить подписку</h2>
            <p class="mt-0.5 text-[12px] text-muted">
              ссылка подписки, happ://crypt… или отдельные конфиги
            </p>
          </div>
          <button class="text-muted transition-colors hover:text-white" @click="close">
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
              <path d="M4 4l8 8M12 4l-8 8" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
            </svg>
          </button>
        </div>

        <div class="mt-4 flex gap-1 rounded-lg bg-white/[0.04] p-1">
          <button
            class="flex-1 rounded-md py-1.5 text-[12px] transition-colors"
            :class="mode === 'link' ? 'bg-white/10 text-white' : 'text-muted hover:text-white/80'"
            @click="mode = 'link'"
          >
            Ссылка на подписку
          </button>
          <button
            class="flex-1 rounded-md py-1.5 text-[12px] transition-colors"
            :class="mode === 'paste' ? 'bg-white/10 text-white' : 'text-muted hover:text-white/80'"
            @click="mode = 'paste'"
          >
            Вставить конфиги
          </button>
        </div>

        <div class="mt-4 space-y-3">
          <div v-if="mode === 'link'">
            <label class="text-[11px] uppercase tracking-[0.12em] text-muted/70">URL</label>
            <input
              v-model="link"
              placeholder="https://provider.example/sub/xxxxx"
              class="mt-1.5 w-full rounded-lg border border-line bg-base/60 px-3 py-2.5 text-[13px] text-white/90 outline-none placeholder:text-muted/40 focus:border-brand/60"
              @keydown.enter="submit"
            />
          </div>
          <div v-else>
            <label class="text-[11px] uppercase tracking-[0.12em] text-muted/70">Конфиги</label>
            <textarea
              v-model="text"
              rows="6"
              placeholder="vless://uuid@host:443?security=reality&amp;pbk=...#Имя"
              class="mt-1.5 w-full resize-none rounded-lg border border-line bg-base/60 px-3 py-2.5 font-mono text-[12px] text-white/90 outline-none placeholder:text-muted/40 focus:border-brand/60"
            />
          </div>

          <div>
            <label class="text-[11px] uppercase tracking-[0.12em] text-muted/70">Название (необязательно)</label>
            <input
              v-model="name"
              placeholder="например, основной"
              class="mt-1.5 w-full rounded-lg border border-line bg-base/60 px-3 py-2.5 text-[13px] text-white/90 outline-none placeholder:text-muted/40 focus:border-brand/60"
            />
          </div>

          <button
            class="flex items-center gap-1.5 text-[11.5px] text-muted transition-colors hover:text-lilac"
            @click="showAdvanced = !showAdvanced"
          >
            <svg
              width="10"
              height="10"
              viewBox="0 0 10 10"
              fill="none"
              class="transition-transform"
              :class="{ 'rotate-90': showAdvanced }"
            >
              <path d="M3 1.5 7 5 3 8.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
            </svg>
            зашифрованная подписка (age)
          </button>

          <div v-if="showAdvanced">
            <label class="text-[11px] uppercase tracking-[0.12em] text-muted/70">age secret key</label>
            <input
              v-model="ageKey"
              placeholder="AGE-SECRET-KEY-1…"
              class="mt-1.5 w-full rounded-lg border border-line bg-base/60 px-3 py-2.5 font-mono text-[12px] text-white/90 outline-none placeholder:text-muted/40 focus:border-brand/60"
            />
            <p class="mt-1.5 text-[11px] leading-relaxed text-muted/60">
              нужен, если сервер отдаёт файл <span class="text-white/50">-----BEGIN AGE ENCRYPTED FILE-----</span>
            </p>
          </div>

          <p v-if="error" class="rounded-lg bg-rose-500/10 px-3 py-2 text-[12px] text-rose-300">{{ error }}</p>
        </div>

        <div class="mt-5 flex justify-end gap-2">
          <button
            class="rounded-lg px-3.5 py-2 text-[12.5px] text-muted transition-colors hover:text-white"
            @click="close"
          >
            Отмена
          </button>
          <button
            class="brand-gradient rounded-lg px-4 py-2 text-[12.5px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-50"
            :disabled="loading"
            @click="submit"
          >
            {{ loading ? 'Загружаю…' : 'Добавить' }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>
