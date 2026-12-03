<script setup lang="ts">
import { computed, onMounted } from 'vue'
import TitleBar from './components/TitleBar.vue'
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

onMounted(() => {
  store.init()
})
</script>

<template>
  <div class="flex h-screen flex-col overflow-hidden bg-base text-[13px]">
    <TitleBar />
    <div class="flex min-h-0 flex-1">
      <Sidebar />
      <main class="relative min-w-0 flex-1">
        <Transition name="fade" mode="out-in">
          <component :is="current" :key="store.tab" />
        </Transition>
      </main>
    </div>
  </div>
</template>
