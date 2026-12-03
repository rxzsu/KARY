<script setup lang="ts">
import { ref, watch } from 'vue'
import { useCore } from '../stores/core'

const store = useCore()
const mixedPort = ref(store.settings.mixedPort)
const sysProxy = ref(store.settings.systemProxy)
const autostart = ref(store.settings.launchAtLogin)
const saved = ref('')
const failed = ref(false)

watch(
  () => store.settings,
  (s) => {
    mixedPort.value = s.mixedPort
    sysProxy.value = s.systemProxy
    autostart.value = s.launchAtLogin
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
    })
    saved.value = 'сохранено'
  } catch (e: any) {
    failed.value = true
    saved.value = String(e?.message ?? e)
  }
  setTimeout(() => (saved.value = ''), 3000)
}

</script>

<template>
  <section class="h-full overflow-y-auto">
    <div class="mx-auto w-full max-w-[620px] px-8 py-6">
      <h1 class="text-[15px] font-semibold text-white/90">Настройки</h1>
      <p class="mt-0.5 text-[12px] text-muted">порт, системный прокси и данные приложения</p>

      <div class="mt-5 space-y-3">
        <div class="rounded-xl border border-line/80 bg-panel/50 p-4">
          <div class="flex items-center justify-between gap-4">
            <div>
              <div class="text-[13px] text-white/90">Системный прокси</div>
              <div class="mt-0.5 text-[11.5px] text-muted">прописывать 127.0.0.1:{{ mixedPort }} при подключении</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors"
              :class="sysProxy ? 'brand-gradient' : 'bg-white/10'"
              @click="sysProxy = !sysProxy"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white transition-all"
                :class="sysProxy ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>
        </div>

        <div class="rounded-xl border border-line/80 bg-panel/50 p-4">
          <div class="flex items-center justify-between gap-4">
            <div>
              <div class="text-[13px] text-white/90">Mixed-порт</div>
              <div class="mt-0.5 text-[11.5px] text-muted">SOCKS5 + HTTP на одном порту</div>
            </div>
            <input
              v-model.number="mixedPort"
              type="number"
              class="w-24 rounded-lg border border-line bg-base/60 px-3 py-1.5 text-right text-[13px] tabular-nums text-white/90 outline-none focus:border-brand/60"
            />
          </div>
        </div>

        <div class="rounded-xl border border-line/80 bg-panel/50 p-4">
          <div class="flex items-center justify-between gap-4">
            <div>
              <div class="text-[13px] text-white/90">Автозапуск с системой</div>
              <div class="mt-0.5 text-[11.5px] text-muted">запускать KARY при входе в Windows</div>
            </div>
            <button
              class="relative h-6 w-11 shrink-0 rounded-full transition-colors"
              :class="autostart ? 'brand-gradient' : 'bg-white/10'"
              @click="autostart = !autostart"
            >
              <span
                class="absolute top-0.5 h-5 w-5 rounded-full bg-white transition-all"
                :class="autostart ? 'left-[22px]' : 'left-0.5'"
              />
            </button>
          </div>
        </div>

        <button
          class="brand-gradient w-full rounded-xl py-2.5 text-[13px] font-medium text-white transition-opacity hover:opacity-90"
          @click="save"
        >
          Сохранить
        </button>
        <p
          v-if="saved"
          class="text-center text-[11.5px]"
          :class="failed ? 'text-red-400' : 'text-emerald-400'"
        >
          {{ saved }}
        </p>
        <button
          class="mt-2 w-full rounded-xl border border-line/80 py-2.5 text-[12px] text-muted transition-colors hover:border-brand/50 hover:text-white"
          @click="store.startWelcome()"
        >
          Показать стартовый экран
        </button>
      </div>

      <div class="mt-6 rounded-xl border border-line/80 bg-panel/40 p-4">
        <div class="text-[10px] uppercase tracking-[0.16em] text-muted/70">о приложении</div>
        <dl class="mt-2 space-y-1.5 text-[11.5px]">
          <div class="flex justify-between gap-4">
            <dt class="text-muted">версия</dt>
            <dd class="text-white/70">{{ store.info.version || '0.1.0' }}</dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="text-muted">ядро</dt>
            <dd class="text-white/70">sing-box {{ store.state.coreVersion }}</dd>
          </div>
          <div class="flex justify-between gap-4">
            <dt class="shrink-0 text-muted">данные</dt>
            <dd class="truncate text-right text-white/70">{{ store.info.dataDir }}</dd>
          </div>
        </dl>
      </div>
    </div>
  </section>
</template>
