<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Browser, Events } from '@wailsio/runtime'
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
import { renderMarkdown } from './lib/markdown'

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
const renderedUpdateNotes = computed(() => renderMarkdown(updateInfo.value?.notes ?? ''))
const conflictText = computed(() => store.conflicts.map((p) => p.name).join(', '))
const conflictBusy = ref(false)

async function killConflicts(pids: number[]) {
  if (!pids.length || conflictBusy.value) return
  conflictBusy.value = true
  try {
    await store.killConflicts(pids)
  } finally {
    conflictBusy.value = false
  }
}

function openChangelogLink(event: MouseEvent) {
  const target = event.target
  if (!(target instanceof Element)) return
  const link = target.closest<HTMLAnchorElement>('a[data-changelog-link]')
  if (!link || !/^https?:$/.test(new URL(link.href).protocol)) return
  event.preventDefault()
  void Browser.OpenURL(link.href).catch(() => undefined)
}

function openReleaseOnGitHub() {
  const version = updateInfo.value?.version
  if (!version) return
  const tag = `v${version}`
  void Browser.OpenURL(`https://github.com/rxzsu/KARY/releases/tag/${encodeURIComponent(tag)}`).catch(() => undefined)
}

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

function goTab(tab: typeof store.tab) {
  store.tab = tab
  closeCtx()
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
    <Transition name="fade">
      <div
        v-if="store.conflicts.length"
        class="mx-4 mt-3 flex shrink-0 items-center gap-3 rounded-2xl border border-amber-400/20 bg-amber-400/[0.07] px-4 py-2.5 text-[12px] text-amber-100/90"
      >
        <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-amber-400/15 text-[13px] text-amber-300">!</span>
        <div class="min-w-0 flex-1">
          <div>
            Возможно, что-то мешает работе VPN: <span class="font-medium text-amber-200">{{ conflictText }}</span>.
            Заверши эти процессы или смени порт в настройках.
          </div>
          <div class="mt-2 flex flex-wrap items-center gap-1.5">
            <button
              v-for="proc in store.conflicts"
              :key="proc.pid"
              type="button"
              :disabled="conflictBusy"
              class="rounded-full border border-amber-300/20 bg-amber-300/10 px-2.5 py-1 text-[11px] text-amber-100 transition-colors hover:bg-amber-300/20 disabled:opacity-50"
              @click="killConflicts([proc.pid])"
            >
              {{ proc.name }} ×
            </button>
            <button
              v-if="store.conflicts.length > 1"
              type="button"
              :disabled="conflictBusy"
              class="rounded-full border border-amber-300/25 bg-amber-300/15 px-2.5 py-1 text-[11px] font-medium text-amber-100 transition-colors hover:bg-amber-300/25 disabled:opacity-50"
              @click="killConflicts(store.conflicts.map((p) => p.pid))"
            >
              Завершить все
            </button>
          </div>
        </div>
      </div>
    </Transition>
    <div class="flex min-h-0 flex-1">
      <main class="relative min-w-0 flex-1">
        <Transition name="fade">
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
        @click="goTab('home')"
      >
        Главная
      </button>
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="goTab('servers')"
      >
        Серверы
      </button>
      <button
        class="flex w-full items-center rounded-xl px-3 py-1.5 text-left transition hover:bg-white/[0.08]"
        @click="goTab('settings')"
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
        <div
          class="w-full max-w-[420px] rounded-[28px] border border-white/[0.14] bg-gradient-to-b from-[#14141b]/95 to-[#09090d]/95 p-6 shadow-[0_24px_80px_rgba(0,0,0,0.85)] ring-1 ring-white/[0.05] backdrop-blur-2xl"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3.5">
              <img src="/logo.png" alt="KARY" class="h-11 w-11 rounded-2xl shadow-lg ring-1 ring-white/15" />
              <div>
                <span
                  class="rounded-full px-2.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider"
                  :class="
                    updateInfo.prerelease ? 'bg-amber-400/15 text-amber-300' : 'bg-emerald-400/15 text-emerald-300'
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
            class="update-notes mt-4 max-h-44 overflow-y-auto rounded-2xl border border-white/[0.08] bg-black/35 p-3.5 text-[12px] leading-relaxed text-white/75"
            @click="openChangelogLink"
          >
            <div v-html="renderedUpdateNotes" />
          </div>

          <button
            v-if="updateInfo.version"
            type="button"
            class="mt-3 inline-flex items-center gap-2 rounded-lg py-1 text-[11.5px] font-medium text-white/55 transition hover:text-white/90"
            @click="openReleaseOnGitHub"
          >
            <svg viewBox="0 0 24 24" class="h-4 w-4 fill-current" aria-hidden="true">
              <path
                d="M12 .5C5.65.5.5 5.65.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.3.8-.6v-2.1c-3.2.7-3.9-1.4-3.9-1.4-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.1.1 1.7 1.2 1.7 1.2 1 .1.5 2.4 3.9 1.7.1-.7.4-1.2.8-1.5-2.8-.3-5.7-1.4-5.7-6.2 0-1.4.5-2.5 1.2-3.4-.1-.3-.5-1.6.1-3.3 0 0 1-.3 3.3 1.3.9-.3 1.8-.4 2.8-.4s1.9.1 2.8.4c2.3-1.6 3.3-1.3 3.3-1.3.6 1.7.2 3 .1 3.3.8.9 1.2 2 1.2 3.4 0 4.8-2.9 5.9-5.7 6.2.4.3.8 1 .8 2v3c0 .3.2.7.8.6C20.7 21.4 24 17.1 24 12 24 5.65 18.35.5 12 .5Z"
              />
            </svg>
            <span>Посмотреть на GitHub</span>
            <svg width="12" height="12" viewBox="0 0 16 16" fill="none" aria-hidden="true">
              <path
                d="M6 3h7v7M13 3 6.5 9.5M11 9v3.5a.5.5 0 0 1-.5.5h-7a.5.5 0 0 1-.5-.5v-7a.5.5 0 0 1 .5-.5H7"
                stroke="currentColor"
                stroke-width="1.3"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </button>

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
  transition:
    opacity 0.65s cubic-bezier(0.22, 1, 0.36, 1),
    transform 0.65s cubic-bezier(0.22, 1, 0.36, 1);
}

