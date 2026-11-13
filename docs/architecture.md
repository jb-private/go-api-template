---
title: Architecture
status: draft
---
# Architecture

의존 방향은 `handler → service → repository interface`다. 도메인은 Fiber, Redis, Kafka, cloud SDK를 import하지 않는다. `internal/platform`은 설정·lifecycle과 vendor adapter 경계를 소유한다.

Fx module은 조립만 담당하며 업무 규칙을 포함하지 않는다. 모든 장기 실행 component는 시작·종료 context를 존중하고 readiness checker로 상태를 노출한다.
