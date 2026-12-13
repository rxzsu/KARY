# KARY

Десктопный клиент для прокси и VPN на базе **sing-box** (основная платформа — Windows). Wails v3 + Go с фронтендом на Vue 3. В репозитории также есть Android-скаффолд на WebView + VpnService: APK собирается в prerelease-воркфлоу и прикладывается к бета-релизу (экспериментально).

## Стек

| Слой | Технологии |
|---|---|
| Оболочка | Wails v3.1 (Go), frameless-окно, встроенный WebView2, системный трей |
| Ядро | Последняя стабильная версия sing-box выбирается в CI, проверяется по SHA-256 и встраивается через `go:embed`; локально ядро распаковывается в `%APPDATA%\KARY\bin` |
| Управление ядром | sidecar-процесс + Clash API (REST + WebSocket) |
| Фронтенд | Vue 3, Vite 8, TypeScript, Tailwind CSS 4, Pinia, motion-v |
| Пакетный менеджер | bun |
| Платформы | Windows (прод), Android (скаффолд, экспериментально) |

## Как устроено

```
main.go                 точка входа, окно, трей, регистрация сервиса
service.go              мост Go → TS: подписки, обновления, старт/стоп, окно, IP/спидтест
internal/assets         go:embed ядра + распаковка по хешу
internal/core
  parse.go              парсер подписок: vless / vmess / trojan / ss / hysteria2
  xray.go               Xray JSON → sing-box (Remnawave, полные конфиги)
  clashyaml.go          Clash/mihomo YAML → узлы + правила
  cryptlinks.go         расшифровка happ://crypt…crypt5 (ключи в cryptkeys/)
  age.go                age-подписки (ASCII armor + X25519/hybrid)
  headers.go            subscription-userinfo, profile-title, update-interval
  config.go             генерация config.json (mixed + selector + route + rule_set, опционально TUN)
  clash.go              клиент Clash API: селект узла, замер задержки, traffic WS
  manager.go            жизненный цикл процесса, состояние, логи, ping, автозапуск
  store.go              settings.json / profiles.json, защита age-ключа через DPAPI
  geoip.go              определение страны узла по IP
  admin_*.go            проверка прав администратора для TUN
  sysproxy_*.go         системный прокси Windows (реестр + WinINET refresh)
  autostart_*.go        автозапуск через HKCU Run
frontend/src
  stores/core.ts        Pinia-стор, подписка на события core:state / core:traffic / core:log
  views/                Главная, Серверы, Логи, Настройки, трей
  components/           ConnectOrb, ImportDialog, WelcomeOverlay, Sidebar, TitleBar и др.
```

Трафик идёт так: приложение пишет `config.json` → запускает `sing-box run` → ждёт Clash API →
прописывает системный прокси `127.0.0.1:2080` (если включено) → стримит трафик и логи в UI.
Переключение узла идёт через `PUT /proxies/proxy`, без перезапуска ядра.

Если в настройках включён TUN, но процесс не запущен от администратора, KARY не даёт ядру
упасть с `Access is denied`: флаг TUN сбрасывается, в логи пишется предупреждение, и приложение
поднимает обычный mixed-прокси. Для включения TUN из UI используется перезапуск через UAC.
Смена `mixedPort` или `clashPort` при активном подключении перезапускает ядро, чтобы новый порт
реально слушался до того, как на него переключится системный прокси.

## Разработка

```bash
.\dev.ps1                       # hot reload (Go + Vite), без спонсорского футера Wails
wails3 build                    # прод-сборка → bin/kary.exe
go test ./internal/...          # парсеры, валидация конфига ядром, e2e жизненного цикла
cd frontend && bun run build    # vue-tsc + production-сборка фронтенда
cd frontend && bun run lint     # eslint + prettier
```

Версия приложения и ядра не лежит в исходниках: CI передаёт их линкеру через
`KARY_LDFLAGS` (`-X main.AppVersion`, `-X main.BuildVersion`,
`-X github.com/nsvl/kary/internal/assets.CoreVersion`), а `build/windows/Taskfile.yml`
подставляет переменную в `-ldflags`. Локальная сборка остаётся с `AppVersion = "dev"`
и никогда не выглядит как опубликованный релиз:

