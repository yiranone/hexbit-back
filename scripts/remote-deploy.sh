#!/usr/bin/env bash
set -euo pipefail

image_archive="${1:?usage: remote-deploy.sh IMAGE_ARCHIVE [DEPLOY_PATH] [HOST_PORT] [CONFIG_FILE] [IMAGE_TAG]}"
deploy_path="${2:-/opt/hexbit-back}"
host_port="${3:-18080}"
config_file="${4:-$deploy_path/config/config.local.json}"
image="${5:-hexbit-back:deploy}"
container_name="hexbit-back"
previous_name="${container_name}-previous"

if [[ "$deploy_path" != /* ]]; then
  echo "DEPLOY_PATH must be an absolute path" >&2
  exit 1
fi
if [[ ! "$host_port" =~ ^[0-9]+$ ]] || ((host_port < 1 || host_port > 65535)); then
  echo "HOST_PORT must be between 1 and 65535" >&2
  exit 1
fi
if [[ ! -r "$config_file" ]]; then
  echo "configuration file is not readable: $config_file" >&2
  exit 1
fi
if [[ ! -r "$image_archive" ]]; then
  echo "image archive is not readable: $image_archive" >&2
  exit 1
fi
for command in docker curl gzip; do
  if ! command -v "$command" >/dev/null 2>&1; then
    echo "required command is missing: $command" >&2
    exit 1
  fi
done

mkdir -p "$deploy_path"
gzip -dc "$image_archive" | docker load >/dev/null
if ! docker image inspect "$image" >/dev/null 2>&1; then
  echo "loaded Docker image not found: $image" >&2
  exit 1
fi
docker rm -f "$previous_name" >/dev/null 2>&1 || true

had_previous=false
if docker container inspect "$container_name" >/dev/null 2>&1; then
  had_previous=true
  docker rename "$container_name" "$previous_name"
  docker stop "$previous_name" >/dev/null
fi

rollback() {
  docker rm -f "$container_name" >/dev/null 2>&1 || true
  if [[ "$had_previous" == "true" ]]; then
    docker rename "$previous_name" "$container_name"
    docker start "$container_name" >/dev/null
    echo "deployment failed; previous container restored" >&2
  fi
}

if ! docker run -d \
  --name "$container_name" \
  --restart unless-stopped \
  --label "com.hexbit.service=backend" \
  -p "127.0.0.1:${host_port}:8080" \
  -e "CONFIG_FILE=/run/secrets/hexbit-config.json" \
  -e "HTTP_ADDR=:8080" \
  -v "$config_file:/run/secrets/hexbit-config.json:ro" \
  "$image" >/dev/null; then
  rollback
  exit 1
fi

healthy=false
for _ in $(seq 1 30); do
  if curl --fail --silent --show-error "http://127.0.0.1:${host_port}/health/ready" >/dev/null; then
    healthy=true
    break
  fi
  sleep 2
done

if [[ "$healthy" != "true" ]]; then
  docker logs --tail 100 "$container_name" >&2 || true
  rollback
  exit 1
fi

docker rm -f "$previous_name" >/dev/null 2>&1 || true
echo "deployed $image on 127.0.0.1:$host_port"
