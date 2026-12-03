<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import TitleBar from './components/TitleBar.vue'
import WelcomeOverlay from './components/WelcomeOverlay.vue'
import Sidebar from './components/Sidebar.vue'
import HomeView from './views/HomeView.vue'
import ServersView from './views/ServersView.vue'
import LogsView from './views/LogsView.vue'
import SettingsView from './views/SettingsView.vue'
import { useCore } from './stores/core'

const store = useCore()

const views = {
  home: HomeView,
  servers: ServersView,
  logs: LogsView,
  settings: SettingsView,
}

const current = computed(() => views[store.tab])
const showWelcome = ref(false)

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
  showWelcome.value = true
})

function finishWelcome() {
  localStorage.setItem('kary.welcome.done', '1')
  showWelcome.value = false
}
</script>

<template>
  <div class="relative flex h-screen flex-col overflow-hidden bg-base text-[13px]">
    <TitleBar />
    <div class="flex min-h-0 flex-1">
      <Sidebar />
      <main class="relative min-w-0 flex-1">
        <Transition name="fade" mode="out-in">
          <component :is="current" :key="store.tab" />
        </Transition>
      </main>
    </div>

    <Transition name="fade">
      <WelcomeOverlay v-if="showWelcome" @done="finishWelcome" />
    </Transition>
  </div>
</template>
