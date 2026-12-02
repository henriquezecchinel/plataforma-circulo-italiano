#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
if [[ "${APP_BACKEND_ONLY:-false}" == "true" ]]; then
  printf '%s\n' 'APP_BACKEND_ONLY=true: build Go sem modificar frontend.'
elif [[ -f web/package.json && -f web/angular.json && -f web/package-lock.json ]]; then
  (cd web && npm ci --no-audit --no-fund && npm run build)
else
  printf '%s\n' 'Frontend ainda não disponível/completo; compilando somente backend (API funciona; SPA responderá 503 claro).'
fi
mkdir -p bin
VERSION="${APP_VERSION:-dev}"
go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o bin/plataforma ./cmd/plataforma
printf '%s\n' 'Backend compilado: bin/plataforma'
