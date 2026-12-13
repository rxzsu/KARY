<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'
import StyledSelect from '../components/StyledSelect.vue'
import { fmtBytes } from '../lib/format'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import type { UpdateInfo } from '../../bindings/github.com/nsvl/kary/models'
import type { Settings } from '../../bindings/github.com/nsvl/kary/internal/core/models'

type SettingsSection = 'menu' | 'network' | 'ping' | 'routing' | 'other' | 'about'

const sections: Array<{
  id: Exclude<SettingsSection, 'menu'>
  title: string
  hint: string
  icon: string
}> = [
  {
    id: 'network',
    title: 'Сеть и прокси',
    hint: 'системный прокси, порты, TUN, автозапуск',
    icon: 'M10 2.8a7.2 7.2 0 1 0 0 14.4 7.2 7.2 0 0 0 0-14.4ZM2.8 10h14.4M10 2.8c2 2 2 12.4 0 14.4',
  },
  {
    id: 'ping',
    title: 'Пинг',
    hint: 'метод проверки и вид задержки',
    icon: 'M9 2 4 10h4l-1 6 7-9h-4l1-5Z',
  },
  {
    id: 'routing',
    title: 'Маршрутизация',
    hint: 'правила, домены и split tunneling',
    icon: 'M4 5h5v4H4zM11 11h5v4h-5zM6.5 9v4h5',
  },
  {
    id: 'other',
    title: 'Обновления',
    hint: 'бета-канал и проверка новых версий',
    icon: 'M13.5 3.5a5.5 5.5 0 1 0 1.6 8.8M13.5 2.5v3h-3',
  },
  {
    id: 'about',
    title: 'О программе',
    hint: 'версия, ядро и путь к данным',
    icon: 'M10 9v5M10 6.2v.1M10 2.8a7.2 7.2 0 1 0 0 14.4 7.2 7.2 0 0 0 0-14.4Z',
  },
]

const store = useCore()
const section = ref<SettingsSection>('menu')
const sectionMeta = computed(() => sections.find((s) => s.id === section.value))
const mixedPort = ref(store.settings.mixedPort)
const sysProxy = ref(store.settings.systemProxy)
const autostart = ref(store.settings.launchAtLogin)
const pingMethod = ref((store.settings as any).pingMethod || 'proxy_get')
const pingDisplay = ref((store.settings as any).pingDisplay || 'ms')
const betaChannel = ref(Boolean((store.settings as any).betaChannel))
const tunMode = ref(Boolean((store.settings as any).tunMode))
const killSwitch = ref(Boolean((store.settings as any).killSwitch))
const dnsMode = ref((store.settings as any).dnsMode || 'system')
const dnsServer = ref((store.settings as any).dnsServer || '')
const fakeIP = ref(Boolean((store.settings as any).fakeIP))
const splitDNS = ref(Boolean((store.settings as any).splitDNS))
const autoConnect = ref(Boolean((store.settings as any).autoConnect))
const startMinimized = ref(Boolean((store.settings as any).startMinimized))
const allowLAN = ref(Boolean((store.settings as any).allowLAN))
const tunMTU = ref(Number((store.settings as any).tunMTU) || 9000)
const logLevel = ref((store.settings as any).logLevel || 'warn')
const bypassLAN = ref((store.settings as any).bypassLAN ?? true)
const bypassRU = ref(Boolean((store.settings as any).bypassRU))
const importInput = ref<HTMLInputElement | null>(null)
const needAdminPrompt = ref(false)

const logLevelOptions = [
  { value: 'error', label: 'Только ошибки (error)' },
  { value: 'warn', label: 'Предупреждения (warn)' },
  { value: 'info', label: 'Подробно (info)' },
  { value: 'debug', label: 'Отладка (debug)' },
]