.welcome-exit-leave-to {
  opacity: 0;
  transform: scale(1.03);
}

.notice-enter-active,
.notice-leave-active {
  transition:
    opacity 0.2s ease,
    transform 0.2s ease;
}

.notice-enter-from,
.notice-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

.update-notes :deep(h2),
.update-notes :deep(h3),
.update-notes :deep(h4) {
  margin: 0.8rem 0 0.4rem;
  color: rgba(255, 255, 255, 0.92);
  font-weight: 650;
  line-height: 1.35;
}

.update-notes :deep(h2:first-child),
.update-notes :deep(h3:first-child),
.update-notes :deep(h4:first-child),
.update-notes :deep(p:first-child) {
  margin-top: 0;
}

.update-notes :deep(p) {
  margin: 0.5rem 0;
}

.update-notes :deep(ul),
.update-notes :deep(ol) {
  margin: 0.45rem 0;
  padding-left: 1.25rem;
}

.update-notes :deep(ul) {
  list-style: disc;
}
.update-notes :deep(ol) {
  list-style: decimal;
}
.update-notes :deep(li) {
  padding-left: 0.15rem;
}
.update-notes :deep(li + li) {
  margin-top: 0.2rem;
}
.update-notes :deep(strong) {
  color: rgba(255, 255, 255, 0.95);
  font-weight: 650;
}
.update-notes :deep(em) {
  font-style: italic;
}
.update-notes :deep(del) {
  opacity: 0.65;
}
.update-notes :deep(a) {
  color: #93c5fd;
  text-decoration: underline;
  text-underline-offset: 2px;
}
.update-notes :deep(a:hover) {
  color: #bfdbfe;
}
.update-notes :deep(code) {
  border-radius: 0.3rem;
  background: rgba(255, 255, 255, 0.08);
  padding: 0.08rem 0.28rem;
  font-size: 0.92em;
}
.update-notes :deep(pre) {
  overflow-x: auto;
  margin: 0.5rem 0;
  border-radius: 0.5rem;
  background: rgba(255, 255, 255, 0.06);
  padding: 0.6rem;
}
.update-notes :deep(pre code) {
  background: transparent;
  padding: 0;
}
.update-notes :deep(hr) {
  margin: 0.65rem 0;
  border-color: rgba(255, 255, 255, 0.1);
}
</style>
