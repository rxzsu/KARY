<script setup lang="ts">
import { computed } from 'vue'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import { fmtSpeed } from '../lib/format'

const store = useCore()
const node = computed(() => store.currentNode)
const isBeta = computed(() => /-beta\./i.test(store.info.version ?? ''))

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

const countryCode = computed(() => (node.value ? detectCountryCode(node.value.name, (node.value as any).country) : ''))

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
  <header
    class="drag grid h-11 shrink-0 grid-cols-[1fr_auto_1fr] items-center border-b border-white/[0.05] bg-black/30 pl-4 pr-2 backdrop-blur-xl"
  >
    <div class="flex items-center gap-2">
      <span class="text-[12px] font-semibold tracking-[0.22em] text-white/80">KARY</span>
      <span
        v-if="isBeta"
        class="rounded-full border border-emerald-400/25 bg-emerald-400/10 px-1.5 py-0.5 text-[9px] font-semibold tracking-[0.14em] text-emerald-300"
      >
        BETA
      </span>
    </div>

    <div
      class="flex items-center justify-center gap-2 rounded-full border px-3.5 py-1 text-[11.5px] transition-all duration-300"
      :class="
        store.running
          ? 'border-emerald-400/20 bg-emerald-400/[0.07] text-white/90'
          : store.connecting
            ? 'border-amber-400/20 bg-amber-400/[0.07] text-amber-200/90'
            : 'border-white/[0.06] bg-white/[0.03] text-white/45'
      "
    >
      <span
        class="h-1.5 w-1.5 rounded-full transition-colors"
        :class="
          store.running
            ? 'bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.9)]'
            : store.connecting
              ? 'animate-pulse bg-amber-400'
              : 'bg-white/30'
        "
      />
      <template v-if="store.running && node">
        <img
          v-if="countryCode && countryCode !== 'auto'"
          :src="`https://flagcdn.com/w40/${countryCode}.png`"
          class="h-3 w-4 rounded-[2px] object-cover"
          alt=""
        />
        <span class="max-w-[200px] truncate font-medium">{{ cleanNodeName(node.name) }}</span>
        <span class="text-white/25">·</span>
        <span class="tabular-nums text-[10.5px] text-emerald-300/85">↓ {{ fmtSpeed(store.traffic.down) }}</span>
      </template>
      <span v-else-if="store.connecting" class="font-medium">Подключение…</span>
      <span v-else>Отключено</span>
    </div>

    <div class="no-drag flex items-center gap-1 justify-self-end">
      <button
        class="grid h-7 w-7 place-items-center rounded-full text-white/45 transition-colors hover:bg-white/[0.08] hover:text-white"
        title="Свернуть"
        @click="minimise"
      >
        <svg width="10" height="10" viewBox="0 0 11 11" fill="none">
          <path d="M2 5.5h7" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
        </svg>
      </button>
      <button
        class="grid h-7 w-7 place-items-center rounded-full text-white/45 transition-colors hover:bg-white/[0.08] hover:text-white"
        title="Развернуть"
        @click="maximise"
      >
        <svg width="10" height="10" viewBox="0 0 11 11" fill="none">
          <rect x="2.2" y="2.2" width="6.6" height="6.6" rx="1.4" stroke="currentColor" stroke-width="1.3" />
        </svg>
      </button>
      <button
        class="grid h-7 w-7 place-items-center rounded-full text-white/45 transition-colors hover:bg-rose-500/20 hover:text-rose-400"
        title="Закрыть"
        @click="close"
      >
        <svg width="10" height="10" viewBox="0 0 11 11" fill="none">
          <path d="M2.5 2.5l6 6M8.5 2.5l-6 6" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </header>
</template>
