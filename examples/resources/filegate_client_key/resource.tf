# raw 키는 여기(TF state)에만 존재한다 — filegate에는 해시만 등록된다.
# 실전은 random_password 리소스로 생성하고, raw는 대상 서비스의
# k8s Secret으로 배달한다 (spec 01).
locals {
  notegate_raw_key = "fg_local-dev-notegate-key-0123456789abcdef"
}

resource "filegate_client_key" "notegate" {
  client_id = "notegate"
  key_hash  = "sha256:${sha256(local.notegate_raw_key)}"
}
