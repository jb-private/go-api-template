---
title: Configuration
status: draft
---
# Configuration

우선순위는 environment variable, `CONFIG_FILE` YAML, default 순이다. 계층 키는 대문자 underscore 환경변수로 바뀐다. 예: `http.port`는 `HTTP_PORT`, `features.redis.enabled`는 `FEATURES_REDIS_ENABLED`다.

secret은 YAML에 저장하지 않는다. DB가 활성화되면 `DATABASE_DSN`이 필수다. cloud provider는 `none`, `aws`, `gcp`만 허용한다.
