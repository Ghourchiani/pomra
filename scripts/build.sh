#!/usr/bin/env bash
# Linux / macOS / WSL native build + optional cross targets.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p bin
go build -o bin/pomra ./cmd/pomra
echo "wrote bin/pomra"

if [[ "${CROSS:-}" == "1" ]]; then
  GOOS=linux   GOARCH=amd64 go build -o bin/pomra-linux-amd64 ./cmd/pomra
  GOOS=linux   GOARCH=arm64 go build -o bin/pomra-linux-arm64 ./cmd/pomra
  GOOS=windows GOARCH=amd64 go build -o bin/pomra-windows-amd64.exe ./cmd/pomra
  GOOS=darwin  GOARCH=amd64 go build -o bin/pomra-darwin-amd64 ./cmd/pomra
  GOOS=darwin  GOARCH=arm64 go build -o bin/pomra-darwin-arm64 ./cmd/pomra
  echo "cross builds in bin/"
fi
