# Поднятие RF-ноды Vervstack с нуля (без доступа к GitHub / с нестабильным Docker Hub)

Инструкция универсальна для любой VPS в РФ ЦОД (Ubuntu 24.04 / Ubuntu с systemd). GitHub при этом может быть полностью недоступен — проверено на живом RF VPS с таймаутом `github.com`.

Эта же инструкция доступна без GitHub: `https://vervstack.ru/mirror/rf-runbook.md`.

## 1. Что делает инфраструктура зеркал (уже развёрнута)

- `https://vervstack.ru/install.sh` (и `/install`) — публичный установочный скрипт без GitHub.
- Garage S3 бакет `verv-releases` хранит **только последний** релиз бинарей: `releases/latest/download/verv_<os>_<arch>`, `releases/latest/tag.txt`, `install.sh`. Старые версии бинарей в S3 не хранятся; закреплённая `VERV_VERSION` скачивается только из GitHub.
- Публичное (без подписи) зеркало файлов: `https://vervstack.ru/mirror/`:
  - `tag.txt` — последний тег `verv`;
  - `latest/verv_<os>_<arch>` — бинари для самообновления и проверки обновлений;
  - `sysbox/releases.json` и `sysbox/<tag>/<deb>` — пакеты sysbox без `api.github.com`;
  - `alexskilled.keys` — дефолтные SSH-ключи без `github.com`.
- CR mirror (pull-through кэш Docker Hub без авторизации): `https://cr-mirror.vervstack.ru`. Подходит для `/etc/docker/daemon.json` → `registry-mirrors` и отдаёт манифесты, слои и список тегов Docker Hub (включая `vervstack/velez`).

## 2. Установка `verv` одной командой

Под обычным пользователем (ставит в `~/.local/bin/verv`):
```sh
curl -fsSL https://vervstack.ru/install.sh | sh
```

Или сразу под root (ставит в `/usr/local/bin/verv`):
```sh
curl -fsSL https://vervstack.ru/install.sh | sudo sh
```

Скрипт сначала пробует GitHub, при таймауте/ошибке соединения (примерно 5–10 с) автоматически переключается на S3-зеркало и печатает `GitHub unavailable, falling back to S3 mirror`. Проверка: `verv --version` (бинарь не должен зависать на проверке обновлений — fallback на зеркало занимает секунды). Самообновление: `verv upgrade`.

Если нужен другой свой mirror-эндпоинт внутренних артефактов бинаря, используется env `VERV_MIRROR_URL` (по умолчанию `https://vervstack.ru/mirror`).

## 3. `setup-server`: Docker, CR mirror и sysbox на RF VPS

`setup-server` запускается **только под root** на Linux. Он создаёт deploy-пользователя, настраивает SSH, ставит базовые пакеты, Docker (`download.docker.com`), пишет `registry-mirrors` в `/etc/docker/daemon.json`, ставит `verv` в системный путь, ключевой каталог Velez и sysbox (пакеты берутся из GitHub, а при недоступности GitHub — автоматически из `vervstack.ru/mirror/sysbox`).

Логика выбора CR mirror:
- По умолчанию `setup-server` проверяет `https://registry-1.docker.io/v2/` (таймаут 5 с; ответы 2xx/3xx/401 = Docker Hub доступен).
- Если Docker Hub недоступен:
  - в интерактивном терминале предлагает mirror URL (предзаполнен `https://cr-mirror.vervstack.ru`, можно ввести свой или `none`);
  - в неинтерактивном запуске или при `SETUP_ASSUME_YES=1` сразу использует `https://cr-mirror.vervstack.ru`.
- Явный выбор (работает всегда, даже когда Docker Hub доступен): флаг `--docker-mirror` или env `DOCKER_MIRROR`. Принимаются полный URL или голый хост (`cr-mirror.vervstack.ru` → `https://cr-mirror.vervstack.ru`), либо `none` / `--docker-mirror=""` для отказа от mirror.
- При записи в `/etc/docker/daemon.json` существующие ключи сохраняются, старый `registry-mirrors` заменяется, перед изменением создаётся `daemon.json.bak` (атомарная запись через temp+rename). Затем dockerd перечитывает конфиг (`systemctl reload docker`, при ошибке — restart).

