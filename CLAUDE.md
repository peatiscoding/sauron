# Sauron

Live document preview server: Go backend + Svelte 5 frontend.

## Build & Deploy

- `./scripts/build.sh` — build frontend + Go binary only
- `./scripts/deploy.sh` — stop service, rebuild, restart service
- Binary outputs to `./sauron`, serves on `:6905`

## Service

Sauron runs as a macOS launchd service (`com.sauron.preview`).
- Plist: `~/Library/LaunchAgents/com.sauron.preview.plist`
- KeepAlive enabled — do NOT kill the process directly, it will respawn
- Always use `./scripts/deploy.sh` or `launchctl unload/load` to restart
- Logs: `/tmp/sauron.stdout.log`, `/tmp/sauron.stderr.log`

## Project Layout

- `server/` — Go HTTP server, WebSocket hub, TODO scanning
- `web/` — Svelte 5 SPA (Vite build → `server/static/`)
- `nvim/` — Neovim plugin (Lua)
- `scripts/` — build, deploy, Claude Code hook
