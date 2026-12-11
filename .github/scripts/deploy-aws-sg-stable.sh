#!/usr/bin/env bash
# Production cutover: a healthy copy of the old image covers the Compose recreate.
set -euo pipefail

image=${1:?usage: deploy-aws-sg-stable.sh <versioned-image> <source-sha> <version>}
source_sha=${2:?missing source SHA}
version=${3:?missing version}
stack_dir=${SUB2API_STACK_DIR:-/mnt/data/srv/sub2api}
env_file=${SUB2API_ENV_FILE:-${stack_dir}/.env}
compose_file=${SUB2API_COMPOSE_FILE:-${stack_dir}/docker-compose.yaml}
service=${SUB2API_SERVICE:-sub2api}
edge=${SUB2API_EDGE_CONTAINER:-caddy}
proxy_dir=${SUB2API_PROXY_DIR:-${stack_dir}/proxy}
config=$proxy_dir/Caddyfile
run=${GITHUB_RUN_ID:-manual-$$}
standby="${service}-release-${run}"
public_health=${SUB2API_PUBLIC_HEALTH:-https://www.apinoria.com/health}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+-ent\.[0-9]{8}-[1-9][0-9]*$ &&
   "$image" == "ghcr.io/cfgxy/sub2api:v${version}" &&
   "$source_sha" =~ ^[0-9a-f]{40}$ && "$standby" =~ ^[a-z0-9][a-z0-9-]+$ ]] || exit 2
[[ -f "$env_file" && -f "$compose_file" && -f "$config" ]] || exit 2
compose=(sudo docker compose -f "$compose_file" --env-file "$env_file")
lock=${SUB2API_RELEASE_LOCK:-${HOME:?}/.sub2api-release.lock}
exec 9>"$lock"
flock -n 9 || { echo 'another production release is active' >&2; exit 1; }

previous_image=$(sudo docker inspect --format '{{.Config.Image}}' "$service")
previous_started=$(sudo docker inspect --format '{{.State.StartedAt}}' "$service")
sudo grep -qxF "SUB2API_IMAGE=$previous_image" "$env_file"
backup="${env_file}.bak.${run}"
edge_backup="${config}.bak.${run}"
stage=$(mktemp -d)
normal_file="$proxy_dir/.release-${run}-normal.caddy"
standby_file="$proxy_dir/.release-${run}-standby.caddy"
standby_created=false
config_touched=false
app_touched=false
released=false

