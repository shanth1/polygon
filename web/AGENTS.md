# Web (Frontend Visualizer & Control Panel) — Agent Instructions

## Stack
- React + TypeScript (strict mode) + Vite.
- Data transport: HTTP REST for commands/settings, WebSocket (JSON) for live simulation telemetry and node logs.

## Architecture: Strict Feature-Sliced Design (FSD)
Enforce unidirectional imports (`app` -> `pages` -> `widgets` -> `features` -> `entities` -> `shared`). Cross-imports between slices on the same layer are forbidden; expose each slice exclusively through its public `index.ts`.

- `src/app/` — Router, providers, global styles.
- `src/pages/` — Route-level views:
  - `viewer/` — Simulation visualizer page with renderer switcher (`2D` active, `3D` disabled placeholder).
  - `control/` — Dedicated Control Panel page, usable independently in a separate browser tab.
- `src/widgets/` — Composed UI blocks (`viewport-2d`, `control-toolbar`, `node-logs-panel`, `link-inspector`).
- `src/features/` — Isolated user actions (`simulation-playback`, `chaos-controls`, `ping-node`, `view-mode-switch`, `link-overlay-toggle`).
- `src/entities/` — Domain models and live state stores (`node`, `link`, `packet-event`, `simulation-config`, `node-log`).
- `src/shared/` — Infrastructure primitives (`api` HTTP client, `ws` client, UI atoms, math/geometry helpers, types).

## UI & Renderer Rules
- Treat the 2D visualizer as one pluggable renderer consuming normalized simulation state; never couple domain state or WebSocket logic directly to Canvas/rendering code so a future 3D renderer drops in seamlessly.
- Keep `2D` and `3D` (disabled/unavailable indicator) visible as view options.
- 2D viewport must clearly render: nodes, coverage zones, active links with link quality/speed indication, packet transmission flashes, and link drops/disruptions.
- Control Panel must support opening in its own tab and stay synchronized with the backend state via WebSocket/HTTP (start, pause, reset, chaos/mobility, range, delay, disruption controls, interactive ping trigger).
- Zero comments in TypeScript/TSX/CSS files. Keep components small, declarative, and minimal.

## Allowed Dependencies (Strict Minimalism)
- Core: `react`, `react-dom`, `react-router-dom`, `zustand`.
- Networking: native `fetch` and native `WebSocket`. No Axios or extra WS wrappers.
- Rendering: native HTML5 `<canvas>` 2D API. No Canvas/SVG frameworks.
- Styling: CSS Modules (`*.module.css`). No CSS frameworks or component libraries.
- Scripts in `package.json` must include `typecheck` (`tsc --noEmit`) and `build` (`vite build`).
