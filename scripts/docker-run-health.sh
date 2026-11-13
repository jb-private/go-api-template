#!/usr/bin/env bash
set -Eeuo pipefail

IMAGE_NAME="${IMAGE_NAME:-go-api-template:local}"
CONTAINER_NAME="${CONTAINER_NAME:-go-api-template}"
HOST_PORT="${HOST_PORT:-8080}"
CONTAINER_PORT=8080
HEALTH_RETRIES="${HEALTH_RETRIES:-30}"
HEALTH_INTERVAL_SECONDS="${HEALTH_INTERVAL_SECONDS:-1}"
HEALTH_URL="http://localhost:${HOST_PORT}/health"

require_command() {
  command -v "$1" >/dev/null 2>&1 || {
    printf 'Required command not found: %s\n' "$1" >&2
    exit 1
  }
}

require_positive_integer() {
  local name=$1 value=$2
  [[ "${value}" =~ ^[1-9][0-9]*$ ]] || {
    printf '%s must be a positive integer: %s\n' "${name}" "${value}" >&2
    exit 1
  }
}

require_command docker
require_command curl
require_positive_integer HOST_PORT "${HOST_PORT}"
require_positive_integer HEALTH_RETRIES "${HEALTH_RETRIES}"
[[ "${HEALTH_INTERVAL_SECONDS}" =~ ^[0-9]+([.][0-9]+)?$ ]] || {
  printf 'HEALTH_INTERVAL_SECONDS must be a non-negative number: %s\n' "${HEALTH_INTERVAL_SECONDS}" >&2
  exit 1
}

docker info >/dev/null

if docker inspect "${CONTAINER_NAME}" >/dev/null 2>&1; then
  printf 'Removing existing container: %s\n' "${CONTAINER_NAME}"
  docker rm -f "${CONTAINER_NAME}" >/dev/null
fi

printf 'Building image: %s\n' "${IMAGE_NAME}"
docker build -t "${IMAGE_NAME}" .

printf 'Starting container: %s\n' "${CONTAINER_NAME}"
docker run -d --name "${CONTAINER_NAME}" -e "HTTP_PORT=${CONTAINER_PORT}" \
  -p "${HOST_PORT}:${CONTAINER_PORT}" "${IMAGE_NAME}" >/dev/null

for ((attempt = 1; attempt <= HEALTH_RETRIES; attempt++)); do
  if curl --fail --silent --show-error "${HEALTH_URL}" >/dev/null; then
    printf 'Health check passed: %s\n' "${HEALTH_URL}"
    docker inspect --format '{{.State.Status}}' "${CONTAINER_NAME}"
    exit 0
  fi

  if [[ "$(docker inspect --format '{{.State.Running}}' "${CONTAINER_NAME}" 2>/dev/null || true)" != true ]]; then
    printf 'Container stopped before becoming healthy: %s\n' "${CONTAINER_NAME}" >&2
    break
  fi
  ((attempt < HEALTH_RETRIES)) && sleep "${HEALTH_INTERVAL_SECONDS}"
done

printf 'Health check failed after %s attempts: %s\n' "${HEALTH_RETRIES}" "${HEALTH_URL}" >&2
docker logs "${CONTAINER_NAME}" >&2 || true
exit 1
