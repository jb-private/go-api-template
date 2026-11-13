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

## Documentation

- [Architecture](docs/architecture.md)
- [Configuration](docs/configuration.md)
- [Add a domain](docs/add-domain.md)
- [Extensions](docs/extensions.md)
- [Production source analysis](docs/production-source-analysis.md)
