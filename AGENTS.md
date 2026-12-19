# AGENTS.md

Tauri 2 desktop app with a SvelteKit 2 / Svelte 5 SPA frontend (TypeScript) and Rust backend. Package manager is Bun (`bun.lock`); Rust crate lives in `src-tauri/` (edition 2024, lib `chaos_lib`, bin `Chaos`).

## Commands

- Dev app (Tauri + Vite): `bun run tauri dev`
- Build app: `bun run tauri build` (frontend output goes to `build/`)
- Typecheck Svelte/TS: `bun run check`
- Rust check: `cargo check --manifest-path src-tauri/Cargo.toml`
- Frontend only: `bun run dev` (Vite on fixed port 1420, strict; `tauri.conf.json` expects `http://localhost:1420`)
- No lint, format, or test scripts exist. `bun run check` runs `svelte-kit sync` first and needs `.svelte-kit/` generated.

## Architecture / gotchas

- Frontend is a single SvelteKit route (`src/routes/+page.svelte`), SPA mode (`ssr = false` in `+layout.ts`, `adapter-static` fallback `index.html`). There is no server.
- Two Tauri windows are declared in `src-tauri/tauri.conf.json`: `main` and `pet` (transparent, frameless, always-on-top). `+page.svelte` reads `getCurrentWindow().label` and renders `Agent.svelte` for `main` or `Pet.svelte` for `pet`. Adding a window requires updating both `tauri.conf.json` and `src-tauri/capabilities/default.json` (the capability lists window labels and allowed permissions).
- `Pet.svelte` relies on window permissions `core:window:allow-close` and `core:window:allow-start-dragging`; missing permissions fail silently at runtime.
- On Linux, `src-tauri/src/lib.rs` forces `GDK_BACKEND=x11` when `DISPLAY` is set and `GDK_BACKEND` is unset, because Wayland breaks `alwaysOnTop` and dragging. Preserve this.
- Vite ignores `src-tauri/**`; Rust changes require restarting/rebuilding the Tauri app, not just frontend reload.
- Static assets live in `static/` and are served from `/` (e.g. pet GIFs at `static/chaos/gif/*.gif` referenced as `/chaos/gif/...`).
