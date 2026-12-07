# Polygon

Polygon запускает обычные Linux-контейнеры без Docker-сети и соединяет их через виртуальный L2 Ether. В Docker-режиме каждый контейнер получает TAP-интерфейс `eth0`; диапазон связи, задержка и потери применяются к реальным Ethernet-кадрам в Go userspace.

## Требования

- Mock-режим: Go 1.25+.
- Docker-режим: Docker Engine. На macOS используйте запущенный OrbStack.
- Web: Node.js и Yarn 4.

## Быстрый запуск

### Mock

```bash
make run ADDR=:8080
```

Mock создаёт виртуальные узлы и имитирует ping без Docker. Этот режим работает нативно на macOS.

### Docker

```bash
make docker-up
```

Команда собирает `polygon-core:latest` и `polygon-demo-node:latest`, затем запускает Core в Linux-контейнере. Создаются реальные workload-контейнеры из образа, указанного в `nodes.image`.

Core запускается с `--privileged`, `--pid=host` и доступом к Docker socket: это необходимо для входа в network namespace sibling-контейнеров и создания TAP. Запускайте режим только в доверенном локальном окружении. Остановка Core по `Ctrl+C` закрывает TAP и удаляет созданные контейнеры.

Другой сценарий или HTTP-порт:

```bash
make docker-up CONFIG=configs/my-scenario.yaml PORT=8081
```

Для повторного запуска без пересборки:

```bash
make docker-run
```

### Web

Во втором терминале:

```bash
cd web
yarn install
yarn dev
```

Открыть:

- симуляцию: http://localhost:5173/
- панель управления: http://localhost:5173/control

Если Core слушает не на `:8080`:

```bash
POLYGON_CORE_URL=http://localhost:8081 yarn dev
```

## Сценарий

Настройки по умолчанию: `configs/scenario.example.yaml`. Образ из `nodes.image` должен существовать локально; Core не скачивает его автоматически. Для диагностического ping в образе нужна команда `ping`.

```bash
make run CONFIG=configs/my-scenario.yaml ADDR=:8080
make docker-run CONFIG=configs/my-scenario.yaml PORT=8080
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