function exportSettings() {
  const data = JSON.stringify(store.settings, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'kary-settings.json'
  a.click()
  URL.revokeObjectURL(url)
}

const boolKeys = [
  'systemProxy',
  'launchAtLogin',
  'betaChannel',
  'tunMode',
  'killSwitch',
  'fakeIP',
  'splitDNS',
  'autoConnect',
  'startMinimized',
  'allowLAN',
  'bypassLAN',
  'bypassRU',
] as const

const enumKeys: Record<string, readonly string[]> = {
  dnsMode: ['system', 'doh', 'dot', 'custom'],
  pingMethod: ['proxy_get', 'proxy_head', 'tcp', 'icmp'],
  pingDisplay: ['dot', 'ms', 'both'],
  logLevel: ['trace', 'debug', 'info', 'warn', 'error'],
}

function validateSettingsPatch(raw: unknown): Partial<Settings> {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('Некорректный формат настроек')
  const input = raw as Record<string, unknown>
  const patch: Record<string, unknown> = {}

  for (const key of ['activeProfile', 'activeNode', 'clashSecret', 'dnsServer'] as const) {
    if (!(key in input)) continue
    if (typeof input[key] !== 'string') throw new Error(`Поле ${key} должно быть строкой`)
    patch[key] = input[key]
  }
  for (const key of boolKeys) {
    if (!(key in input)) continue
    if (typeof input[key] !== 'boolean') throw new Error(`Поле ${key} должно быть true/false`)
    patch[key] = input[key]
  }
  for (const [key, allowed] of Object.entries(enumKeys)) {
    if (!(key in input)) continue
    if (typeof input[key] !== 'string' || !allowed.includes(input[key] as string)) {
      throw new Error(`Недопустимое значение ${key}`)
    }
    patch[key] = input[key]
  }
  for (const key of ['mixedPort', 'clashPort', 'tunMTU'] as const) {
    if (!(key in input)) continue
    const value = input[key]
    if (typeof value !== 'number' || !Number.isInteger(value)) throw new Error(`Поле ${key} должно быть числом`)
    patch[key] = value
  }
  if ('customRules' in input) {
    const rules = input.customRules
    if (!Array.isArray(rules)) throw new Error('Поле customRules должно быть массивом')
    for (const rule of rules) {
      if (!rule || typeof rule !== 'object' || Array.isArray(rule)) throw new Error('Некорректное правило маршрутизации')
      const r = rule as Record<string, unknown>
      if (typeof r.kind !== 'string' || typeof r.value !== 'string' || typeof r.target !== 'string') {
        throw new Error('Некорректное правило маршрутизации')
      }
    }
    patch.customRules = rules
  }

  const mixed = (patch.mixedPort ?? store.settings.mixedPort) as number
  const clash = (patch.clashPort ?? store.settings.clashPort) as number
  if (mixed < 1 || mixed > 65535 || clash < 1 || clash > 65535 || mixed === clash) {
    throw new Error('Порты должны быть разными и в диапазоне 1–65535')
  }
  const mtu = (patch.tunMTU ?? (store.settings as any).tunMTU ?? 9000) as number
  if (mtu < 1280 || mtu > 65535) throw new Error('MTU должен быть в диапазоне 1280–65535')

  return patch as Partial<Settings>
}

async function importSettings(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const patch = validateSettingsPatch(JSON.parse(await file.text()))
    await store.saveSettings({ ...store.settings, ...patch } as Settings)
    saved.value = 'Настройки импортированы'
    failed.value = false
  } catch (err) {
    failed.value = true
    saved.value = err instanceof Error ? err.message : 'Неверный JSON-файл'
  } finally {
    if (importInput.value) importInput.value.value = ''
  }
}

async function toggleTun() {
  const next = !tunMode.value
  tunMode.value = next
  if (next) {
    try {
      const admin = await CoreService.IsAdmin()
      needAdminPrompt.value = !admin
      if (!admin) {
        failed.value = true
        saved.value = 'Для TUN-режима нужны права администратора'
      }
    } catch (e: any) {
      needAdminPrompt.value = true
      failed.value = true
      saved.value = String(e?.message ?? 'Не удалось проверить права администратора')
    }
  } else {
    needAdminPrompt.value = false
  }
}

async function restartAsAdmin() {
  try {
    await store.saveSettings({
      mixedPort: Number(mixedPort.value) || 2080,
      systemProxy: sysProxy.value,
      launchAtLogin: autostart.value,
      pingMethod: pingMethod.value,
      pingDisplay: pingDisplay.value,
      betaChannel: betaChannel.value,
      tunMode: true,
      killSwitch: killSwitch.value,
      dnsMode: dnsMode.value,
      dnsServer: dnsServer.value,
      fakeIP: fakeIP.value,
      splitDNS: splitDNS.value,
      autoConnect: autoConnect.value,
      startMinimized: startMinimized.value,
      allowLAN: allowLAN.value,
      tunMTU: Number(tunMTU.value) || 9000,
      logLevel: logLevel.value,
      bypassLAN: bypassLAN.value,
      bypassRU: bypassRU.value,
      customRules: customRules.value,
    } as any)
    await CoreService.RestartAsAdmin()
  } catch (e: any) {
    failed.value = true
    saved.value = String(e?.message ?? e)
  }
}
type CustomRule = { kind: string; value: string; target: string; disabled?: boolean }
const customRules = ref<CustomRule[]>(
  Array.isArray((store.settings as any).customRules) ? [...(store.settings as any).customRules] : [],
)
const processNames = ref<string[]>([])
const dragIndex = ref<number | null>(null)

function moveRule(from: number, to: number) {
  if (to < 0 || to >= customRules.value.length || from === to) return
  const next = [...customRules.value]
  const [item] = next.splice(from, 1)
  next.splice(to, 0, item)
  customRules.value = next
}

function onRuleDrop(to: number) {
  if (dragIndex.value === null) return
  moveRule(dragIndex.value, to)
  dragIndex.value = null
}
const ruleKind = ref('domain_suffix')
const ruleValue = ref('')
const ruleTarget = ref('direct')
const processSuggestionsOpen = ref(false)
const processSuggestions = computed(() => {
  const query = ruleValue.value.trim().toLowerCase()
  return processNames.value.filter((name) => !query || name.toLowerCase().includes(query)).slice(0, 8)
})

function chooseProcessSuggestion(name: string) {
  ruleValue.value = name
  processSuggestionsOpen.value = false
}

const dnsModeOptions = [
  { value: 'system', label: 'Системный' },
  { value: 'doh', label: 'DoH (HTTPS)' },
  { value: 'dot', label: 'DoT (TLS)' },
  { value: 'custom', label: 'Свой сервер' },
]