```bash
KARY_LDFLAGS="-X main.AppVersion=1.0.0 -X main.BuildVersion=local" wails3 build
```

Полезное:

- `wails3 generate bindings -ts -d frontend/bindings` — после изменения экспортируемых методов сервиса.
- `go build ./...` на Windows падает на пакете `build/ios` из шаблона Wails (у него нет `main` под эту
  платформу). Собирать приложение нужно через `go build .` или `wails3 build`; `go vet ./...` и
  `go test ./...` при этом проходят.
- `TestBuildConfigIsValid` гоняет `sing-box check` на сгенерированном конфиге.
- `TestManagerLifecycle` поднимает реальное ядро, проверяет Clash API, mixed-порт и остановку.
- `TestStartDisablesTunWithoutAdmin` проверяет откат к прокси без прав администратора.
- `TestUpdateSettingsRestartsCoreOnPortChange` проверяет перезапуск ядра при смене портов.

## Возможности

- Импорт подписок и вставка ссылок/конфигов, список узлов с пингом и автовыбором лучшего.
- Переключение узла на лету, счётчики скорости, аптайм, логи ядра в реальном времени.
- Системный прокси Windows, TUN-режим (нужны права администратора), kill switch при падении
  ядра, DNS-режимы (системный / DoH / DoT / свой), Fake IP и split-DNS для китайских доменов.
- Кастомные правила маршрутизации (домены, IP/CIDR, процессы, GEOIP/GEOSITE) с пресетами,
  drag&drop порядком, включением/выключением и выбором процесса из запущенных.
- Проверка внешнего IP через ip-api.com / ipwho.is / ipinfo.io с фолбэком и спидтест
  через `speed.cloudflare.com`: загрузка, выгрузка и джиттер (средняя разница между RTT).
  Замер идёт через VPN, когда он включён.
- Лимит трафика, срок действия и интервал обновления из заголовков подписки; автообновление
  по `profile-update-interval` и уведомления об истечении/лимите; бета-канал обновлений
  через GitHub Releases с прогрессом и проверкой SHA256 инсталлятора.
- Минималистичный UI с треем, кастомным контекстным меню и мобильной адаптацией.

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
`DST-PORT`, `GEOIP`, `GEOSITE`, `MATCH`) конвертируются в route-правила sing-box.
`GEOIP`/`GEOSITE` маппятся на внешние бинарные rule-set из `MetaCubeX/meta-rules-dat` (ветка `sing`).
KARY кэширует их в `%APPDATA%\KARY\rulesets`, перепроверяет по ETag/Last-Modified и при отсутствии
сети использует последнюю хорошую копию. В конфиг попадают уже локальные `path`. Встроенные geo-базы
в sing-box 1.12+ удалены, поэтому без rule-set эти правила работать не могли.

Не поддерживаем: WireGuard-конфиги и транспорт `xhttp` (его нет в sing-box).

## Статус

Готово: sidecar-ядро, импорт подписок (Marzban / Remnawave / 3x-ui) и вставка конфигов,
список узлов с пингом, переключение на лету, системный прокси, TUN-режим с запросом прав
администратора, kill switch, DNS-настройки, кастомные правила маршрутизации (включая
`GEOIP`/`GEOSITE` через кэшируемые rule-set), логи, счётчики скорости, автовыбор сервера,
проверка IP, спидтест, лимит трафика и срок действия из заголовков, уведомления, автозапуск
с системой, обновление подписок по `profile-update-interval` и обновление приложения
с GitHub Releases с прогрессом и проверкой SHA256.

Pre-release-версии имеют вид `<next-stable>-beta.N`, где `N` считается только внутри базовой версии:
после выхода стабильного тега `vX.Y.Z` база сдвигается и счётчик `beta` начинается заново с `1`.

Дальше: расширение Android-версии, поддержка WireGuard и `xhttp` (после появления в sing-box),
macOS/Linux.
