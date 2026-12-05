<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ImportDialog from '../components/ImportDialog.vue'
import StyledSelect from '../components/StyledSelect.vue'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import { delayLabel, delayTone, fmtDate, trafficPercent, trafficSummary, typeBadge } from '../lib/format'

const store = useCore()
const showImport = ref(false)
const query = ref('')
const showHidden = ref(false)
const hiddenNodes = ref<Record<string, string[]>>(loadHiddenNodes())
const providerLogoFailed = ref(false)

function loadHiddenNodes(): Record<string, string[]> {
  try {
    const data = JSON.parse(localStorage.getItem('kary.hiddenNodes') || '{}')
    if (!data || typeof data !== 'object' || Array.isArray(data)) return {}
    return Object.fromEntries(
      Object.entries(data).filter((entry): entry is [string, string[]] =>
        Array.isArray(entry[1]) && entry[1].every((tag) => typeof tag === 'string'),
      ),
    )
  } catch {
    return {}
  }
}

const hiddenTags = computed(() => {
  const id = store.activeProfile?.id
  return id ? hiddenNodes.value[id] ?? [] : []
})
const hiddenCount = computed(() => store.nodes.filter((node) => hiddenTags.value.includes(node.tag)).length)

function toggleNodeHidden(tag: string) {
  const profileID = store.activeProfile?.id
  if (!profileID) return
  const current = hiddenNodes.value[profileID] ?? []
  hiddenNodes.value = {
    ...hiddenNodes.value,
    [profileID]: current.includes(tag) ? current.filter((value) => value !== tag) : [...current, tag],
  }
  try {
    localStorage.setItem('kary.hiddenNodes', JSON.stringify(hiddenNodes.value))
  } catch { /* Storage may be disabled or full; keep this session's selection. */ }
}

watch(() => store.activeProfile?.id, () => {
  showHidden.value = false
  providerLogoFailed.value = false
})

function safeHttpUrl(raw?: string): URL | null {
  if (!raw) return null
  try {
    const url = new URL(raw)
    return url.protocol === 'https:' || url.protocol === 'http:' ? url : null
  } catch {
    return null
  }
}
const providerPage = computed(() => safeHttpUrl(store.activeProfile?.webPage))
const providerHost = computed(() => {
  const url = providerPage.value ?? safeHttpUrl(store.activeProfile?.subUrl)
  return url?.host ?? ''
})
const supportLink = computed(() => safeHttpUrl(store.activeProfile?.supportUrl)?.href ?? '')
const providerFavicon = computed(() => {
  if (!providerPage.value || providerLogoFailed.value || !store.activeProfile?.webPage) return ''
  return new URL('/favicon.ico', providerPage.value.origin).href
})
async function renameActiveProfile() {
  const p = store.activeProfile
  if (!p) return
  const next = window.prompt('Новое имя профиля', p.name)?.trim()
  if (!next || next === p.name) return
  try { await CoreService.RenameProfile(p.id, next); await store.refreshAll() }
  catch (e: any) { store.error = String(e?.message ?? e) }
}
const sortMode = ref<'default' | 'latency' | 'favorites'>('default')
const sortModeOptions = [
  { value: 'default', label: 'По списку' },
  { value: 'latency', label: 'По задержке' },
  { value: 'favorites', label: 'Избранное' },
]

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
  const visibleNodes = store.nodes.filter((node) => hiddenTags.value.includes(node.tag) === showHidden.value)
  const matching = !q ? [...visibleNodes] : visibleNodes.filter(
    (n) => n.name.toLowerCase().includes(q) || n.host.toLowerCase().includes(q) || n.type.includes(q),
  )
  if (sortMode.value === 'latency') return matching.sort((a,b) => (a.delay < 0 ? 1e9 : a.delay) - (b.delay < 0 ? 1e9 : b.delay))
  if (sortMode.value === 'favorites') return matching.sort((a,b) => Number(store.favorites.includes(b.tag))-Number(store.favorites.includes(a.tag)))
  return matching
})

async function pick(tag: string) {
  await store.selectNode(tag)
  if (!store.running) await store.toggle()
}

function cleanNodeName(name: string): string {
  return name.replace(/[\u{1F1E6}-\u{1F1FF}]{2}\s*/gu, '').trim()
}