const ruleKindOptions = [
  { value: 'domain_suffix', label: 'Домен / суффикс' },
  { value: 'ip_cidr', label: 'IP / CIDR' },
  { value: 'process_name', label: 'Процесс (.exe)' },
  { value: 'geoip', label: 'GEOIP (страна)' },
  { value: 'geosite', label: 'GEOSITE (список)' },
]
const ruleTargetOptions = [
  { value: 'direct', label: 'Напрямую' },
  { value: 'proxy', label: 'Через VPN' },
  { value: 'block', label: 'Блокировать' },
]

function kindLabel(kind: string) {
  return ruleKindOptions.find((o) => o.value === kind)?.label ?? kind
}

function targetLabel(target: string) {
  return ruleTargetOptions.find((o) => o.value === target)?.label ?? target
}

function targetTone(target: string) {
  if (target === 'direct') return 'bg-emerald-400/10 text-emerald-300'
  if (target === 'block') return 'bg-rose-400/10 text-rose-300'
  return 'bg-sky-400/10 text-sky-300'
}

function addRule() {
  const val = ruleValue.value.trim()
  if (!val) return
  customRules.value = [...customRules.value, { kind: ruleKind.value, value: val, target: ruleTarget.value }]
  ruleValue.value = ''
}

function addPresetRule(kind: string, value: string, target: string) {
  if (customRules.value.some((r) => r.kind === kind && r.value === value)) return
  customRules.value = [...customRules.value, { kind, value, target }]
}

const routingPresets = [
  { title: 'Discord', kind: 'domain_suffix', value: 'discord.com', target: 'proxy' },
  { title: 'YouTube', kind: 'domain_suffix', value: 'youtube.com', target: 'proxy' },
  { title: 'Telegram', kind: 'process_name', value: 'Telegram.exe', target: 'proxy' },
  { title: 'Браузер напрямую', kind: 'process_name', value: 'msedge.exe', target: 'direct' },
]

function addRoutingPreset(preset: (typeof routingPresets)[number]) {
  addPresetRule(preset.kind, preset.value, preset.target)
  saved.value = `Добавлено правило: ${preset.title}`
}