Непрерывная (non-TTY) команда без последующих интерактивных вопросов:
```sh
sudo env USER_PWD='<strong-deploy-user-password>' SETUP_ASSUME_YES=1 \
  /usr/local/bin/verv setup-server --docker-mirror=https://cr-mirror.vervstack.ru
```
В не-TTY режиме `setup-server` завершается сразу после системной настройки с exit code 0 (не пытается рисовать диалоги Bubble Tea) и подсказывает следующий шаг.

Дополнительные переменные/флаги при ограничениях сети:
- `VERV_DOCKER_REPO_URL` — свой apt-репозиторий Docker (`<base>/gpg` и `<base> <codename> stable`), если `download.docker.com` недоступен.
- `VERV_GOPROXY` (или автоматический retry с `https://goproxy.io` при падении `go mod tidy`) — для `go mod tidy` через `verv` на RF.

Проверка после шага:
```sh
docker info | grep -A2 -i "Registry Mirrors"   # там https://cr-mirror.vervstack.ru/
curl -fsS https://cr-mirror.vervstack.ru/v2/    # {} (HTTP 200)
```

## 4. Деплой Velez на RF VPS

```sh
sudo /usr/local/bin/verv deploy-velez --version <tag-образа-velez> --mount-daemon-json
```
- Флаг `--version` отключает запрос списка тегов на `hub.docker.com` (который из РФ нестабилен) и диалог выбора версии. Без `--version` в интерактивном терминале версия выбирается из списка Docker Hub, в не-TTY берётся первая полученная версия (если список недоступен — ошибка с подсказкой передать `--version`).
- `--mount-daemon-json` монтирует хостовый `/etc/docker/daemon.json` в контейнер Velez (по умолчанию флаг спрашивается интерактивно).
- Образ `vervstack/velez:<tag>` скачивается dockerd через настроенный CR mirror.
- Контейнер называется `velez`, порт хоста по умолчанию `53890`. Ключи и состояние лежат в `/opt/velez` (при `--key-path` — в своём каталоге), внутри контейнера смонтированы как `/tmp/velez`. `local_state.json` содержит `VelezKey`.
- Проверка API с самой VPS: `curl -H "Authorization: $VELEZ_KEY" http://127.0.0.1:53890/api/dms/list -d '{}' -H 'Content-Type: application/json'`. Заголовок `Authorization` принимает сам `VelezKey` без префикса `Bearer`.

## 5. Ручная выдача домена и TLS (через API DMS и DNS-01)

В текущей версии домен и сертификат назначаются через API (без отдельного UI-визарда «Assign domain»). Все запросы ниже — `POST` с заголовками `Authorization: $VELEZ_KEY` и `Content-Type: application/json` к `http://127.0.0.1:53890`.

### 5.1 DMS-инстанс и токен Cloudflare
1. Создать DMS (одноразово; имя например `cloudflare-main`):
   `POST /api/dms/create` с `{"name":"cloudflare-main","engineType":"cloudflare","environment":"PROD"}` — возвращает `taskId` (асинхронная джоба). Подождать появления инстанса в `POST /api/dms/list` (`{}`).
2. Токен Cloudflare с правами **Zone → Zone → Read** и **Zone → DNS → Edit** на нужную зону. Если на токене в Cloudflare включён IP Address Filtering (allowlist IP), в него ОБЯЗАТЕЛЬНО должен входить публичный IP той VPS, где работает Velez (иначе Cloudflare отклоняет вызовы с ошибкой `Cannot use the access token from location: <ip>`). Проверка без сохранения:
   `POST /api/dms/token/ping` с `{"engineType":"cloudflare","token":"<CF_TOKEN>"}`.
   Сохранение (повторно валидируется провайдером, при ошибке НЕ сохраняется):
   `POST /api/dms/token/add` с `{"instanceName":"cloudflare-main","engineType":"cloudflare","token":"<CF_TOKEN>"}`.
3. Получить `zoneId`:
   `POST /api/dms/zone/list` с `{"instanceName":"cloudflare-main"}`.

