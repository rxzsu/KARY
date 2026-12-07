<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { motion } from 'motion-v'
import LightRays from '../components/LightRays.vue'
import ProviderCard from '../components/ProviderCard.vue'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import type { IPInfo, SpeedResult } from '../../bindings/github.com/nsvl/kary/models'
import { delayLabel, delayTone, fmtSpeed, fmtUptime } from '../lib/format'

const store = useCore()
const now = ref(Date.now())
const showLocations = ref(true)
const showNetModal = ref(false)
const showAdminModal = ref(false)
const refreshing = ref(false)
const pinging = ref(false)
const checkingIP = ref(false)
const testingSpeed = ref(false)
const ipInfo = ref<IPInfo | null>(null)
const speed = ref<SpeedResult>({ download: 0, upload: 0, jitter: 0 })
const speedRan = ref(false)
type SpeedPhase = 'idle' | 'download' | 'upload' | 'jitter'
const speedPhase = ref<SpeedPhase>('idle')
const netErr = ref('')
const actionMsg = ref<{ text: string; ok: boolean } | null>(null)
let timer: number | undefined
let msgTimer: number | undefined

function showActionMsg(text: string, ok: boolean) {
  actionMsg.value = { text, ok }
  if (msgTimer) window.clearTimeout(msgTimer)
  msgTimer = window.setTimeout(() => (actionMsg.value = null), 3000)
}

async function handleRefresh() {
  if (!store.activeProfile?.id || refreshing.value) return
  refreshing.value = true
  try {
    await store.refreshProfile(store.activeProfile.id)
    showActionMsg('Подписка обновлена', true)
  } catch (e: any) {
    showActionMsg(String(e?.message ?? 'Ошибка обновления'), false)
  } finally {
    refreshing.value = false
  }
}

async function handlePing() {
  if (pinging.value) return
  pinging.value = true
  try {
    await store.pingAll()
    showActionMsg('Пинг обновлён', true)
  } catch (e: any) {
    showActionMsg(String(e?.message ?? 'Ошибка пинга'), false)
  } finally {
    pinging.value = false
  }
}

async function handlePickBest() {
  if (pinging.value || !store.nodes.length) return
  pinging.value = true
  try {
    await store.pingAll()
    const valid = store.nodes.filter((n) => n.delay >= 0).sort((a, b) => a.delay - b.delay)
    if (!valid.length) {
      showActionMsg('Нет доступных серверов', false)
      return
    }
    const best = valid[0]
    await store.selectNode(best.tag)
    showActionMsg(`Лучший: ${cleanNodeName(best.name)} (${best.delay} мс)`, true)
  } catch (e: any) {
    showActionMsg(String(e?.message ?? 'Ошибка автовыбора'), false)
  } finally {
    pinging.value = false
  }
}

async function handleRemoveProfile() {
  if (!store.activeProfile?.id) return
  try {
    await store.removeProfile(store.activeProfile.id)
    showActionMsg('Подписка удалена', true)
  } catch (e: any) {
    showActionMsg(String(e?.message ?? 'Ошибка удаления'), false)
  }
}

const isTun = computed(() => Boolean((store.settings as any).tunMode))

async function setMode(tun: boolean) {
  if (isTun.value === tun) return
  if (tun) {
    try {
      const admin = await CoreService.IsAdmin()
      if (!admin) {
        showAdminModal.value = true
        return
      }
    } catch (e: any) {
      // Do not enable TUN when privileges are unknown: the core would just die.
      showAdminModal.value = true
      showActionMsg(String(e?.message ?? 'Не удалось проверить права администратора'), false)
      return
    }
  }
  await store.saveSettings({ tunMode: tun } as any)
  if (store.running) {
    await store.reconnect()
  }
}

async function confirmAdminRestart() {
  try {
    await store.saveSettings({ tunMode: true } as any)
    await CoreService.RestartAsAdmin()
  } catch (e: any) {
    showAdminModal.value = false
    showActionMsg(String(e?.message ?? 'Не удалось перезапустить приложение'), false)
  }
}

async function handleCheckIP() {
  if (checkingIP.value) return
  checkingIP.value = true
  netErr.value = ''
  try {
    ipInfo.value = await CoreService.CheckIP()
  } catch (e: any) {
    netErr.value = String(e?.message ?? 'Не удалось проверить IP')
  } finally {
    checkingIP.value = false
  }
}

