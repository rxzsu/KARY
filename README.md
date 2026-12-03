# KARY

Десктоп-клиент для прокси на базе **sing-box** (Windows). Wails v3 + Go с фронтендом на Vue 3.

## Стек

| Слой | Технологии |
|---|---|
| Оболочка | Wails v3.1 (Go), frameless-окно, встроенный WebView2 |
| Ядро | sing-box 1.14.7, зашит в бинарь через `go:embed`, распаковывается в `%APPDATA%\KARY\bin` |
| Управление ядром | sidecar-процесс + Clash API (REST + WebSocket) |
| Фронтенд | Vue 3, Vite 8, TypeScript, Tailwind CSS 4, Pinia, motion-v |
| Пакетный менеджер | bun |

## Как устроено

```
main.go                 точка входа, окно, регистрация сервиса
service.go              мост Go → TS (подписки, автообновление, старт/стоп, окно)
internal/assets         go:embed ядра + распаковка по хешу
internal/core
  parse.go              парсер подписок: vless / vmess / trojan / ss / hysteria2
  xray.go               Xray JSON → sing-box (Remnawave, полные конфиги)
  clashyaml.go          Clash/mihomo YAML → узлы + правила
  happ.go               расшифровка happ://crypt…crypt5 (ключи в happkeys/)
  age.go                age-подписки (ASCII armor + X25519/hybrid)
  headers.go            subscription-userinfo, profile-title, update-interval
  config.go             генерация config.json (mixed inbound + selector + route)
  clash.go              клиент Clash API: селект узла, замер задержки, traffic WS
  manager.go            жизненный цикл процесса, состояние, логи, ping
  store.go              settings.json / profiles.json
  sysproxy_*.go         системный прокси Windows (реестр + WinINET refresh)
  autostart_*.go        автозапуск через HKCU Run
frontend/src
  stores/core.ts        Pinia-стор, подписка на события core:state / core:traffic / core:log
  views/                Главная, Серверы, Логи, Настройки
```

Трафик идёт так: приложение пишет `config.json` → запускает `sing-box run` → ждёт Clash API →
прописывает системный прокси `127.0.0.1:2080` (если включено) → стримит трафик и логи в UI.
Переключение узла идёт через `PUT /proxies/proxy`, без перезапуска ядра.

## Разработка

```bash
.\dev.ps1             # hot reload (Go + Vite), без спонсорского футера Wails
wails3 build          # прод-сборка → bin/kary.exe
go test ./internal/... # парсер + валидация конфига ядром + e2e жизненного цикла
```

Полезное:

- `wails3 generate bindings -ts -d frontend/bindings` — после изменения экспортируемых методов сервиса.
- Тест `TestBuildConfigIsValid` гоняет `sing-box check` на сгенерированном конфиге.
- `TestManagerLifecycle` поднимает реальное ядро, проверяет Clash API, mixed-порт и остановку.

## Форматы подписок

| Источник | Что принимаем |
|---|---|
| 3x-ui | base64-список `vless/vmess/trojan/ss` + `subscription-userinfo` |
| Marzban | то же + `profile-title` |
| Remnawave | base64-ссылки **и** Xray JSON (`serveJsonAtBaseSubscription`): объект, массив или `{outbounds:[...]}` |
| Clash / mihomo | YAML (`?format=clash`): `proxies`, `proxy-groups`, `rules` |
| Happ | `happ://crypt` … `happ://crypt5` (RSA PKCS#1 v1.5, для crypt5 — CDAB + ChaCha20-Poly1305) |
| age | ASCII-armored age-файл + ключ `AGE-SECRET-KEY-1…` / `…-PQ-1…` |

Ключ age хранится в `profiles.json` не в открытом виде: на Windows он шифруется через DPAPI текущего пользователя.

Из заголовков берём лимит трафика, дату окончания, интервал обновления и ссылку на веб-страницу подписки.

Правила Clash (`DOMAIN`, `DOMAIN-SUFFIX`, `DOMAIN-KEYWORD`, `IP-CIDR`, `SRC-IP-CIDR`, `PROCESS-NAME`,
`DST-PORT`, `MATCH`) конвертируются в route-правила sing-box. `GEOIP`/`GEOSITE` пропускаются:
в sing-box 1.12+ встроенные базы удалены, нужны внешние rule-set.

Не поддерживаем: WireGuard-конфиги, транспорт `xhttp` (его нет в sing-box), `GEOIP`/`GEOSITE` без rule-set.

## Статус

Готово: sidecar-ядро, импорт подписок (Marzban / Remnawave / 3x-ui) и вставка конфигов,
список узлов с пингом, переключение на лету, системный прокси, логи, счётчики скорости,
лимит трафика и срок действия из заголовков, автозапуск с системой и обновление подписок
по `profile-update-interval`.

Дальше: TUN-режим (wintun, права админа), правила маршрутизации по приложениям, трей.
