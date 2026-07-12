# terraform-provider-filegate

[filegate](https://github.com/cagojeiger/filegate) 운영자 API의 Terraform 프로바이더.
등록부(storages · clients · bindings)를 선언적으로 관리한다 — 정본은 filegate DB이고,
이 프로바이더는 `.tf` 선언과 등록부를 맞추는 얇은 클라이언트다.

filegate는 셀프호스트 서비스라, 프로바이더는 **관리 대상 인스턴스의 주소**(endpoint)와
**운영자 토큰**을 받는다. 로컬 개발이든 외부 서버든 endpoint만 바꿔 같은 프로바이더로 쓴다.

## 요구사항

- Terraform >= 1.0
- 접근 가능한 filegate 인스턴스 (endpoint + 운영자 토큰)

## 사용

```hcl
terraform {
  required_providers {
    filegate = {
      source = "cagojeiger/filegate"
    }
  }
}

provider "filegate" {
  endpoint = "https://filegate.example.com" # 생략 시 env FILEGATE_ENDPOINT
  # token은 env FILEGATE_OPERATOR_TOKEN으로 공급 (Sensitive)
}
```

| 프로바이더 인자 | env 폴백 | 설명 |
|---|---|---|
| `endpoint` | `FILEGATE_ENDPOINT` | filegate 주소 |
| `token` | `FILEGATE_OPERATOR_TOKEN` | 운영자 토큰 |

## 리소스

- `filegate_storage_s3` — s3 호환 저장 공간 (직결 기본, `force_relay`로 중계 강제)
- `filegate_storage_fs` — 로컬/NFS 파일시스템 저장 공간 (항상 중계)
- `filegate_client` — 서비스 신원
- `filegate_client_key` — 클라이언트 키 (해시만 등록; raw는 TF state에만)
- `filegate_binding` — `(client, intent) → storage` 배치 엣지

전체 그래프를 한 번에 세우는 예시는 [`examples/main.tf`](examples/main.tf) 참고.

## 로컬 개발 (레지스트리 없이)

```sh
go build -o bin/terraform-provider-filegate .
export TF_CLI_CONFIG_FILE=$PWD/dev.tfrc   # dev.tfrc.example 참고
export FILEGATE_OPERATOR_TOKEN=fgop_local-dev
terraform -chdir=examples apply
```

`dev_overrides` 모드에서는 `terraform init`이 필요 없다 (경고는 정상).

## 라이선스

Apache License 2.0 — [LICENSE](LICENSE).
