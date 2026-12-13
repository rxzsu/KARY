<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import MockTitleBar from './MockTitleBar.vue'
import MockNav, { type MockTab } from './MockNav.vue'
import HomeScreen from './HomeScreen.vue'
import ServersScreen from './ServersScreen.vue'
import LogsScreen from './LogsScreen.vue'
import SettingsScreen from './SettingsScreen.vue'
import { servers } from './data'

const tab = ref<MockTab>('home')
const running = ref(true)
const connecting = ref(false)
const tun = ref(false)
const activeCode = ref('nl')

const down = ref(13.1 * 1024 * 1024)
const up = ref(3.2 * 1024 * 1024)
const seconds = ref(2 * 3600 + 14 * 60 + 7)

const auto = ref(true)
let demoTimer: ReturnType<typeof setInterval> | undefined
let trafficTimer: ReturnType<typeof setInterval> | undefined
let clockTimer: ReturnType<typeof setInterval> | undefined
let connectTimer: ReturnType<typeof setTimeout> | undefined

const order: MockTab[] = ['home', 'servers', 'logs', 'settings']

const server = computed(() => servers.find((s) => s.code === activeCode.value) ?? servers[0])

// окно можно таскать за titlebar — как обычное десктопное
const pos = ref({ x: 0, y: 0 })
const dragging = ref(false)
const closed = ref(false)
const expanded = ref(false)
let drag: { sx: number; sy: number; ox: number; oy: number } | null = null

const clamp = (value: number, limit: number) => Math.max(-limit, Math.min(limit, value))

function startDrag(event: PointerEvent) {
  drag = { sx: event.clientX, sy: event.clientY, ox: pos.value.x, oy: pos.value.y }
  dragging.value = true
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}

function moveDrag(event: PointerEvent) {
  if (!drag) return
  pos.value = {
    x: clamp(drag.ox + event.clientX - drag.sx, 26),
    y: clamp(drag.oy + event.clientY - drag.sy, 18),
  }
}

function endDrag() {
  drag = null
  dragging.value = false
}

function restoreWindow() {
  pos.value = { x: 0, y: 0 }
  expanded.value = false
  closed.value = false
}

function fmtSpeed(bytes: number) {
  if (!running.value) return '0 КБ/с'
  if (bytes < 1024) return `${Math.round(bytes)} Б/с`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} КБ/с`
  return `${(bytes / 1024 / 1024).toFixed(1)} МБ/с`
}

const uptime = computed(() => {
  if (!running.value) return '—'
  const h = Math.floor(seconds.value / 3600)
  const m = Math.floor((seconds.value % 3600) / 60)
  const s = seconds.value % 60
  return [h, m, s].map((n) => String(n).padStart(2, '0')).join(':')
})

const windowStyle = computed(() => ({
  transform: `translate3d(${pos.value.x}px, ${pos.value.y}px, 0) scale(${expanded.value ? 1.012 : 1})`,
  transition: dragging.value ? 'none' : 'transform 0.55s cubic-bezier(0.22, 1, 0.36, 1)',
}))

function select(t: MockTab) {
  auto.value = false
  tab.value = t
}

function toggle() {
  auto.value = false
  if (connecting.value) return
  connecting.value = true
  connectTimer = setTimeout(() => {
    running.value = !running.value
    connecting.value = false
    if (running.value) seconds.value = 0
  }, 1100)
}

onMounted(() => {
  demoTimer = setInterval(() => {
    if (!auto.value) return
    const next = order[(order.indexOf(tab.value) + 1) % order.length]
    tab.value = next
  }, 7000)

  trafficTimer = setInterval(() => {
    if (!running.value) return
    down.value = (8 + Math.random() * 11) * 1024 * 1024
    up.value = (1.4 + Math.random() * 3.6) * 1024 * 1024
  }, 1500)

  clockTimer = setInterval(() => {
    if (running.value) seconds.value += 1
  }, 1000)
})

onBeforeUnmount(() => {
  clearInterval(demoTimer)
  clearInterval(trafficTimer)
  clearInterval(clockTimer)
  clearTimeout(connectTimer)
})
</script>

<template>
  <div class="relative">
    <Transition name="mock-window">
      <div
        v-if="!closed"
        key="window"
        class="relative overflow-hidden rounded-[20px] border border-black/[0.08] bg-white dark:bg-[#141417] shadow-[0_40px_90px_-50px_rgba(0,0,0,0.35)]"
        :style="windowStyle"
      >
        <div class="flex h-[470px] flex-col sm:h-[500px]">
          <MockTitleBar
            :running="running"
            :server="server"
            :speed="fmtSpeed(down)"
            :dragging="dragging"
            @dragstart="startDrag"
            @dragmove="moveDrag"
            @dragend="endDrag"
            @minimize="closed = true"
            @close="closed = true"
            @maximize="expanded = !expanded"
          />

          <div class="relative min-h-0 flex-1">
            <Transition name="mock-screen" mode="out-in">
              <HomeScreen
                v-if="tab === 'home'"
                key="home"
                :running="running"
                :connecting="connecting"
                :tun="tun"
                :server="server"
                :nodes="servers"
                :down="fmtSpeed(down)"
                :up="fmtSpeed(up)"
                :uptime="uptime"
                @toggle="toggle"
                @mode="tun = $event"
                @select-node="activeCode = $event"
              />
              <ServersScreen
                v-else-if="tab === 'servers'"
                key="servers"
                :nodes="servers"
                :active="activeCode"
                @select="activeCode = $event"
              />
              <LogsScreen v-else-if="tab === 'logs'" key="logs" />
              <SettingsScreen v-else key="settings" />
            </Transition>

            <MockNav :active="tab" @select="select" />
          </div>
        </div>
      </div>

      <button
        v-else
        key="closed"
        class="flex h-[470px] w-full items-center justify-center rounded-[20px] border border-dashed border-black/[0.12] bg-panel-2/40 sm:h-[500px]"
        @click="restoreWindow"
      >
        <span class="inline-flex items-center gap-2 rounded-full bg-brand px-4 py-2 text-[13px] font-medium text-base transition-transform hover:scale-[1.03] active:scale-[0.98]">
          <img src="/logo.png" alt="" width="16" height="16" class="size-4 rounded-[4px]" />
          Открыть KARY
        </span>
      </button>
    </Transition>
  </div>
</template>

<style scoped>
.mock-window-enter-active,
.mock-window-leave-active {
  transition: opacity 0.35s ease;
}
.mock-window-enter-from,
.mock-window-leave-to {
  opacity: 0;
}

.mock-screen-enter-active {
  transition:
    opacity 0.22s ease,
    transform 0.22s ease;
}
.mock-screen-leave-active {
  transition:
    opacity 0.16s ease,
    transform 0.16s ease;
}
.mock-screen-enter-from {
  opacity: 0;
  transform: translateY(6px);
}
.mock-screen-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>
