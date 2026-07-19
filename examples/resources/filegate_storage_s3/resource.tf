resource "filegate_storage_s3" "minio_local" {
  id              = "minio-local"
  endpoint        = "http://127.0.0.1:9000"
  public_endpoint = "http://127.0.0.1:9000"
  region          = "us-east-1"
  bucket          = "filegate-std"

  force_path_style = true

  # 로컬 개발 전용 값 (docker-compose.yml과 동일). 실전은 TF 변수·시크릿으로.
  access_key     = "filegate"
  secret_key     = "filegate-secret"
  capacity_bytes = 1073741824 # 1 GiB
}

# ── Cloudflare R2 (S3 호환) ──────────────────────────────────────
# R2는 SigV4 S3 프로토콜. endpoint는 계정 단위, region은 관례상 "auto".
# access_key/secret_key는 R2 API 토큰에서 파생(access=토큰ID, secret=sha256(토큰값)).
# public_endpoint 생략 시 endpoint와 동일하게 등록된다(presigned 직결).
resource "filegate_storage_s3" "r2" {
  id       = "r2-prod"
  endpoint = "https://<account_id>.r2.cloudflarestorage.com"
  region   = "auto"
  bucket   = "my-bucket"

  force_path_style = true

  # 시크릿: 실전은 TF 변수/환경/remote_state로 주입한다.
  access_key     = "<r2_access_key_id>"
  secret_key     = "<r2_secret_access_key>"
  capacity_bytes = 10 * 1024 * 1024 * 1024 # 10 GiB
}
