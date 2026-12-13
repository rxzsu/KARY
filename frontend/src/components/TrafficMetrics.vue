<script setup lang="ts">
import { useCore } from '../stores/core'
import { fmtSpeed } from '../lib/format'
import Uptime from './Uptime.vue'

const store = useCore()
</script>

<template>
  <div class="mx-auto grid w-full max-w-[540px] grid-cols-3 gap-3">
    <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
      <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Приём</div>
      <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">{{ fmtSpeed(store.traffic.down) }}</div>
    </div>
    <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
      <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Отдача</div>
      <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">{{ fmtSpeed(store.traffic.up) }}</div>
    </div>
    <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
      <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Сессия</div>
      <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">
        <Uptime :started-at="store.state.startedAt" :running="store.running" />
      </div>
    </div>
  </div>
</template>
