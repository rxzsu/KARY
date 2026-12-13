<script setup lang="ts">
const props = withDefaults(defineProps<{ code: string; class?: string }>(), { code: 'nl' })

type Flag = { stripes: string[]; vertical?: boolean; cross?: boolean }

const flags: Record<string, Flag> = {
  nl: { stripes: ['#c8102e', '#f7f7f7', '#1f4e9c'] },
  de: { stripes: ['#1a1a1a', '#dd0000', '#ffce00'] },
  fi: { stripes: ['#f7f7f7', '#f7f7f7', '#f7f7f7'], cross: true },
  tr: { stripes: ['#e30a17'] },
  se: { stripes: ['#005293', '#f7f7f7', '#005293'], cross: true },
  pl: { stripes: ['#f7f7f7', '#dc143c'] },
  us: { stripes: ['#b22234', '#f7f7f7', '#3c3b6e'] },
  gb: { stripes: ['#012169', '#f7f7f7', '#c8102e'] },
}

const flag = flags[props.code] ?? flags.nl
</script>

<template>
  <svg viewBox="0 0 20 14" class="block" aria-hidden="true">
    <g v-if="flag.cross">
      <rect width="20" height="14" :fill="flag.stripes[0]" />
      <rect x="6" width="3.4" height="14" :fill="code === 'fi' ? '#002f6c' : '#f7f7f7'" />
      <rect y="5.4" width="20" height="3.2" :fill="code === 'fi' ? '#002f6c' : '#f7f7f7'" />
      <template v-if="code === 'se'">
        <rect x="6.7" width="2" height="14" fill="#005293" />
        <rect y="6" width="20" height="2" fill="#005293" />
      </template>
    </g>
    <g v-else-if="code === 'tr'">
      <rect width="20" height="14" fill="#e30a17" />
      <circle cx="8" cy="7" r="3.1" fill="#fff" />
      <circle cx="9.2" cy="7" r="2.5" fill="#e30a17" />
      <path d="M13.2 5.6l.55 1.25 1.35.15-.98.95.25 1.35-1.17-.66-1.18.66.25-1.35-.98-.95 1.35-.15z" fill="#fff" />
    </g>
    <g v-else>
      <rect
        v-for="(color, i) in flag.stripes"
        :key="i"
        :y="(14 / flag.stripes.length) * i"
        width="20"
        :height="14 / flag.stripes.length"
        :fill="color"
      />
    </g>
    <rect width="20" height="14" fill="none" stroke="rgba(255,255,255,0.22)" stroke-width="1" />
  </svg>
</template>
