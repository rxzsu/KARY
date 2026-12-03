<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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
    return
  }
  store.startWelcome()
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
