#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
if [[ ! -x bin/plataforma ]]; then
  printf '%s\n' 'Execute scripts/build.sh antes de gerar backup.' >&2
  exit 1
fi
exec ./bin/plataforma backup "$@"
