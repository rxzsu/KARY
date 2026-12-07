<script setup lang="ts">
import { computed, ref } from 'vue'
import { useCore } from '../stores/core'
import { CoreService } from '../../bindings/github.com/nsvl/kary'

const store = useCore()
const node = computed(() => store.currentNode)
const pickServer = ref(false)

function cleanName(name: string): string {
  return name.replace(/[\u{1F1E6}-\u{1F1FF}]{2}\s*/gu, '').trim()
}

function openMain() {
  void (CoreService as any).ShowMainWindow?.()
}

function quitApp() {
  void (CoreService as any).QuitApp?.()
}

async function toggleProxy() {
  await store.saveSettings({ systemProxy: !store.settings.systemProxy })
}

function chooseNode(tag: string) {
  store.selectNode(tag)
  pickServer.value = false
}
</script>

<template>
  <div class="flex h-screen flex-col overflow-hidden border border-white/10 bg-[#0a0a0d] text-white">
    <!-- Шапка: статус и выбранный сервер -->
    <div class="flex items-center gap-2.5 border-b border-white/[0.07] px-3.5 py-2.5">
      <span
        class="h-2.5 w-2.5 shrink-0 rounded-full"
        :class="
          store.running
            ? 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.8)]'
            : store.connecting
              ? 'animate-pulse bg-amber-400'
              : 'bg-white/25'
        "
      />
      <span class="truncate text-[12px] font-medium text-white/75">
        {{ node ? `Выбрано: ${cleanName(node.name)}` : 'Сервер не выбран' }}
      </span>
    </div>

    <!-- Подменю выбора сервера -->
    <div v-if="pickServer" class="flex min-h-0 flex-1 flex-col">
      <button
        class="flex items-center gap-2 border-b border-white/[0.06] px-3.5 py-2 text-left text-[12px] text-white/60 transition hover:bg-white/[0.05] hover:text-white"
        @click="pickServer = false"
      >
        <span>‹</span>
        <span>Назад</span>
      </button>
      <div class="flex-1 overflow-y-auto p-1.5">
        <button
          v-for="n in store.nodes"
          :key="n.tag"
          class="flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-left text-[12px] transition"
          :class="n.tag === node?.tag ? 'bg-white/12 text-white' : 'text-white/75 hover:bg-white/[0.06]'"
          @click="chooseNode(n.tag)"
        >
          <span class="truncate">{{ cleanName(n.name) }}</span>
          <span v-if="n.tag === node?.tag" class="ml-2 text-emerald-400">✓</span>
        </button>
      </div>
    </div>

    <!-- Основное меню -->
    <div v-else class="flex flex-1 flex-col justify-between p-1.5 text-[12.5px]">
      <div class="space-y-0.5">
        <button
          class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left font-medium transition hover:bg-white/[0.07] disabled:opacity-50"
          :class="store.running ? 'text-emerald-300' : 'text-white/90'"
          :disabled="store.busy"
          @click="store.toggle()"
        >
          <span>{{ store.connecting ? 'Подключение…' : store.running ? 'Отключиться' : 'Подключиться' }}</span>
        </button>

        <button
          class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-white/85 transition hover:bg-white/[0.07]"
          @click="pickServer = true"
        >
          <span>Сменить сервер</span>
          <span class="text-white/40">›</span>
        </button>

        <button
          class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-white/85 transition hover:bg-white/[0.07]"
          @click="toggleProxy"
        >
          <span>Системный прокси</span>
          <span class="text-[11px]" :class="store.settings.systemProxy ? 'text-emerald-400' : 'text-white/35'">
            {{ store.settings.systemProxy ? 'Вкл' : 'Выкл' }}
          </span>
        </button>
      </div>

      <div class="border-t border-white/[0.07] pt-1">
        <button
          class="flex w-full items-center rounded-lg px-3 py-2 text-left text-white/85 transition hover:bg-white/[0.07]"
          @click="openMain"
        >
          Показать окно
        </button>
        <button
          class="flex w-full items-center rounded-lg px-3 py-2 text-left text-white/65 transition hover:bg-rose-500/15 hover:text-rose-300"
          @click="quitApp"
        >
          Выйти
        </button>
      </div>
    </div>
  </div>
</template>
