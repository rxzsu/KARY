<script setup lang="ts">
import { computed } from 'vue'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()
const node = computed(() => store.currentNode)

function cleanNodeName(name: string): string {
  return name.replace(/[\u{1F1E6}-\u{1F1FF}]{2}\s*/gu, '').trim()
}

function detectCountryCode(name: string, country?: string): string {
  const lower = name.toLowerCase()
  if (lower.includes('авто') || lower.includes('auto') || lower.includes('🚀')) return 'auto'
  const flagMatch = /([\u{1F1E6}-\u{1F1FF}]{2})/u.exec(name)
  if (flagMatch) {
    const cps = [...flagMatch[1]].map((c) => (c.codePointAt(0) ?? 0) - 0x1f1e6 + 65)
    return String.fromCharCode(cps[0], cps[1]).toLowerCase()
  }
  const prefixMatch = /^([A-Za-z]{2})\s/.exec(name.trim())
  if (prefixMatch) return prefixMatch[1].toLowerCase()
  if (country && /^[a-zA-Z]{2}$/.test(country.trim())) return country.trim().toLowerCase()
  return ''
}

const countryCode = computed(() =>
  node.value ? detectCountryCode(node.value.name, (node.value as any).country) : '',
)

function minimise() {
  CoreService.WindowMinimise()
}
function maximise() {
  CoreService.WindowToggleMaximise()
}
function close() {
  CoreService.WindowClose()
}
</script>

<template>
  <header class="drag grid h-11 shrink-0 grid-cols-[1fr_auto_1fr] items-center border-b border-white/[0.06] bg-panel/60 pl-4 pr-1 backdrop-blur-xl">
    <div class="flex items-center">
      <span class="text-[12.5px] font-semibold tracking-[0.2em] text-white/85">KARY</span>
    </div>

    <div class="flex items-center justify-center gap-2 text-[12px]">
      <span
        class="h-1.5 w-1.5 rounded-full transition-colors"
        :class="
          store.running
            ? 'bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.8)]'
            : store.connecting
              ? 'animate-pulse bg-amber-400'
              : 'bg-white/30'
        "
      />
      <template v-if="store.running && node">
        <span v-if="countryCode === 'auto'" class="text-[12px]">🚀</span>
        <img
          v-else-if="countryCode"
          :src="`https://flagcdn.com/w40/${countryCode}.png`"
          class="h-3.5 w-5 rounded-[3px] object-cover"
          alt=""
        />
        <span class="max-w-[260px] truncate font-medium text-white/90">{{ cleanNodeName(node.name) }}</span>
      </template>
      <span v-else-if="store.connecting" class="font-medium text-amber-200/90">Подключение…</span>
      <span v-else class="text-white/45">Отключено</span>
    </div>

    <div class="no-drag flex items-center justify-self-end">
      <button
        class="grid h-9 w-11 place-items-center text-muted transition-colors hover:bg-white/5 hover:text-white"
        title="Свернуть"
        @click="minimise"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <path d="M2 5.5h7" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
        </svg>
      </button>
      <button
        class="grid h-9 w-11 place-items-center text-muted transition-colors hover:bg-white/5 hover:text-white"
        title="Развернуть"
        @click="maximise"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <rect x="2.2" y="2.2" width="6.6" height="6.6" rx="1.2" stroke="currentColor" stroke-width="1.2" />
        </svg>
      </button>
      <button
        class="grid h-9 w-11 place-items-center text-muted transition-colors hover:bg-rose-500/80 hover:text-white"
        title="Закрыть"
        @click="close"
      >
        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
          <path d="M2.5 2.5l6 6M8.5 2.5l-6 6" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </header>
</template>
