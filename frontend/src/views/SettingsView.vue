<script setup lang="ts">
import { ref, watch } from 'vue'
import { motion } from 'motion-v'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()
const mixedPort = ref(store.settings.mixedPort)
const sysProxy = ref(store.settings.systemProxy)
const autostart = ref(store.settings.launchAtLogin)
const pingMethod = ref((store.settings as any).pingMethod || 'proxy_get')
const pingDisplay = ref((store.settings as any).pingDisplay || 'ms')
const betaChannel = ref(Boolean((store.settings as any).betaChannel))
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
            <span class="text-white/90">{{ store.info.appVersion || '2026.12.03' }}</span>
          </div>
          <div class="flex items-center justify-between px-4 py-3">
            <span class="text-white/50">Ядро</span>
            <span class="text-white/90">sing-box {{ store.state.coreVersion }}</span>
          </div>
          <div class="flex items-center justify-between gap-4 px-4 py-3">
            <span class="text-white/50">Данные</span>
            <span class="truncate text-white/70">{{ store.info.dataDir }}</span>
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
    </div>
  </section>
</template>
