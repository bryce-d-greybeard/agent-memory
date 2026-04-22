#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

mkdir -p .tmp-logs
stamp=$(date -u +%Y%m%dT%H%M%SZ)
log="$repo_root/.tmp-logs/${stamp}-validate-v010.log"

run() {
  local description=$1
  shift
  echo
  echo "=== ${description} ==="
  printf '+ '
  printf '%q ' "$@"
  echo
  "$@"
}

{
  echo "v0.1.0 validation started at $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  run "package suite" go test -count=1 ./...
  run "race suite" go test -count=1 -race ./...
  run "kernel acceptance repeat" go test -count=25 ./internal/kernel -run '^TestV010Acceptance$' -v
  run "kernel failure suite repeat" go test -count=10 ./internal/kernel -run '^TestFailurePluginSuite$' -v
  run "daemon and admin CLI end-to-end repeat" go test -count=10 ./cmd/agent-memoryd -run '^(TestDaemonAndCLIEndToEnd|TestDaemonShutdownRemovesRuntimeArtifacts)$' -v
  echo
  echo "v0.1.0 validation finished at $(date -u +%Y-%m-%dT%H:%M:%SZ)"
} 2>&1 | tee "$log"

echo
echo "validation log: $log"
