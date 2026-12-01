# Polygon Web

React + TypeScript frontend for the Polygon network emulation platform.

## Development

Start Polygon Core from the repository root:

```bash
make run
```

Install dependencies and start Vite:

```bash
cd web
yarn install
yarn dev
```

The viewer is available at `http://localhost:5173/`, and the independent control panel at `http://localhost:5173/control`.

Vite proxies HTTP and WebSocket traffic to `http://localhost:8080` by default. To use another Core address:

```bash
POLYGON_CORE_URL=http://127.0.0.1:8081 yarn dev
```

## Verification

```bash
yarn typecheck
yarn build
```

The application uses native `fetch`, native WebSocket, Zustand and Canvas 2D. Backend access from the browser relies on the same-origin Vite proxy because Core does not provide HTTP CORS headers.