async function handleSpeedTest() {
  if (testingSpeed.value) return
  testingSpeed.value = true
  netErr.value = ''
  speedRan.value = true
  speed.value = { download: 0, upload: 0, jitter: 0 }
  speedPhase.value = 'download'
  try {
    const result = await CoreService.SpeedTest()
    speed.value = { download: result.download, upload: result.upload, jitter: result.jitter }
  } catch (e: any) {
    netErr.value = String(e?.message ?? 'Не удалось замерить скорость')
  } finally {
    testingSpeed.value = false
    speedPhase.value = 'idle'
  }
}

const phaseLabel = computed(() => {
  if (speedPhase.value === 'download') return 'Загрузка…'
  if (speedPhase.value === 'upload') return 'Выгрузка…'
  if (speedPhase.value === 'jitter') return 'Джиттер…'
  return 'Замер…'
})

let unsubSpeed: (() => void) | undefined

onMounted(() => {
  timer = window.setInterval(() => (now.value = Date.now()), 1000)
  unsubSpeed = Events.On('core:speedtest', (e) => {
    if (!testingSpeed.value) return
    const data = e.data as Partial<SpeedResult> & { phase?: string }
    if (data.phase === 'download' || data.phase === 'upload' || data.phase === 'jitter') {
      speedPhase.value = data.phase
    }
    if (typeof data.download === 'number') speed.value.download = data.download
    if (typeof data.upload === 'number') speed.value.upload = data.upload
    if (typeof data.jitter === 'number') speed.value.jitter = data.jitter
  })
})
onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
  if (msgTimer) window.clearTimeout(msgTimer)
  unsubSpeed?.()
})

const node = computed(() => store.currentNode)
const uptime = computed(() => fmtUptime(store.state.startedAt, now.value))
const raysColor = computed(() => (store.running ? '#34d399' : '#ffffff'))

function cleanNodeName(name: string): string {
  return name.replace(/[\u{1F1E6}-\u{1F1FF}]{2}\s*/gu, '').trim()
}

const pingDisplay = computed(() => (store.settings as any).pingDisplay || 'ms')

