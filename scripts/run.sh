#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
if [[ ! -x bin/plataforma ]]; then
  printf '%s\n' 'Execute scripts/build.sh antes de iniciar.' >&2
  exit 1
fi
# Foreground, sem PM2/systemd/autostart. O binário herda APP_*.
exec ./bin/plataforma serve "$@"
