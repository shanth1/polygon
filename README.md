# Polygon

## Запуск

Нужны Go 1.25+, Node.js и Yarn 4.

**Core:**
```bash
make run ADDR=:8080
```

**Web, во втором терминале:**
```bash
cd web
yarn install
yarn dev
```

Открыть:
- симуляцию: http://localhost:5173/
- панель управления: http://localhost:5173/control

Сейчас доступен только `mock`-режим. Docker/TAP ещё не реализованы.

## Сценарий

Настройки по умолчанию: `configs/scenario.example.yaml`.

```bash
make run CONFIG=configs/my-scenario.yaml ADDR=:8080
```

Если Core запущен не на `:8080`:

```bash
POLYGON_CORE_URL=http://localhost:8081 yarn dev
```

## Разработка

```bash
make help   # все команды
make check  # vet, тесты и сборка Core
make fmt    # форматирование Go
```

```bash
cd web
yarn typecheck
yarn build
```

## Структура

- `core/` — симуляция и HTTP/WebSocket API
- `web/` — интерфейс
- `configs/` — YAML-сценарии
- `docs/` — [архитектура](docs/architecture.md) и [API](docs/api.md)