function pingDotClass(delay: number): string {
  if (delay < 0) return 'bg-red-400/80'
  if (delay < 150) return 'bg-emerald-400'
  if (delay < 350) return 'bg-amber-400'
  return 'bg-red-400'
}
function stackTone(): string {
  return 'border-white/[0.08] bg-black/40 text-white/55'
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
  <section class="relative h-full overflow-hidden">
    <!-- Фоновые лучи света LightRays -->
    <div class="pointer-events-none absolute inset-0">
      <LightRays
        rays-origin="top-center"
        :rays-color="raysColor"
        :rays-speed="0.8"
        :light-spread="0.55"
        :ray-length="2.8"
        :glow="0.55"
        :haze="0.25"
        :opacity="store.running ? 0.85 : 0.65"
        follow-mouse
        :mouse-influence="0.1"
      />
    </div>

    <div
      class="relative z-10 grid h-full w-full grid-cols-1 gap-5 px-6 pt-5 pb-20"
      :class="showLocations ? 'md:grid-cols-[1fr_290px]' : ''"
    >
      <!-- Левая колонка: статус, кнопка подключения и метрики -->
      <div class="flex min-h-0 flex-col justify-between">
        <div class="flex items-center justify-between">
          <div
            class="relative flex items-center gap-1 rounded-full border border-white/10 bg-white/[0.04] p-1 backdrop-blur-xl"
          >
            <button
              v-for="m in [
                { id: false, label: 'Прокси' },
                { id: true, label: 'TUN' },
              ]"
              :key="String(m.id)"
              class="relative z-10 rounded-full px-3 py-1 text-[11.5px] font-medium transition-colors"
              :class="isTun === m.id ? 'text-[#050506]' : 'text-white/60 hover:text-white'"
              @click="setMode(m.id)"
            >
              <motion.span
                v-if="isTun === m.id"
                layout-id="home-mode-pill"
                class="absolute inset-0 -z-10 rounded-full bg-white shadow-sm"
                :transition="{ type: 'spring', stiffness: 420, damping: 24, mass: 0.9 }"
              />
              {{ m.label }}
            </button>
          </div>

          <div class="flex items-center gap-2">
            <div
              v-if="node"
              class="flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5 text-[11.5px] text-white/70 backdrop-blur-xl"
            >
              <img
                v-if="
                  detectCountryCode(node.name, (node as any).country) &&
                  detectCountryCode(node.name, (node as any).country) !== 'auto'
                "
                :src="`https://flagcdn.com/w40/${detectCountryCode(node.name, (node as any).country)}.png`"
                class="h-3.5 w-5 rounded-[3px] object-cover"
                alt=""
              />
              <span
                >{{ cleanNodeName(node.name) }} ·
                <span :class="delayTone(node.delay)">{{ delayLabel(node.delay) }}</span></span
              >
            </div>
            <button
              class="flex h-7 w-7 items-center justify-center rounded-full border border-white/10 bg-white/[0.05] text-white/55 backdrop-blur-xl transition hover:border-white/25 hover:text-white"
              :title="showLocations ? 'Скрыть локации' : 'Показать локации'"
              @click="showLocations = !showLocations"
            >
              <svg width="14" height="14" viewBox="0 0 16 16" fill="none">
                <rect x="2" y="2.5" width="12" height="11" rx="2.5" stroke="currentColor" stroke-width="1.2" />
                <path d="M10 2.5v11" stroke="currentColor" stroke-width="1.2" />
              </svg>
            </button>
          </div>
        </div>

        <div
          v-if="isTun && !store.running && !store.connecting"
          class="mt-3 rounded-xl border border-amber-400/20 bg-amber-400/[0.07] px-3.5 py-2 text-[11.5px] text-amber-100/75"
        >
          TUN выбран, но VPN сейчас отключён. Нажми «Подключить», чтобы запустить туннель.
        </div>

        <div
          v-if="store.configStale"
          class="mt-3 flex items-center justify-between gap-3 rounded-2xl border border-amber-400/25 bg-amber-400/10 px-4 py-2.5 backdrop-blur-xl"
        >
          <span class="text-[12px] text-amber-100/90">Подписка обновилась — переподключитесь</span>
          <button
            class="shrink-0 rounded-full bg-amber-300/20 px-3 py-1 text-[11px] font-medium text-amber-100 transition hover:bg-amber-300/30 disabled:opacity-50"
            :disabled="store.busy"
            @click="store.reconnect()"
          >
            Обновить
          </button>
        </div>
        <div
          v-if="store.state.lastError || store.error"
          class="mt-3 flex items-start justify-between gap-3 rounded-2xl border border-rose-400/25 bg-rose-400/10 px-4 py-2.5"
        >
          <div class="min-w-0">
            <div class="text-[11px] font-semibold text-rose-200">
              {{ store.running ? 'Подключено с предупреждением' : 'Не удалось подключиться' }}
            </div>
            <p class="mt-0.5 break-words text-[11px] text-rose-100/70">{{ store.state.lastError || store.error }}</p>
          </div>
          <button
            v-if="!store.running"
            class="shrink-0 rounded-full bg-rose-300/15 px-3 py-1 text-[11px] text-rose-100 hover:bg-rose-300/25"
            :disabled="store.busy"
            @click="store.toggle()"
          >
            Повторить
          </button>
        </div>

        <!-- Центральная кнопка подключения в стиле iOS -->
        <div class="flex flex-1 flex-col items-center justify-center py-6">
          <div
            class="relative flex items-center justify-center rounded-full p-2.5 transition-all duration-500"
            :class="
              store.running
                ? 'bg-emerald-400/[0.06] shadow-[0_0_80px_rgba(16,185,129,0.22)] ring-1 ring-emerald-400/20'
                : 'bg-white/[0.02] shadow-[0_0_70px_rgba(255,255,255,0.06)] ring-1 ring-white/[0.07]'
            "
          >
            <Transition name="connect-ring">
              <div
                v-if="store.connecting || store.disconnecting"
                class="connecting-orbit pointer-events-none absolute inset-[-8px] rounded-full"
                aria-hidden="true"
              />
            </Transition>
            <button
              class="group relative flex h-44 w-44 flex-col items-center justify-center rounded-full border bg-gradient-to-b transition-all duration-300 active:scale-[0.96] disabled:opacity-50"
              :class="
                store.running
                  ? 'border-emerald-300/45 from-emerald-400/25 to-emerald-500/10 text-emerald-50 shadow-[inset_0_1px_1px_rgba(255,255,255,0.25)] hover:from-emerald-400/35 hover:to-emerald-500/15'
                  : 'border-white/20 from-white/[0.12] to-white/[0.03] text-white shadow-[inset_0_1px_1px_rgba(255,255,255,0.22)] backdrop-blur-2xl hover:border-white/35 hover:from-white/[0.18] hover:to-white/[0.05]'
              "
              :disabled="store.busy"
              @click="store.toggle()"
            >
              <svg
                width="30"
                height="30"
                viewBox="0 0 24 24"
                fill="none"
                class="mb-2.5 transition-transform duration-300 group-hover:scale-105"
              >
                <path
                  d="M12 3v8M18.36 6.64a9 9 0 1 1-12.73 0"
                  stroke="currentColor"
                  stroke-width="1.7"
                  stroke-linecap="round"
                />
              </svg>
              <span class="text-[14.5px] font-semibold tracking-tight">
                {{ store.connecting ? 'Подключение…' : store.running ? 'Отключить' : 'Подключить' }}
              </span>
            </button>
          </div>
          <p
            v-if="store.running && (store.serverSwitching || store.state.networkStatus !== 'unknown')"
            class="mt-3 text-[11px] transition-colors duration-300"
            :class="store.state.networkStatus === 'offline' ? 'text-amber-200/80' : 'text-white/45'"
          >
            {{
              store.serverSwitching
                ? 'Сервер сменился · переподключаемся…'
                : store.state.networkStatus === 'online'
                  ? 'Связь с VPN-сервером есть'
                  : store.state.networkStatus === 'offline'
                    ? 'Нет связи с VPN-сервером · повторяем проверку'
                    : 'Проверяем связь с VPN-сервером…'
            }}
          </p>
        </div>

        <!-- Метрики -->
        <div class="mx-auto grid w-full max-w-[540px] grid-cols-3 gap-3">
          <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
            <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Приём</div>
            <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">
              {{ fmtSpeed(store.traffic.down) }}
            </div>
          </div>
          <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
            <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Отдача</div>
            <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">
              {{ fmtSpeed(store.traffic.up) }}
            </div>
          </div>
          <div class="rounded-2xl border border-white/[0.08] bg-white/[0.04] px-3.5 py-2.5 backdrop-blur-xl">
            <div class="text-[10px] font-medium uppercase tracking-[0.12em] text-white/40">Сессия</div>
            <div class="mt-1 text-[14px] font-medium tabular-nums text-white/90">
              {{ store.running ? uptime : '—' }}
            </div>
          </div>
        </div>

        <!-- Кнопка открытия проверки IP и спидтеста -->
        <div
          class="mx-auto mt-2.5 flex w-full max-w-[540px] items-center justify-between gap-3 rounded-2xl border border-white/[0.08] bg-white/[0.04] px-4 py-2.5 backdrop-blur-xl"
        >
          <div class="flex min-w-0 items-center gap-2.5">
            <img
              v-if="ipInfo?.countryCode"
              :src="`https://flagcdn.com/w40/${ipInfo.countryCode.toLowerCase()}.png`"
              class="h-3.5 w-5 shrink-0 rounded-[3px] object-cover"
              alt=""
            />
            <div class="min-w-0">
              <div class="truncate text-[12px] font-medium text-white/90">
                {{ ipInfo ? `${ipInfo.ip} · ${ipInfo.country}` : 'Проверка IP и скорости' }}
              </div>
              <div v-if="ipInfo?.isp" class="truncate text-[10.5px] text-white/45">
                {{ ipInfo.isp }}
              </div>
            </div>
          </div>

          <div class="flex shrink-0 items-center gap-2.5">
            <span v-if="speedRan" class="text-[11.5px] font-semibold tabular-nums text-emerald-300">
              {{ speed.download.toFixed(1) }}↓ {{ speed.upload.toFixed(1) }}↑ · {{ speed.jitter.toFixed(0) }} мс
            </span>
            <button
              class="rounded-full border border-white/12 bg-white/[0.08] px-3.5 py-1 text-[11.5px] font-medium text-white/90 transition hover:bg-white/[0.15]"
              @click="showNetModal = true"
            >
              Открыть
            </button>
          </div>
        </div>
      </div>

      <!-- Правая колонка: список серверов -->
      <aside
        v-if="showLocations"
        class="flex min-h-0 flex-col rounded-3xl border border-white/[0.08] bg-white/[0.04] p-4 backdrop-blur-2xl"
      >
        <div class="flex items-center justify-between px-1 pb-3">
          <h2 class="text-[13px] font-semibold tracking-tight text-white/90">Локации</h2>
          <div class="flex items-center gap-1.5">
            <button
              v-if="store.activeProfile?.subUrl"
              class="flex h-6 w-6 items-center justify-center rounded-full border border-white/10 bg-white/[0.04] text-white/60 transition hover:border-white/25 hover:text-white disabled:opacity-40"
              title="Обновить подписку"
              :disabled="store.busy || refreshing"
              @click="handleRefresh"
            >
              <svg width="12" height="12" viewBox="0 0 16 16" fill="none" :class="refreshing ? 'animate-spin' : ''">
                <path
                  d="M13.5 8a5.5 5.5 0 1 1-1.4-3.65M13.5 2.5v2.75h-2.75"
                  stroke="currentColor"
                  stroke-width="1.4"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <button
              v-if="store.nodes.length"
              class="flex h-6 w-6 items-center justify-center rounded-full border border-white/10 bg-white/[0.04] text-white/60 transition hover:border-white/25 hover:text-white disabled:opacity-40"
              title="Проверить пинг"
              :disabled="store.busy || pinging"
              @click="handlePing"
            >
              <svg v-if="pinging" width="12" height="12" viewBox="0 0 16 16" fill="none" class="animate-spin">
                <circle cx="8" cy="8" r="5.5" stroke="currentColor" stroke-width="1.5" stroke-opacity="0.25" />
                <path
                  d="M13.5 8a5.5 5.5 0 0 0-5.5-5.5"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linecap="round"
                />
              </svg>
              <svg v-else width="12" height="12" viewBox="0 0 16 16" fill="none">
                <path
                  d="M9 1.5 3.5 9h4.5l-1 5.5L12.5 7H8l1-5.5Z"
                  stroke="currentColor"
                  stroke-width="1.3"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <button
              v-if="store.nodes.length"
              class="flex h-6 w-6 items-center justify-center rounded-full border border-white/10 bg-white/[0.04] text-white/60 transition hover:border-white/25 hover:text-white disabled:opacity-40"
              title="Автовыбор лучшего сервера"
              :disabled="store.busy || pinging"
              @click="handlePickBest"
            >
              <svg width="11" height="11" viewBox="0 0 16 16" fill="none">
                <path
                  d="M8 1.5 9.8 5.6l4.4.5-3.3 3 1 4.4L8 11.2 4.1 13.5l1-4.4-3.3-3 4.4-.5L8 1.5Z"
                  stroke="currentColor"
                  stroke-width="1.3"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <button
              v-if="store.activeProfile"
              class="flex h-6 w-6 items-center justify-center rounded-full border border-white/10 bg-white/[0.04] text-white/50 transition hover:border-rose-400/40 hover:text-rose-400 disabled:opacity-40"
              title="Удалить подписку"
              :disabled="store.busy"
              @click="handleRemoveProfile"
            >
              <svg width="11" height="11" viewBox="0 0 16 16" fill="none">
                <path
                  d="M2.5 4.5h11M6 4.5V3a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1v1.5M4.5 4.5l.7 8.2a1 1 0 0 0 1 .9h3.6a1 1 0 0 0 1-.9l.7-8.2"
                  stroke="currentColor"
                  stroke-width="1.3"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <button
              class="ml-1 text-[11.5px] text-white/45 transition-colors hover:text-white/80"
              @click="store.tab = 'servers'"
            >
              Все ({{ store.nodes.length }})
            </button>
          </div>
        </div>

        <ProviderCard v-if="store.activeProfile" :profile="store.activeProfile" compact class="mb-2" />

        <div
          v-if="actionMsg"
          class="mb-2 rounded-xl border px-3 py-1.5 text-center text-[11.5px] font-medium transition-all"
          :class="
            actionMsg.ok
              ? 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300'
              : 'border-red-400/20 bg-red-400/10 text-red-300'
          "
        >
          {{ actionMsg.text }}
        </div>

        <div v-if="!store.nodes.length" class="flex flex-1 flex-col items-center justify-center text-center">
          <p class="text-[12.5px] text-white/50">Нет доступных серверов</p>
          <button
            class="mt-3 rounded-full bg-white/10 px-4 py-1.5 text-[12px] text-white/85 transition hover:bg-white/15"
            @click="store.tab = 'servers'"
          >
            Добавить подписку
          </button>
        </div>

        <div v-else class="flex-1 space-y-1.5 overflow-y-auto pr-1">
          <button
            v-for="n in store.nodes"
            :key="n.tag"
            class="flex w-full items-center justify-between rounded-2xl px-3 py-2.5 text-left transition-all duration-200"
            :class="
              n.tag === node?.tag
                ? 'bg-white/[0.12] text-white shadow-[inset_0_0_0_1px_rgba(255,255,255,0.14)]'
                : 'text-white/75 hover:bg-white/[0.06]'
            "
            @click="store.selectNode(n.tag)"
          >
            <div class="flex min-w-0 items-center gap-2.5 pr-2">
              <span
                v-if="detectCountryCode(n.name, (n as any).country) === 'auto'"
                class="flex h-4 w-5 shrink-0 items-center justify-center text-[13px]"
                >🚀</span
              >
              <img
                v-else-if="detectCountryCode(n.name, (n as any).country)"
                :src="`https://flagcdn.com/w40/${detectCountryCode(n.name, (n as any).country)}.png`"
                class="h-4 w-5 shrink-0 rounded-[3px] object-cover"
                alt=""
              />
              <span v-else class="flex h-4 w-5 shrink-0 items-center justify-center text-[12px] text-white/50">🌐</span>
              <div class="min-w-0">
                <div class="truncate text-[12.5px] font-medium">{{ cleanNodeName(n.name) }}</div>
                <div
                  class="mt-1 inline-flex items-center rounded-full border px-2 py-0.5 text-[10px] font-medium tracking-wide"
                  :class="stackTone()"
                >
                  {{ formatStack(n) }}
                </div>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-1.5 text-[11.5px] tabular-nums" :class="delayTone(n.delay)">
              <span
                v-if="pinging"
                class="inline-block h-3.5 w-3.5 animate-spin rounded-full border-[1.5px] border-white/20 border-t-white/80 align-middle"
              />
              <template v-else>
                <svg
                  v-if="(pingDisplay === 'dot' || pingDisplay === 'both') && n.delay >= 0"
                  width="13"
                  height="13"
                  viewBox="0 0 16 16"
                  fill="none"
                  :class="n.delay < 350 ? 'text-emerald-400' : 'text-amber-400'"
                >
                  <path
                    d="M3.5 8.5 6.5 11.5 12.5 4.5"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>
                <svg
                  v-else-if="(pingDisplay === 'dot' || pingDisplay === 'both') && n.delay < 0"
                  width="13"
                  height="13"
                  viewBox="0 0 16 16"
                  fill="none"
                  class="text-red-400"
                >
                  <path
                    d="M4.5 4.5 11.5 11.5M11.5 4.5 4.5 11.5"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linecap="round"
                  />
                </svg>
                <span v-if="pingDisplay === 'ms' || pingDisplay === 'both'">{{ delayLabel(n.delay) }}</span>
              </template>
            </div>
          </button>
        </div>
      </aside>
    </div>
    <!-- Модалка запроса прав администратора для TUN -->
    <Transition name="fade">
      <div
        v-if="showAdminModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6 backdrop-blur-md"
        @click.self="showAdminModal = false"
      >
        <div
          class="w-full max-w-[380px] rounded-[26px] border border-white/12 bg-[#0c0c10]/95 p-5 shadow-2xl backdrop-blur-2xl"
        >
          <h3 class="text-[15.5px] font-semibold text-white">Нужны права администратора</h3>
          <p class="mt-2 text-[12.5px] leading-relaxed text-white/60">
            Для работы TUN-режима (системного VPN) требуется запустить KARY от имени администратора.
          </p>
          <div class="mt-5 flex items-center gap-2.5">
            <button
              class="flex-1 rounded-full border border-white/12 py-2 text-[12.5px] font-medium text-white/70 transition hover:bg-white/[0.06] hover:text-white"
              @click="showAdminModal = false"
            >
              Отмена
            </button>
            <button
              class="flex-1 rounded-full bg-white py-2 text-[12.5px] font-semibold text-[#050506] transition hover:bg-white/90"
              @click="confirmAdminRestart"
            >
              Перезапустить
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Всплывающее окно проверки IP и скорости -->
    <Transition name="fade">
      <div
        v-if="showNetModal"
        class="absolute inset-0 z-40 flex items-center justify-center bg-black/60 p-6 backdrop-blur-lg"
        @click.self="showNetModal = false"
      >
        <div
          class="w-full max-w-[430px] rounded-[28px] border border-white/[0.12] bg-gradient-to-b from-[#131319]/95 to-[#09090c]/95 p-6 shadow-[0_24px_80px_rgba(0,0,0,0.85)] ring-1 ring-white/[0.05] backdrop-blur-2xl"
        >
          <div class="flex items-start justify-between pb-5">
            <div>
              <div class="flex items-center gap-2.5">
                <h3 class="text-[16px] font-semibold tracking-tight text-white">Проверка сети</h3>
                <span
                  class="rounded-full px-2.5 py-0.5 text-[10.5px] font-medium"
                  :class="store.running ? 'bg-emerald-400/15 text-emerald-300' : 'bg-white/[0.07] text-white/55'"
                >
                  {{ store.running ? 'Через VPN' : 'Напрямую' }}
                </span>
              </div>
              <p class="mt-1 text-[12px] text-white/45">Внешний адрес и реальная скорость канала</p>
            </div>
            <button
              class="flex h-8 w-8 items-center justify-center rounded-full border border-white/10 bg-white/[0.05] text-white/55 transition hover:bg-white/[0.12] hover:text-white"
              @click="showNetModal = false"
            >
              <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
                <path d="M2.5 2.5l7 7M9.5 2.5l-7 7" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
              </svg>
            </button>
          </div>

          <!-- Блок IP -->
          <div class="rounded-2xl border border-white/[0.08] bg-white/[0.02] p-4">
            <div class="flex items-center justify-between">
              <span class="text-[10px] font-semibold uppercase tracking-[0.16em] text-white/40">Внешний IP</span>
              <button
                class="rounded-full border border-white/15 bg-white/[0.08] px-3 py-1 text-[11px] font-medium text-white/90 transition hover:bg-white/[0.15] active:scale-[0.97] disabled:opacity-50"
                :disabled="checkingIP"
                @click="handleCheckIP"
              >
                {{ checkingIP ? 'Проверка…' : 'Проверить' }}
              </button>
            </div>
            <div v-if="ipInfo" class="mt-3.5 flex items-center gap-3.5">
              <img
                v-if="ipInfo.countryCode"
                :src="`https://flagcdn.com/w40/${ipInfo.countryCode.toLowerCase()}.png`"
                class="h-6 w-8 shrink-0 rounded-[5px] object-cover ring-1 ring-white/15"
                alt=""
              />
              <div class="min-w-0">
                <div class="text-[16px] font-semibold tabular-nums tracking-tight text-white">{{ ipInfo.ip }}</div>
                <div class="truncate text-[12px] text-white/65">
                  {{ ipInfo.country }}{{ ipInfo.city ? `, ${ipInfo.city}` : '' }}
                </div>
                <div v-if="ipInfo.isp || (ipInfo as any).source" class="truncate text-[11px] text-white/40">
                  {{ ipInfo.isp }}<span v-if="(ipInfo as any).source"> · {{ (ipInfo as any).source }}</span>
                </div>
              </div>
            </div>
            <div v-else class="mt-3 flex items-center justify-between text-[12px] text-white/40">
              <span>Статус</span>
              <span>Не проверено</span>
            </div>
          </div>

          <!-- Блок Спидтеста в стиле Speedtest Ookla -->
          <div class="mt-3 rounded-2xl border border-white/[0.08] bg-white/[0.02] p-4">
            <div class="flex items-center justify-between">
              <span class="text-[10px] font-semibold uppercase tracking-[0.16em] text-white/40"
                >Скорость соединения</span
              >
              <button
                class="rounded-full bg-white px-3.5 py-1 text-[11px] font-semibold text-[#050506] shadow-sm transition hover:bg-white/90 active:scale-[0.97] disabled:opacity-50"
                :disabled="testingSpeed"
                @click="handleSpeedTest"
              >
                {{ testingSpeed ? phaseLabel : 'Замерить' }}
              </button>
            </div>

            <div class="relative mt-2 flex flex-col items-center justify-center">
              <svg class="h-36 w-56 overflow-visible" viewBox="0 0 200 124">
                <defs>
                  <linearGradient id="ookla-arc" x1="0%" y1="0%" x2="100%" y2="0%">
                    <stop offset="0%" stop-color="#38bdf8" />
                    <stop offset="55%" stop-color="#34d399" />
                    <stop offset="100%" stop-color="#a7f3d0" />
                  </linearGradient>
                </defs>
                <!-- Внешняя тонкая шкала -->
                <path
                  d="M 16 106 A 88 88 0 1 1 184 106"
                  fill="none"
                  stroke="rgba(255,255,255,0.06)"
                  stroke-width="1.5"
                  stroke-dasharray="2 8"
                />
                <!-- Фоновая дуга -->
                <path
                  d="M 24 104 A 80 80 0 1 1 176 104"
                  fill="none"
                  stroke="rgba(255,255,255,0.07)"
                  stroke-width="8"
                  stroke-linecap="round"
                />
                <!-- Заполняющаяся дуга -->
                <path
                  d="M 24 104 A 80 80 0 1 1 176 104"
                  fill="none"
                  stroke="url(#ookla-arc)"
                  stroke-width="8"
                  stroke-linecap="round"
                  stroke-dasharray="345"
                  :stroke-dashoffset="345 - 345 * Math.min(1, speed.download / 200)"
                  class="transition-all duration-700 ease-out"
                  style="filter: drop-shadow(0 0 8px rgba(52, 211, 153, 0.35))"
                />
              </svg>
              <div class="absolute bottom-3 flex flex-col items-center">
                <span class="text-[32px] font-semibold tabular-nums leading-none tracking-tight text-white">
                  {{ speedRan ? speed.download.toFixed(1) : '0.0' }}
                </span>
                <span class="mt-1 text-[10px] font-medium uppercase tracking-wider text-white/40"
                  >Загрузка · Мбит/с</span
                >
              </div>
            </div>

            <div class="mt-3 grid grid-cols-2 gap-2.5">
              <div class="rounded-xl border border-white/[0.08] bg-black/25 px-3 py-2.5">
                <div class="text-[9.5px] font-semibold uppercase tracking-[0.14em] text-white/40">Выгрузка</div>
                <div class="mt-1 flex items-baseline gap-1.5">
                  <span class="text-[17px] font-semibold tabular-nums text-white/90">
                    {{ speedRan ? speed.upload.toFixed(1) : '—' }}
                  </span>
                  <span class="text-[10px] text-white/40">Мбит/с</span>
                </div>
              </div>
              <div class="rounded-xl border border-white/[0.08] bg-black/25 px-3 py-2.5">
                <div class="text-[9.5px] font-semibold uppercase tracking-[0.14em] text-white/40">Джиттер</div>
                <div class="mt-1 flex items-baseline gap-1.5">
                  <span class="text-[17px] font-semibold tabular-nums text-white/90">
                    {{ speedRan ? speed.jitter.toFixed(1) : '—' }}
                  </span>
                  <span class="text-[10px] text-white/40">мс</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Всплывающее toast-уведомление сбоку экрана -->
    <motion.div
      v-if="actionMsg || netErr"
      :initial="{ opacity: 0, x: 24, scale: 0.96 }"
      :animate="{ opacity: 1, x: 0, scale: 1 }"
      :transition="{ duration: 0.35, ease: [0.22, 1, 0.36, 1] }"
      class="fixed bottom-20 right-6 z-50 flex max-w-[320px] items-center gap-3 overflow-hidden rounded-2xl border border-white/[0.1] bg-[#070709]/95 px-4 py-3 text-[12px] font-medium text-white/95 shadow-[0_16px_40px_rgba(0,0,0,0.8)] backdrop-blur-2xl"
    >
      <span
        class="h-5 w-1 shrink-0 rounded-full"
        :class="
          netErr || (actionMsg && !actionMsg.ok)
            ? 'bg-rose-500 shadow-[0_0_14px_rgba(244,63,94,0.95)]'
            : 'bg-emerald-400 shadow-[0_0_14px_rgba(52,211,153,0.9)]'
        "
      />
      <span class="min-w-0 break-words leading-snug">{{ netErr || actionMsg?.text }}</span>
    </motion.div>

    <!-- Верхняя gooey-пилюля при обновлении или пинге (не блокирует интерфейс) -->
    <Transition name="fade">
      <div v-if="refreshing || pinging" class="pointer-events-none absolute left-1/2 top-4 z-30 -translate-x-1/2">
        <div
          class="flex items-center gap-3 rounded-full border border-white/12 bg-[#0a0a0d]/85 px-4 py-1.5 shadow-xl backdrop-blur-2xl"
        >
          <svg class="h-6 w-14" viewBox="0 0 120 44">
            <defs>
              <filter id="kary-gooey">
                <feGaussianBlur in="SourceGraphic" stdDeviation="4.5" result="blur" />
                <feColorMatrix
                  in="blur"
                  mode="matrix"
                  values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 18 -7"
                  result="goo"
                />
              </filter>
            </defs>
            <g filter="url(#kary-gooey)" fill="#ffffff">
              <circle cx="60" cy="22" r="8">
                <animate attributeName="cx" values="38;82;38" dur="1.5s" repeatCount="indefinite" />
              </circle>
              <circle cx="60" cy="22" r="8">
                <animate attributeName="cx" values="82;38;82" dur="1.5s" repeatCount="indefinite" />
              </circle>
              <circle cx="60" cy="22" r="5.5" />
            </g>
          </svg>
          <span class="text-[12px] font-medium tracking-tight text-white/85">
            {{ refreshing ? 'Обновление подписки…' : 'Проверка серверов…' }}
          </span>
        </div>
      </div>
    </Transition>
  </section>
</template>
