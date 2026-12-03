<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

export interface GlobeLocation {
  code: string
  country: string
  lat: number
  lon: number
  active?: boolean
}

const props = defineProps<{
  lat: number
  lon: number
  connected: boolean
  connecting: boolean
  locations?: GlobeLocation[]
}>()

const canvasRef = ref<HTMLCanvasElement | null>(null)
let raf = 0

let curLon = (props.lon * Math.PI) / 180
let curLat = (props.lat * Math.PI) / 180
let targetLon = curLon
let targetLat = curLat
let prevLat = curLat
let prevLon = curLon
let arcProgress = 1
let dragging = false
let lastX = 0
let lastY = 0
let autoSpin = 0

watch(
  () => [props.lat, props.lon],
  ([lat, lon], [oldLat, oldLon]) => {
    prevLat = ((oldLat ?? lat) * Math.PI) / 180
    prevLon = ((oldLon ?? lon) * Math.PI) / 180
    targetLat = (lat * Math.PI) / 180
    targetLon = (lon * Math.PI) / 180
    arcProgress = 0
  },
)

// 900 равномерных точек на сфере (алгоритм Фибоначчи)
const N = 900
const spherePoints: Array<{ x: number; y: number; z: number }> = []
const goldenAngle = Math.PI * (3 - Math.sqrt(5))
for (let i = 0; i < N; i++) {
  const y = 1 - (i / (N - 1)) * 2
  const r = Math.sqrt(1 - y * y)
  const theta = goldenAngle * i
  spherePoints.push({
    x: Math.cos(theta) * r,
    y,
    z: Math.sin(theta) * r,
  })
}

function latLonToVec(latRad: number, lonRad: number) {
  const cosLat = Math.cos(latRad)
  return {
    x: cosLat * Math.sin(lonRad),
    y: -Math.sin(latRad),
    z: cosLat * Math.cos(lonRad),
  }
}

function rotatePoint(
  p: { x: number; y: number; z: number },
  rotY: number,
  rotX: number,
) {
  const cosY = Math.cos(rotY)
  const sinY = Math.sin(rotY)
  const x1 = p.x * cosY - p.z * sinY
  const z1 = p.x * sinY + p.z * cosY

  const cosX = Math.cos(rotX)
  const sinX = Math.sin(rotX)
  const y2 = p.y * cosX - z1 * sinX
  const z2 = p.y * sinX + z1 * cosX

  return { x: x1, y: y2, z: z2 }
}

function onPointerDown(e: PointerEvent) {
  dragging = true
  lastX = e.clientX
  lastY = e.clientY
  ;(e.target as HTMLElement)?.setPointerCapture?.(e.pointerId)
}

function onPointerMove(e: PointerEvent) {
  if (!dragging) return
  const dx = e.clientX - lastX
  const dy = e.clientY - lastY
  lastX = e.clientX
  lastY = e.clientY
  targetLon -= dx * 0.006
  targetLat = Math.max(-1.2, Math.min(1.2, targetLat + dy * 0.006))
}

function onPointerUp() {
  dragging = false
}

