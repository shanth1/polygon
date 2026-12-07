# Polygon Web

React + TypeScript frontend for the Polygon network emulation platform.

## Development

Install dependencies once:

```bash
cd web
yarn install
```

Start Core and Web from the repository root in separate terminals, using the same Core port:

```bash
make run PORT=8080
make web PORT=8080
```

For Docker mode:

```bash
make docker-up PORT=18080
make web PORT=18080
```

The viewer is available at `http://localhost:5173/`, and the independent control panel at `http://localhost:5173/control`.

`make web` passes `POLYGON_CORE_URL=http://localhost:<PORT>` to Vite. Vite proxies HTTP and WebSocket traffic to that Core address, so the browser uses only the same-origin Vite URL. The default port is `8080`.

To run Vite directly or use a non-local Core address:

```bash
cd web
POLYGON_CORE_URL=http://127.0.0.1:18080 yarn dev
```

## Verification

```bash
yarn typecheck
yarn build
```

The application uses native `fetch`, native WebSocket, Zustand and Canvas 2D. Backend access from the browser relies on the same-origin Vite proxy because Core does not provide HTTP CORS headers.