wait_app() {
  local name=$1 expected=$2 attempt
  [[ $(sudo docker inspect --format '{{.Config.Image}}' "$name") == "$expected" ]] || return 1
  for ((attempt=0; attempt<40; attempt++)); do
    if [[ $(sudo docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{end}}' "$name") == healthy ]] &&
       sudo docker exec "$edge" wget -q -T 2 -O - "http://$name:8080/health" | grep -Fq '"status":"ok"'; then return 0; fi
    sleep 2
  done
  return 1
}

wait_edge() {
  local mode=$1 attempt=0 consecutive=0
  for ((attempt=0; attempt<45; attempt++)); do
    if curl -fsS --connect-timeout 2 --max-time 4 -D "$stage/headers" -o "$stage/body" "$public_health" 2>/dev/null &&
       grep -Fq '"status":"ok"' "$stage/body" &&
       { if [[ $mode == standby ]]; then grep -Eiq '^x-sub2api-release-route: standby[[:space:]]*$' "$stage/headers"; else ! grep -Eiq '^x-sub2api-release-route:' "$stage/headers"; fi; }; then
      consecutive=$((consecutive+1))
      [[ $consecutive -ge 3 ]] && return 0
    else
      consecutive=0
    fi
    sleep 2
  done
  echo "public health did not confirm release route: $mode" >&2
  return 1
}

route() {
  local from=$1 mode=$2
  # All files are in the same bind-mounted directory. Rename is atomic on the host.
  sudo install -m 644 "$from" "${config}.next.${run}" &&
    sudo mv -f "${config}.next.${run}" "$config" &&
    sudo docker kill --signal=USR1 "$edge" >/dev/null && wait_edge "$mode"
}

# Leave the currently serving copy alone if recovery cannot be verified.
finish() {
  local rc=$? safe=false
  trap - EXIT HUP INT TERM
  set +e
  if [[ $released == true ]]; then
    safe=true
  elif [[ $app_touched == true ]]; then
    echo 'release failed; restoring previous application while standby serves' >&2
    if route "$standby_file" standby &&
       { [[ $(sudo docker inspect --format '{{.State.Running}}' "$service" 2>/dev/null) != true ]] || drain "$service"; } &&
       sudo cp -p "$backup" "$env_file" &&
       "${compose[@]}" up -d --no-deps "$service" && wait_app "$service" "$previous_image" &&
       route "$edge_backup" normal; then safe=true; fi
  elif [[ $config_touched == true ]]; then
    if route "$edge_backup" normal; then safe=true; fi
  else
    safe=true
  fi
  if [[ $standby_created == true && $safe == true ]] && sudo docker inspect "$standby" >/dev/null 2>&1; then
    if drain "$standby" && sudo docker rm -f "$standby" >/dev/null; then
      echo 'standby retired after connections drained'
    else
      echo 'standby retained: drain not confirmed' >&2
      rc=1
    fi
  fi
  if [[ $safe == false ]]; then
    echo "automatic rollback not confirmed; retained standby ${standby} and release backups" >&2
    rc=1
  else
    sudo rm -f -- "$normal_file" "$standby_file" "${config}.next.${run}"
  fi
  rm -rf -- "$stage"
  exit "$rc"
}

# Require a quiet application socket before removing a backend. Fail closed if
# egress is still draining, or if the container cannot be inspected.
drain() {
  local name=$1 attempt count quiet=0
  for ((attempt=0; attempt<90; attempt++)); do
    count=$(sudo docker exec "$name" awk '$4=="01" && $2 ~ /:1F90$/ {n++} END {print n+0}' /proc/net/tcp /proc/net/tcp6) || return 1
    if [[ $count == 0 ]]; then
      quiet=$((quiet+1)); [[ $quiet -ge 3 ]] && return 0
    else
      quiet=0
    fi
    sleep 2
  done
  return 1
}

trap finish EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
wait_app "$service" "$previous_image"
wait_edge normal
if [[ "$image" != "$previous_image" ]]; then sudo docker pull "$image" >/dev/null; fi
sudo cp -p "$env_file" "$backup"
sudo cp -p "$config" "$edge_backup"
# Work from the live topology only; a prior interrupted release must be reconciled first.
sudo python3 - "$edge_backup" "$standby" "$stage" <<'PY'
from pathlib import Path
import re, sys
source, standby, stage = sys.argv[1:]
s = Path(source).read_text()
if 'X-Sub2API-Release-Route' in s or not re.search(r'(?m)^\s*admin off\s*$', s):
    raise SystemExit('unexpected edge baseline; leaving current route untouched')
if not re.search(r'(?m)^\s*grace_period\s+', s):
    s = re.sub(r'(?m)^([ \t]*)admin off[ \t]*$', r'\g<0>\n\g<1>grace_period 2m', s, count=1)
pattern = (r'(?m)^([ \t]*)reverse_proxy \{\$SUB2API_HOST\}( \{)?[ \t]*$'
           r'(?:\n[ \t]+stream_close_delay 2m[ \t]*$)?')
def render(mode):
    def change(m):
        indent, block = m.groups()
        target = standby + ':8080' if mode == 'standby' else '{$SUB2API_HOST}'
        extra = '\n' + indent + '\tstream_close_delay 2m'
        if mode == 'standby':
            extra += '\n' + indent + '\theader_down X-Sub2API-Release-Route standby'
        return f'{indent}reverse_proxy {target} {{' + extra + ('' if block else '\n'+indent+'}')
    text, count = re.subn(pattern, change, s)
    if count != 4:
        raise SystemExit(f'expected four application routes, found {count}')
    Path(stage, mode).write_text(text)
for mode in ('normal','standby'):
    render(mode)
PY
sudo install -m 644 "$stage/normal" "$normal_file"
sudo install -m 644 "$stage/standby" "$standby_file"
for file in "$normal_file" "$standby_file"; do
  sudo docker exec "$edge" caddy validate --config "/etc/caddy/${file##*/}" --adapter caddyfile >/dev/null
done
if resolved=$(sudo docker inspect --format '{{.Config.Image}}' "$standby" 2>/dev/null); then
  echo "release standby already exists ($resolved); reconcile the prior release first" >&2
  exit 1
fi
standby_created=true
"${compose[@]}" run --no-deps -d --pull never --name "$standby" "$service" >/dev/null
wait_app "$standby" "$previous_image"
config_touched=true
route "$standby_file" standby
drain "$service"

# Do not print the environment file, including on failure.
sudo awk -v image="$image" '/^SUB2API_IMAGE=/ { print "SUB2API_IMAGE=" image; next } { print }' "$env_file" > "$stage/next.env"
app_touched=true
sudo install -m 600 "$stage/next.env" "$env_file"
"${compose[@]}" up -d --no-deps "$service"
wait_app "$service" "$image"
route "$normal_file" normal
sudo grep -qxF "SUB2API_IMAGE=$image" "$env_file"
current_started=$(sudo docker inspect --format '{{.State.StartedAt}}' "$service")
released=true
printf 'deployed_version=%s\nimage=%s\nsource_sha=%s\nprevious_image=%s\nprevious_started=%s\ncurrent_started=%s\n' \
  "$version" "$image" "$source_sha" "$previous_image" "$previous_started" "$current_started"
