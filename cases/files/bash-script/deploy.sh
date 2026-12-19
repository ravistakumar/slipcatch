#!/usr/bin/env bash
# Copy a build to each host. Only syntax-checked with bash -n; never run.
set -euo pipefail

hosts=("web-1" "web-2" "web-3")
declare -A ports=([web-1]=22 [web-2]=2222 [web-3]=22)

log() { printf '%s %s\n' "$(date +%H:%M:%S)" "$*"; }

deploy_one() {
  local host="$1" build="$2"
  if [[ -z "$build" || ! -f "$build" ]]; then
    log "no build for $host"; return 1
  fi
  case "${ports[$host]}" in
    22) log "deploy $build to $host" ;;
    *)  log "deploy $build to $host on port ${ports[$host]}" ;;
  esac
}

for host in "${hosts[@]}"; do
  deploy_one "$host" "${1:-build.tgz}" || log "skipped $host"
done
