# storage_id 한 줄이 배치 선언이다. 바꾸면 새 파일만 새 곳으로 간다 (v0).
resource "filegate_binding" "notegate_attachment" {
  client_id  = "notegate"
  intent     = "attachment"
  storage_id = "minio-local"
}
