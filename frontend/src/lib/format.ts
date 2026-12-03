export function fmtSpeed(bps: number): string {
  if (!bps || bps < 0) return '0 Б/с'
  const units = ['Б/с', 'КБ/с', 'МБ/с', 'ГБ/с']
  let v = bps
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)} ${units[i]}`
}

export function fmtUptime(startedAt: number, now: number): string {
  if (!startedAt) return '00:00'
  const total = Math.max(0, Math.floor(now / 1000 - startedAt))
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return h > 0 ? `${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`
}

export function fmtClock(ms: number): string {
  const d = new Date(ms)
  return d.toLocaleTimeString('ru-RU', { hour12: false })
}

export function delayTone(delay: number): string {
  if (delay < 0) return 'text-muted'
  if (delay < 120) return 'text-emerald-400'
  if (delay < 300) return 'text-amber-400'
  return 'text-rose-400'
}

export function delayLabel(delay: number): string {
  if (delay === undefined || delay === null || delay < 0) return '—'
  return `${delay} мс`
}

const BADGES: Record<string, string> = {
  vless: 'VL',
  vmess: 'VM',
  trojan: 'TJ',
  shadowsocks: 'SS',
  hysteria2: 'HY2',
  hysteria: 'HY',
  tuic: 'TU',
}

export function typeBadge(type: string): string {
  return BADGES[type] ?? type.slice(0, 3).toUpperCase()
}

export function fmtBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0'
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ']
  let v = bytes
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v >= 100 ? Math.round(v) : v.toFixed(1)} ${units[i]}`
}

export function fmtDate(unix: number): string {
  if (!unix) return ''
  return new Date(unix * 1000).toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

export function trafficSummary(used: number, total: number): string {
  if (!total) return ''
  return `${fmtBytes(used)} из ${fmtBytes(total)}`
}

export function trafficPercent(used: number, total: number): number {
  if (!total) return 0
  return Math.min(100, Math.round((used / total) * 100))
}

export function daysLeft(expire: number): number {
  if (!expire) return -1
  const diff = expire * 1000 - Date.now()
  return Math.max(0, Math.ceil(diff / 86400000))
}
