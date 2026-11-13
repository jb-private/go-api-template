---
title: Production Source Analysis
status: draft
---
# Production Source Analysis

## 대상

`analysis/production-sources`의 `go.mod` 중 경로에 `jp`가 없는 21개를 조사했다: `collectiv-admin-gw`, `collectiv-alarm-server`, `collectiv-alarm`, `collectiv-api-gate`, `collectiv-auth`, `collectiv-benefit`, `collectiv-delivery`, `collectiv-fraud-detector`, `collectiv-home`, `collectiv-image-server`, `collectiv-image`, `collectiv-order`, `collectiv-pay`, `collectiv-product`, `collectiv-prompt`, `collectiv-report`, `collectiv-search`, `collectiv-sensor`, `collectiv-user-auth`, `collectiv-user-batch`, `collectiv-user`.

## 관찰 결과

- 최신 API 서비스 다수는 Go 1.25.x, Fiber v3, Fx, Zap, Viper, Ent를 함께 사용한다.
- `collectiv-api-gate/go.mod`, `collectiv-home/go.mod`, `collectiv-product/go.mod`, `collectiv-user/go.mod`가 최신 조합의 대표 근거다.
- `collectiv-api-gate/internal/pkg/server/server.go`와 `collectiv-home/internal/pkg/v1/server/server.go`는 Fx lifecycle에서 Fiber를 시작·종료한다.
- 구형 `collectiv-alarm-server`와 `collectiv-image-server`는 Gin/Gorm 계열이므로 레거시 참고로만 사용했다.
- `collectiv-user-batch`와 `collectiv-sensor`는 API 서버 대표성이 낮아 구조 결정의 주 근거에서 제외했다.

## 채택과 제외

Fiber/Fx/Zap/Viper/Ent 및 lifecycle 패턴을 채택했다. 서비스별 Kafka topic, Redis key, JWT claim, AWS/GCP resource와 gRPC protobuf는 재사용 가능한 공통값이 아니므로 복사하지 않고 interface와 adapter 경계만 제공한다. 최신 서비스에 존재하는 인증·관측성 구현도 제품 정책을 내포하므로 확장 지점으로 남겼다.
