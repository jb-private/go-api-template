# Docker Build, Run, Health Check Script Design

## 목적

Go API 템플릿의 Docker 이미지를 빌드하고, 컨테이너를 실행한 뒤 `GET /health`가 정상 응답할 때까지 확인하는 단일 Bash 스크립트를 제공한다.

## 범위

- `scripts/docker-run-health.sh`를 추가한다.
- Docker CLI의 `docker build`와 `docker run`을 직접 사용한다.
- 기본 이미지명은 `go-api-template:local`, 컨테이너명은 `go-api-template`, host port와 container port는 모두 `8080`으로 한다.
- 이미지명, 컨테이너명, host port는 환경변수로 재정의할 수 있게 한다.
- 기존에 같은 이름의 컨테이너가 있으면 해당 컨테이너만 중지하고 삭제한 뒤 새 컨테이너를 실행한다.
- 컨테이너 실행 후 `http://localhost:${HOST_PORT}/health`를 제한된 횟수 동안 재시도한다.
- health 확인에 성공하면 컨테이너 상태와 health URL을 출력하고 종료 코드 `0`을 반환한다.
- health 확인에 실패하면 컨테이너 로그를 출력하고 종료 코드 `1`을 반환한다. 실패한 컨테이너는 진단을 위해 남겨 둔다.

## 인터페이스

기본 실행:

```bash
./scripts/docker-run-health.sh
```

환경변수 재정의 예시:

```bash
IMAGE_NAME=my-api:local CONTAINER_NAME=my-api HOST_PORT=18080 \
  ./scripts/docker-run-health.sh
```

지원 환경변수:

| 변수 | 기본값 | 설명 |
|---|---|---|
| `IMAGE_NAME` | `go-api-template:local` | 빌드할 Docker 이미지명과 태그 |
| `CONTAINER_NAME` | `go-api-template` | 실행할 컨테이너명 |
| `HOST_PORT` | `8080` | localhost에 공개할 port |
| `HEALTH_RETRIES` | `30` | health 요청 최대 횟수 |
| `HEALTH_INTERVAL_SECONDS` | `1` | health 요청 사이의 대기 시간 |

## 오류 처리

- `set -Eeuo pipefail`로 명령 실패, 미정의 변수, pipeline 실패를 즉시 감지한다.
- `docker`와 `curl` 명령이 없으면 실행 전에 명확한 오류를 출력한다.
- Docker daemon 접근 실패와 image build 실패는 해당 Docker 오류를 보존한 채 즉시 종료한다.
- health 재시도 중 컨테이너가 종료되면 불필요한 대기를 중단하고 로그를 출력한다.
- 스크립트가 관리하는 정확한 컨테이너명만 제거하며 다른 Docker 리소스는 변경하지 않는다.

## 검증

- `bash -n scripts/docker-run-health.sh`로 문법을 검사한다.
- `shellcheck`가 설치되어 있으면 정적 검사를 수행한다.
- 실제 스크립트를 실행해 image build, container run, `GET /health` 성공을 확인한다.
- 검증 후 컨테이너는 실행 상태로 유지해 사용자가 바로 API를 사용할 수 있게 한다.

## 제외 범위

- Docker Compose 기반 실행
- image push 또는 registry 인증
- HTTPS health check
- 실행 성공 후 컨테이너 자동 삭제