### 5.2 A-запись на публичный IP RF VPS
`POST /api/dms/record/create`:
```json
{"instanceName":"cloudflare-main","zoneId":"<zoneId>","type":"A","name":"app","content":"<PUBLIC_IP_VPS>","ttl":300,"proxied":false}
```
Ответ вернёт полное имя `app.example.com`. Поддерживаются также `AAAA`, `CNAME` и `TXT` (TXT нужен для ACME DNS-01, но руками его вводить не надо). Удаление записи: `POST /api/dms/record/delete` (`instanceName`, `zoneId`, `recordId`).

### 5.3 WebServer и выпуск сертификата DNS-01
1. Поднять или подключить WebServer AAS (nginx). Для нового: `POST /api/webserver/create` (`{"name":"web","httpPort":80,"httpsPort":443}`), дождаться `status: "running"` в `POST /api/webserver/get` (`{"name":"web"}`). На машине с уже занятыми портами 80/443 задайте свободные `httpPort`/`httpsPort` или используйте существующий Velez-WebServer. Продакшен-nginx, развёрнутый через `docker compose` мимо Velez (без меток Velez), `EnableAcmeDnsCerts` не трогает.
2. Найти адрес Velez, доступный из контейнера certbot в сети default bridge:
   ```sh
   GW=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
   echo "http://$GW:53890"
   ```
3. Вызвать `POST /api/webserver/acme/dns/enable`:
   ```json
   {
     "name": "web",
     "domains": ["app.example.com"],
     "email": "admin@example.com",
     "dmsInstance": "cloudflare-main",
     "hookBaseUrl": "http://<GW>:53890",
     "propagationSeconds": 30
   }
   ```
   Поле `server` НЕ передаём для боевого Let's Encrypt. Для теста на staging: `"server": "https://acme-staging-v02.api.letsencrypt.org/directory"`. Опционально `schedule` (5 полей cron, по умолчанию `"17 3 * * *"`).
4. Ответ: `{"cronName":"web-acme","certDirectory":"/etc/letsencrypt/live/app.example.com"}`. Сама выдача идёт асинхронно джобой `CronJob` в контейнере `certbot/certbot`. Проверка статуса запусков:
   `GET /api/crons/get?serviceName=web&environment=<env>&name=web-acme` (поле `runs[0].status` становится `ok`; при ошибке — `failed` и хвост логов). Сертификаты лежат в named volume `web-acme` (`subpath: conf` монтируется в контейнер WebServer на `/etc/letsencrypt` read-only). Проверить чтение внутри контейнера: `docker exec web cat /etc/letsencrypt/live/app.example.com/fullchain.pem`.
5. После того как запуск стал `ok` и файлы на месте, прописать в конфиг сайта WebServer:
   - `ssl_certificate /etc/letsencrypt/live/app.example.com/fullchain.pem;`
   - `ssl_certificate_key /etc/letsencrypt/live/app.example.com/privkey.pem;`
   - `server_name app.example.com;`
   Создать/обновить конфиг сайта (`POST /api/webserver/configs/create_site` с `fileName: "app.conf"`, `content: "..."` — создаётся выключенным, или `PUT /api/webserver/configs/put` с `saveMode`), включить `POST /api/webserver/configs/set_site_enabled` (`{"name":"web","fileName":"app.conf","isEnabled":true}`), затем `POST /api/webserver/reload` (`{"name":"web"}`). Не включайте SSL-сайт до появления файлов сертификата — `nginx -t` упадёт на несуществующем пути.
6. Продление автоматическое: ежедневная джоба запускает `certbot --keep-until-expiring --cert-name app.example.com` с теми же auth/cleanup хуками; после успешного продления выполняется `nginx -s reload`. Фиксированный `--cert-name` исключает расщепление lineage на `-0001` и протухшие пути в nginx.

Отзыв/выключение: `POST /api/webserver/acme/disable` (`{"name":"web"}`) удаляет cron-задачу — токен хуков сразу перестаёт приниматься (401), уже выписанные сертификаты остаются до истечения.

## 6. Опционально: свой внешний HTTP/SOCKS прокси пользователя

