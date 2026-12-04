<script setup lang="ts">
import { ref, watch } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'
import StyledSelect from '../components/StyledSelect.vue'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()
const mixedPort = ref(store.settings.mixedPort)
const sysProxy = ref(store.settings.systemProxy)
const autostart = ref(store.settings.launchAtLogin)
const pingMethod = ref((store.settings as any).pingMethod || 'proxy_get')
const pingDisplay = ref((store.settings as any).pingDisplay || 'ms')
const betaChannel = ref(Boolean((store.settings as any).betaChannel))
const tunMode = ref(Boolean((store.settings as any).tunMode))
const needAdminPrompt = ref(false)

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
      customRules: customRules.value,
    } as any)
    await CoreService.RestartAsAdmin()
  } catch (e: any) {
    failed.value = true
    saved.value = String(e?.message ?? e)
  }
}
const customRules = ref<Array<{ kind: string; value: string; target: string }>>(
  Array.isArray((store.settings as any).customRules) ? [...(store.settings as any).customRules] : [],
)
const ruleKind = ref('domain_suffix')
const ruleValue = ref('')
const ruleTarget = ref('direct')

const ruleKindOptions = [
  { value: 'domain_suffix', label: 'Домен / суффикс' },
  { value: 'ip_cidr', label: 'IP / CIDR' },
  { value: 'process_name', label: 'Процесс (.exe)' },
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

function removeRule(idx: number) {
  customRules.value = customRules.value.filter((_, i) => i !== idx)
}
const saved = ref('')
const failed = ref(false)
const checkingUpdate = ref(false)
const updateStatus = ref('')

async function checkUpdatesNow() {
  if (checkingUpdate.value) return
  checkingUpdate.value = true
  updateStatus.value = ''
  try {
    const u = await CoreService.CheckUpdate()
    if (u?.available) {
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
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-[17px] font-semibold tracking-tight text-white/95">Настройки</h1>
          <p class="mt-0.5 text-[12px] text-white/45">сеть, пинг и параметры приложения</p>
        </div>
        <button
          class="flex items-center justify-center gap-1.5 rounded-full px-4 py-1.5 text-[12px] font-semibold transition-all duration-300 active:scale-[0.97]"
          :class="
            saved && !failed
              ? 'bg-emerald-500 text-white'
              : 'bg-white text-[#050506] hover:bg-white/90'
          "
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

      <p
        v-if="saved"
        class="mt-3 text-right text-[11.5px]"
        :class="failed ? 'text-red-400' : 'text-emerald-400'"
      >
        {{ saved }}
      </p>

      <!-- Сеть -->
      <div class="mt-6">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Сеть</div>
        <div class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]">
          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Системный прокси</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">прописывать 127.0.0.1:{{ mixedPort }} при подключении</div>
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
                <div class="mt-0.5 text-[11.5px] text-white/45">заворачивает весь трафик ПК (игры, Discord); нужны права админа</div>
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
        </div>
      </div>

      <!-- Пинг -->
      <div class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Пинг</div>
        <div class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]">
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
      <div class="mt-5">
        <div class="mb-2 flex items-center justify-between px-1">
          <span class="text-[11px] font-medium text-white/45">Правила маршрутизации</span>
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
        <div class="rounded-2xl border border-white/[0.08] bg-white/[0.03] p-3.5">
          <div class="flex flex-wrap items-center gap-2">
            <StyledSelect v-model="ruleKind" :options="ruleKindOptions" class="min-w-[168px]" />
            <input
              v-model="ruleValue"
              type="text"
              placeholder="example.com или chrome.exe"
              class="min-w-[140px] flex-1 rounded-xl border border-white/10 bg-black/50 px-3 py-1.5 text-[12px] text-white/90 outline-none transition focus:border-white/30 focus:bg-white/[0.05]"
              @keyup.enter="addRule"
            />
            <StyledSelect v-model="ruleTarget" :options="ruleTargetOptions" class="min-w-[132px]" />
            <button
              class="flex h-[31px] w-[31px] items-center justify-center rounded-xl bg-white text-[17px] font-medium leading-none text-[#050506] transition hover:bg-white/90 active:scale-95"
              title="Добавить правило"
              @click="addRule"
            >
              +
            </button>
          </div>

          <div v-if="customRules.length" class="mt-3 divide-y divide-white/[0.06] rounded-xl border border-white/[0.06] bg-black/25">
            <div
              v-for="(r, idx) in customRules"
              :key="idx"
              class="flex items-center justify-between px-3 py-2 text-[12px]"
            >
              <div class="flex min-w-0 items-center gap-2">
                <span class="shrink-0 rounded-md bg-white/[0.07] px-1.5 py-0.5 text-[10px] text-white/55">
                  {{ kindLabel(r.kind) }}
                </span>
                <span class="truncate font-medium text-white/90">{{ r.value }}</span>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <span class="rounded-full px-2 py-0.5 text-[10px] font-medium" :class="targetTone(r.target)">
                  {{ targetLabel(r.target) }}
                </span>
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
      <div class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">Другое</div>
        <div class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03]">
          <div class="flex items-center justify-between gap-4 px-4 py-3.5">
            <div>
              <div class="text-[13px] font-medium text-white/90">Бета-версии (Pre-release)</div>
              <div class="mt-0.5 text-[11.5px] text-white/45">получать тестовые сборки до выхода стабильного релиза</div>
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
            :disabled="checkingUpdate"
            @click="checkUpdatesNow"
          >
            <span>{{ checkingUpdate ? 'Проверка обновлений…' : 'Проверить обновления' }}</span>
            <span class="text-[11.5px] text-white/45">{{ updateStatus || '›' }}</span>
          </button>
        </div>
      </div>

      <!-- О программе -->
      <div class="mt-5">
        <div class="mb-2 px-1 text-[11px] font-medium text-white/45">О программе</div>
        <div class="divide-y divide-white/[0.06] overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.03] text-[12.5px]">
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
        </div>
      </div>
    </div>
  </section>
</template>