function detectCountryCode(name: string, country?: string): string {
  const lower = name.toLowerCase()
  if (lower.includes('авто') || lower.includes('auto') || lower.includes('🚀')) return 'eu'
  const flagMatch = /([\u{1F1E6}-\u{1F1FF}]{2})/u.exec(name)
  if (flagMatch) {
    const cps = [...flagMatch[1]].map((c) => (c.codePointAt(0) ?? 0) - 0x1f1e6 + 65)
    return String.fromCharCode(cps[0], cps[1]).toLowerCase()
  }
  const prefixMatch = /^([A-Za-z]{2})\s/.exec(name.trim())
  if (prefixMatch) return prefixMatch[1].toLowerCase()
  if (country && /^[a-zA-Z]{2}$/.test(country.trim())) return country.trim().toLowerCase()
  return 'eu'
}

function formatStack(n: any): string {
  const outType = n?.outbound?.type as string | undefined
  const raw = String(n?.raw ?? '').toLowerCase()
  let rawType = n?.type || ''
  if (outType) rawType = outType
  else if (raw.startsWith('hy2://') || raw.startsWith('hysteria2://')) rawType = 'hysteria2'
  else if (raw.startsWith('vless://')) rawType = 'vless'
  else if (raw.startsWith('vmess://')) rawType = 'vmess'
  else if (raw.startsWith('trojan://')) rawType = 'trojan'
  else if (raw.startsWith('ss://')) rawType = 'ss'

  const protoMap: Record<string, string> = {
    vless: 'VLESS',
    vmess: 'VMess',
    trojan: 'Trojan',
    shadowsocks: 'SS',
    ss: 'SS',
    hysteria2: 'Hysteria2',
    hy2: 'Hysteria2',
    selector: 'Auto',
    urltest: 'Auto',
  }
  const base = protoMap[rawType.toLowerCase()] ?? rawType.toUpperCase()
  const extras: string[] = []
  const tls = n?.outbound?.tls
  const transport = n?.outbound?.transport?.type as string | undefined
  const lower = `${n?.name ?? ''} ${raw}`.toLowerCase()

  if (tls?.reality?.enabled || lower.includes('reality')) extras.push('Reality')
  if (transport === 'grpc' || lower.includes('type=grpc')) extras.push('gRPC')
  else if (transport === 'ws' || lower.includes('type=ws')) extras.push('WS')
  if ((tls?.enabled || lower.includes('security=tls')) && !extras.includes('Reality')) extras.push('TLS')

  return extras.length ? `${base} · ${extras.join(' · ')}` : base
}
</script>

