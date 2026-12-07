# Polygon

Polygon запускает обычные Linux-контейнеры без Docker-сети и соединяет их через виртуальный L2 Ether. В Docker-режиме каждый контейнер получает TAP-интерфейс `eth0`; диапазон связи, задержка и потери применяются к реальным Ethernet-кадрам в Go userspace.

## Требования

- Mock-режим: Go 1.25+.
- Docker-режим: Docker Engine. На macOS используйте запущенный OrbStack.
- Web: Node.js и Yarn 4.

## Быстрый запуск

Один раз установи зависимости Web:

```bash
cd web && yarn install
```

### Docker-режим

В первом терминале запусти **Core в Docker-режиме**:

```bash
make docker-up PORT=18080
```

Во втором запусти Web с прокси на тот же порт:

```bash
make web PORT=18080
```

`docker-up` собирает `polygon-core:latest` и `polygon-demo-node:latest`, затем запускает backend в Linux-контейнере и создаёт реальные workload-контейнеры из `nodes.image`. Для повторного запуска без пересборки используй `make docker-run PORT=18080`. Перед запуском команда автоматически удаляет предыдущий `polygon-core` и оставшиеся Polygon-ноды, поэтому повторный запуск не вызывает конфликт стабильных имён.

Core требует `--privileged`, `--pid=host` и Docker socket для работы с network namespace и TAP. Используй это только в доверенном локальном окружении. `Ctrl+C` закрывает TAP и удаляет созданные контейнеры. Для отдельной полной остановки и очистки после аварийного завершения используй `make docker-stop`.

Имя контейнера совпадает с узлом на фронте: `node-3` → `polygon-node-3`. IP узла указан на canvas и в панели ping. Например, для проверки связи `node-3` → `node-4`:

```bash
make nodes
docker exec polygon-node-3 ping -c 3 10.10.0.4
```

`make nodes` выводит таблицу «нода → контейнер → IP». Без Make используй:

```bash
docker ps --filter label=io.polygon.managed=true --format 'table {{.Label "io.polygon.node"}}\t{{.Names}}\t{{.Label "io.polygon.ip"}}'
```

Для интерактивного shell: `docker exec -it polygon-node-3 sh`. Команда ping выполняется внутри исходного контейнера, а её кадры проходят через Polygon Ether с текущими задержками и потерями.

### Mock-режим

Mock работает нативно на macOS, создаёт виртуальные узлы и имитирует ping без Docker:

```bash
make run PORT=8080
```

Во втором терминале:

```bash
make web PORT=8080
```

### Адреса и порты

- Web: http://localhost:5173/
- Панель управления: http://localhost:5173/control
- Core API: `http://localhost:<PORT>/api/v1`

`PORT` — внешний порт Core на хосте, по умолчанию `8080`. Если он занят, выбери свободный, например `18080`, и передай **одинаковое значение обеим командам**. `make web` сам настраивает HTTP- и WebSocket-прокси Vite; браузер обращается только к Vite на `5173` и не должен знать внутренний адрес Core. Внутри Docker Core всегда слушает `8080`, наружу пробрасывается выбранный `PORT`.

## Сценарий

Настройки по умолчанию: `configs/scenario.example.yaml`. Образ из `nodes.image` должен существовать локально; Core не скачивает его автоматически. Для диагностического ping в образе нужна команда `ping`.

```bash
make run CONFIG=configs/my-scenario.yaml PORT=8080
make docker-run CONFIG=configs/my-scenario.yaml PORT=18080
```

Контейнер получает `POLYGON_NODE_ID`, `POLYGON_NODE_IP`, `POLYGON_SUBNET` и `POLYGON_PEERS`. Workload стартует до настройки `eth0`, поэтому приложение, использующее сеть сразу при запуске, должно ожидать появления интерфейса.

Pause останавливает движение узлов, но не запрещает пользовательский трафик.

## Разработка

```bash
make help        # все команды
make check       # vet, тесты и сборка Core
make test-race   # тесты с race detector
make build-linux # проверка Linux-сборки
make fmt         # форматирование Go
```

```bash
cd web
yarn typecheck
yarn build
```

## Структура

- `core/` — симуляция, Docker/TAP-адаптеры и HTTP/WebSocket API
- `web/` — интерфейс
- `examples/demo-node/` — минимальный workload-образ
- `configs/` — YAML-сценарии
- `docs/` — [архитектура](docs/architecture.md), [интеграция](docs/integration.md) и [API](docs/api.md)