onMounted(() => {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const render = (time: number) => {
    const dpr = window.devicePixelRatio || 1
    const rect = canvas.getBoundingClientRect()
    const w = Math.max(1, Math.floor(rect.width))
    const h = Math.max(1, Math.floor(rect.height))

    if (canvas.width !== w * dpr || canvas.height !== h * dpr) {
      canvas.width = w * dpr
      canvas.height = h * dpr
    }

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    ctx.clearRect(0, 0, w, h)

    if (!dragging) {
      autoSpin += 0.0007
    }

    curLon += (targetLon - curLon) * 0.065
    curLat += (targetLat - curLat) * 0.065
    if (arcProgress < 1) {
      arcProgress = Math.min(1, arcProgress + 0.025)
    }

    const cx = w / 2
    const cy = h / 2
    const radius = Math.min(w, h) * 0.46

    // Внешнее атмосферное свечение
    const outerGlow = ctx.createRadialGradient(cx, cy, radius * 0.72, cx, cy, radius * 1.15)
    if (props.connected) {
      outerGlow.addColorStop(0, 'rgba(52, 211, 153, 0.08)')
      outerGlow.addColorStop(0.55, 'rgba(255, 255, 255, 0.03)')
      outerGlow.addColorStop(1, 'rgba(0, 0, 0, 0)')
    } else {
      outerGlow.addColorStop(0, 'rgba(255, 255, 255, 0.05)')
      outerGlow.addColorStop(1, 'rgba(0, 0, 0, 0)')
    }
    ctx.fillStyle = outerGlow
    ctx.beginPath()
    ctx.arc(cx, cy, radius * 1.15, 0, Math.PI * 2)
    ctx.fill()

    // Объёмная чёрная сфера с мягким бликом Apple-style
    const sphereGrad = ctx.createRadialGradient(
      cx - radius * 0.32,
      cy - radius * 0.34,
      radius * 0.08,
      cx,
      cy,
      radius,
    )
    sphereGrad.addColorStop(0, '#181822')
    sphereGrad.addColorStop(0.55, '#09090e')
    sphereGrad.addColorStop(1, '#030305')

    ctx.fillStyle = sphereGrad
    ctx.beginPath()
    ctx.arc(cx, cy, radius, 0, Math.PI * 2)
    ctx.fill()

    // Тонкий ободок (rim light)
    ctx.strokeStyle = props.connected
      ? 'rgba(52, 211, 153, 0.22)'
      : 'rgba(255, 255, 255, 0.11)'
    ctx.lineWidth = 1.2
    ctx.stroke()

    const rotY = -curLon + (dragging ? 0 : Math.sin(autoSpin) * 0.035)
    const rotX = curLat

    // Точки сферы
    for (let i = 0; i < N; i++) {
      const p = rotatePoint(spherePoints[i], rotY, rotX)
      if (p.z < -0.22) continue

      const depth = (p.z + 1) / 2
      const px = cx + p.x * radius
      const py = cy + p.y * radius
      const alpha = p.z > 0 ? 0.14 + depth * 0.56 : 0.04
      const size = p.z > 0 ? 0.8 + depth * 1.15 : 0.65

      ctx.fillStyle = `rgba(236, 240, 250, ${alpha.toFixed(3)})`
      ctx.beginPath()
      ctx.arc(px, py, size, 0, Math.PI * 2)
      ctx.fill()
    }

    // Дуга перелёта при смене страны
    if (arcProgress < 1) {
      const p1 = rotatePoint(latLonToVec(prevLat, prevLon), rotY, rotX)
      const p2 = rotatePoint(
        latLonToVec((props.lat * Math.PI) / 180, (props.lon * Math.PI) / 180),
        rotY,
        rotX,
      )
      if (p1.z > -0.2 && p2.z > -0.2) {
        const x1 = cx + p1.x * radius
        const y1 = cy + p1.y * radius
        const x2 = cx + p2.x * radius
        const y2 = cy + p2.y * radius
        const mx = (x1 + x2) / 2
        const my = (y1 + y2) / 2 - Math.hypot(x2 - x1, y2 - y1) * 0.25

        ctx.save()
        ctx.strokeStyle = `rgba(255, 255, 255, ${(1 - arcProgress) * 0.5})`
        ctx.lineWidth = 1.5
        ctx.setLineDash([4, 4])
        ctx.beginPath()
        ctx.moveTo(x1, y1)
        ctx.quadraticCurveTo(mx, my, x2, y2)
        ctx.stroke()
        ctx.restore()
      }
    }

    // Соседние локации на видимой полусфере
    if (props.locations?.length) {
      const seen = new Set<string>()
      for (const loc of props.locations) {
        if (loc.active || seen.has(loc.code)) continue
        seen.add(loc.code)

        const lv = latLonToVec((loc.lat * Math.PI) / 180, (loc.lon * Math.PI) / 180)
        const lp = rotatePoint(lv, rotY, rotX)
        if (lp.z <= 0.12) continue

        const lx = cx + lp.x * radius
        const ly = cy + lp.y * radius
        const fade = Math.min(1, (lp.z - 0.12) * 1.8)

        ctx.fillStyle = `rgba(255, 255, 255, ${(0.45 * fade).toFixed(3)})`
        ctx.beginPath()
        ctx.arc(lx, ly, 2.3, 0, Math.PI * 2)
        ctx.fill()

        ctx.font = '500 10px Inter, system-ui, sans-serif'
        ctx.fillStyle = `rgba(255, 255, 255, ${(0.48 * fade).toFixed(3)})`
        ctx.fillText(loc.code, lx + 6, ly + 3)
      }
    }

    // Маркер активной локации
    const targetVec = latLonToVec((props.lat * Math.PI) / 180, (props.lon * Math.PI) / 180)
    const tp = rotatePoint(targetVec, rotY, rotX)
    if (tp.z > -0.1) {
      const mx = cx + tp.x * radius
      const my = cy + tp.y * radius
      const pulse = (Math.sin(time * 0.004) + 1) / 2

      const markerColor = props.connected
        ? '52, 211, 153'
        : props.connecting
          ? '251, 191, 36'
          : '255, 255, 255'

      // Мягкое свечение под маркером
      const halo = ctx.createRadialGradient(mx, my, 1, mx, my, 18)
      halo.addColorStop(0, `rgba(${markerColor}, 0.45)`)
      halo.addColorStop(1, `rgba(${markerColor}, 0)`)
      ctx.fillStyle = halo
      ctx.beginPath()
      ctx.arc(mx, my, 18, 0, Math.PI * 2)
      ctx.fill()

      // Пульсирующее кольцо
      ctx.strokeStyle = `rgba(${markerColor}, ${(0.25 + pulse * 0.4).toFixed(3)})`
      ctx.lineWidth = 1.5
      ctx.beginPath()
      ctx.arc(mx, my, 6 + pulse * 9, 0, Math.PI * 2)
      ctx.stroke()

      // Центральная точка
      ctx.fillStyle = `rgba(${markerColor}, 1)`
      ctx.beginPath()
      ctx.arc(mx, my, 4, 0, Math.PI * 2)
      ctx.fill()

      // Подпись текущей точки
      const activeLoc = props.locations?.find((l) => l.active)
      if (activeLoc) {
        const label = activeLoc.country
        ctx.font = '600 11.5px Inter, system-ui, sans-serif'
        const tw = ctx.measureText(label).width
        const px = mx + 11
        const py = my - 10

        ctx.fillStyle = 'rgba(12, 12, 18, 0.78)'
        ctx.strokeStyle = `rgba(${markerColor}, 0.45)`
        ctx.lineWidth = 1
        ctx.beginPath()
        ctx.roundRect(px, py - 8, tw + 14, 20, 10)
        ctx.fill()
        ctx.stroke()

        ctx.fillStyle = 'rgba(255, 255, 255, 0.95)'
        ctx.fillText(label, px + 7, py + 6)
      }
    }

    raf = window.requestAnimationFrame(render)
  }

  raf = window.requestAnimationFrame(render)
})

onBeforeUnmount(() => {
  if (raf) window.cancelAnimationFrame(raf)
})
</script>

<template>
  <canvas
    ref="canvasRef"
    class="h-full w-full cursor-grab touch-none active:cursor-grabbing"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="onPointerUp"
    @pointercancel="onPointerUp"
  />
</template>
