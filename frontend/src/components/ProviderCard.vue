<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CoreService } from '../../bindings/github.com/nsvl/kary'
import type { Profile } from '../../bindings/github.com/nsvl/kary/internal/core/models'
import { fmtBytes, fmtDate, trafficPercent } from '../lib/format'

const props = withDefaults(defineProps<{ profile: Profile; compact?: boolean }>(), { compact: false })
const logoFailed = ref(false)
const logoDataURI = ref('')

function safeHttpUrl(raw?: string): URL | null {
  if (!raw) return null
  try {
    const url = new URL(raw)
    if ((url.protocol !== 'https:' && url.protocol !== 'http:') || url.username || url.password) return null
    return url
  } catch {
    return null
  }
}

const website = computed(() => safeHttpUrl(props.profile.webPage))
const subscription = computed(() => safeHttpUrl(props.profile.subUrl))
const providerHost = computed(() => website.value?.host || subscription.value?.host || '')
const logoURL = computed(() => (logoFailed.value ? '' : logoDataURI.value))
const supportURL = computed(() => safeHttpUrl(props.profile.supportUrl))
const isTelegram = computed(() => {
  const host = supportURL.value?.hostname.toLowerCase()
  return host === 't.me' || host === 'telegram.me'
})
const remaining = computed(() => Math.max(0, (props.profile.total || 0) - (props.profile.used || 0)))
const quotaPercent = computed(() => trafficPercent(props.profile.used || 0, props.profile.total || 0))
const expires = computed(() => fmtDate(props.profile.expire || 0))

let logoRequest = 0
async function loadProviderLogo() {
  const request = ++logoRequest
  const profileID = props.profile.id
  logoDataURI.value = ''
  logoFailed.value = false
  if (!profileID) return
  try {
    const dataURI = await CoreService.GetProviderLogo(profileID)
    if (request !== logoRequest || profileID !== props.profile.id) return
    logoDataURI.value = dataURI || ''
    logoFailed.value = !dataURI
  } catch {
    if (request === logoRequest) logoFailed.value = true
  }
}

watch(
  () => [props.profile.id, props.profile.webPage, props.profile.subUrl],
  () => {
    void loadProviderLogo()
  },
  { immediate: true },
)
</script>

<template>
  <section
    class="flex items-start border border-white/[0.08] bg-white/[0.035]"
    :class="compact ? 'gap-2.5 rounded-xl p-2.5' : 'gap-3 rounded-2xl p-3.5'"
    :aria-label="`Провайдер ${profile.name}`"
  >
    <img
      v-if="logoURL"
      :src="logoURL"
      alt=""
      referrerpolicy="no-referrer"
      class="shrink-0 rounded-xl border border-white/10 bg-black/30 object-contain p-1.5"
      :class="compact ? 'h-8 w-8' : 'h-10 w-10'"
      @error="logoFailed = true"
    />
    <div
      v-else
      class="flex shrink-0 items-center justify-center rounded-xl border border-white/10 bg-black/30 font-semibold text-white/70"
      :class="compact ? 'h-8 w-8 text-xs' : 'h-10 w-10 text-sm'"
    >
      {{ (profile.name || 'P').slice(0, 1).toUpperCase() }}
    </div>

    <div class="min-w-0 flex-1">
      <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5">
        <span class="truncate text-[12px] font-medium text-white/90">{{ profile.name }}</span>
        <a
          v-if="website && providerHost"
          :href="website.href"
          target="_blank"
          rel="noreferrer"
          referrerpolicy="no-referrer"
          class="truncate text-[10.5px] text-white/40 hover:text-white/70"
          >{{ providerHost }}</a
        >
        <span v-else-if="providerHost" class="truncate text-[10.5px] text-white/40">{{ providerHost }}</span>
      </div>

      <p class="mt-0.5 text-[10.5px] leading-relaxed text-white/50" :class="compact ? 'line-clamp-1' : 'line-clamp-2'">
        {{ profile.description || 'Описание провайдера не передано в подписке.' }}
      </p>

      <a
        v-if="supportURL"
        :href="supportURL.href"
        target="_blank"
        rel="noreferrer"
        referrerpolicy="no-referrer"
        class="mt-1 inline-flex items-center gap-1 text-[10.5px] text-sky-300/90 transition-colors hover:text-sky-200"
      >
        <svg v-if="isTelegram" width="12" height="12" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
          <path
            d="M21.4 4.6 18.2 20c-.2 1.1-.9 1.4-1.8.9l-5-3.7-2.4 2.3c-.3.3-.5.5-1 .5l.4-5.1 9.3-8.4c.4-.4-.1-.6-.6-.2L5.6 13.6.7 12c-1.1-.3-1.1-1.1.2-1.6L20 2.9c.9-.3 1.7.2 1.4 1.7Z"
          />
        </svg>
        <span>{{ isTelegram ? 'Telegram' : 'Поддержка провайдера' }}</span>
      </a>

      <div v-if="compact && (profile.total || expires)" class="mt-2">
        <div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-0.5 text-[10px] text-white/55">
          <span v-if="profile.total">Осталось {{ fmtBytes(remaining) }} из {{ fmtBytes(profile.total) }}</span>
          <span v-else>Лимит трафика не указан</span>
          <span v-if="expires">до {{ expires }}</span>
        </div>
        <div v-if="profile.total" class="mt-1 h-1 overflow-hidden rounded-full bg-white/10">
          <div class="h-full rounded-full bg-white/70 transition-[width]" :style="{ width: `${quotaPercent}%` }" />
        </div>
      </div>
    </div>
  </section>
</template>
