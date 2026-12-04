<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { CoreService } from '../bindings/github.com/nsvl/kary'
import type { UpdateInfo } from '../bindings/github.com/nsvl/kary/models'
import TitleBar from './components/TitleBar.vue'
import WelcomeOverlay from './components/WelcomeOverlay.vue'
import Sidebar from './components/Sidebar.vue'
import HomeView from './views/HomeView.vue'
import ServersView from './views/ServersView.vue'
import LogsView from './views/LogsView.vue'
import SettingsView from './views/SettingsView.vue'
import TrayView from './views/TrayView.vue'
import { useCore } from './stores/core'
import { fmtBytes } from './lib/format'

interface UpdateProgressData {
  loaded: number
  total: number
  percent: number
}

interface AppNotice {
  title: string
  body: string
}

const store = useCore()
const showSidebar = ref(true)
const isTray = window.location.hash === '#/tray'
const isMobile = Boolean((window as any).KaryAndroid) || /Android|iPhone|iPad/i.test(navigator.userAgent)
const updateInfo = ref<UpdateInfo | null>(null)
const updating = ref(false)
const updateErr = ref('')
const updateProgress = ref<UpdateProgressData | null>(null)
const ctxMenu = ref<{ x: number; y: number } | null>(null)
const notice = ref<AppNotice | null>(null)
let unsubUpdateProgress: (() => void) | undefined
let unsubNotice: (() => void) | undefined
let noticeTimer: ReturnType<typeof setTimeout> | undefined

const updatePercent = computed(() => {
  const p = updateProgress.value?.percent ?? 0
  return p >= 0 ? Math.min(100, Math.round(p)) : 0
})
const updateHasTotal = computed(() => (updateProgress.value?.total ?? 0) > 0)

function onContextMenu(e: MouseEvent) {
  e.preventDefault()
  const w = 190
  const h = 170
  const x = Math.min(e.clientX, window.innerWidth - w - 8)
  const y = Math.min(e.clientY, window.innerHeight - h - 8)
  ctxMenu.value = { x: Math.max(8, x), y: Math.max(8, y) }
}

function closeCtx() {
  ctxMenu.value = null
}

function copySelection() {
  const sel = window.getSelection()?.toString()
  if (sel) void navigator.clipboard.writeText(sel)
  closeCtx()
}

async function installUpdate() {
  if (!updateInfo.value?.downloadUrl || updating.value) return
  updating.value = true
  updateErr.value = ''
  updateProgress.value = { loaded: 0, total: 0, percent: -1 }
  try {
    await CoreService.ApplyUpdate(updateInfo.value.downloadUrl)
  } catch (e: any) {
    updateErr.value = String(e?.message ?? e)
    updating.value = false
    updateProgress.value = null
  }
}

const views = {
  home: HomeView,
  servers: ServersView,
  logs: LogsView,
  settings: SettingsView,
}

const current = computed(() => views[store.tab])

onMounted(async () => {
  try {
    unsubUpdateProgress = Events.On('core:update-progress', (e) => {
      if (updating.value) updateProgress.value = e.data as UpdateProgressData
    })
  } catch {
    // No Wails runtime in a plain browser preview.
  }
  try {
    unsubNotice = Events.On('core:notice', (e) => {
      notice.value = e.data as AppNotice
      if (noticeTimer) clearTimeout(noticeTimer)
      noticeTimer = setTimeout(() => (notice.value = null), 6000)
    })
  } catch {
    // No Wails runtime in a plain browser preview.
  }
  try {
    await store.init()
  } catch {
    // Bindings are unavailable in a plain browser preview.
  }
  if (localStorage.getItem('kary.welcome.done') === '1' || store.profiles.length > 0) {
    localStorage.setItem('kary.welcome.done', '1')
  } else {
    store.startWelcome()
  }

  if (!isTray) {
    try {
      const u = await CoreService.CheckUpdate()
      if (u?.available) updateInfo.value = u
    } catch {
      // Ignore offline update check failures.
    }
  }
})

onBeforeUnmount(() => {
  unsubUpdateProgress?.()
  unsubNotice?.()
  if (noticeTimer) clearTimeout(noticeTimer)
})
</script>

