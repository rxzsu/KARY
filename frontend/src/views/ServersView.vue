<script setup lang="ts">
import { computed, ref } from 'vue'
import ImportDialog from '../components/ImportDialog.vue'
import { useCore } from '../stores/core'
import { delayLabel, delayTone, fmtDate, trafficPercent, trafficSummary, typeBadge } from '../lib/format'

const store = useCore()
const showImport = ref(false)
const query = ref('')

const limit = computed(() => {
  const p = store.activeProfile
  if (!p) return ''
  return trafficSummary(p.used ?? 0, p.total ?? 0)
})

const limitPercent = computed(() => {
  const p = store.activeProfile
  if (!p) return 0
  return trafficPercent(p.used ?? 0, p.total ?? 0)
})

const expire = computed(() => {
  const p = store.activeProfile
  return p?.expire ? fmtDate(p.expire) : ''
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return store.nodes
  return store.nodes.filter(
    (n) => n.name.toLowerCase().includes(q) || n.host.toLowerCase().includes(q) || n.type.includes(q),
  )
})

async function pick(tag: string) {
  await store.selectNode(tag)
  if (!store.running) await store.toggle()
}
</script>

<template>
  <section class="relative h-full overflow-y-auto">
    <div class="mx-auto w-full max-w-[760px] px-8 py-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-[15px] font-semibold text-white/90">Серверы</h1>
          <p class="mt-0.5 text-[12px] text-muted">
            {{ store.activeProfile?.name || 'профиль не выбран' }} · {{ store.nodes.length }} узлов
            <span v-if="store.activeProfile?.rules?.length"> · {{ store.activeProfile.rules.length }} правил</span>
          </p>
          <div v-if="limit" class="mt-2 flex items-center gap-2.5">
            <div class="h-1 w-40 overflow-hidden rounded-full bg-white/10">
              <div
                class="h-full rounded-full transition-all"
                :class="limitPercent > 90 ? 'bg-rose-400' : 'brand-gradient'"
                :style="{ width: limitPercent + '%' }"
              />
            </div>
            <span class="text-[11.5px] text-muted">{{ limit }}</span>
            <span v-if="expire" class="text-[11.5px] text-muted/60">· до {{ expire }}</span>
          </div>
        </div>
        <div class="flex gap-2">
          <button
            v-if="store.activeProfile"
            class="rounded-lg border border-rose-500/30 px-3 py-1.5 text-[12px] text-rose-300/90 transition-colors hover:bg-rose-500/15 disabled:opacity-40"
            :disabled="store.busy"
            @click="store.removeProfile(store.activeProfile.id)"
          >
            Удалить
          </button>
          <button
            class="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition-colors hover:border-brand/50 hover:text-white disabled:opacity-40"
            :disabled="store.busy || !store.nodes.length"
            @click="store.pingAll()"
          >
            {{ store.busy ? 'проверяю…' : 'Пинг' }}
          </button>
          <button
            class="rounded-lg bg-white px-3.5 py-1.5 text-[12px] font-semibold text-[#050506] transition-opacity hover:bg-white/90"
            @click="showImport = true"
          >
            Добавить
          </button>
        </div>
      </div>

      <div v-if="store.profiles.length > 1" class="mt-4 flex flex-wrap gap-1.5">
        <button
          v-for="p in store.profiles"
          :key="p.id"
          class="rounded-full border px-3 py-1 text-[11.5px] transition-colors"
          :class="
            p.id === store.state.activeProfile
              ? 'border-brand/60 bg-brand/15 text-white'
              : 'border-line text-muted hover:text-white'
          "
          @click="store.useProfile(p.id)"
        >
          {{ p.name }}
        </button>
      </div>

      <div class="mt-4 flex items-center gap-2">
        <div class="relative flex-1">
          <svg
            width="14"
            height="14"
            viewBox="0 0 16 16"
            fill="none"
            class="absolute left-3 top-1/2 -translate-y-1/2 text-muted/60"
          >
            <circle cx="7" cy="7" r="4.6" stroke="currentColor" stroke-width="1.2" />
            <path d="M10.5 10.5 14 14" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" />
          </svg>
          <input
            v-model="query"
            placeholder="Поиск по имени или адресу"
            class="w-full rounded-lg border border-line bg-panel/60 py-2 pl-9 pr-3 text-[12.5px] text-white/90 outline-none placeholder:text-muted/40 focus:border-brand/50"
          />
        </div>
        <button
          v-if="store.activeProfile?.subUrl"
          class="rounded-lg border border-line px-3 py-2 text-[12px] text-muted transition-colors hover:border-brand/50 hover:text-white disabled:opacity-40"
          :disabled="store.busy"
          title="Обновить подписку"
          @click="store.refreshProfile(store.activeProfile!.id)"
        >
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none" :class="{ 'animate-spin': store.busy }">
            <path
              d="M13.5 8a5.5 5.5 0 1 1-1.6-3.9M13.5 2.5V5H11"
              stroke="currentColor"
              stroke-width="1.3"
              stroke-linecap="round"
            />
          </svg>
        </button>
      </div>

      <div v-if="!store.nodes.length" class="mt-10 rounded-xl border border-dashed border-line py-12 text-center">
        <p class="text-[13px] text-muted">Пока пусто</p>
        <button class="mt-3 text-[12.5px] text-lilac hover:underline" @click="showImport = true">
          Добавить подписку или конфиги
        </button>
      </div>

      <ul v-else class="mt-3 space-y-1.5">
        <li v-for="n in filtered" :key="n.tag">
          <button
            class="group flex w-full items-center gap-3 rounded-xl border px-3.5 py-2.5 text-left transition-colors"
            :class="
              n.tag === store.state.activeNode
                ? 'border-brand/50 bg-brand/[0.09]'
                : 'border-line/70 bg-panel/40 hover:border-line hover:bg-panel/70'
            "
            @click="pick(n.tag)"
          >
            <span
              class="grid h-7 w-7 shrink-0 place-items-center rounded-lg text-[9.5px] font-semibold uppercase"
              :class="n.tag === store.state.activeNode ? 'brand-gradient text-white' : 'bg-white/[0.06] text-muted'"
            >
              {{ typeBadge(n.type) }}
            </span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[13px] text-white/90">{{ n.name }}</span>
              <span class="block truncate text-[11px] text-muted">{{ n.host }}:{{ n.port }}</span>
            </span>
            <span class="shrink-0 text-[12px] tabular-nums" :class="delayTone(n.delay)">
              {{ delayLabel(n.delay) }}
            </span>
          </button>
        </li>
      </ul>

      <button
        v-if="store.activeProfile"
        class="mt-6 text-[11.5px] text-muted/60 transition-colors hover:text-rose-400"
        @click="store.removeProfile(store.activeProfile!.id)"
      >
        Удалить профиль «{{ store.activeProfile.name }}»
      </button>
    </div>

    <ImportDialog :open="showImport" @close="showImport = false" />
  </section>
</template>