Roadmap сам прокси-серверов не ставит, но если у пользователя уже есть собственный внешний прокси, его можно передать сервису через `HTTP_PROXY`/`HTTPS_PROXY`/`NO_PROXY` (Velez умеет применять прокси к сервисам и GitLab runner). Для `dockerd` прокси задаётся стандартным systemd drop-in (`/etc/systemd/system/docker.service.d/http-proxy.conf` с `Environment="HTTPS_PROXY=..." "NO_PROXY=localhost,127.0.0.1"`) и `systemctl daemon-reload && systemctl restart docker`.

## 7. Типичные сбои и диагностика

| Симптом | Причина и что проверить |
| --- | --- |
| `install.sh` висит и падает по SSL timeout на github.com | Нормально для РФ: скрипт сам падает на GitHub ~5–10 с и идёт в S3 mirror. Проверить доступность `curl -I https://vervstack.ru/install.sh`. |
| `install.sh` вывел `Already on the latest` / проверка обновлений долгая | Обновитесь до `verv >= v0.0.71` (там зеркало `tag.txt` и отдельные timeout-контексты). Скачать свежий напрямую: `curl -fsSL https://vervstack.ru/mirror/latest/verv_linux_amd64 -o verv` и проверить `--version`. |
| Пинованная `VERV_VERSION=v0.0.x` не скачалась при недоступном GitHub | В S3 хранится только `latest`. Без `VERV_VERSION` ставится последний бинарь. |
| `setup-server` в не-TTY упал на диалоге пароля / sysbox | Передайте `USER_PWD=...` и `SETUP_ASSUME_YES=1`, запускайте с пайпом stdin (`printf '' | ssh host 'sudo env ... verv setup-server ...'`). |
| Сборка (`go mod tidy`) висит на `proxy.golang.org` | `proxy.golang.org` из РФ часто блокирован; задайте `GOPROXY=https://goproxy.io` или `VERV_GOPROXY` (у `verv` есть встроенный retry на `goproxy.io`). |
| `docker pull` падает на timeout к Docker Hub | Проверить `docker info` (есть ли `https://cr-mirror.vervstack.ru/` в Registry Mirrors), `curl https://cr-mirror.vervstack.ru/v2/`, и `DOCKER_MIRROR=https://cr-mirror.vervstack.ru` повторить шаг зеркала (при необходимости `dockerd` перезагрузить через `systemctl reload docker`). Откат `daemon.json` — из `daemon.json.bak`. |
| `deploy-velez` падает при получении списка тегов с `hub.docker.com` | Передайте явный `--version <tag>` — тогда `hub.docker.com` вообще не вызывается. |
| DNS-01 хук возвращает `401` | Cron-задача удалена/выключена или токен в файле тома не совпадает с хешем задачи. Повторить `EnableAcmeDnsCerts`. |
| DNS-01 хук возвращает `400` | Домен в `domain` не входит в список `domains` задачи, либо для него нет зоны в DMS, либо неизвестная зона/невалидное имя. |
| DNS-01 хук возвращает `502 DNS provider error` | Токен Cloudflare потерял права (`Zone → Read`, `DNS → Edit`), отозван или зона недоступна этому токену. Проверить через `/api/dms/token/ping`. |
| `nginx -t` ругается на `ssl_certificate` | Сайт включён раньше окончания джобы выпуска (последний не-`skipped` элемент `runs` не в `ok`). Дождаться `ok`, проверить наличие `fullchain.pem` внутри контейнера и только потом включать сайт. |
| Cloudflare: `Cannot use the access token from location: <ip>` | На токене настроен IP allowlist в Cloudflare, и IP сервера Velez в него не входит. Добавить IP VPS в IP Access Rules токена в Cloudflare dashboard (или создать токен без IP-фильтра) и повторить. Не выдавайте доступ неизвестным IP. |
| HTTP-01 падает, хотя домен открывается | Частая ошибка — catch-all `location / { return 200 ...; }` перехватывает `/.well-known/acme-challenge/`. Для HTTP-01 нужен отдельный `location ^~ /.well-known/acme-challenge/ { root /var/www/certbot; }` (или используйте DNS-01, который не зависит от входящего 80 порта). |
| Проверка с вашего ПК по `curl` падает по timeout, хотя с другого сервера 200 | Проверяйте из независимой точки (например с зарубежного сервера/другой сети): домашний/офисный ISP или маршрут до конкретного RF IP может быть закрыт отдельно от самого VPS. |