<template>
  <TrayView v-if="isTray" />
  <div
    v-else
    class="relative flex h-screen flex-col overflow-hidden bg-base text-[13px]"
    @contextmenu="onContextMenu"
    @click="closeCtx"
  >
    <TitleBar v-if="!isMobile" />
    <div class="flex min-h-0 flex-1">
      <main class="relative min-w-0 flex-1">
        <Transition name="fade" mode="out-in">
          <component :is="current" :key="store.tab" />
        </Transition>
      </main>
    </div>
    <Sidebar />

    <Transition name="welcome-exit">
      <WelcomeOverlay v-if="store.welcome" @done="store.finishWelcome" />
    </Transition>

    <!-- Кастомное контекстное меню -->
    <div
      v-if="ctxMenu"
      class="fixed z-[100] w-44 rounded-2xl border border-white/[0.14] bg-white/[0.06] p-1.5 text-[12px] text-white/90 shadow-[0_16px_48px_rgba(0,0,0,0.65),inset_0_1px_0_rgba(255,255,255,0.15)] backdrop-blur-3xl backdrop-saturate-150"
      :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }"
      @click.stop
    >
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="copySelection"
      >
        Копировать
      </button>
      <div class="my-1 border-t border-white/[0.07]" />
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="store.tab = 'home'; closeCtx()"
      >
        Главная
      </button>
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="store.tab = 'servers'; closeCtx()"
      >
        Серверы
      </button>
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="store.tab = 'settings'; closeCtx()"
      >
        Настройки
      </button>
    </div>

    <!-- Модалка новой версии -->
    <Transition name="fade">
      <div
        v-if="updateInfo"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/65 p-6 backdrop-blur-lg"
        @click.self="!updating && (updateInfo = null)"
      >
        <div class="w-full max-w-[420px] rounded-[28px] border border-white/[0.14] bg-gradient-to-b from-[#14141b]/95 to-[#09090d]/95 p-6 shadow-[0_24px_80px_rgba(0,0,0,0.85)] ring-1 ring-white/[0.05] backdrop-blur-2xl">
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3.5">
              <img src="/logo.png" alt="KARY" class="h-11 w-11 rounded-2xl shadow-lg ring-1 ring-white/15" />
              <div>
                <span
                  class="rounded-full px-2.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider"
                  :class="
                    updateInfo.prerelease
                      ? 'bg-amber-400/15 text-amber-300'
                      : 'bg-emerald-400/15 text-emerald-300'
                  "
                >
                  {{ updateInfo.prerelease ? 'Бета-версия' : 'Новое обновление' }}
                </span>
                <h3 class="mt-1.5 text-[16px] font-semibold tracking-tight text-white">
                  KARY {{ updateInfo.version }}
                </h3>
              </div>
            </div>
            <button
              v-if="!updating"
              class="flex h-7 w-7 items-center justify-center rounded-full border border-white/10 bg-white/[0.05] text-white/55 transition hover:bg-white/[0.12] hover:text-white"
              @click="updateInfo = null"
            >
              ✕
            </button>
          </div>

          <div
            v-if="updateInfo.notes"
            class="mt-4 max-h-44 overflow-y-auto whitespace-pre-wrap rounded-2xl border border-white/[0.08] bg-black/35 p-3.5 text-[12px] leading-relaxed text-white/75"
          >
            {{ updateInfo.notes }}
          </div>

          <p v-if="updateErr" class="mt-2.5 text-[11.5px] text-rose-400">{{ updateErr }}</p>

          <div class="mt-5 flex items-center gap-2.5">
            <button
              v-if="!updating"
              class="flex-1 rounded-full border border-white/12 py-2.5 text-[12.5px] font-medium text-white/70 transition hover:bg-white/[0.06] hover:text-white"
              @click="updateInfo = null"
            >
              Позже
            </button>
            <button
              class="flex-1 rounded-full bg-white py-2.5 text-[12.5px] font-semibold text-[#050506] shadow-[0_6px_20px_rgba(255,255,255,0.14)] transition hover:bg-white/90 active:scale-[0.98] disabled:opacity-50"
              :disabled="updating"
              @click="installUpdate"
            >
              {{ updating ? (updateHasTotal ? `Скачивание… ${updatePercent}%` : 'Скачивание…') : 'Обновить сейчас' }}
            </button>
          </div>

          <div v-if="updating" class="mt-4">
            <div class="h-1.5 overflow-hidden rounded-full bg-white/10">
              <div
                class="h-full rounded-full bg-white transition-[width] duration-200 ease-out"
                :style="{
                  width: updateHasTotal ? `${Math.max(2, updatePercent)}%` : '35%',
                }"
              />
            </div>
            <div class="mt-1.5 flex items-center justify-between text-[10.5px] text-white/45">
              <span>
                {{
                  updateHasTotal
                    ? `${fmtBytes(updateProgress?.loaded ?? 0)} / ${fmtBytes(updateProgress?.total ?? 0)}`
                    : `${fmtBytes(updateProgress?.loaded ?? 0)} загружено`
                }}
              </span>
              <span v-if="updateHasTotal">{{ updatePercent }}%</span>
            </div>
          </div>
        </div>
      </div>
    </Transition>

    <Transition name="notice">
      <div
        v-if="notice"
        class="fixed bottom-20 right-5 z-[80] w-[300px] rounded-2xl border border-white/15 bg-[#141419]/95 px-4 py-3 shadow-[0_16px_44px_rgba(0,0,0,0.75)] backdrop-blur-xl"
      >
        <div class="text-[12.5px] font-semibold text-white/95">{{ notice.title }}</div>
        <div class="mt-1 text-[11.5px] leading-relaxed text-white/60">{{ notice.body }}</div>
        <button
          class="absolute right-2.5 top-2.5 text-[11px] text-white/35 transition hover:text-white"
          @click="notice = null"
        >
          ✕
        </button>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.welcome-exit-leave-active {
  transition: opacity 0.65s cubic-bezier(0.22, 1, 0.36, 1), transform 0.65s cubic-bezier(0.22, 1, 0.36, 1);
}

.welcome-exit-leave-to {
  opacity: 0;
  transform: scale(1.03);
}

.notice-enter-active,
.notice-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.notice-enter-from,
.notice-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>
