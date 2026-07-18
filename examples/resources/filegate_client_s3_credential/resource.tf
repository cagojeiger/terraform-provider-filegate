# 서비스가 자기 S3 SDK를 filegate에 그대로 겨눌 때 쓰는 SigV4 자격증명.
# 벤더 키는 노출하지 않는다 — 서비스는 이 키로만 인증하고 filegate가 중계한다.
# access_key_id·secret_key는 filegate가 생성하며, secret은 발급 시 한 번만
# 나가므로 대상 서비스의 k8s Secret으로 배달한다 (spec 03).
resource "filegate_client_s3_credential" "notegate" {
  client_id = "notegate"
}

output "notegate_s3_access_key_id" {
  value = filegate_client_s3_credential.notegate.access_key_id
}

output "notegate_s3_secret_key" {
  value     = filegate_client_s3_credential.notegate.secret_key
  sensitive = true
}
