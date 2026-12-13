export type Server = {
  code: string
  name: string
  proto: string
  ping: number
  favorite?: boolean
}

export const servers: Server[] = [
  { code: 'nl', name: 'Amsterdam', proto: 'VLESS · Reality', ping: 38, favorite: true },
  { code: 'de', name: 'Frankfurt', proto: 'VLESS · TLS', ping: 44 },
  { code: 'fi', name: 'Helsinki', proto: 'Hysteria2', ping: 51 },
  { code: 'se', name: 'Stockholm', proto: 'VLESS · Reality', ping: 47 },
  { code: 'pl', name: 'Warsaw', proto: 'VMess · WS', ping: 58 },
  { code: 'tr', name: 'Istanbul', proto: 'Trojan · TLS', ping: 63 },
]

export type LogLine = { level: 'info' | 'warn' | 'error' | 'debug'; text: string }

export const logPool: LogLine[] = [
  { level: 'info', text: 'sing-box started, mixed → 127.0.0.1:2080' },
  { level: 'info', text: 'selector: outbound Amsterdam · VLESS selected' },
  { level: 'debug', text: 'route: rule-set geoip-ru → direct' },
  { level: 'info', text: 'system proxy enabled 127.0.0.1:2080' },
  { level: 'debug', text: 'dns: query api.github.com → 140.82.121.5 via DoH' },
  { level: 'info', text: 'clash api listening 127.0.0.1:9090' },
  { level: 'warn', text: 'ping: Helsinki timed out, retry in 5s' },
  { level: 'debug', text: 'rule: DOMAIN-SUFFIX,openai.com → proxy' },
  { level: 'info', text: 'traffic: ↑ 2.1 MB ↓ 18.4 MB' },
  { level: 'info', text: 'network check: online, rtt 38 ms' },
  { level: 'warn', text: 'tun: interface wintun0 not elevated, fallback to proxy' },
  { level: 'info', text: 'subscription updated: 6 nodes, expires 2027-01-14' },
]

export type Toggle = { label: string; hint: string; on: boolean; tone?: 'emerald' | 'rose' }

export type SettingsGroup = { title: string; rows: Toggle[] }

export const settingsGroups: SettingsGroup[] = [
  {
    title: 'Сеть',
    rows: [
      { label: 'Системный прокси', hint: 'прописывать 127.0.0.1:2080 при подключении', on: true },
      { label: 'TUN-режим (системный VPN)', hint: 'весь трафик ПК, нужны права админа', on: false },
      { label: 'Защита системного прокси', hint: 'при сбое ядра прокси уходит в недоступный адрес', on: true, tone: 'rose' },
      { label: 'Автозапуск с системой', hint: 'запускать KARY при входе в Windows', on: true },
    ],
  },
]
