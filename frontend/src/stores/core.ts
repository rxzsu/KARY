import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'
import { Events } from '@wailsio/runtime'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import type { ConflictingProcess } from '../../bindings/github.com/nsvl/kary/models'
import type { LogEntry, Node, Profile, Settings, State } from '../../bindings/github.com/nsvl/kary/internal/core/models'

export interface Traffic {
  up: number
  down: number
}

export type Tab = 'home' | 'servers' | 'logs' | 'settings'

export const useCore = defineStore('core', () => {
  const state = ref<State>({
    running: false,
    starting: false,
    networkStatus: 'unknown',
    activeNode: '',
    activeProfile: '',
    startedAt: 0,
    coreVersion: '',
    mixedPort: 2080,
    systemProxy: false,
    lastError: '',
  })
  const settings = ref<Settings>({
    activeProfile: '',
    activeNode: '',
    mixedPort: 2080,
    clashPort: 9090,
    clashSecret: '',
    systemProxy: true,
    launchAtLogin: false,
    pingMethod: 'proxy_get',
    pingDisplay: 'ms',
    betaChannel: false,
    tunMode: false,
    killSwitch: false,
    dnsMode: 'system',
    dnsServer: '',
    fakeIP: false,
    splitDNS: false,
    autoConnect: false,
    startMinimized: false,
    allowLAN: false,
    tunMTU: 9000,
    logLevel: 'warn',
    bypassLAN: true,
    bypassRU: false,
    customRules: [],
  })
  const profiles = ref<Profile[]>([])
  const activeProfile = ref<Profile | null>(null)
  const logs = shallowRef<LogEntry[]>([])
  const traffic = shallowRef<Traffic>({ up: 0, down: 0 })
  const tab = ref<Tab>('home')
  const busy = ref(false)
  const disconnecting = ref(false)
  const serverSwitching = ref(false)
  const error = ref('')
  const info = ref<Record<string, string | undefined>>({})
  const configStale = ref(false)
  const conflicts = ref<ConflictingProcess[]>([])
  const welcome = ref(false)
  const favorites = ref<string[]>(loadFavorites())
  let serverSwitchStartedAt = 0
  let serverSwitchTimer: ReturnType<typeof setTimeout> | undefined

  function finishServerSwitchWhenSettled(status: string) {
    if (!serverSwitching.value || (status !== 'online' && status !== 'offline')) return
    const remaining = Math.max(0, 900 - (Date.now() - serverSwitchStartedAt))
    if (serverSwitchTimer) clearTimeout(serverSwitchTimer)
    serverSwitchTimer = setTimeout(() => {
      serverSwitching.value = false
      serverSwitchTimer = undefined
    }, remaining)
  }

  function loadFavorites(): string[] {
    try {
      return JSON.parse(localStorage.getItem('kary.nodeFavorites') || '[]')
    } catch {
      return []
    }
  }
  function toggleFavorite(tag: string) {
    favorites.value = favorites.value.includes(tag)
      ? favorites.value.filter((item) => item !== tag)
      : [...favorites.value, tag]
    localStorage.setItem('kary.nodeFavorites', JSON.stringify(favorites.value))
  }

  const running = computed(() => state.value.running)
  const connecting = computed(() => state.value.starting)

  const nodes = computed<Node[]>(() => activeProfile.value?.nodes ?? [])

  const currentNode = computed<Node | null>(() => {
    const list = nodes.value
    if (!list.length) return null
    return list.find((n) => n.tag === state.value.activeNode) ?? list[0]
  })

  let initialized = false

  async function init() {
    if (initialized) return
    initialized = true

    Events.On('core:state', (e) => {
      state.value = e.data as State
      if (state.value.lastError) error.value = state.value.lastError
      finishServerSwitchWhenSettled(state.value.networkStatus)
    })
    Events.On('core:traffic', (e) => {
      traffic.value = e.data as Traffic
    })
    Events.On('core:log', (e) => {
      logs.value = [...logs.value.slice(-399), e.data as LogEntry]
    })
    Events.On('core:profiles', () => {
      void refreshAll()
    })
    Events.On('core:config-stale', () => {
      configStale.value = true
    })

    await refreshAll()
    info.value = (await CoreService.AppInfo()) ?? {}
    await refreshConflicts()
  }

  async function refreshConflicts() {
    try {
      conflicts.value = (await CoreService.ConflictingProcesses()) ?? []
    } catch {
      conflicts.value = []
    }
  }

  async function killConflicts(pids: number[]) {
    if (!pids.length) return
    await CoreService.KillConflictingProcesses(pids)
    await refreshConflicts()
  }

  async function refreshAll() {
    state.value = await CoreService.GetState()
    settings.value = await CoreService.GetSettings()
    profiles.value = (await CoreService.GetProfiles()) ?? []
    activeProfile.value = await CoreService.GetActiveProfile()
    logs.value = (await CoreService.GetLogs()) ?? []
  }

  async function toggle() {
    busy.value = true
    disconnecting.value = state.value.running
    error.value = ''
    if (!state.value.running) await refreshConflicts()
    try {
      if (state.value.running) {
        await CoreService.Disconnect()
        configStale.value = false
      } else {
        state.value = { ...state.value, starting: true }
        await CoreService.Connect()
        configStale.value = false
      }
    } catch (e: any) {
      error.value = String(e?.message ?? e)
      state.value = { ...state.value, starting: false, lastError: error.value }
    } finally {
      busy.value = false
      state.value = await CoreService.GetState()
      disconnecting.value = false
    }
  }

  function startWelcome() {
    welcome.value = true
  }

  function finishWelcome() {
    localStorage.setItem('kary.welcome.done', '1')
    welcome.value = false
  }

  async function reconnect() {
    busy.value = true
    error.value = ''
    try {
      await CoreService.Disconnect()
      configStale.value = false
      state.value = { ...state.value, starting: true }
      await CoreService.Connect()
    } catch (e: any) {
      error.value = String(e?.message ?? e)
      state.value = { ...state.value, starting: false, lastError: error.value }
    } finally {
      busy.value = false
      state.value = await CoreService.GetState()
    }
  }

  async function selectNode(tag: string) {
    const isLiveSwitch = state.value.running && state.value.activeNode !== tag
    try {
      await CoreService.SelectNode(tag)
      if (isLiveSwitch) {
        serverSwitchStartedAt = Date.now()
        serverSwitching.value = true
        if (serverSwitchTimer) clearTimeout(serverSwitchTimer)
        serverSwitchTimer = setTimeout(() => {
          serverSwitching.value = false
          serverSwitchTimer = undefined
        }, 30_000)
      }
      state.value = await CoreService.GetState()
      if (isLiveSwitch) finishServerSwitchWhenSettled(state.value.networkStatus)
    } catch (e: any) {
      if (isLiveSwitch) {
        serverSwitching.value = false
        if (serverSwitchTimer) clearTimeout(serverSwitchTimer)
        serverSwitchTimer = undefined
      }
      error.value = String(e?.message ?? e)
    }
  }

  async function pingAll() {
    busy.value = true
    try {
      const updated = await CoreService.PingNodes()
      if (updated?.length && activeProfile.value) {
        activeProfile.value = { ...activeProfile.value, nodes: updated }
      } else {
        activeProfile.value = await CoreService.GetActiveProfile()
      }
      profiles.value = (await CoreService.GetProfiles()) ?? []
    } finally {
      busy.value = false
    }
  }

  async function importSubscription(link: string, name: string, ageKey = '') {
    const p = await CoreService.ImportSubscription(link, name, ageKey)
    await refreshAll()
    return p
  }

  async function importLinks(text: string, name: string, ageKey = '') {
    const p = await CoreService.ImportLinks(text, name, ageKey)
    await refreshAll()
    return p
  }

  async function refreshProfile(id: string, ageKey = '') {
    busy.value = true
    try {
      await CoreService.RefreshProfile(id, ageKey)
      await refreshAll()
    } finally {
      busy.value = false
    }
  }

  async function removeProfile(id: string) {
    await CoreService.RemoveProfile(id)
    await refreshAll()
  }

  async function useProfile(id: string) {
    await CoreService.UseProfile(id)
    await refreshAll()
  }

  async function saveSettings(patch: Partial<Settings>) {
    settings.value = await CoreService.SaveSettings({
      ...settings.value,
      ...patch,
    } as Settings)
    state.value = await CoreService.GetState()
  }

  return {
    state,
    settings,
    profiles,
    activeProfile,
    logs,
    traffic,
    tab,
    busy,
    disconnecting,
    serverSwitching,
    error,
    info,
    configStale,
    conflicts,
    refreshConflicts,
    killConflicts,
    welcome,
    favorites,
    toggleFavorite,
    running,
    connecting,
    nodes,
    currentNode,
    init,
    refreshAll,
    toggle,
    reconnect,
    startWelcome,
    finishWelcome,
    selectNode,
    pingAll,
    importSubscription,
    importLinks,
    refreshProfile,
    removeProfile,
    useProfile,
    saveSettings,
  }
})
