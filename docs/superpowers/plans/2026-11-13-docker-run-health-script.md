# Docker Build, Run, Health Check Script Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Docker 이미지를 빌드하고 컨테이너를 실행한 뒤 `/health` 응답을 재시도하여 성공 또는 진단 가능한 실패로 종료하는 Bash 스크립트를 제공한다.

**Architecture:** `scripts/docker-run-health.sh`가 입력 환경변수 검증, 기존 대상 컨테이너 정리, image build, container run, health polling을 순서대로 담당한다. `scripts/docker-run-health_test.sh`는 임시 `PATH`에 `docker`, `curl`, `sleep` mock을 설치해 Docker daemon 없이 성공·실패 제어 흐름을 검증하고, 마지막에 실제 Docker 환경에서 smoke test를 수행한다.

**Tech Stack:** Bash, Docker CLI, curl

---

### Task 1: Mock 기반 스크립트 계약 테스트

**Files:**
- Create: `scripts/docker-run-health_test.sh`
- Test: `scripts/docker-run-health_test.sh`

- [ ] **Step 1: 실패하는 계약 테스트 작성**

`scripts/docker-run-health_test.sh`를 다음 내용으로 만든다. 테스트는 임시 mock binary를 사용해 기존 컨테이너 제거, build/run 인자, health 재시도, 실패 로그 출력을 검증한다.

```bash
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCRIPT="${ROOT_DIR}/scripts/docker-run-health.sh"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() {
  local file=$1 expected=$2
  grep -Fq -- "${expected}" "${file}" || fail "${file} does not contain: ${expected}"
}

make_mocks() {
  local bin_dir=$1
  mkdir -p "${bin_dir}"
  cat >"${bin_dir}/docker" <<'MOCK'
#!/usr/bin/env bash
set -u
printf 'docker %s\n' "$*" >>"${MOCK_LOG}"
case "${1:-}" in
  info|build|run|rm|logs) exit 0 ;;
  inspect)
    if [[ "${2:-}" == "--format" ]]; then printf '%s\n' "${MOCK_RUNNING:-true}"; exit 0; fi
    [[ "${MOCK_CONTAINER_EXISTS:-false}" == true ]]
    ;;
esac
MOCK
  cat >"${bin_dir}/curl" <<'MOCK'
#!/usr/bin/env bash
set -u
count_file="${MOCK_CURL_COUNT}"
count=0
[[ -f "${count_file}" ]] && count=$(<"${count_file}")
count=$((count + 1))
printf '%s' "${count}" >"${count_file}"
printf 'curl %s\n' "$*" >>"${MOCK_LOG}"
(( count >= ${MOCK_CURL_SUCCEED_AT:-1} ))
MOCK
  cat >"${bin_dir}/sleep" <<'MOCK'
#!/usr/bin/env bash
printf 'sleep %s\n' "$*" >>"${MOCK_LOG}"
MOCK
  chmod +x "${bin_dir}/docker" "${bin_dir}/curl" "${bin_dir}/sleep"
}

run_success_test() {
  local case_dir="${TMP_DIR}/success" bin_dir="${TMP_DIR}/success/bin"
  mkdir -p "${case_dir}"
  make_mocks "${bin_dir}"
  MOCK_LOG="${case_dir}/calls.log" MOCK_CURL_COUNT="${case_dir}/curl-count" \
  MOCK_CONTAINER_EXISTS=true MOCK_CURL_SUCCEED_AT=3 PATH="${bin_dir}:${PATH}" \
  IMAGE_NAME=test-api:local CONTAINER_NAME=test-api HOST_PORT=18080 \
  HEALTH_RETRIES=5 HEALTH_INTERVAL_SECONDS=0 \
    "${SCRIPT}" >"${case_dir}/stdout" 2>"${case_dir}/stderr"
  assert_contains "${case_dir}/calls.log" 'docker rm -f test-api'
  assert_contains "${case_dir}/calls.log" 'docker build -t test-api:local .'
  assert_contains "${case_dir}/calls.log" 'docker run -d --name test-api -e HTTP_PORT=8080 -p 18080:8080 test-api:local'
  assert_contains "${case_dir}/calls.log" 'curl --fail --silent --show-error http://localhost:18080/health'
  assert_contains "${case_dir}/stdout" 'Health check passed: http://localhost:18080/health'
}

run_failure_test() {
  local case_dir="${TMP_DIR}/failure" bin_dir="${TMP_DIR}/failure/bin"
  mkdir -p "${case_dir}"
  make_mocks "${bin_dir}"
  if MOCK_LOG="${case_dir}/calls.log" MOCK_CURL_COUNT="${case_dir}/curl-count" \
    MOCK_CURL_SUCCEED_AT=99 PATH="${bin_dir}:${PATH}" HEALTH_RETRIES=2 \
    HEALTH_INTERVAL_SECONDS=0 "${SCRIPT}" >"${case_dir}/stdout" 2>"${case_dir}/stderr"; then
    fail 'health failure must return non-zero'
  fi
  assert_contains "${case_dir}/calls.log" 'docker logs go-api-template'
  assert_contains "${case_dir}/stderr" 'Health check failed after 2 attempts'
}

run_success_test
run_failure_test
printf 'PASS: docker-run-health tests\n'
```

