<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

interface SelectOption {
  value: string
  label: string
}

const props = defineProps<{
  modelValue: string
  options: SelectOption[]
  ariaLabel?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const open = ref(false)
const dropUp = ref(false)
const root = ref<HTMLElement | null>(null)
const selected = computed(() => props.options.find((o) => o.value === props.modelValue) ?? props.options[0])

function toggle() {
  if (!open.value && root.value) {
    const rect = root.value.getBoundingClientRect()
    dropUp.value = window.innerHeight - rect.bottom < 180
  }
  open.value = !open.value
}

function choose(value: string) {
  emit('update:modelValue', value)
  open.value = false
}

function onPointerDown(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) open.value = false
}

function onKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape') open.value = false
}

onMounted(() => {
  document.addEventListener('mousedown', onPointerDown)
  document.addEventListener('keydown', onKeyDown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onPointerDown)
  document.removeEventListener('keydown', onKeyDown)
})
</script>

<template>
  <div ref="root" class="relative shrink-0">
    <button
      type="button"
      class="flex w-full items-center justify-between gap-2 rounded-xl border border-white/10 bg-black/50 px-2.5 py-1.5 text-[12px] text-white/85 outline-none transition duration-200 hover:border-white/25 hover:bg-white/[0.06] focus:border-white/30"
      :class="open ? 'border-white/25 bg-white/[0.07] text-white' : ''"
      aria-haspopup="listbox"
      :aria-label="ariaLabel"
      :aria-expanded="open"
      @click.stop="toggle"
    >
      <span class="truncate">{{ selected?.label }}</span>
      <svg
        width="11"
        height="11"
        viewBox="0 0 16 16"
        fill="none"
        class="shrink-0 text-white/45 transition-transform duration-200"
        :class="open ? 'rotate-180' : ''"
      >
        <path
          d="m4 6 4 4 4-4"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
    </button>

    <Transition name="styled-select">
      <div
        v-if="open"
        class="absolute left-0 z-50 min-w-full overflow-hidden rounded-xl border border-white/[0.14] bg-[#141419] p-1 shadow-[0_16px_44px_rgba(0,0,0,0.75)]"
        :class="[dropUp ? 'bottom-[calc(100%+6px)]' : 'top-[calc(100%+6px)]', dropUp ? 'is-drop-up' : 'is-drop-down']"
        role="listbox"
        @click.stop
      >
        <button
          v-for="option in options"
          :key="option.value"
          type="button"
          class="flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-1.5 text-left text-[12px] transition-colors duration-150"
          :class="
            option.value === modelValue
              ? 'bg-white/[0.12] text-white'
              : 'text-white/65 hover:bg-white/[0.08] hover:text-white'
          "
          role="option"
          :aria-selected="option.value === modelValue"
          @click="choose(option.value)"
        >
          <span class="truncate">{{ option.label }}</span>
          <svg
            v-if="option.value === modelValue"
            width="12"
            height="12"
            viewBox="0 0 16 16"
            fill="none"
            class="shrink-0 text-emerald-300"
          >
            <path
              d="m3.5 8.5 3 3 6-6.5"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.styled-select-enter-active,
.styled-select-leave-active {
  transition:
    opacity 0.14s ease,
    transform 0.14s ease;
}

.styled-select-enter-from.is-drop-down,
.styled-select-leave-to.is-drop-down {
  opacity: 0;
  transform: translateY(-4px) scale(0.98);
}

.styled-select-enter-from.is-drop-up,
.styled-select-leave-to.is-drop-up {
  opacity: 0;
  transform: translateY(4px) scale(0.98);
}

@media (prefers-reduced-motion: reduce) {
  .styled-select-enter-active,
  .styled-select-leave-active {
    transition-duration: 0.01ms;
  }
}
</style>
