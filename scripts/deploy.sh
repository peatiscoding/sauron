#!/usr/bin/env bash
# Build and (re)deploy Sauron locally.
# Stops the launchd service, rebuilds, and restarts it.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVICE="com.sauron.preview"
PLIST="$HOME/Library/LaunchAgents/$SERVICE.plist"
PORT=6905

# ── Stop service ──────────────────────────────────────────
if launchctl list "$SERVICE" >/dev/null 2>&1; then
  echo "==> Stopping $SERVICE..."
  launchctl unload "$PLIST" 2>/dev/null || true
fi

# ── Build ─────────────────────────────────────────────────
"$ROOT/scripts/build.sh"

# ── Start service ─────────────────────────────────────────
echo "==> Starting $SERVICE..."
launchctl load "$PLIST"

sleep 1
if curl -s -o /dev/null -w '' "http://localhost:$PORT/" 2>/dev/null; then
  echo "==> Sauron running on http://localhost:$PORT"
else
  echo "==> Warning: server may not have started. Check /tmp/sauron.stderr.log"
fi