- [ ] **Step 2: 테스트가 스크립트 부재로 실패하는지 확인**

Run: `bash scripts/docker-run-health_test.sh`

Expected: non-zero exit와 `scripts/docker-run-health.sh: No such file or directory` 또는 동등한 파일 부재 오류.

- [ ] **Step 3: 테스트 파일 문법 확인**

Run: `bash -n scripts/docker-run-health_test.sh`

Expected: 출력 없이 exit code `0`.

- [ ] **Step 4: 테스트 커밋**

```bash
git add scripts/docker-run-health_test.sh
git commit -m "test: define docker health script behavior"
```

### Task 2: Docker build, run, health 스크립트 구현

**Files:**
- Create: `scripts/docker-run-health.sh`
- Test: `scripts/docker-run-health_test.sh`

- [ ] **Step 1: 최소 구현 작성**

`scripts/docker-run-health.sh`를 다음 내용으로 만든다.

```bash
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
  (( attempt < HEALTH_RETRIES )) && sleep "${HEALTH_INTERVAL_SECONDS}"
done

printf 'Health check failed after %s attempts: %s\n' "${HEALTH_RETRIES}" "${HEALTH_URL}" >&2
docker logs "${CONTAINER_NAME}" >&2 || true
exit 1
```

- [ ] **Step 2: 실행 권한 부여**

Run: `chmod +x scripts/docker-run-health.sh scripts/docker-run-health_test.sh`

Expected: 출력 없이 exit code `0`.

- [ ] **Step 3: mock 계약 테스트 실행**

Run: `bash scripts/docker-run-health_test.sh`

Expected: `PASS: docker-run-health tests`와 exit code `0`.

- [ ] **Step 4: Bash 문법과 정적 분석 실행**

Run: `bash -n scripts/docker-run-health.sh scripts/docker-run-health_test.sh`

Expected: 출력 없이 exit code `0`.

Run: `if command -v shellcheck >/dev/null 2>&1; then shellcheck scripts/docker-run-health.sh scripts/docker-run-health_test.sh; fi`

Expected: shellcheck이 설치된 경우 경고 없이 exit code `0`; 미설치 시 출력 없이 건너뜀.

- [ ] **Step 5: 구현 커밋**

```bash
git add scripts/docker-run-health.sh scripts/docker-run-health_test.sh
git commit -m "feat: automate docker build run and health check"
```

### Task 3: 실제 Docker smoke test와 사용법 문서화

**Files:**
- Modify: `README.md`
- Test: `scripts/docker-run-health.sh`

- [ ] **Step 1: README Quick start에 Docker 실행법 추가**

`README.md`의 기존 Quick start code block 다음에 아래 내용을 추가한다.

````markdown
Docker image build, container run, health 확인을 한 번에 실행하려면:

```bash
./scripts/docker-run-health.sh
```

기본값은 image `go-api-template:local`, container `go-api-template`, host port `8080`이다. `IMAGE_NAME`, `CONTAINER_NAME`, `HOST_PORT`, `HEALTH_RETRIES`, `HEALTH_INTERVAL_SECONDS` 환경변수로 재정의할 수 있다.
````

- [ ] **Step 2: 실제 Docker smoke test 실행**

Run: `./scripts/docker-run-health.sh`

Expected: image build와 container 시작 후 `Health check passed: http://localhost:8080/health`, `running`, exit code `0`.

- [ ] **Step 3: 실제 health 응답 직접 확인**

Run: `curl --fail --silent --show-error http://localhost:8080/health`

Expected: HTTP 성공 응답과 health JSON body.

- [ ] **Step 4: 전체 Go 회귀 테스트 실행**

Run: `go test ./...`

Expected: 모든 package가 `ok` 또는 `[no test files]`, exit code `0`.

- [ ] **Step 5: 문서와 최종 검증 커밋**

```bash
git add README.md
git commit -m "docs: document docker health workflow"
```

