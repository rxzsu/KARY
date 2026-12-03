<script setup lang="ts">
import { computed } from 'vue'
import { motion } from 'motion-v'

const props = defineProps<{
  status: 'off' | 'connecting' | 'on'
}>()

const emit = defineEmits<{ (e: 'toggle'): void }>()

const label = computed(() =>
  props.status === 'on' ? 'Отключить' : props.status === 'connecting' ? 'Подключение' : 'Подключить',
)
</script>

<template>
  <div class="relative grid place-items-center">
    <div
      class="pointer-events-none absolute h-[420px] w-[420px] rounded-full glow-brand transition-opacity duration-700"
      :class="status === 'on' ? 'opacity-100' : 'opacity-40'"
    />

    <motion.div
      v-if="status === 'on'"
      class="pointer-events-none absolute h-[240px] w-[240px] rounded-full border border-brand/40"
      :animate="{ scale: [1, 1.35, 1], opacity: [0.5, 0, 0.5] }"
      :transition="{ duration: 3.2, repeat: Infinity, ease: 'easeOut' }"
    />
    <motion.div
      v-if="status === 'on'"
      class="pointer-events-none absolute h-[240px] w-[240px] rounded-full border border-violet/30"
      :animate="{ scale: [1, 1.6, 1], opacity: [0.35, 0, 0.35] }"
      :transition="{ duration: 3.2, repeat: Infinity, ease: 'easeOut', delay: 0.7 }"
    />

    <motion.button
      class="relative h-[196px] w-[196px] rounded-full grid place-items-center outline-none"
      :class="
        status === 'on'
          ? 'brand-gradient shadow-[0_24px_80px_-24px_rgba(88,96,255,0.9)]'
          : 'bg-panel-2 orb-idle'
      "
      :while-hover="{ scale: 1.03 }"
      :while-tap="{ scale: 0.97 }"
      :transition="{ type: 'spring', stiffness: 320, damping: 22 }"
      @click="emit('toggle')"
    >
      <span
        v-if="status !== 'on'"
        class="absolute inset-0 rounded-full"
        style="background: radial-gradient(circle at 50% 30%, rgba(61, 91, 255, 0.16), transparent 65%)"
      />

      <svg v-if="status === 'off'" width="52" height="52" viewBox="0 0 24 24" fill="none" class="relative text-white/70">
        <path
          d="M12 3v8"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
        />
        <path
          d="M7.5 6.6a7.5 7.5 0 1 0 9 0"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
        />
      </svg>

      <svg
        v-else-if="status === 'on'"
        width="52"
        height="52"
        viewBox="0 0 24 24"
        fill="none"
        class="relative text-white"
      >
        <path d="M12 3v8" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        <path d="M7.5 6.6a7.5 7.5 0 1 0 9 0" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
      </svg>

      <svg v-else width="46" height="46" viewBox="0 0 24 24" fill="none" class="relative animate-spin text-lilac">
        <circle cx="12" cy="12" r="8.5" stroke="currentColor" stroke-opacity="0.2" stroke-width="2" />
        <path d="M20.5 12a8.5 8.5 0 0 0-8.5-8.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
    </motion.button>

    <p class="mt-6 text-[13px] tracking-wide text-muted">{{ label }}</p>
  </div>
</template>
