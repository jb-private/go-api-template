---
title: Add a Domain
status: draft
---
# Add a Domain

1. `internal/domain/<name>`에 model과 repository interface를 정의한다.
2. service가 interface에만 의존하도록 작성하고 단위 테스트를 먼저 만든다.
3. handler에서 HTTP 요청과 도메인 타입을 변환한다.
4. `Module`에 provider와 route registration을 묶는다.
5. `internal/app/app.go`에 module을 추가한다.
