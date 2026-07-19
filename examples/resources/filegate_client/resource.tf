resource "filegate_client" "notegate" {
  id         = "notegate"
  storage_id = filegate_storage_s3.r2.id
}
