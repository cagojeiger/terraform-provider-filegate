## 0.2.0 (Unreleased)

BREAKING CHANGES:

* 운영자 API 경로를 서버 관례(`/api/admin/v1`)에 맞춰 갱신 (#2)

FEATURES:

* **New Resource:** `filegate_storage_s3` — S3 호환 저장 공간 등록
* **New Resource:** `filegate_storage_fs` — 로컬/NFS 파일시스템 저장 공간 등록
* **New Resource:** `filegate_client` — 서비스 신원 등록
* **New Resource:** `filegate_client_key` — 클라이언트 키 해시 등록
* **New Resource:** `filegate_client_s3_credential` — 서비스용 S3(SigV4) 자격증명 발급
* **New Resource:** `filegate_binding` — 클라이언트 intent를 storage에 잇는 연결