<template>
  <section class="relative h-full overflow-y-auto">
    <div class="mx-auto w-full max-w-[760px] px-8 pt-6 pb-24">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-[15px] font-semibold text-white/90">Серверы</h1>
          <p class="mt-0.5 text-[12px] text-muted">
            {{ store.activeProfile?.name || 'профиль не выбран' }} · {{ store.nodes.length }} узлов<span v-if="hiddenCount"> · {{ hiddenCount }} скрыто</span>
            <button v-if="store.activeProfile" class="ml-1 text-[11px] text-white/40 hover:text-white" title="Переименовать профиль" @click="renameActiveProfile">Переименовать</button>
            <span v-if="store.activeProfile?.rules?.length"> · {{ store.activeProfile.rules.length }} правил</span>
          </p>
          <div v-if="limit" class="mt-2 flex items-center gap-2.5">
            <div class="h-1 w-40 overflow-hidden rounded-full bg-white/10">
              <div
                class="h-full rounded-full transition-all"
                :class="limitPercent > 90 ? 'bg-rose-400' : 'bg-white/75'"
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

      <div v-if="store.activeProfile" class="mt-4 flex items-center gap-3 rounded-2xl border border-white/[0.08] bg-white/[0.035] p-3.5">
        <img
          v-if="providerFavicon"
          :src="providerFavicon"
          alt=""
          referrerpolicy="no-referrer"
          class="h-10 w-10 shrink-0 rounded-xl border border-white/10 bg-black/30 object-contain p-1.5"
          @error="providerLogoFailed = true"
        />
        <div v-else class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-black/30 text-sm font-semibold text-white/70">
          {{ (store.activeProfile.name || 'P').slice(0, 1).toUpperCase() }}
        </div>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5">
            <span class="text-[12px] font-medium text-white/90">{{ store.activeProfile.name }}</span>
            <a v-if="providerPage" :href="providerPage.href" target="_blank" rel="noreferrer" class="truncate text-[10.5px] text-white/40 hover:text-white/70">{{ providerHost }}</a>
            <span v-else-if="providerHost" class="truncate text-[10.5px] text-white/40">{{ providerHost }}</span>
          </div>
          <p class="mt-1 line-clamp-2 text-[11px] leading-relaxed text-white/50">
            {{ store.activeProfile.description || (providerHost ? 'Подписка и серверы этого провайдера.' : 'Информация о провайдере не передана в подписке.') }}
          </p>
          <a v-if="supportLink" :href="supportLink" target="_blank" rel="noreferrer" class="mt-1 inline-block text-[10.5px] text-brand/80 hover:text-brand">
            Поддержка провайдера
          </a>
        </div>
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
          v-if="hiddenCount"
          class="shrink-0 rounded-lg border px-2.5 py-2 text-[11px] transition-colors"
          :class="showHidden ? 'border-brand/50 bg-brand/10 text-white' : 'border-line text-muted hover:text-white'"
          @click="showHidden = !showHidden"
        >
          {{ showHidden ? 'Скрытые' : `Скрытые · ${hiddenCount}` }}
        </button>
        <StyledSelect v-model="sortMode" :options="sortModeOptions" aria-label="Сортировка серверов" class="w-[116px]" />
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

      <div v-if="!filtered.length" class="mt-10 rounded-xl border border-dashed border-line py-12 text-center">
        <p class="text-[13px] text-muted">{{ store.nodes.length ? (showHidden ? 'Скрытых серверов не найдено' : 'Все серверы скрыты или не найдены') : 'Пока пусто' }}</p>
        <button v-if="!store.nodes.length" class="mt-3 text-[12.5px] text-lilac hover:underline" @click="showImport = true">
          Добавить подписку или конфиги
        </button>
      </div>

      <ul v-else class="mt-3 space-y-1.5">
        <li v-for="n in filtered" :key="n.tag">
          <div class="flex items-center rounded-2xl border border-white/[0.07] bg-white/[0.03] pr-3">
          <button
            class="group flex min-w-0 flex-1 items-center gap-3 px-3.5 py-2.5 text-left transition-colors"
            :class="
              n.tag === store.state.activeNode
                ? 'border-white/20 bg-white/[0.09]'
                : 'border-white/[0.07] bg-white/[0.03] hover:border-white/15 hover:bg-white/[0.06]'
            "
            @click="pick(n.tag)"
          >
            <img
              :src="`https://flagcdn.com/w40/${detectCountryCode(n.name, (n as any).country)}.png`"
              class="h-4 w-6 shrink-0 rounded-[4px] object-cover"
              alt=""
            />
            <span class="min-w-0 flex-1">
              <span class="flex items-center gap-2">
                <span class="truncate text-[13px] font-medium text-white/95">{{ cleanNodeName(n.name) }}</span>
                <span class="shrink-0 rounded-full border border-white/[0.08] bg-black/40 px-2 py-0.5 text-[10px] font-medium text-white/55">
                  {{ formatStack(n) }}
                </span>
              </span>
            </span>
            <span class="shrink-0 text-[12px] tabular-nums" :class="delayTone(n.delay)">
              {{ delayLabel(n.delay) }}
            </span>
          </button>
          <button class="px-2 py-2 text-lg" :class="store.favorites.includes(n.tag) ? 'text-amber-300' : 'text-white/30 hover:text-amber-200'" :aria-label="store.favorites.includes(n.tag) ? 'Убрать из избранного' : 'В избранное'" @click.stop="store.toggleFavorite(n.tag)">{{ store.favorites.includes(n.tag) ? '★' : '☆' }}</button>
          <button
            class="flex h-8 w-8 items-center justify-center rounded-lg text-white/35 transition-colors hover:bg-white/[0.07] hover:text-white/80"
            :aria-label="showHidden ? 'Вернуть сервер в список' : 'Скрыть сервер'"
            :title="showHidden ? 'Вернуть сервер в список' : 'Скрыть сервер'"
            @click.stop="toggleNodeHidden(n.tag)"
          >
            <svg v-if="!showHidden" width="15" height="15" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="M2 2l12 12M6.6 6.6a2 2 0 0 0 2.8 2.8M4.2 4.2C2.8 5.1 1.8 6.4 1 8c1.4 2.8 3.8 4.5 7 4.5 1 0 1.9-.2 2.7-.5M6.2 3.7c.6-.1 1.2-.2 1.8-.2 3.2 0 5.6 1.7 7 4.5-.4.8-.9 1.5-1.5 2.1" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/></svg>
            <svg v-else width="15" height="15" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="M1 8s2.4-4.5 7-4.5S15 8 15 8s-2.4 4.5-7 4.5S1 8 1 8Z" stroke="currentColor" stroke-width="1.2"/><circle cx="8" cy="8" r="2" stroke="currentColor" stroke-width="1.2"/></svg>
          </button>
          </div>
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
