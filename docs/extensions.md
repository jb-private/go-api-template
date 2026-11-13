---
title: Extensions
status: draft
---
# Extensions

JWT, Redis, Kafka, gRPC, AWS와 GCP 폴더는 SDK 구현이 아닌 계약과 설정 골격이다. 해당 SDK를 추가하고 기술 중립 interface를 구현한 다음 Fx에서 adapter를 공급하고 `extensions.Adapters`의 대응 필드를 `true`로 설정한다. 마지막으로 feature 설정을 활성화한다.

adapter는 context-aware I/O, 명시적 timeout, graceful close, readiness check와 safe error wrapping을 제공해야 한다. vendor 타입을 domain interface로 누출하지 않는다.
