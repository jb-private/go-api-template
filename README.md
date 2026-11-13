---
title: Go API Template
status: draft
---
# Go API Template

CWS 운영 서비스의 공통 패턴으로 만든 Fiber v3/Fx 기반 API 서버 출발점이다.

## Quick start

```bash
cp -R templates/go-template my-service
cd my-service
go mod edit -module example.com/my-service
make test
CONFIG_FILE=configs/local.yaml make run
```

Docker image build, container run, health 확인을 한 번에 실행하려면:

```bash
./scripts/docker-run-health.sh
```

기본값은 image `go-api-template:local`, container `go-api-template`, host port `8080`이다. `IMAGE_NAME`, `CONTAINER_NAME`, `HOST_PORT`, `HEALTH_RETRIES`, `HEALTH_INTERVAL_SECONDS` 환경변수로 재정의할 수 있다.

기본 endpoint는 `GET /health`, `GET /ready`, `POST /api/v1/examples`, `GET /api/v1/examples/:id`다.

## 복사 후 변경

- Go module path와 application name
- port, DB driver 및 secret 환경변수
- `example` 도메인 제거 또는 이름 변경
- 필요한 extension adapter 등록
- container registry와 CI 배포 설정

확장 기능은 adapter가 등록되기 전까지 비활성화해야 한다. 활성화된 기능에 adapter가 없으면 애플리케이션이 시작 단계에서 실패한다.

## 운영 API 준비도

이 템플릿은 일반적인 HTTP API와 CRUD 개발을 시작할 수 있는 골격을 제공한다. Fiber v3, Fx, Zap, Viper, Ent를 기반으로 handler → service → repository 구조, 표준 오류 응답, request ID, recovery, access log, health/readiness endpoint, graceful shutdown, Docker, CI를 포함한다.

다만 현재 DB, migration, JWT, Redis, Kafka, gRPC, Prometheus, OpenTelemetry, AWS/GCP는 주로 interface와 설정 골격만 제공한다. 실제 adapter를 등록하지 않은 상태에서는 메모리 repository를 사용하는 단순 API와 prototype에 적합하다.

### Production source 비교

`analysis/production-sources`의 `go.mod`가 있는 28개 Go 저장소를 비교한 결과다.

| 기술 | 사용 저장소 |
|---|---:|
| Fiber | 24/28 |
| Fx | 22/28 |
| gRPC | 24/28 |
| Ent | 21/28 |
| Prometheus | 21/28 |
| OpenTelemetry | 21/28 |
| Kafka (`kafka-go`) | 18/28 |
| Redis | 16/28 |
| Zap | 23/28 |

현재 기술 선택은 최신 운영 서비스의 공통 구성과 맞지만, 동일한 운영 수준을 얻으려면 아래 항목을 보강해야 한다.

### P0 — 운영 API 개발 전 필수

1. **DB/Ent adapter와 migration**
   - PostgreSQL adapter를 기본 제공하고, 필요하면 MySQL adapter를 추가한다.
   - writer/reader 분리, connection pool, transaction context, readiness, Fx lifecycle을 연결한다.
   - `database.Module`을 애플리케이션 조립에 포함하고 `cmd/migrate`를 실제 migration 명령으로 구현한다.
2. **서버 시작·종료 안정성**
   - listener를 먼저 생성해 port bind 실패를 Fx `OnStart`에서 반환한다.
   - runtime server failure를 process lifecycle에 전파하고 `ShutdownTimeout`을 실제 종료 context에 적용한다.
3. **Request validation**
   - Fiber `StructValidator`, field tag validation, query/path/body validation을 추가한다.
   - validation error를 표준 API 오류 응답으로 변환하고 body size를 제한한다.
4. **Secret과 production 설정 검증**
   - secret은 환경변수나 AWS/GCP Secret Manager로만 주입하고 설정·로그에서 masking한다.
   - production에서 빈 JWT secret, 비안전한 TLS, 누락된 timeout 등을 startup validation으로 거부한다.
   - `.env.example`과 CI secret scanning을 제공한다.

### P1 — 운영 서비스 표준 기능

- **Observability:** `/metrics`, HTTP/DB/Redis/Kafka/gRPC metric, OTLP trace exporter, Fiber/gRPC instrumentation, provider graceful shutdown을 구현한다.
- **Extension module:** JWT middleware, Redis client, Kafka publisher/consumer, gRPC server/client, AWS/GCP storage adapter를 선택 가능한 Fx module로 제공한다.
- **Outbound client:** HTTP/gRPC timeout, 제한된 retry, backoff, trace/request ID 전파, 내부 인증, response size 제한을 공통화한다.
- **Security middleware:** 환경별 CORS allowlist, trusted proxy, secure headers, rate limit, max body size, 인증·인가 예제, 민감정보 log masking을 추가한다.
- **CI 품질·보안:** `golangci-lint`, `govulncheck`, dependency/license 검사, secret scanning, container image scan, migration 검증, generated-code diff 검증을 실행한다.

### P2 — 개발 경험

- `scripts/init-service.sh <module> <app-name>`으로 module path, application name, image name을 자동 치환한다.
- example 도메인 제거, Ent/protobuf/mock generation을 초기화 옵션으로 제공한다.
- Testcontainers 기반 integration test, OpenAPI contract test, 배포 workflow, Kubernetes probe/resource/securityContext 예제를 추가한다.
- API server 외에 worker, cron, replay, backfill 명령 패턴을 문서화한다.

### 적용 판단

| 용도 | 현재 템플릿 사용 조건 |
|---|---|
| 단순 CRUD, prototype | 현재 상태로 가능 |
| DB를 사용하는 내부 API | DB adapter와 migration 보강 후 사용 |
| 기존 Collectiv 운영 API와 동등한 서비스 | P0 전체와 관측성·통신 adapter 구현 필요 |
| API Gateway, 주문, 결제 등 중요 서비스 | idempotency, transaction/outbox, audit log 추가 필요 |

권장 구현 순서는 DB/Ent adapter와 migration → 서버 lifecycle → validation → Prometheus/OpenTelemetry → HTTP/gRPC client → JWT/Redis/Kafka module → CI 강화 → project init script 순이다.

## Documentation

- [Architecture](docs/architecture.md)
- [Configuration](docs/configuration.md)
- [Add a domain](docs/add-domain.md)
- [Extensions](docs/extensions.md)
- [Production source analysis](docs/production-source-analysis.md)
