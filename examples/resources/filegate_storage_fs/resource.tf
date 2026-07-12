resource "filegate_storage_fs" "local_fs" {
  id             = "fs-local"
  root_path      = "/tmp/filegate-fs-demo" # 로컬 개발용 — 실전은 NFS 마운트
  capacity_bytes = 1073741824
}
