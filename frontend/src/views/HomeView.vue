<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import ConnectOrb from '../components/ConnectOrb.vue'
import { useCore } from '../stores/core'
import { delayLabel, delayTone, fmtSpeed, fmtUptime } from '../lib/format'

const store = useCore()
const now = ref(Date.now())
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => (now.value = Date.now()), 1000)
})
onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

const status = computed<'off' | 'connecting' | 'on'>(() => {
  if (store.connecting) return 'connecting'
  return store.running ? 'on' : 'off'
})

const node = computed(() => store.currentNode)
const uptime = computed(() => fmtUptime(store.state.startedAt, now.value))
</script>

<template>
  <section class="h-full overflow-y-auto">
    <div class="mx-auto flex min-h-full w-full max-w-[620px] flex-col items-center px-8 py-6">
      <div class="flex w-full items-center justify-between">
        <div>
          <h1 class="text-[15px] font-semibold text-white/90">
            {{ store.running ? 'Соединение защищено' : 'Соединение не защищено' }}
          </h1>
          <p class="mt-0.5 text-[12px] text-muted">
            {{ store.running ? 'трафик идёт через выбранный узел' : 'трафик идёт напрямую' }}
          </p>
        </div>
        <button
          class="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition-colors hover:border-brand/50 hover:text-white"
          @click="store.tab = 'servers'"
        >
          {{ store.nodes.length }} узлов
        </button>
      </div>

      <div
        v-if="store.configStale"
        class="mt-4 flex w-full items-center justify-between gap-3 rounded-xl border border-amber-400/30 bg-amber-400/10 px-4 py-2.5"
      >
        <div class="text-[12px] text-amber-100/90">
          подписка обновилась — переподключитесь, чтобы применить новые узлы
        </div>
        <button
          class="shrink-0 rounded-lg border border-amber-300/40 px-2.5 py-1 text-[11px] text-amber-100 transition-colors hover:bg-amber-300/10 disabled:opacity-50"
          :disabled="store.busy"
          @click="store.reconnect()"
        >
          переподключить
        </button>
      </div>

      <div class="mt-8">
        <ConnectOrb :status="status" @toggle="store.toggle()" />
      </div>

      <div class="mt-2 w-full">
        <button
          class="group flex w-full items-center justify-between rounded-xl border border-line/80 bg-panel/70 px-4 py-3 text-left transition-colors hover:border-brand/40"
          @click="store.tab = 'servers'"
        >
          <div class="min-w-0">
            <div class="text-[10px] uppercase tracking-[0.16em] text-muted/70">активный узел</div>
            <div class="mt-1 truncate text-[13.5px] text-white/90">
              {{ node?.name || 'узел не выбран' }}
            </div>
            <div class="mt-0.5 truncate text-[11px] text-muted">
              {{ node ? `${node.type} · ${node.host}:${node.port}` : 'добавь подписку, чтобы начать' }}
            </div>
          </div>
          <div class="ml-4 shrink-0 text-right">
            <div class="text-[13px]" :class="delayTone(node?.delay ?? -1)">
              {{ delayLabel(node?.delay ?? -1) }}
            </div>
            <div class="mt-0.5 text-[11px] text-muted/60 group-hover:text-lilac">сменить →</div>
          </div>
        </button>
      </div>

      <div class="mt-3 grid w-full grid-cols-3 gap-3">
        <div class="rounded-xl border border-line/80 bg-panel/50 px-3.5 py-3">
          <div class="flex items-center gap-1.5 text-[10px] uppercase tracking-[0.14em] text-muted/70">
            <svg width="11" height="11" viewBox="0 0 12 12" fill="none">
              <path d="M6 1.5v9M2.5 7 6 10.5 9.5 7" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
            </svg>
            приём
          </div>
          <div class="mt-1.5 text-[15px] tabular-nums text-white/90">{{ fmtSpeed(store.traffic.down) }}</div>
        </div>
        <div class="rounded-xl border border-line/80 bg-panel/50 px-3.5 py-3">
          <div class="flex items-center gap-1.5 text-[10px] uppercase tracking-[0.14em] text-muted/70">
            <svg width="11" height="11" viewBox="0 0 12 12" fill="none">
              <path d="M6 10.5v-9M2.5 5 6 1.5 9.5 5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
            </svg>
            отдача
          </div>
          <div class="mt-1.5 text-[15px] tabular-nums text-white/90">{{ fmtSpeed(store.traffic.up) }}</div>
        </div>
        <div class="rounded-xl border border-line/80 bg-panel/50 px-3.5 py-3">
          <div class="flex items-center gap-1.5 text-[10px] uppercase tracking-[0.14em] text-muted/70">
            <svg width="11" height="11" viewBox="0 0 12 12" fill="none">
              <circle cx="6" cy="6" r="4.5" stroke="currentColor" stroke-width="1.2" />
              <path d="M6 3.5V6l1.8 1.2" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
            </svg>
            сессия
          </div>
          <div class="mt-1.5 text-[15px] tabular-nums text-white/90">{{ store.running ? uptime : '—' }}</div>
        </div>
      </div>

      <div
        v-if="store.error || store.state.lastError"
        class="mt-3 w-full rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-[12px] text-rose-300"
      >
        {{ store.error || store.state.lastError }}
      </div>

      <p v-if="!store.nodes.length" class="mt-4 text-center text-[12px] text-muted">
        Профилей пока нет —
        <button class="text-lilac underline-offset-2 hover:underline" @click="store.tab = 'servers'">
          добавь подписку
        </button>
      </p>
    </div>
  </section>
</template>
