<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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

const store = useCore()
const showSidebar = ref(true)
const isTray = window.location.hash === '#/tray'
const updateInfo = ref<UpdateInfo | null>(null)
const updating = ref(false)
const updateErr = ref('')

async function installUpdate() {
  if (!updateInfo.value?.downloadUrl || updating.value) return
  updating.value = true
  updateErr.value = ''
  try {
    await CoreService.ApplyUpdate(updateInfo.value.downloadUrl)
  } catch (e: any) {
    updateErr.value = String(e?.message ?? e)
    updating.value = false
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
</script>

<template>
  <TrayView v-if="isTray" />
  <div v-else class="relative flex h-screen flex-col overflow-hidden bg-base text-[13px]">
    <TitleBar />
    <div class="flex min-h-0 flex-1">
      <Sidebar v-if="showSidebar" />
      <main class="relative min-w-0 flex-1">
        <button
          v-if="store.tab === 'home'"
          class="absolute left-3 top-3 z-20 flex h-7 w-7 items-center justify-center rounded-full border border-white/10 bg-white/[0.05] text-white/55 backdrop-blur-xl transition hover:border-white/25 hover:text-white"
          :title="showSidebar ? 'Скрыть меню' : 'Показать меню'"
          @click="showSidebar = !showSidebar"
        >
          <svg width="14" height="14" viewBox="0 0 16 16" fill="none">
            <rect x="2" y="2.5" width="12" height="11" rx="2.5" stroke="currentColor" stroke-width="1.2" />
            <path d="M6 2.5v11" stroke="currentColor" stroke-width="1.2" />
          </svg>
        </button>
        <Transition name="fade" mode="out-in">
          <component :is="current" :key="store.tab" />
        </Transition>
      </main>
    </div>

    <Transition name="welcome-exit">
      <WelcomeOverlay v-if="store.welcome" @done="store.finishWelcome" />
    </Transition>

    <!-- Модалка новой версии -->
    <Transition name="fade">
      <div
        v-if="updateInfo"
        class="absolute inset-0 z-50 flex items-center justify-center bg-black/60 p-6 backdrop-blur-md"
        @click.self="!updating && (updateInfo = null)"
      >
        <div class="w-full max-w-[420px] rounded-[26px] border border-white/12 bg-[#0c0c10]/95 p-5 shadow-2xl backdrop-blur-2xl">
          <div class="flex items-start justify-between gap-3">
            <div>
              <span
                class="rounded-full px-2.5 py-0.5 text-[10.5px] font-semibold"
                :class="
                  updateInfo.prerelease
                    ? 'bg-amber-400/15 text-amber-300'
                    : 'bg-emerald-400/15 text-emerald-300'
                "
              >
                {{ updateInfo.prerelease ? 'Бета-версия' : 'Доступно обновление' }}
              </span>
              <h3 class="mt-2 text-[17px] font-semibold tracking-tight text-white">
                KARY {{ updateInfo.version }}
              </h3>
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
            class="mt-3 max-h-44 overflow-y-auto whitespace-pre-wrap rounded-2xl border border-white/[0.08] bg-white/[0.03] p-3.5 text-[12px] leading-relaxed text-white/75"
          >
            {{ updateInfo.notes }}
          </div>

          <p v-if="updateErr" class="mt-2.5 text-[11.5px] text-rose-400">{{ updateErr }}</p>

          <div class="mt-4 flex items-center gap-2.5">
            <button
              v-if="!updating"
              class="flex-1 rounded-full border border-white/12 py-2.5 text-[12.5px] font-medium text-white/70 transition hover:bg-white/[0.06] hover:text-white"
              @click="updateInfo = null"
            >
              Позже
            </button>
            <button
              class="flex-1 rounded-full bg-white py-2.5 text-[12.5px] font-semibold text-[#050506] transition hover:bg-white/90 disabled:opacity-50"
              :disabled="updating"
              @click="installUpdate"
            >
              {{ updating ? 'Скачивание…' : 'Обновить сейчас' }}
            </button>
          </div>
        </div>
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
</style>