const profileFile = ref<HTMLInputElement | null>(null)
const profileTransferStatus = ref('')
async function exportProfiles() {
  try {
    const data = await CoreService.ExportProfiles()
    const blob = new Blob([data], { type: 'application/json' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = 'kary-profiles.json'
    a.click()
    URL.revokeObjectURL(a.href)
    profileTransferStatus.value = 'Профили экспортированы. Ссылки и ключи доступа в файл не включены.'
  } catch (e: any) {
    profileTransferStatus.value = String(e?.message ?? e)
  }
}
async function importProfiles(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    const count = await CoreService.ImportProfiles(await file.text())
    await store.refreshAll()
    profileTransferStatus.value = `Импортировано профилей: ${count}`
  } catch (e: any) {
    profileTransferStatus.value = String(e?.message ?? e)
  } finally {
    input.value = ''
  }
}

function removeRule(idx: number) {
  customRules.value = customRules.value.filter((_, i) => i !== idx)
}
const saved = ref('')
const failed = ref(false)
const checkingUpdate = ref(false)
const downloadingUpdate = ref(false)
const availableUpdate = ref<UpdateInfo | null>(null)
const updateStatus = ref('')
const downloadLoaded = ref(0)
const downloadTotal = ref(0)
const downloadPercent = ref(-1)
let unsubUpdateProgress: (() => void) | undefined

const updateHasTotal = computed(() => downloadTotal.value > 0)
const updatePercent = computed(() =>
  downloadPercent.value >= 0 ? Math.min(100, Math.round(downloadPercent.value)) : 0,
)

onMounted(async () => {
  try {
    processNames.value = (await CoreService.ListProcesses()) ?? []
  } catch {
    processNames.value = []
  }
  try {
    unsubUpdateProgress = Events.On('core:update-progress', (e) => {
      if (!downloadingUpdate.value) return
      const p = e.data as { loaded: number; total: number; percent: number }
      downloadLoaded.value = p.loaded ?? 0
      downloadTotal.value = p.total ?? 0
      downloadPercent.value = p.percent ?? -1
    })
  } catch {
    // No Wails runtime in a plain browser preview.
  }
})

onBeforeUnmount(() => unsubUpdateProgress?.())

async function downloadUpdate() {
  const url = availableUpdate.value?.downloadUrl
  if (!url || downloadingUpdate.value) return
  downloadingUpdate.value = true
  downloadLoaded.value = 0
  downloadTotal.value = 0
  downloadPercent.value = -1
  updateStatus.value = 'Скачивание…'
  try {
    await CoreService.ApplyUpdate(url)
  } catch (e: any) {
    updateStatus.value = String(e?.message ?? 'Не удалось скачать обновление')
    downloadingUpdate.value = false
  }
}

async function checkUpdatesNow() {
  if (checkingUpdate.value || downloadingUpdate.value) return
  if (availableUpdate.value) {
    await downloadUpdate()
    return
  }
  checkingUpdate.value = true
  updateStatus.value = ''
  try {
    const u = await CoreService.CheckUpdate()
    if (u?.available) {
      availableUpdate.value = u
      updateStatus.value = `Доступна новая версия: ${u.version}`
    } else {
      updateStatus.value = 'У вас актуальная версия'
    }
  } catch {
    updateStatus.value = 'Не удалось проверить обновления'
  } finally {
    checkingUpdate.value = false
  }
}

watch(
  () => store.settings,
  (s) => {
    mixedPort.value = s.mixedPort
    sysProxy.value = s.systemProxy
    autostart.value = s.launchAtLogin
    pingMethod.value = (s as any).pingMethod || 'proxy_get'
    pingDisplay.value = (s as any).pingDisplay || 'ms'
    betaChannel.value = Boolean((s as any).betaChannel)
    tunMode.value = Boolean((s as any).tunMode)
    killSwitch.value = Boolean((s as any).killSwitch)
    dnsMode.value = (s as any).dnsMode || 'system'
    dnsServer.value = (s as any).dnsServer || ''
    fakeIP.value = Boolean((s as any).fakeIP)
    splitDNS.value = Boolean((s as any).splitDNS)
    autoConnect.value = Boolean((s as any).autoConnect)
    startMinimized.value = Boolean((s as any).startMinimized)
    allowLAN.value = Boolean((s as any).allowLAN)
    tunMTU.value = Number((s as any).tunMTU) || 9000
    logLevel.value = (s as any).logLevel || 'warn'
    bypassLAN.value = (s as any).bypassLAN ?? true
    bypassRU.value = Boolean((s as any).bypassRU)
    customRules.value = Array.isArray((s as any).customRules) ? [...(s as any).customRules] : []
  },
  { deep: true },
)

async function save() {
  saved.value = ''
  failed.value = false
  try {
    await store.saveSettings({
      mixedPort: Number(mixedPort.value) || 2080,
      systemProxy: sysProxy.value,
      launchAtLogin: autostart.value,
      pingMethod: pingMethod.value,
      pingDisplay: pingDisplay.value,
      betaChannel: betaChannel.value,
      tunMode: tunMode.value,
      killSwitch: killSwitch.value,
      dnsMode: dnsMode.value,
      dnsServer: dnsServer.value,
      fakeIP: fakeIP.value,
      splitDNS: splitDNS.value,
      autoConnect: autoConnect.value,
      startMinimized: startMinimized.value,
      allowLAN: allowLAN.value,
      tunMTU: Number(tunMTU.value) || 9000,
      logLevel: logLevel.value,
      bypassLAN: bypassLAN.value,
      bypassRU: bypassRU.value,
      customRules: customRules.value,
    } as any)
    saved.value = 'Сохранено'
  } catch (e: any) {
    failed.value = true
    saved.value = String(e?.message ?? e)
  }
  setTimeout(() => (saved.value = ''), 3000)
}
</script>

<template>
  <section class="h-full overflow-y-auto">
    <div class="mx-auto w-full max-w-[680px] px-8 pt-6 pb-24">
      <div class="flex items-center justify-between gap-3">
        <div class="flex min-w-0 items-center gap-3">
          <button
            v-if="section !== 'menu'"
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-white/10 bg-white/[0.04] text-white/60 transition hover:border-white/25 hover:text-white"
            title="Назад к разделам"
            @click="section = 'menu'"
          >
            <svg width="14" height="14" viewBox="0 0 16 16" fill="none">
              <path
                d="m10 3-5 5 5 5"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </button>
          <div class="min-w-0">
            <h1 class="truncate text-[17px] font-semibold tracking-tight text-white/95">
              {{ sectionMeta?.title ?? 'Настройки' }}
            </h1>
            <p class="mt-0.5 truncate text-[12px] text-white/45">
              {{ sectionMeta?.hint ?? 'настройки по разделам' }}
            </p>
          </div>
        </div>
        <button
          class="flex shrink-0 items-center justify-center gap-1.5 rounded-full px-4 py-1.5 text-[12px] font-semibold transition-all duration-300 active:scale-[0.97]"
          :class="saved && !failed ? 'bg-emerald-500 text-white' : 'bg-white text-[#050506] hover:bg-white/90'"
          @click="save"
        >
          <svg v-if="saved && !failed" width="13" height="13" viewBox="0 0 16 16" fill="none">
            <motion.path
              d="M3 8.5 6.5 12 13 4.5"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              :initial="{ pathLength: 0 }"
              :animate="{ pathLength: 1 }"
              :transition="{ duration: 0.35, ease: 'easeOut' }"
            />
          </svg>
          <span>{{ saved && !failed ? 'Сохранено' : 'Сохранить' }}</span>
        </button>
      </div>

      <p v-if="saved" class="mt-3 text-right text-[11.5px]" :class="failed ? 'text-red-400' : 'text-emerald-400'">
        {{ saved }}
      </p>

      <div v-if="section === 'menu'" class="mt-6 space-y-2">
        <button
          v-for="s in sections"
          :key="s.id"
          class="flex w-full items-center gap-3 rounded-2xl border border-white/[0.08] bg-white/[0.03] px-4 py-3 text-left transition-all duration-200 hover:border-white/20 hover:bg-white/[0.06] active:scale-[0.99]"
          @click="section = s.id"
        >
          <span
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-black/40 text-white/70"
          >
            <svg width="17" height="17" viewBox="0 0 20 20" fill="none">
              <path
                :d="s.icon"
                stroke="currentColor"
                stroke-width="1.4"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </span>
          <span class="min-w-0 flex-1">
            <span class="block text-[13px] font-medium text-white/90">{{ s.title }}</span>
            <span class="mt-0.5 block truncate text-[11.5px] text-white/45">{{ s.hint }}</span>
          </span>
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none" class="shrink-0 text-white/30">
            <path
              d="m6 3 5 5-5 5"
              stroke="currentColor"
              stroke-width="1.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>

      <!-- Сеть -->
      <div v-if="section === 'network'" class="mt-6">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Сеть</div>
        <div
          class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]"
        >
          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Системный прокси</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">
                прописывать 127.0.0.1:{{ mixedPort }} при подключении
              </div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="sysProxy ? 'bg-emerald-500' : 'bg-white/15'"
              @click="sysProxy = !sysProxy"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="sysProxy ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Mixed-порт</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">SOCKS5 + HTTP на одном порту</div>
            </div>
            <input
              v-model.number="mixedPort"
              type="number"
              class="w-24 rounded-lg border border-white/10 bg-black/40 px-3 py-1.5 text-right text-[13px] tabular-nums text-white/90 outline-none focus:border-white/30"
            />
          </div>

          <div class="px-4 py-3.5">
            <div class="flex items-center justify-between gap-4">
              <div>
                <div class="text-[13px] font-medium text-white/90">TUN-режим (системный VPN)</div>
                <div class="mt-0.5 text-[11.5px] text-white/45">
                  заворачивает весь трафик ПК (игры, Discord); нужны права админа
                </div>
              </div>
              <button
                class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
                :class="tunMode ? 'bg-emerald-500' : 'bg-white/15'"
                @click="toggleTun"
              >
                <span
                  class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                  :class="tunMode ? 'left-[22px]' : 'left-0.5'"
                />
              </button>
            </div>
            <div
              v-if="needAdminPrompt"
              class="mt-3 flex items-center justify-between gap-3 rounded-xl border border-amber-400/25 bg-amber-400/10 px-3.5 py-2.5"
            >
              <span class="text-[11.5px] text-amber-200/90">Для работы TUN-режима нужны права администратора</span>
              <button
                class="shrink-0 rounded-full bg-amber-300/20 px-3 py-1 text-[11px] font-semibold text-amber-100 transition hover:bg-amber-300/30"
                @click="restartAsAdmin"
              >
                Запустить от админа
              </button>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5" :class="{ 'opacity-50': tunMode }">
            <div>
              <div class="text-[13px] font-medium text-white/90">Защита системного прокси</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">
                {{
                  tunMode
                    ? 'В TUN-режиме не применяется: системный прокси там не используется.'
                    : 'При сбое ядра направляет системный прокси на недоступный адрес. Приложения, обходящие его, могут выйти в сеть напрямую.'
                }}
              </div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95 disabled:cursor-not-allowed"
              :class="killSwitch ? 'bg-rose-500' : 'bg-white/15'"
              :disabled="tunMode"
              @click="killSwitch = !killSwitch"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="killSwitch ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="px-4 py-3.5">
            <div class="mb-2 flex items-center justify-between">
              <span class="text-[13px] font-medium text-white/90">DNS</span>
              <span class="text-[10.5px] text-white/40">применяется после сохранения</span>
            </div>
            <div class="flex flex-wrap gap-2">
              <StyledSelect v-model="dnsMode" :options="dnsModeOptions" class="min-w-[150px]" />
              <input
                v-model="dnsServer"
                :disabled="dnsMode === 'system'"
                type="text"
                placeholder="cloudflare-dns.com или 1.1.1.1"
                class="min-w-[160px] flex-1 rounded-xl border border-white/10 bg-black/50 px-3 py-1.5 text-[12px] text-white/90 outline-none transition focus:border-white/30 disabled:opacity-40"
              />
            </div>
            <div class="mt-3 space-y-2">
              <div class="flex items-center justify-between gap-4">
                <div>
                  <div class="text-[12px] text-white/80">Fake IP</div>
                  <div class="text-[11px] text-white/40">меньше утечек DNS, быстрее первый запрос</div>
                </div>
                <button
                  class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300"
                  :class="fakeIP ? 'bg-emerald-500' : 'bg-white/15'"
                  @click="fakeIP = !fakeIP"
                >
                  <span
                    class="absolute top-0.5 h-5 w-5 rounded-full bg-white transition-all duration-300"
                    :class="fakeIP ? 'left-[22px]' : 'left-0.5'"
                  />
                </button>
              </div>
              <div class="flex items-center justify-between gap-4">
                <div>
                  <div class="text-[12px] text-white/80">Split DNS для .cn</div>
                  <div class="text-[11px] text-white/40">китайские домены резолвить локально</div>
                </div>
                <button
                  class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300"
                  :class="splitDNS ? 'bg-emerald-500' : 'bg-white/15'"
                  @click="splitDNS = !splitDNS"
                >
                  <span
                    class="absolute top-0.5 h-5 w-5 rounded-full bg-white transition-all duration-300"
                    :class="splitDNS ? 'left-[22px]' : 'left-0.5'"
                  />
                </button>
              </div>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Автозапуск с системой</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">запускать KARY при входе в Windows</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="autostart ? 'bg-emerald-500' : 'bg-white/15'"
              @click="autostart = !autostart"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="autostart ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Автоподключение</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">подключаться автоматически при запуске приложения</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="autoConnect ? 'bg-emerald-500' : 'bg-white/15'"
              @click="autoConnect = !autoConnect"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="autoConnect ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Запуск в трее</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">сворачивать окно в трей при старте</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="startMinimized ? 'bg-emerald-500' : 'bg-white/15'"
              @click="startMinimized = !startMinimized"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="startMinimized ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Доступ из локальной сети (Allow LAN)</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">слушать mixed-прокси на 0.0.0.0 вместо 127.0.0.1</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="allowLAN ? 'bg-emerald-500' : 'bg-white/15'"
              @click="allowLAN = !allowLAN"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="allowLAN ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Обход локальной сети (LAN)</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">направлять приватные IP-адреса напрямую</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="bypassLAN ? 'bg-emerald-500' : 'bg-white/15'"
              @click="bypassLAN = !bypassLAN"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="bypassLAN ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Обход RU-доменов</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">направлять .ru и .рф напрямую без VPN</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="bypassRU ? 'bg-emerald-500' : 'bg-white/15'"
              @click="bypassRU = !bypassRU"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="bypassRU ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">MTU для TUN</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">размер пакета в TUN-режиме (1280–65535)</div>
            </div>
            <input
              v-model.number="tunMTU"
              type="number"
              min="1280"
              max="65535"
              class="w-24 rounded-xl border border-white/10 bg-black/50 px-3 py-1.5 text-right text-[12.5px] text-white/90 outline-none transition focus:border-white/30"
            />
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Уровень логов ядра</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">детализация логов sing-box</div>
            </div>
            <StyledSelect v-model="logLevel" :options="logLevelOptions" class="min-w-[190px]" />
          </div>
        </div>
      </div>

      <!-- Пинг -->
      <div v-if="section === 'ping'" class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Пинг</div>
        <div
          class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]"
        >
          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Метод проверки</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">TCP и ICMP работают при выключенном VPN</div>
            </div>
            <div class="relative flex items-center gap-1 rounded-xl bg-black/40 p-1">
              <button
                v-for="m in [
                  { id: 'proxy_get', label: 'GET' },
                  { id: 'proxy_head', label: 'HEAD' },
                  { id: 'tcp', label: 'TCP' },
                  { id: 'icmp', label: 'ICMP' },
                ]"
                :key="m.id"
                class="relative z-10 rounded-lg px-2.5 py-1 text-[11.5px] font-medium transition-colors duration-200"
                :class="pingMethod === m.id ? 'text-[#050506]' : 'text-white/60 hover:text-white'"
                @click="pingMethod = m.id"
              >
                <motion.span
                  v-if="pingMethod === m.id"
                  layout-id="ping-method-pill"
                  class="absolute inset-0 -z-10 rounded-lg bg-white shadow-sm"
                  :transition="{ type: 'spring', stiffness: 420, damping: 24, mass: 0.9 }"
                />
                {{ m.label }}
              </button>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Отображение в списке</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">вид задержки возле серверов</div>
            </div>
            <div class="relative flex items-center gap-1 rounded-xl bg-black/40 p-1">
              <button
                v-for="d in [
                  { id: 'dot', label: 'Значок' },
                  { id: 'ms', label: 'Время' },
                  { id: 'both', label: 'Оба' },
                ]"
                :key="d.id"
                class="relative z-10 rounded-lg px-2.5 py-1 text-[11.5px] font-medium transition-colors duration-200"
                :class="pingDisplay === d.id ? 'text-[#050506]' : 'text-white/60 hover:text-white'"
                @click="pingDisplay = d.id"
              >
                <motion.span
                  v-if="pingDisplay === d.id"
                  layout-id="ping-display-pill"
                  class="absolute inset-0 -z-10 rounded-lg bg-white shadow-sm"
                  :transition="{ type: 'spring', stiffness: 420, damping: 24, mass: 0.9 }"
                />
                {{ d.label }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Маршрутизация (Split Tunneling) -->
      <div v-if="section === 'routing'" class="mt-5">
        <div class="mb-2 flex items-center justify-between px-1">
          <div>
            <span class="text-[11px] font-medium text-white/45">Мастер правил маршрутизации</span>
            <p class="mt-0.5 text-[10px] text-white/30">Выбери приложение или домен, затем направление трафика</p>
          </div>
          <div class="flex gap-1.5">
            <button
              class="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-0.5 text-[10.5px] text-white/65 transition hover:bg-white/[0.1] hover:text-white"
              @click="addPresetRule('domain_suffix', '.ru', 'direct')"
            >
              + .ru напрямую
            </button>
            <button
              class="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-0.5 text-[10.5px] text-white/65 transition hover:bg-white/[0.1] hover:text-white"
              @click="addPresetRule('domain_suffix', 'discord.com', 'proxy')"
            >
              + discord.com через VPN
            </button>
          </div>
        </div>
        <div class="mb-3 flex flex-wrap gap-1.5">
          <button
            v-for="preset in routingPresets"
            :key="preset.title"
            class="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[10.5px] text-white/65 hover:bg-white/[0.1]"
            @click="addRoutingPreset(preset)"
          >
            + {{ preset.title }} · {{ preset.target === 'proxy' ? 'VPN' : 'напрямую' }}
          </button>
        </div>
        <div class="rounded-2xl border border-white/[0.08] bg-white/[0.03] p-3.5">
          <div class="flex flex-wrap items-center gap-2">
            <StyledSelect v-model="ruleKind" :options="ruleKindOptions" class="min-w-[168px]" />
            <div class="relative min-w-[140px] flex-1">
              <input
                v-model="ruleValue"
                type="text"
                placeholder="example.com, 1.2.3.0/24, CN или youtube"
                class="w-full rounded-xl border border-white/10 bg-black/50 px-3 py-1.5 text-[12px] text-white/90 outline-none transition focus:border-white/30 focus:bg-white/[0.05]"
                @focus="processSuggestionsOpen = ruleKind === 'process_name'"
                @blur="processSuggestionsOpen = false"
                @keyup.enter="addRule"
                @keydown.esc="processSuggestionsOpen = false"
              />
              <Transition name="styled-select">
                <div
                  v-if="ruleKind === 'process_name' && processSuggestionsOpen && processSuggestions.length"
                  class="absolute left-0 top-[calc(100%+6px)] z-50 max-h-56 min-w-full overflow-y-auto rounded-xl border border-white/[0.14] bg-[#141419] p-1 shadow-[0_16px_44px_rgba(0,0,0,0.75)]"
                  role="listbox"
                >
                  <button
                    v-for="name in processSuggestions"
                    :key="name"
                    type="button"
                    class="w-full rounded-lg px-2.5 py-1.5 text-left text-[12px] text-white/70 transition-colors hover:bg-white/[0.08] hover:text-white"
                    role="option"
                    @mousedown.prevent
                    @click="chooseProcessSuggestion(name)"
                  >
                    {{ name }}
                  </button>
                </div>
              </Transition>
            </div>
            <StyledSelect v-model="ruleTarget" :options="ruleTargetOptions" class="min-w-[132px]" />
            <button
              class="flex h-[31px] w-[31px] items-center justify-center rounded-xl bg-white text-[17px] font-medium leading-none text-[#050506] transition hover:bg-white/90 active:scale-95"
              title="Добавить правило"
              @click="addRule"
            >
              +
            </button>
          </div>

          <p class="mt-2.5 text-[10.5px] leading-relaxed text-white/35">
            GEOIP и GEOSITE используют внешние rule-set из meta-rules-dat и загружаются при старте ядра.
          </p>

          <div
            v-if="customRules.length"
            class="mt-3 divide-y divide-white/[0.06] rounded-xl border border-white/[0.06] bg-black/25"
          >
            <div
              v-for="(r, idx) in customRules"
              :key="idx"
              draggable="true"
              class="flex items-center justify-between px-3 py-2 text-[12px] transition-colors"
              :class="[r.disabled ? 'opacity-40' : '', dragIndex === idx ? 'bg-white/[0.08]' : '']"
              @dragstart="dragIndex = idx"
              @dragover.prevent
              @drop="onRuleDrop(idx)"
              @dragend="dragIndex = null"
            >
              <div class="flex min-w-0 items-center gap-2">
                <span class="cursor-grab text-[13px] leading-none text-white/25 hover:text-white/60" title="Перетащить"
                  >⠿</span
                >
                <button
                  class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-[10px] transition hover:bg-white/[0.08]"
                  :class="r.disabled ? 'text-white/25' : 'text-emerald-300'"
                  :title="r.disabled ? 'Включить правило' : 'Выключить правило'"
                  @click="r.disabled = !r.disabled"
                >
                  ●
                </button>
                <span class="shrink-0 rounded-md bg-white/[0.07] px-1.5 py-0.5 text-[10px] text-white/55">
                  {{ kindLabel(r.kind) }}
                </span>
                <span class="truncate font-medium text-white/90" :class="r.disabled ? 'line-through' : ''">{{
                  r.value
                }}</span>
              </div>
              <div class="flex shrink-0 items-center gap-1.5">
                <span class="rounded-full px-2 py-0.5 text-[10px] font-medium" :class="targetTone(r.target)">
                  {{ targetLabel(r.target) }}
                </span>
                <button
                  class="flex h-5 w-5 items-center justify-center rounded text-[11px] text-white/30 transition hover:bg-white/[0.08] hover:text-white"
                  title="Выше"
                  @click="moveRule(idx, idx - 1)"
                >
                  ↑
                </button>
                <button
                  class="flex h-5 w-5 items-center justify-center rounded text-[11px] text-white/30 transition hover:bg-white/[0.08] hover:text-white"
                  title="Ниже"
                  @click="moveRule(idx, idx + 1)"
                >
                  ↓
                </button>
                <button
                  class="flex h-5 w-5 items-center justify-center rounded-full text-[11px] text-white/35 transition hover:bg-white/[0.08] hover:text-rose-400"
                  title="Удалить правило"
                  @click="removeRule(idx)"
                >
                  ✕
                </button>
              </div>
            </div>
          </div>
          <p v-else class="mt-2.5 text-[11.5px] text-white/40">
            Правила применяются после нажатия «Сохранить» (при активном VPN потребуется переподключение).
          </p>
        </div>
      </div>

      <!-- Другое -->
      <div v-if="section === 'other'" class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Другое</div>
        <div
          class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]"
        >
          <div class="px-4 py-3.5">
            <div class="text-[13px] font-medium text-white/90">Перенос профилей</div>
            <p class="mt-0.5 text-[11px] text-white/45">
              Экспорт не включает URL подписок и ключи. Перед обновлением профиль автоматически сохраняется в backups.
            </p>
            <div class="mt-3 flex flex-wrap gap-2">
              <button
                class="rounded-lg border border-white/10 px-3 py-1.5 text-[11px] text-white/75 hover:bg-white/[0.06]"
                @click="exportProfiles"
              >
                Экспортировать JSON
              </button>
              <button
                class="rounded-lg border border-white/10 px-3 py-1.5 text-[11px] text-white/75 hover:bg-white/[0.06]"
                @click="profileFile?.click()"
              >
                Импортировать JSON
              </button>
              <input
                ref="profileFile"
                type="file"
                accept="application/json,.json"
                class="hidden"
                @change="importProfiles"
              />
            </div>
            <p v-if="profileTransferStatus" class="mt-2 text-[10.5px] text-white/50">{{ profileTransferStatus }}</p>
          </div>
          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Бета-версии (Pre-release)</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">
                получать тестовые сборки до выхода стабильного релиза
              </div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors duration-300 active:scale-95"
              :class="betaChannel ? 'bg-emerald-500' : 'bg-white/15'"
              @click="betaChannel = !betaChannel"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-all duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                :class="betaChannel ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>
          <button
            class="flex w-full items-center justify-between px-4 py-3.5 text-left text-[13px] font-medium text-white/90 transition hover:bg-white/[0.04] disabled:opacity-50"
            :disabled="checkingUpdate || downloadingUpdate"
            @click="checkUpdatesNow"
          >
            <span>
              {{
                checkingUpdate
                  ? 'Проверка обновлений…'
                  : downloadingUpdate
                    ? 'Скачивание…'
                    : availableUpdate
                      ? 'Скачать обновление'
                      : 'Проверить обновления'
              }}
            </span>
            <span class="text-[11.5px] text-white/45">{{ updateStatus || '›' }}</span>
          </button>
          <div v-if="availableUpdate || downloadingUpdate" class="border-t border-white/[0.06] px-4 py-3.5">
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <div class="text-[12.5px] font-medium text-white/90">KARY {{ availableUpdate?.version }}</div>
                <div class="mt-0.5 truncate text-[11px] text-white/45">
                  {{
                    downloadingUpdate
                      ? updateHasTotal
                        ? `${fmtBytes(downloadLoaded)} / ${fmtBytes(downloadTotal)}`
                        : `${fmtBytes(downloadLoaded)} загружено`
                      : 'нажмите «Скачать», чтобы установить'
                  }}
                </div>
              </div>
              <button
                v-if="!downloadingUpdate"
                class="shrink-0 rounded-full bg-white px-3 py-1.5 text-[11.5px] font-semibold text-[#050506] transition hover:bg-white/90"
                @click="downloadUpdate"
              >
                Скачать
              </button>
              <span v-else class="shrink-0 text-[12px] font-semibold tabular-nums text-emerald-300">
                {{ updateHasTotal ? `${updatePercent}%` : '…' }}
              </span>
            </div>
            <div v-if="downloadingUpdate" class="mt-3 h-1.5 overflow-hidden rounded-full bg-white/10">
              <div
                class="h-full rounded-full bg-white transition-[width] duration-200 ease-out"
                :style="{ width: updateHasTotal ? `${Math.max(2, updatePercent)}%` : '35%' }"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- О программе -->
      <div v-if="section === 'about'" class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">О программе</div>
        <div
          class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03] text-[12.5px]"
        >
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Версия</span>
            <span class="text-white/90">{{ store.info.version || '2026.12.03' }}</span>
          </div>
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Билд</span>
            <span class="text-white/75">{{ store.info.buildVersion || 'dev' }}</span>
          </div>
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Ядро</span>
            <span class="text-white/90">sing-box {{ store.state.coreVersion }}</span>
          </div>
          <div class="flex items-center justify-between gap-4 px-4 py-3">
            <span class="text-white/50">Данные</span>
            <span class="truncate text-white/70">{{ store.info.dataDir }}</span>
          </div>
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Приветствие</span>
            <button
              type="button"
              class="rounded-lg border border-white/12 bg-white/[0.04] px-3 py-1.5 text-[12px] text-white/80 transition-colors hover:border-white/25 hover:bg-white/[0.08] hover:text-white"
              @click="store.welcome = true"
            >
              Посмотреть анимацию
            </button>
          </div>
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Бэкап настроек</span>
            <div class="flex items-center gap-2">
              <input ref="importInput" type="file" accept=".json,application/json" class="hidden" @change="importSettings" />
              <button
                type="button"
                class="rounded-lg border border-white/12 bg-white/[0.04] px-3 py-1.5 text-[12px] text-white/80 transition-colors hover:border-white/25 hover:bg-white/[0.08] hover:text-white"
                @click="exportSettings"
              >
                Экспорт JSON
              </button>
              <button
                type="button"
                class="rounded-lg border border-white/12 bg-white/[0.04] px-3 py-1.5 text-[12px] text-white/80 transition-colors hover:border-white/25 hover:bg-white/[0.08] hover:text-white"
                @click="importInput?.click()"
              >
                Импорт JSON
              </button>
            </div>
          </div>
        </div>
      </div>

      <button
        v-if="section !== 'menu'"
        class="mt-6 text-[11.5px] text-white/45 transition-colors hover:text-white"
        @click="section = 'menu'"
      >
        ← Назад к разделам
      </button>
    </div>
  </section>
</template>
